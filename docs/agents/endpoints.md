# Endpoint methods

How a Biteship endpoint becomes a method here: which file and section it goes in, what it's called, and the helpers every method is built from.

## Files

One flat package, one file per Biteship resource:

```
biteship.go      BaseURL, NewRESTClient
type.go          Client, ClientOptions, defaults, types shared by several resources
enum.go          every enum type and its constants
error.go         Error type and every ErrorCode, grouped by resource
rates.go         maps.go  couriers.go  orders.go  draft_orders.go
locations.go     trackings.go  shipping_labels.go  webhook.go
```

- Unexported helpers shared by every method live in `biteship.go`: `do` (send, decode, turn non-2xx into `*Error`), `pathID` (escape an id, refuse an empty one), `withQuery`. A method is those plus a path, nothing else.

## Sections inside a resource file

A resource file reads top to bottom as: the resource itself, then one section per kind of operation, always in this order and each opened by its marker comment.

```go
// (no marker) the resource: types more than one section uses (OrderResponse, Order, nested)

// --- Create ---
// --- Read ---
// --- Update ---
// --- Delete ---
```

- A file only has the sections it needs (`rates.go` is all Read), never out of order, never twice.
- Inside a section each operation is together: its request or params type, its response type, then its method. Everything about "get" is in Read, and nowhere else.
- The verb decides the section:

| Section | Verbs |
|---|---|
| Create | `Create` |
| Read | `Get`, `Search` |
| Update | `Update`, `Confirm` (an action that changes the resource) |
| Delete | `Delete`, `Cancel` |

- This holds for methods and for types named after an operation (`GetCancellationReasonsParams` is in Read, `CancelOrderResponse` in Delete). A type that isn't named after an operation (`CancellationReason`) sits next to the one that uses it.
- `TestResourceFilesFollowCRUDSections` in `layout_test.go` fails on a method or type under the wrong section, on sections out of order, and on a `*Client` method whose verb it doesn't know. A new verb is added to `crudVerbs` there and to the table above.
- Test files and the README coverage table follow the same order, without the markers.

## Naming

- Signature: `func (c *Client) <Verb><Resource>(ctx context.Context, ...) (*<Verb><Resource>Response, error)`. `ctx` is always first. Endpoints that answer with the bare resource share `<Resource>Response` (`OrderResponse`, `DraftOrderResponse`, `LocationResponse`, `TrackingResponse`).
- Verbs: `Get` (retrieve or list), `Create`, `Update`, `Delete`, plus the Biteship action name where there is one (`CancelOrder`, `ConfirmDraftOrder`, `SearchAreas`).
- Path ids are plain string params (`GetOrder(ctx, id)`) and always go through `pathID`; bodies are a `<Verb><Resource>Request` value; query strings are a `<Verb><Resource>Params` value built with `url.Values`, leaving out params that are empty.
- A 2xx with an empty body is an error, except on an endpoint whose docs show no response (`DeleteDraftOrder`), which checks for `errEmptyBody`.
- A 2xx whose body says `"success": false` is returned as an `*Error` too (with the 2xx as its `StatusCode`), never as a response with a nil error.
- A non-2xx response decodes into `*Error` with `StatusCode` filled from the HTTP response. Everything else (network, encoding) is wrapped: `fmt.Errorf("biteship: <action>: %w", err)`.
- Error strings are lowercase, start with `biteship:`, and have no trailing punctuation.

## One method per way of calling

- One method per way of calling, not one method with every field. When the docs split an endpoint into types of request (Rates: by area id, postal code, coordinate, mix, type), each type gets `<Verb><Resource>By<What>` and its own request struct holding only the fields that type uses. Fields they share are repeated flat in each struct, not embedded, so a caller fills one plain literal. They share the response type and one unexported method that does the call.
- Rates is the case today: `GetRatesByAreaID`, `GetRatesByPostalCode`, `GetRatesByCoordinate`, `GetRatesByMix`, `GetRatesByType`, all through `getRates`, all returning `GetRatesResponse`. There is no catch-all `GetRates`, on purpose.

## Request and response types

- Requests: every field has `omitempty`; required ones say `Required.` in their comment. Nested optional objects are pointers (`*Coordinate`). An optional bool whose default is true is a `*bool` set with `biteship.Bool`, or false could never be sent (`ShippingLabelSettings`).
- Update requests are a defined type over the create request (`type UpdateOrderRequest CreateOrderRequest`) when the fields are the same.
- Responses: embed `BaseResponse`, plus the resource struct when it's reused (`OrderResponse{BaseResponse; Order}`). Nullable fields are plain values, pointers only when missing and zero mean different things.
- When a request-side type needs pointers and the response echoes the same fields filled in, they are two types (`ShippingLabelSettings` to send, `AppliedShippingLabelSettings` to read).
- Enums are string types with a constant per documented value, in `enum.go`. Never `iota`.
