# AGENTS.md

Rules for anyone (human or AI) changing this repo. This is the only instruction file; tool-specific configs are gitignored on purpose.

## Meta

When code establishes a new pattern, convention or constraint, record it without being asked: the full rule goes into the matching `docs/agents/<topic>.md` (create one if no topic fits). This file only gets a one-line entry under Project-Specific, plus a row in the table below for a new doc. State each rule once, as briefly as it can be stated; point to real code instead of pasting examples.

Everything above `## Project-Specific` applies to any Go client library for a third-party HTTP API; keep this library's own API name, endpoints, units and business terms out of it.

**Read before working in these areas:**

| Working on | Read |
|---|---|
| Adding or changing an endpoint method, its request or response types, or where it sits in its file | `docs/agents/endpoints.md` |
| Checking a field, unit, auth or behaviour against the provider, or anything the provider documents badly | `docs/agents/biteship-api.md` |
| Adding or renaming an error code, or touching the `Error` type | `docs/agents/errors.md` |
| Writing a test or a fixture | `docs/agents/testing.md` |
| Webhook payloads, or checking that a webhook call is genuine | `docs/agents/webhooks.md` |

## What this is

A Go client library for a third-party HTTP API, imported by other people, so the public API is a promise: don't rename or remove exported identifiers casually.

- **Standard library only.** No third-party dependencies, tests included.
- **Minimum Go is set in `go.mod`.** Don't use language or stdlib features newer than that.
- **The provider's API docs are the source of truth.** Check every field name, type and endpoint against them, never against memory. When the docs contradict themselves, follow the JSON examples and note the conflict in a comment.
- Where the docs are silent, the provider's other published material (a Postman collection, an OpenAPI file) is the next source. Whatever rests on it, or on an assumption, says so in its comment.

## Layout

One flat package, one file per API resource:

```
<package>.go     BaseURL, NewRESTClient, unexported request/decode helpers
type.go          Client, ClientOptions, defaults, types shared by several resources
enum.go          every enum type and its constants
error.go         Error type and every ErrorCode, grouped by resource
<resource>.go    one per API resource (orders.go, rates.go, webhook.go, ...)
```

- A resource file is laid out in CRUD sections, always in this order: the resource's shared types first, then `// --- Create ---`, `// --- Read ---`, `// --- Update ---`, `// --- Delete ---`. Only the sections the resource has, each at most once.
- Inside a section each operation stays together: its request or params type, its response type, then its method. Everything about reading a resource is in Read and nowhere else.
- The verb decides the section: create goes in Create, get and search in Read, update and other actions that change the resource in Update, delete and cancel in Delete.
- A type used by two or more resources moves to `type.go`.
- Unexported helpers shared by every method (building requests, decoding errors) live in `<package>.go`.

## Client

- `Client` fields are unexported and set once in `NewRESTClient`, so a client is safe to share across goroutines and credentials can't leak through printing.
- New configuration goes into `ClientOptions` as an optional field with a sensible default when zero. Never add constructor parameters.
- A nil `HTTPClient` falls back to `DefaultHTTPClient`; an empty `BaseURL` falls back to the `BaseURL` const.
- Methods build URLs from `c.baseURL`, never the const.
- Authentication headers are set in one shared request helper, never per method.

## Methods

- Signature: `func (c *Client) <Verb><Resource>(ctx context.Context, ...) (*<Verb><Resource>Response, error)`. `ctx` is always first.
- Verbs: `Get` (retrieve or list), `Create`, `Update`, `Delete`, plus the provider's own action name where there is one (`CancelOrder`, `ConfirmDraftOrder`, `SearchAreas`).
- One method per way of calling, not one method with every field. When the provider's docs split an endpoint into types of request, each type gets `<Verb><Resource>By<What>` and its own request struct holding only the fields that type uses. Shared fields are repeated flat in each struct, not embedded, so a caller fills one plain literal.
- Path ids are plain string params (`GetOrder(ctx, id)`); bodies are a `<Verb><Resource>Request` value; query strings are a `<Verb><Resource>Params` value built with `url.Values`.
- Don't repeat the provider's validation (limits, required fields, business rules); it changes without notice and the API answers with a precise error code. Only reject what would send a broken request, like an empty path id.
- Set `Content-Type: application/json` on requests with a body.
- A non-2xx response decodes into `*Error` with `StatusCode` filled from the HTTP response. Everything else (network, encoding) is wrapped: `fmt.Errorf("<package>: <action>: %w", err)`.
- Error strings are lowercase, start with `<package>:`, and have no trailing punctuation.

## Types

