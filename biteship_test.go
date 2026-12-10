package biteship

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const testAPIKey = "biteship_test.key"

// exchange is one request the client should send and the answer the fake Biteship gives.
type exchange struct {
	method string
	path   string
	// query is the raw query string, "" when the call has none
	query string
	// reqBody is the JSON the client should send, "" when the call has no body
	reqBody string
	status  int
	resBody string
}

// newTestClient starts a fake Biteship that checks the request against x and answers with
// x.status and x.resBody, and returns a client pointed at it.
func newTestClient(t *testing.T, x exchange) *Client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != x.method {
			t.Errorf("method = %s, want %s", r.Method, x.method)
		}
		if r.URL.Path != x.path {
			t.Errorf("path = %s, want %s", r.URL.Path, x.path)
		}
		if r.URL.RawQuery != x.query {
			t.Errorf("query = %q, want %q", r.URL.RawQuery, x.query)
		}
		if got := r.Header.Get("Authorization"); got != testAPIKey {
			t.Errorf("Authorization = %q, want the raw key", got)
		}

		raw, _ := io.ReadAll(r.Body)
		if x.reqBody == "" {
			if len(raw) != 0 {
				t.Errorf("body = %s, want none", raw)
			}
			if got := r.Header.Get("Content-Type"); got != "" {
				t.Errorf("Content-Type = %q on a request without a body", got)
			}
		} else {
			if got := r.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			if !sameJSON(t, raw, []byte(x.reqBody)) {
				t.Errorf("body = %s\nwant %s", raw, x.reqBody)
			}
		}

		w.WriteHeader(x.status)
		_, _ = io.WriteString(w, x.resBody)
	}))
	t.Cleanup(srv.Close)

	return NewRESTClient(testAPIKey, ClientOptions{BaseURL: srv.URL})
}

// sameJSON compares two documents by value, so key order and whitespace don't matter.
func sameJSON(t *testing.T, got, want []byte) bool {
	t.Helper()

	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Errorf("sent body isn't json: %v", err)
		return false
	}
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatalf("wanted body isn't json: %v", err)
	}
	return reflect.DeepEqual(g, w)
}

// fixture reads testdata/<name>.json. The files are the JSON examples from the Biteship
// docs, touched only where the docs' own example wasn't valid JSON.
func fixture(t *testing.T, name string) string {
	t.Helper()

	raw, err := os.ReadFile(filepath.Join("testdata", name+".json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return string(raw)
}

// wantError checks err is the *Error Biteship's answer should have decoded into.
func wantError(t *testing.T, err error, status int, code ErrorCode, message string) {
	t.Helper()

	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want *Error", err)
	}
	if apiErr.StatusCode != status || apiErr.Code != code || apiErr.Message != message {
		t.Errorf("err = %+v, want status %d code %d message %q", apiErr, status, code, message)
	}
}

func TestFixturesAreValidJSON(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("testdata", "*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures found (err = %v)", err)
	}
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		if !json.Valid(raw) {
			t.Errorf("%s isn't valid json", file)
		}
	}
}

func TestNewRESTClient(t *testing.T) {
	custom := &http.Client{}

	tests := []struct {
		name        string
		options     ClientOptions
		wantBaseURL string
		wantHTTP    *http.Client
	}{
		{name: "zero options", options: ClientOptions{}, wantBaseURL: BaseURL, wantHTTP: DefaultHTTPClient},
		{name: "custom http client", options: ClientOptions{HTTPClient: custom}, wantBaseURL: BaseURL, wantHTTP: custom},
		{name: "custom base url", options: ClientOptions{BaseURL: "http://localhost:8080"}, wantBaseURL: "http://localhost:8080", wantHTTP: DefaultHTTPClient},
		{name: "trailing slash is dropped", options: ClientOptions{BaseURL: "http://localhost:8080/"}, wantBaseURL: "http://localhost:8080", wantHTTP: DefaultHTTPClient},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewRESTClient(testAPIKey, tt.options)
			if c.apiKey != testAPIKey {
				t.Errorf("apiKey = %q", c.apiKey)
			}
			if c.baseURL != tt.wantBaseURL {
				t.Errorf("baseURL = %q, want %q", c.baseURL, tt.wantBaseURL)
			}
			if c.httpClient != tt.wantHTTP {
				t.Errorf("httpClient = %p, want %p", c.httpClient, tt.wantHTTP)
			}
		})
	}
}

