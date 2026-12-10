# The Biteship API

What is particular to Biteship itself: where the truth lives, how requests authenticate, which units and JSON quirks the types have to follow, and which parts of the library rest on thin documentation.

## Identity

- `biteship-go` is a Go client library for the [Biteship API](https://biteship.com/en/docs/api). Module `github.com/ramufinds/biteship-go`, package `biteship`.
- **Minimum Go is set in `go.mod`** (1.22). Don't use language or stdlib features newer than that.

## Sources of truth

- **The Biteship docs are the source of truth.** Check every field name, type and endpoint against them, never against memory. When the docs contradict themselves, follow the JSON examples and note the conflict in a comment.
- Where a docs page is silent, Biteship's own Postman collection (linked from the docs) is the next source. Whatever rests on it, or on an assumption, says so in its comment.
- What the live API has been seen doing outranks both when they disagree with it (an undocumented field that is really sent, a request that really arrives unsigned). Say in the comment that it comes from observation, not from the docs.
- The docs change: endpoints, error codes and whole APIs (Shipping Label, the plan and quota codes) were added in late 2026. Read the [changelog](https://biteship.com/en/docs/api/changelog) before trusting an older reading of a page.

## Authentication and environments

- Set `Authorization` to the raw API key and `Content-Type: application/json` on requests with a body.
- Methods build URLs from `c.baseURL`, never the const. Sandbox and production share one URL; the API key picks the mode.
- `Client` fields are unexported and set once in `NewRESTClient`, so a client is safe to share across goroutines and the API key can't leak through printing.

## Units and JSON

- JSON tags match Biteship exactly: snake_case, including their typos (`shippment_fee`). Never camelCase.
- Field order follows the Biteship docs, so a struct can be checked against its page top to bottom.
- Go initialisms are all caps: `ID`, `URL`, `HTTP`, `API`, `SKU`, `COD` (`WaybillID`, `DriverPhotoURL`).
- Money: `int64` IDR. Counts, postal codes, codes: `int`. Weight (grams), dimensions (cm), coordinates: `float64`. No unsigned or sized ints.
- Datetimes in responses are `string`; Biteship mixes formats and one bad `time.Time` fails the whole decode. Orders send `2029-09-24T12:00+07:00` (no seconds, not RFC 3339), draft orders send `2024-09-19T03:40:22.810Z`.
- Undocumented shapes (`extra`, `tax_lines`, `stops`) are `json.RawMessage`; free-form `metadata` is `map[string]any`.
- A field Biteship only sends on some endpoints gets `omitempty` and a comment saying which.
- Don't repeat Biteship's validation (limits, required fields, courier rules); it changes without notice and Biteship answers with a precise `ErrorCode`. Only reject what would send a broken request, like an empty path id.

## Where the docs are thin

Each of these says so in its own comment. Keep that comment honest when the docs catch up.

| What | What the docs give | What the code assumes |
|---|---|---|
| `UpdateOrder` | `POST /v1/orders/:id` in the Orders overview and its error codes, no page | body and response mirror create |
| `GetPublicTracking` | one line on the Tracking error page naming `GET /v1/trackings/:waybillId/couriers/:courierId` | response has the shape of `GetTracking`; the second path value is the courier code. A production integration calls it exactly this way and reads waybill, status, link, driver and history from it |
| Area names on an order | not shown on any Orders page | `ShipmentOrigin` has `administrative_division_level_1..4_name`, because a real `GET /v1/orders/:id` sends them and the Postman collection shows them |
| COD currency keys | docs pages: `amount_currency`, `fee_currency` | the Postman collection shows orders sending `amountCurrency`, `feeCurrency`; `CashOnDelivery.UnmarshalJSON` accepts both |
| `Order.ReturnID`, COD `status` | Postman collection only | |
| `Location` beyond its first five fields | docs pages show id, name, contact and address only | note, coordinate, postal code, status, timestamps, type and the two raw lists come from the Postman collection |
| `UpdateLocation`, `DeleteLocation` responses | docs: the location back, and the removed id | Postman: a message only, so both can come back with nothing but the envelope |
| `Courier.AvailableCollectionMethod`, `GetRatesResponse.Stops` | Postman collection only | |
| Draft order not found | error page: `40411007` | Postman: `40400000` (`ErrCodeNotFound`); a caller checks for both |
| Webhook installation request | "if you set a signature key and secret, that header is included too" | seen arriving without it, so `WebhookMiddleware` lets an empty body through (see `webhooks.md`) |
| A 2xx with `"success": false` | never mentioned | `do` turns it into an `*Error` anyway, so a refusal can't come back as a nil error |
| `DeleteDraftOrder` | no response on the docs page; the Postman collection shows the draft back with status `deleted` | decodes that draft, and still treats an empty 2xx as a clean delete |
| `DraftOrderStatusDeleted` | Postman collection only | |
| `TrackingResponse` | field table says `message`, the JSON example says `messsage` | `UnmarshalJSON` accepts both |
| `GetRatesByTypeRequest` | the example locates the destination by coordinate only | area id and postal code are offered too |
| `Error.Amount` | "response may include amount", nothing more | kept as a plain number |
