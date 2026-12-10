# biteship-go

Unofficial Go client for the [Biteship API](https://biteship.com/en/docs/api): shipping rates, orders, draft orders, tracking, shipping labels, saved locations and webhooks for Indonesian couriers.

No dependencies beyond the Go standard library.

## Install

```sh
go get github.com/ramufinds/biteship-go
```

Requires Go 1.22 or newer. The module path is `biteship-go`, the package name is `biteship`:

```go
import "github.com/ramufinds/biteship-go"
```

## Usage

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

A `Client` is safe to share across goroutines. Build one and reuse it.

### Rates, then an order

Money is `int64` rupiah, weight is grams, dimensions are centimetres.

```go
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
	ReferenceID:             "INV-2026-0001", // your own id, see below
	Items:                   items,
})
if err != nil {
	return err
}

// order.ID is for GetOrder and CancelOrder, order.Courier.TrackingID for GetTracking
```

Rates come in one function per way of saying where the shipment starts and ends, each with a request that only has the fields it needs:

| Function | Locate by | Good for |
|---|---|---|
| `GetRatesByAreaID` | area ids from `SearchAreas` | the most accurate price, no instant couriers |
| `GetRatesByPostalCode` | postal codes | the least typing for your customer |
| `GetRatesByCoordinate` | latitude and longitude | instant couriers (gojek, grab, ...), which only price this way |
| `GetRatesByMix` | one way for the origin, another for the destination | a warehouse by postal code, a customer by map pin |
| `GetRatesByType` | the destination only | letting Biteship pick the closest of your saved origins |

All five take `CourierInsurance` and the cash on delivery fields, and answer with the same `GetRatesResponse`.

`CreateOrder` books a courier and charges your balance, and Biteship has no idempotency key. Set `ReferenceID` to your own order id: a retry after a timeout then fails with `ErrCodeOrderReferenceIDUsed` instead of booking twice.

Request fields you leave at their zero value aren't sent, which is also how updates work: `UpdateOrder`, `UpdateDraftOrder` and `UpdateLocation` only change what you set.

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

### Webhooks

Biteship doesn't sign the body. What it offers is a "signature key" and a "secret" you set on the webhook in the dashboard: it then sends the secret in a header named after the key. `WebhookMiddleware` checks that header (in constant time) and answers 401 before your handler runs:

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
		// biteship.WebhookOrderPrice
	case biteship.WebhookEventOrderWaybillID:
		// biteship.WebhookOrderWaybillID
	}
	w.WriteHeader(http.StatusOK)
}
```

`WebhookMiddleware` lets a request with an empty body through unchecked: that's the one Biteship sends when you save the webhook, it doesn't reliably carry the secret, and the handler above already answers it with a 200 and nothing else. If you call `ValidateWebhook` yourself, check for the empty body first.

The header proves who is calling, not what the payload says, so register an HTTPS URL. Retries (off by default) repeat the `X-Biteship-Delivery-Id` header, which is `biteship.WebhookHeaderDeliveryID`, so dedupe on it.

### Errors

The library never logs. When Biteship rejects a request, you get a `*biteship.Error` with the HTTP status, Biteship's error code and its message:

```go
var bErr *biteship.Error
if errors.As(err, &bErr) {
	switch bErr.Code {
	case biteship.ErrCodeOrderNotFound:
		// ...
	case biteship.ErrCodeOrderReferenceIDUsed:
		// bErr.Details holds the order that already uses this reference id
	case biteship.ErrCodePlanMonthlyLimitReached:
		// this month's quota for that API is used up
	}
}
```

Every documented code is a constant in [`error.go`](error.go). Anything else (network, timeouts, a body that doesn't decode) comes back as a wrapped error starting with `biteship: <action>:`.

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

Two of these lean on less than a full docs page. `UpdateOrder` is listed in the Orders overview without a page of its own, and `GetPublicTracking` (tracking a waybill that wasn't ordered through Biteship) is only named on the Tracking error page. Both assume the request and response of their documented sibling.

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

## License

[MIT](LICENSE). Not affiliated with or endorsed by Biteship.