// every method that takes a path id has to refuse an empty one before touching the network
func TestEmptyIDIsRejected(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("%s %s reached the server", r.Method, r.URL.Path)
	}))
	defer srv.Close()

	c := NewRESTClient(testAPIKey, ClientOptions{BaseURL: srv.URL})
	ctx := context.Background()

	tests := []struct {
		action string
		call   func() (any, error)
	}{
		{"get order", func() (any, error) { return c.GetOrder(ctx, "") }},
		{"update order", func() (any, error) { return c.UpdateOrder(ctx, "", UpdateOrderRequest{}) }},
		{"cancel order", func() (any, error) { return c.CancelOrder(ctx, "", CancelOrderRequest{}) }},
		{"get draft order", func() (any, error) { return c.GetDraftOrder(ctx, "") }},
		{"get draft order rates", func() (any, error) { return c.GetDraftOrderRates(ctx, "") }},
		{"update draft order", func() (any, error) { return c.UpdateDraftOrder(ctx, "", UpdateDraftOrderRequest{}) }},
		{"delete draft order", func() (any, error) { return c.DeleteDraftOrder(ctx, "") }},
		{"confirm draft order", func() (any, error) { return c.ConfirmDraftOrder(ctx, "") }},
		{"get location", func() (any, error) { return c.GetLocation(ctx, "") }},
		{"update location", func() (any, error) { return c.UpdateLocation(ctx, "", UpdateLocationRequest{}) }},
		{"delete location", func() (any, error) { return c.DeleteLocation(ctx, "") }},
		{"get tracking", func() (any, error) { return c.GetTracking(ctx, "") }},
		{"get public tracking", func() (any, error) { return c.GetPublicTracking(ctx, "", "jne") }},
		{"get public tracking", func() (any, error) { return c.GetPublicTracking(ctx, "0123082100003094", "") }},
		{"get shipping label", func() (any, error) { return c.GetShippingLabel(ctx, "", GetShippingLabelParams{}) }},
		{"get bulk shipping label", func() (any, error) { return c.GetBulkShippingLabel(ctx, "") }},
	}

	for _, tt := range tests {
		t.Run(tt.action, func(t *testing.T) {
			res, err := tt.call()
			if want := "biteship: " + tt.action + ": id is empty"; err == nil || err.Error() != want {
				t.Errorf("err = %v, want %q", err, want)
			}
			// a typed nil pointer in an any isn't == nil, so look inside
			if v := reflect.ValueOf(res); !v.IsNil() {
				t.Errorf("res = %+v, want nil", res)
			}
		})
	}
}

// an id is caller input, so it must not be able to change which endpoint gets hit
func TestPathIDIsEscaped(t *testing.T) {
	var gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		_, _ = io.WriteString(w, `{"success": true}`)
	}))
	defer srv.Close()

	c := NewRESTClient(testAPIKey, ClientOptions{BaseURL: srv.URL})
	if _, err := c.GetOrder(context.Background(), "abc/cancel?x=1"); err != nil {
		t.Fatalf("err = %v", err)
	}
	if want := "/v1/orders/abc%2Fcancel%3Fx=1"; gotPath != want {
		t.Errorf("path = %s, want %s", gotPath, want)
	}
}

func TestTransportErrorIsWrapped(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	c := NewRESTClient(testAPIKey, ClientOptions{BaseURL: srv.URL})
	// nothing is listening anymore, so the request fails before any HTTP happens
	srv.Close()

	res, err := c.GetOrder(context.Background(), "5dd599ebdefcd4158eb8470b")
	if err == nil || !strings.HasPrefix(err.Error(), "biteship: get order: ") {
		t.Errorf("err = %v, want it wrapped with the action", err)
	}
	var apiErr *Error
	if errors.As(err, &apiErr) {
		t.Errorf("err = %+v, a network failure isn't a Biteship answer", apiErr)
	}
	if res != nil {
		t.Errorf("res = %+v, want nil", res)
	}
}