- JSON tags match the API exactly, including its casing and typos. Never "fix" a tag the API misspells.
- Field order follows the provider's docs, so a struct can be checked against its page top to bottom.
- Go initialisms are all caps: `ID`, `URL`, `HTTP`, `API`, `SKU` (`WaybillID`, `PhotoURL`).
- Money: `int64` in the currency's smallest unit the API uses. Counts and codes: `int`. Measurements and coordinates: `float64`. No unsigned or sized ints.
- Requests: every field has `omitempty`; required ones say `Required.` in their comment. Nested optional objects are pointers (`*Coordinate`). An optional bool the API defaults to true is a `*bool`, or false could never be sent.
- Update requests are a defined type over the create request (`type UpdateOrderRequest CreateOrderRequest`) when the fields are the same.
- Responses: embed `BaseResponse`, plus the resource struct when it's reused (`OrderResponse{BaseResponse; Order}`). Nullable fields are plain values, pointers only when missing and zero mean different things.
- Datetimes in responses are `string` unless the API documents one consistent format; one bad `time.Time` fails the whole decode.
- Undocumented shapes are `json.RawMessage`; free-form metadata is `map[string]any`.
- Enums are string types with a constant per documented value, in `enum.go`. Never `iota`.
- Error codes are `ErrorCode` constants named `ErrCode<Resource><What>`, in `error.go` under a comment naming the endpoint. One constant per number, never a second name for the same value.

## Comments

- Every exported type, field, constant and function has a comment starting with its name.
- Say what the value means for a caller: units, allowed values, where it comes from, which endpoint only sends it. Don't restate the type.
- Write like a person explaining it, not boilerplate. No em dashes.

## Logging

The library never logs. Return errors with enough context for the caller to log them. Callers who want request logs pass an `HTTPClient` with their own `RoundTripper`.

## Testing

- `go test ./... -race` must pass; also `gofmt -l .` (empty) and `go vet ./...`.
- Stdlib `testing` only. Same-package `<file>_test.go`, table-driven with `t.Run`.
- Endpoint methods are tested against an `httptest.Server`: assert method, path, headers and body sent, and decode both a success fixture and an `*Error` fixture. Fixtures copy the JSON examples from the provider's docs.
- Point the client at the test server through `ClientOptions`, never by changing package globals.
- No test talks to the real API.

## Unused and Deprecated Code

- Unexported code a change leaves unused is deleted in the same change.
- Exported identifiers are a promise to callers, so they aren't deleted right away. Mark them `// Deprecated: Use X instead.` as its own paragraph at the end of the doc comment, keep them working (a thin wrapper over the replacement), and remove them only in a major version.
- When the provider retires a field, endpoint or enum value, deprecate it the same way and say so in the comment ("the API stopped sending this in <month year>").

## Git

- Commit format: `type(scope): message`, lowercase imperative. Types `feat`, `fix`, `chore`, `refactor`, `docs`, `test`; scope is the resource or area (`orders`, `client`, `errors`).
- One commit per feature. Never push.
- Before applying this convention, check `git log --oneline -20`; if the repo already follows a different one, follow it instead.

## Project-Specific

Conventions that only apply to this library's API. One line per topic: what must not break or what must change together, then where the full rule lives. Read the doc before working in that area.

- **Identity:** module `github.com/ramufinds/biteship-go`, package `biteship`, minimum Go 1.22, client for the [Biteship API](https://biteship.com/en/docs/api) (full: docs/agents/biteship-api.md).
- **Auth and environments:** `Authorization` is the raw API key, no `Bearer`; sandbox and production share one URL and the key picks the mode (full: docs/agents/biteship-api.md).
- **Units and JSON:** money is `int64` IDR, weight grams, dimensions cm; tags are snake_case and keep Biteship's typos (`shippment_fee`); response datetimes stay `string` because orders and draft orders format them differently (full: docs/agents/biteship-api.md).
- **Thin docs:** `UpdateOrder`, `GetPublicTracking` and the response of `DeleteDraftOrder` rest on an overview line, an error-page line and the Postman collection; their comments say so and must keep saying so until the docs catch up (full: docs/agents/biteship-api.md).
- **CRUD sections:** `Confirm` counts as Update and `Cancel` as Delete; `layout_test.go` fails on a method or type under the wrong `// --- <Section> ---` marker, and a new verb must be added to `crudVerbs` there (full: docs/agents/endpoints.md).
- **Rates:** five methods (`GetRatesByAreaID`, `ByPostalCode`, `ByCoordinate`, `ByMix`, `ByType`) over one endpoint, each with its own flat request; there is no catch-all `GetRates` and none should come back (full: docs/agents/endpoints.md).
- **Method helpers:** every path id goes through `pathID`, every call through `do`; an empty 2xx body is an error everywhere except `DeleteDraftOrder` (full: docs/agents/endpoints.md).
- **Shipping label settings:** request switches are `*bool` set with `biteship.Bool`, responses use the separate plain `AppliedShippingLabelSettings` (full: docs/agents/endpoints.md).
- **Error codes:** quota and plan codes are shared by every API and named `ErrCodePlan<What>`, the resource-less ones `ErrCode<What>`; search `error.go` for the number before adding a constant (full: docs/agents/errors.md).
- **Fixtures:** `testdata/<resource>_<action>.json` are the docs' own examples, changed only where the example isn't valid JSON, typos kept; request tests compare against them (full: docs/agents/testing.md).
- **Webhooks:** Biteship doesn't sign the body, it sends a dashboard-set secret in a header; `ValidateWebhook` must keep failing when the secret is empty, and a handler must accept the empty-body request Biteship sends on save (full: docs/agents/webhooks.md).
