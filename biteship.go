package biteship

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// BaseURL is where every request goes. Sandbox and production share it; the API key picks the mode.
const BaseURL = "https://api.biteship.com"

// errEmptyBody is what do reports when a 2xx came back with nothing in it. Almost every
// endpoint promises a body, so that's an error; the one that doesn't checks for this.
var errEmptyBody = errors.New("empty response body")

// do sends one request and decodes a 2xx body into out. A nil body sends no body,
// a nil out discards the response.
func (c *Client) do(ctx context.Context, action, method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("biteship: %s: %w", action, err)
		}
		reader = bytes.NewReader(buf)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("biteship: %s: %w", action, err)
	}
	req.Header.Set("Authorization", c.apiKey)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("biteship: %s: %w", action, err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return decodeError(res)
	}

	if out == nil {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil
	}

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("biteship: %s: read response: %w", action, err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return fmt.Errorf("biteship: %s: decode response: %w", action, errEmptyBody)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("biteship: %s: decode response: %w", action, err)
	}

	// a 2xx that says "success": false is still a refusal. Biteship isn't known to do
	// that, but a caller who gets a nil error won't think to look at Success
	var envelope struct {
		Success *bool `json:"success"`
	}
	if err := json.Unmarshal(raw, &envelope); err == nil && envelope.Success != nil && !*envelope.Success {
		return decodeErrorBody(res.StatusCode, raw)
	}
	return nil
}

// decodeError turns a non-2xx response into *Error. Gateways and plain 5xx pages
// aren't JSON, so the HTTP status text stands in for the message then.
func decodeError(res *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return decodeErrorBody(res.StatusCode, raw)
}

// decodeErrorBody builds the *Error out of a body that's already been read.
func decodeErrorBody(status int, raw []byte) error {
	apiErr := &Error{StatusCode: status}
	if err := json.Unmarshal(raw, apiErr); err != nil || apiErr.Message == "" {
		// failures carry their text under "error", but fall back to "message" before giving up
		var alt struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(raw, &alt) == nil && alt.Message != "" {
			apiErr.Message = alt.Message
		} else {
			apiErr.Message = http.StatusText(status)
		}
	}
	return apiErr
}

// pathID makes an id safe to put in a path. An empty one is refused: "/v1/orders/" + ""
// is a different endpoint, and the caller would get a confusing answer from it.
func pathID(action, id string) (string, error) {
	if id == "" {
		return "", fmt.Errorf("biteship: %s: id is empty", action)
	}
	return url.PathEscape(id), nil
}

// withQuery appends the query string, or nothing when every param was left empty.
func withQuery(path string, query url.Values) string {
	if len(query) == 0 {
		return path
	}
	return path + "?" + query.Encode()
}

// NewRESTClient returns a client that authenticates with apiKey. A zero ClientOptions is fine.
func NewRESTClient(apiKey string, options ClientOptions) *Client {
	// nobody should have to build an http.Client just to get started
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = DefaultHTTPClient
	}

	// methods append paths like "/v1/orders", so a trailing slash would double up
	baseURL := strings.TrimRight(options.BaseURL, "/")
	if baseURL == "" {
		baseURL = BaseURL
	}

	return &Client{
		apiKey:     apiKey,
		baseURL:    baseURL,
		httpClient: httpClient,
	}
}