func TestMalformedSuccessBodyIsAnError(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr string
	}{
		{name: "empty", body: "", wantErr: "biteship: get order: decode response: empty response body"},
		{name: "not json", body: "<html>ok</html>", wantErr: "biteship: get order: decode response: "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{method: http.MethodGet, path: "/v1/orders/abc", status: http.StatusOK, resBody: tt.body})

			res, err := c.GetOrder(context.Background(), "abc")
			if err == nil || !strings.HasPrefix(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want prefix %q", err, tt.wantErr)
			}
			if res != nil {
				t.Errorf("res = %+v, want nil", res)
			}
		})
	}
}

// a 2xx whose body says it failed must not come back as a nil error with an empty response
func TestSuccessFalseOnOKIsAnError(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		wantErr bool
		wantMsg string
	}{
		{name: "failure under error", body: `{"success": false, "error": "Order not found", "code": 40002057}`, wantErr: true, wantMsg: "Order not found"},
		{name: "failure under message", body: `{"success": false, "message": "Something went wrong"}`, wantErr: true, wantMsg: "Something went wrong"},
		{name: "failure with no text", body: `{"success": false}`, wantErr: true, wantMsg: "OK"},
		{name: "success", body: `{"success": true, "id": "abc"}`},
		// not every success carries the flag, and its absence isn't a failure
		{name: "no success key", body: `{"id": "abc"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{method: http.MethodGet, path: "/v1/orders/abc", status: http.StatusOK, resBody: tt.body})

			res, err := c.GetOrder(context.Background(), "abc")

			if !tt.wantErr {
				if err != nil || res == nil || res.ID != "abc" {
					t.Errorf("res = %+v, err = %v", res, err)
				}
				return
			}
			var apiErr *Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *Error", err)
			}
			if apiErr.StatusCode != http.StatusOK || apiErr.Message != tt.wantMsg {
				t.Errorf("err = %+v, want message %q", apiErr, tt.wantMsg)
			}
			if res != nil {
				t.Errorf("res = %+v, want nil", res)
			}
		})
	}
}

// the plan errors carry their extra fields next to "error", not under "details"
func TestPlanErrorFields(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		want   Error
	}{
		{
			name:   "feature not on plan",
			status: http.StatusUnprocessableEntity,
			body: `{
				"success": false,
				"code": 42200002,
				"error": "This feature is not available on your current subscription plan. Please upgrade to continue.",
				"feature_key": "order.features.is_eligible_for_shipping_label_api",
				"required_tier": "grow"
			}`,
			want: Error{
				StatusCode:   http.StatusUnprocessableEntity,
				Code:         ErrCodePlanFeatureUnavailable,
				Message:      "This feature is not available on your current subscription plan. Please upgrade to continue.",
				FeatureKey:   "order.features.is_eligible_for_shipping_label_api",
				RequiredTier: "grow",
			},
		},
		{
			name:   "overage without balance",
			status: http.StatusPaymentRequired,
			body: `{
				"success": false,
				"code": 40200000,
				"error": "You have reached your monthly Rates API limit and do not have sufficient balance for the overage charge (Rp5). Please top up your balance.",
				"amount": 10
			}`,
			want: Error{
				StatusCode: http.StatusPaymentRequired,
				Code:       ErrCodePlanInsufficientBalance,
				Message:    "You have reached your monthly Rates API limit and do not have sufficient balance for the overage charge (Rp5). Please top up your balance.",
				Amount:     10,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{method: http.MethodGet, path: "/v1/couriers", status: tt.status, resBody: tt.body})

			_, err := c.GetCouriers(context.Background())
			var apiErr *Error
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *Error", err)
			}
			if !reflect.DeepEqual(*apiErr, tt.want) {
				t.Errorf("err = %+v\nwant %+v", *apiErr, tt.want)
			}
		})
	}
}

func TestErrorString(t *testing.T) {
	tests := []struct {
		name string
		err  Error
		want string
	}{
		{name: "with code", err: Error{StatusCode: 400, Code: ErrCodeOrderNotFound, Message: "Order not found"}, want: "biteship: 40002057 Order not found (http 400)"},
		{name: "without code", err: Error{StatusCode: 401, Message: "Unauthorized"}, want: "biteship: Unauthorized (http 401)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}
