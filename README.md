# biteship-go

[![CI](https://github.com/ramufinds/biteship-go/actions/workflows/ci.yml/badge.svg)](https://github.com/ramufinds/biteship-go/actions/workflows/ci.yml)

Unofficial Go client for the [Biteship API](https://biteship.com/en/docs/api): shipping rates, orders, draft orders, tracking, shipping labels, saved locations and webhooks for Indonesian couriers.

- A method for every documented endpoint, with typed requests, responses and error codes.
- No dependencies beyond the Go standard library.
- Checked against Biteship's docs pages, its Postman collection and a production integration. Where those disagree, the code says so in a comment.

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [Guide](#guide): [client](#client), [areas](#areas), [rates](#rates), [orders](#orders), [draft orders](#draft-orders), [tracking](#tracking), [shipping labels](#shipping-labels), [locations](#locations), [webhooks](#webhooks), [errors](#errors)
- [Coverage](#coverage)
- [Where the docs are thin](#where-the-docs-are-thin)
- [Contributing](#contributing)

## Install

```sh
go get github.com/ramufinds/biteship-go
```

Requires Go 1.22 or newer. The import path ends in `biteship-go`, the package is called `biteship`:

```go
import "github.com/ramufinds/biteship-go"
```

## Quick start

Price a shipment, book the courier the customer picked, and keep the ids you need later. Money is `int64` rupiah, weight is grams, dimensions are centimetres.

```go
client := biteship.NewRESTClient(os.Getenv("BITESHIP_API_KEY"), biteship.ClientOptions{})
ctx := context.Background()

items := []biteship.Item{{
	Name:     "Black L",
	Category: biteship.ItemCategoryFashion,
	Value:    165000,
	Quantity: 1,
	Weight:   200,
}}

rates, err := client.GetRatesByPostalCode(ctx, biteship.GetRatesByPostalCodeRequest{
	OriginPostalCode:      12440,
	DestinationPostalCode: 12950,
	Couriers:              "jne,sicepat,anteraja",
	Items:                 items,
})
if err != nil {
	return err
}
pick := rates.Pricing[0] // show them to your customer, this just takes the first

order, err := client.CreateOrder(ctx, biteship.CreateOrderRequest{
	OriginContactName:       "Amir",
	OriginContactPhone:      "088888888888",
	OriginAddress:           "Plaza Senayan, Jalan Asia Afrika",
	OriginPostalCode:        12440,
	DestinationContactName:  "John Doe",
	DestinationContactPhone: "088888888888",
	DestinationAddress:      "Lebak Bulus MRT",
	DestinationPostalCode:   12950,
	CourierCompany:          pick.Company,
	CourierType:             pick.CourierServiceCode,
	DeliveryType:            biteship.DeliveryTypeNow,
	ReferenceID:             "INV-2026-0001", // your own order id, see Orders below
	Items:                   items,
})
if err != nil {
	return err
}

// keep these: order.ID (get, cancel, label), order.Courier.WaybillID and
// order.Courier.Company (tracking)
```

## Guide

### Client

```go
client := biteship.NewRESTClient(os.Getenv("BITESHIP_API_KEY"), biteship.ClientOptions{})
```

Sandbox and production share the same base URL: the API key decides whether a request runs in test or live mode. Get your keys from the [Biteship dashboard](https://dashboard.biteship.com).

Bring your own `*http.Client` for custom timeouts, retries, proxies or request logging. Without one, `DefaultHTTPClient` (80 second timeout) is used:

```go
client := biteship.NewRESTClient(key, biteship.ClientOptions{
	HTTPClient: &http.Client{Timeout: 30 * time.Second},
})
```

A `Client` is safe to share across goroutines. Build one and reuse it. Every method takes a `context.Context` first, and the library never logs.

Request fields you leave at their zero value aren't sent. That is also how updates work: `UpdateOrder`, `UpdateDraftOrder` and `UpdateLocation` only change what you set.

### Areas

`SearchAreas` turns what a customer types into Biteship area ids, for address autocomplete. Call it once they stop typing, not on every key: live keys count each call against a monthly quota.

```go
found, err := client.SearchAreas(ctx, biteship.SearchAreasParams{
	Countries: "ID",
	Input:     "Lebak Bulus",
	Type:      biteship.MapsSearchTypeSingle,
})
// found.Areas[0].ID goes into the area id fields of rates and orders,
// found.Areas[0].Name is the label to show ("Lebak Bulus, Cilandak, Jakarta Selatan. DKI Jakarta. 12440")
```

### Rates

There is one function per way of saying where the shipment starts and ends, each with a request that only has the fields it needs:

| Function | Locate by | Good for |
|---|---|---|
| `GetRatesByAreaID` | area ids from `SearchAreas` | the most accurate price, no instant couriers |
| `GetRatesByPostalCode` | postal codes | the least typing for your customer |
| `GetRatesByCoordinate` | latitude and longitude | instant couriers (gojek, grab, ...), which only price this way |
| `GetRatesByMix` | one way for the origin, another for the destination | a warehouse by postal code, a customer by map pin |
| `GetRatesByType` | the destination only | letting Biteship pick the closest of your saved origins |

```go
rates, err := client.GetRatesByCoordinate(ctx, biteship.GetRatesByCoordinateRequest{
	OriginLatitude:       -6.2253114,
	OriginLongitude:      106.7993735,
	DestinationLatitude:  -6.28927,
	DestinationLongitude: 106.77492,
	Couriers:             "gojek,grab,jne",
	Items:                items,
	CourierInsurance:     165000, // optional: adds InsuranceFee to each price
})
```

All five take `CourierInsurance` and the cash on delivery fields, and answer with the same `GetRatesResponse`. In each `CourierPricing`, `ShippingFee` is the base rate and `Price` the total with insurance, COD and your custom rates applied. `Company` and `CourierServiceCode` are what an order is booked with. `GetCouriers` lists every courier and service code Biteship knows.

No courier serving the route is an error, not an empty list: `ErrCodeRatesNoCourierAvailable` (see [Errors](#errors)).

### Orders

`CreateOrder` books a courier and charges your balance, and Biteship has no idempotency key. Set `ReferenceID` to your own order id: a retry after a timeout then fails with `ErrCodeOrderReferenceIDUsed` instead of booking twice.

```go
order, err := client.GetOrder(ctx, orderID)
// order.Status, order.Price, order.Courier.WaybillID, order.Courier.DriverName, order.Courier.History
```

Cancelling works until the courier has the parcel (statuses `confirmed`, `scheduled`, `allocated`, `picking_up`). After that Biteship refuses with `ErrCodeOrderCannotCancel`.

```go
// the codes Biteship accepts, with a text for each to show a person
reasons, err := client.GetCancellationReasons(ctx, biteship.GetCancellationReasonsParams{Lang: "en"})

cancelled, err := client.CancelOrder(ctx, orderID, biteship.CancelOrderRequest{
	CancellationReasonCode: biteship.CancellationReasonOthers,
	CancellationReason:     "Customer changed their mind",
})
// cancelled.Status == biteship.OrderStatusCancelled
```

### Draft orders

A draft holds a shipment without booking or charging anything, so the courier can be chosen later:

```go
draft, err := client.CreateDraftOrder(ctx, biteship.CreateDraftOrderRequest{ /* no courier yet */ })
rates, err := client.GetDraftOrderRates(ctx, draft.ID)

_, err = client.UpdateDraftOrder(ctx, draft.ID, biteship.UpdateDraftOrderRequest{
	CourierCompany: rates.Pricing[0].Company,
	CourierType:    rates.Pricing[0].CourierServiceCode,
})

order, err := client.ConfirmDraftOrder(ctx, draft.ID) // this is the call that charges
```

A draft is `placed` until it has a courier, then `ready`, and only a ready one can be confirmed. `DeleteDraftOrder` removes one that was never confirmed.

### Tracking

Two calls return the same shape: status, courier and driver, the link to the courier's tracking page, and the history of events.

```go
// by waybill and courier code: works for any shipment, and for your own orders it's the
// fuller answer (driver photo and plate number included)
tracking, err := client.GetPublicTracking(ctx, order.Courier.WaybillID, order.Courier.Company)

// by Biteship's tracking id, for orders made through this API
tracking, err = client.GetTracking(ctx, order.Courier.TrackingID)

for _, event := range tracking.History {
	// event.Status, event.Note, event.UpdatedAt
}
```

A waybill can arrive after the order is created (the `order.waybill_id` webhook brings it), so check it isn't empty first. Live keys count each tracking call against a monthly quota; [webhooks](#webhooks) are the cheaper way to follow a status.

### Shipping labels

A label is a PDF Biteship hosts, you get its URL. This API needs the Grow plan or higher.

```go
// one order: the label comes back right away
label, err := client.GetShippingLabel(ctx, order.ID, biteship.GetShippingLabelParams{
	PaperSize:        biteship.PaperSizeA4,
	ShippingFeeShown: biteship.Bool(false), // settings you leave out use your dashboard defaults
})
// label.ShippingLabel.FileURL

// up to 50 orders in one PDF: start the job, then poll it
job, err := client.CreateBulkShippingLabel(ctx, biteship.CreateBulkShippingLabelRequest{
	OrderIDs: []string{order.ID, otherOrder.ID},
})
for job.BulkLabel.Status == biteship.BulkShippingLabelStatusPending ||
	job.BulkLabel.Status == biteship.BulkShippingLabelStatusProcessing {
	time.Sleep(3 * time.Second)
	if job, err = client.GetBulkShippingLabel(ctx, job.BulkLabel.ID); err != nil {
		return err
	}
}
// job.BulkLabel.FileURL, and job.BulkLabel.ErrorMessage for any order that was skipped
```

The label settings that switch something on or off are `*bool`, set with `biteship.Bool`: Biteship defaults them to true, so a plain `false` has to be told apart from "not set".

### Locations

A location is an address saved at Biteship (a warehouse, a store). Its id can stand in for the origin or destination fields of an order, and `GetRatesByType` picks the closest saved origin for you.

```go
warehouse, err := client.CreateLocation(ctx, biteship.CreateLocationRequest{
	Name:         "Main Warehouse",
	ContactName:  "Amir",
	ContactPhone: "088888888888",
	Address:      "Plaza Senayan, Jalan Asia Afrika",
	PostalCode:   12440,
	Latitude:     -6.2253114,
	Longitude:    106.7993735,
	Type:         biteship.LocationTypeOrigin,
})
// then on an order: OriginLocationID: warehouse.ID

rates, err := client.GetRatesByType(ctx, biteship.GetRatesByTypeRequest{
	Type:                 biteship.RatesTypeOriginSuggestionToClosestDestination,
	DestinationLatitude:  -6.28927,
	DestinationLongitude: 106.77492,
	Couriers:             "jne,sicepat",
	Items:                items,
})
// rates.Origin says which saved location Biteship chose
```

Your plan caps how many origin locations an account can hold. After `UpdateLocation`, call `GetLocation` for the saved state: Biteship doesn't reliably send the location back.

### Webhooks

Biteship POSTs order events to a URL you register in its dashboard. It doesn't sign the body. What it offers is a "signature key" and a "secret" you set on the webhook: it then sends the secret in a header named after the key. `WebhookMiddleware` checks that header (in constant time) and answers 401 before your handler runs:

```go
// "X-My-Secret" and secret are the signature key and secret from the dashboard
mux.Handle("POST /webhooks/biteship", biteship.WebhookMiddleware("X-My-Secret", secret)(http.HandlerFunc(handleBiteship)))
```

To answer a failed check your own way, call `ValidateWebhook` inside the handler instead:

```go
if err := biteship.ValidateWebhook(r, "X-My-Secret", secret); err != nil {
	http.Error(w, "unauthorized", http.StatusUnauthorized)
	return
}
```

The payloads are plain structs, the handler is yours. Read `event` first, then decode into the matching type:

```go
func handleBiteship(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if len(body) == 0 {
		// Biteship sends an empty body once, when you save the webhook, and wants a 2xx back
		w.WriteHeader(http.StatusOK)
		return
	}

	var payload biteship.WebhookPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	switch payload.Event {
	case biteship.WebhookEventOrderStatus:
		var event biteship.WebhookOrderStatus
		_ = json.Unmarshal(body, &event)
		// event.OrderID moved to event.Status
	case biteship.WebhookEventOrderPrice:
		// biteship.WebhookOrderPrice: the courier re-weighed the parcel
	case biteship.WebhookEventOrderWaybillID:
		// biteship.WebhookOrderWaybillID: the waybill was assigned or changed
	}
	w.WriteHeader(http.StatusOK)
}
```

Things a handler has to live with:

- **The installation request.** When you save the webhook Biteship sends one request with an empty body and only saves on a 2xx. It doesn't reliably carry the secret, so `WebhookMiddleware` lets an empty body through unchecked and the handler above answers it with a 200 and nothing else. If you call `ValidateWebhook` yourself, check for the empty body first.
- **Answer 2xx within 45 seconds.** Biteship disables a webhook that keeps failing, so when a delivery arrived fine but you couldn't apply it, logging and answering 200 usually beats a 500.
- **Retries** are off by default. Switched on, a retry repeats the body and the `X-Biteship-Delivery-Id` header (`biteship.WebhookHeaderDeliveryID`), so dedupe on it or make the handler safe to run twice.
- **No timestamp** in the payloads, and statuses can arrive out of order.
- The header proves who is calling, not what the payload says, so register an HTTPS URL.

### Errors

When Biteship rejects a request you get a `*biteship.Error` with the HTTP status, Biteship's error code and its message:

```go
var bErr *biteship.Error
if errors.As(err, &bErr) {
	switch {
	case bErr.Code == biteship.ErrCodeRatesNoCourierAvailable:
		// nobody delivers there: an outcome to show the customer, not a failure
	case bErr.Code == biteship.ErrCodeOrderReferenceIDUsed:
		// bErr.Details holds the order that already uses this reference id
	case bErr.Code == biteship.ErrCodePlanMonthlyLimitReached:
		// this month's quota for that API is used up
	case bErr.StatusCode >= 500:
		// Biteship is having trouble, try again later
	}
}
```

Every documented code is a constant in [`error.go`](error.go), grouped by endpoint. A response that says `"success": false` is returned as a `*biteship.Error` whatever its HTTP status, so a nil error always means Biteship accepted the call. Anything else (network, timeouts, a body that doesn't decode) comes back as a wrapped error starting with `biteship: <action>:`.

## Coverage

| Resource | Endpoint | Method |
|---|---|---|
| Maps | `GET /v1/maps/areas` | `SearchAreas` |
| Rates | `POST /v1/rates/couriers` | `GetRatesByAreaID`, `GetRatesByPostalCode`, `GetRatesByCoordinate`, `GetRatesByMix`, `GetRatesByType` |
| Couriers | `GET /v1/couriers` | `GetCouriers` |
| Orders | `POST /v1/orders` | `CreateOrder` |
| | `GET /v1/orders/:id` | `GetOrder` |
| | `GET /v1/orders/cancellation_reasons` | `GetCancellationReasons` |
| | `POST /v1/orders/:id` | `UpdateOrder` |
| | `POST /v1/orders/:id/cancel` | `CancelOrder` |
| Draft orders | `POST /v1/draft_orders` | `CreateDraftOrder` |
| | `GET /v1/draft_orders/:id` | `GetDraftOrder` |
| | `GET /v1/draft_orders/:id/rates` | `GetDraftOrderRates` |
| | `POST /v1/draft_orders/:id` | `UpdateDraftOrder` |
| | `POST /v1/draft_orders/:id/confirm` | `ConfirmDraftOrder` |
| | `DELETE /v1/draft_orders/:id` | `DeleteDraftOrder` |
| Locations | `POST /v1/locations` | `CreateLocation` |
| | `GET /v1/locations/:id` | `GetLocation` |
| | `POST /v1/locations/:id` | `UpdateLocation` |
| | `DELETE /v1/locations/:id` | `DeleteLocation` |
| Trackings | `GET /v1/trackings/:id` | `GetTracking` |
| | `GET /v1/trackings/:waybill_id/couriers/:courier_code` | `GetPublicTracking` |
| Shipping labels | `POST /v1/bulk_shipping_labels` | `CreateBulkShippingLabel` |
| | `GET /v1/orders/:order_id/shipping_labels` | `GetShippingLabel` |
| | `GET /v1/bulk_shipping_labels/:bulk_label_id` | `GetBulkShippingLabel` |
| Webhooks | `order.status`, `order.price`, `order.waybill_id` | payload types, `ValidateWebhook`, `WebhookMiddleware` |

Within a resource the rows, like the source files, go create, read, update, delete.

## Where the docs are thin

Biteship's docs pages, its Postman collection and its live API don't always say the same thing. The library follows the docs pages first, the collection where a page is silent, and what the API has really been seen doing where that differs. The cases worth knowing as a caller:

- **`UpdateOrder`** is listed in the Orders overview but has no page of its own. Its body and response are assumed to mirror create.
- **`GetPublicTracking`** is only named on the Tracking error page. The shape here is what a production integration reads from it.
- **Orders carry more than the docs show**: the area names of both postal codes, `return_id`, and COD currency keys spelled `amountCurrency`/`feeCurrency` on some responses. All are decoded.
- **Locations carry more than the docs show** (note, coordinate, postal code, status, timestamps), and update and delete may answer with a message only.
- **A missing draft order** is `ErrCodeDraftOrderNotFound` on the error page and `ErrCodeNotFound` in the collection. Check for both.

The full list, with what each assumption rests on, is in [`docs/agents/biteship-api.md`](docs/agents/biteship-api.md).

## Contributing

Issues and pull requests are welcome. Keep the library dependency free and the public API small.

**AI-assisted contributions are fine.** Use whichever tool you like, but [`AGENTS.md`](AGENTS.md) is the single source of project rules: point your tool at it and make sure what it produces follows it. It stays short on purpose and points to [`docs/agents/`](docs/agents) for the detail of each area, so read the doc it names before working there. Tool-specific config (`.claude/`, `.codex/`, `.cursor/`, `CLAUDE.md`, ...) is gitignored on purpose, so keep it local and don't commit rules anywhere else. If a rule is missing or wrong, change `AGENTS.md` or the doc in your PR.

You're responsible for every line you submit, whoever or whatever typed it. Read it, run it, and check field names against the [Biteship docs](https://biteship.com/en/docs/api) rather than trusting a model's memory of them.

Before opening a PR:

```sh
gofmt -l .
go vet ./...
go test ./... -race
```

CI runs the same three on every pull request and on every push to `master`, against Go 1.22 (the minimum) and the current release.

## License

[MIT](LICENSE). Not affiliated with or endorsed by Biteship.
