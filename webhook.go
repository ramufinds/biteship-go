package biteship

import (
	"bufio"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"io"
	"net/http"
)

// Biteship POSTs these to the URL you register in the dashboard. Read "event" first
// (WebhookPayload), then decode the body again into the matching type. Answer 2xx within
// 45 seconds or the delivery counts as failed.
//
// There's no signature over the body. What you can set in the dashboard is a key and a
// secret, and Biteship then sends that secret in a header named after the key.
// ValidateWebhook checks it, WebhookMiddleware does the same in front of a handler.
//
// When you save the webhook, Biteship first POSTs an empty body (not even "{}") to the URL
// and only saves it on a 2xx, so a handler has to let an empty body through. The docs say
// that call carries your secret header; it has been seen arriving without, so don't count
// on it. It never carries the delivery headers below.

const (
	// WebhookHeaderDeliveryID is the header holding the id of one delivery. Retries of the
	// same webhook repeat it, so it's what to dedupe on.
	WebhookHeaderDeliveryID = "X-Biteship-Delivery-Id"
	// WebhookHeaderDeliveryAttempt is the header counting the attempts of one delivery,
	// starting at "1". Retries are off unless you turn them on in the dashboard.
	WebhookHeaderDeliveryAttempt = "X-Biteship-Delivery-Attempt"
)

// WebhookPayload is just enough to tell which event arrived.
type WebhookPayload struct {
	// Event names the payload type.
	Event WebhookEvent `json:"event"`
}

// WebhookOrderStatus is the payload of the order.status event.
type WebhookOrderStatus struct {
	// Event is WebhookEventOrderStatus.
	Event WebhookEvent `json:"event"`
	// OrderID of the order that changed.
	OrderID string `json:"order_id"`
	// CourierTrackingID is Biteship's tracking id.
	CourierTrackingID string `json:"courier_tracking_id"`
	// CourierWaybillID is the courier's air waybill.
	CourierWaybillID string `json:"courier_waybill_id"`
	// CourierCompany is the courier code.
	CourierCompany string `json:"courier_company"`
	// CourierType is the service code.
	CourierType string `json:"courier_type"`
	// CourierDriverName once a driver is assigned.
	CourierDriverName string `json:"courier_driver_name"`
	// CourierDriverPhone once a driver is assigned.
	CourierDriverPhone string `json:"courier_driver_phone"`
	// CourierDriverPhotoURL once a driver is assigned.
	CourierDriverPhotoURL string `json:"courier_driver_photo_url"`
	// CourierDriverPlateNumber of the driver's vehicle.
	CourierDriverPlateNumber string `json:"courier_driver_plate_number"`
	// CourierLink to the courier's own tracking page.
	CourierLink string `json:"courier_link"`
	// OrderPrice is the order's current price in IDR.
	OrderPrice int64 `json:"order_price"`
	// Status the order moved to.
	Status OrderStatus `json:"status"`
}

// WebhookOrderPrice is the payload of the order.price event, e.g. after the courier
// re-weighs the package.
type WebhookOrderPrice struct {
	// Event is WebhookEventOrderPrice.
	Event WebhookEvent `json:"event"`
	// OrderID of the order that changed.
	OrderID string `json:"order_id"`
	// CourierTrackingID is Biteship's tracking id.
	CourierTrackingID string `json:"courier_tracking_id"`
	// CourierWaybillID is the courier's air waybill.
	CourierWaybillID string `json:"courier_waybill_id"`
	// Price is the new total in IDR.
	Price int64 `json:"price"`
	// ShipmentFee is the new courier fee. Biteship really spells the key "shippment_fee".
	ShipmentFee int64 `json:"shippment_fee"`
	// CashOnDeliveryFee is the new COD fee.
	CashOnDeliveryFee int64 `json:"cash_on_delivery_fee"`
	// ProofOfDeliveryFee is the new proof of delivery fee.
	ProofOfDeliveryFee int64 `json:"proof_of_delivery_fee"`
	// Status of the order at the time of the change.
	Status OrderStatus `json:"status"`
}

// WebhookOrderWaybillID is the payload of the order.waybill_id event, sent when a courier
// that doesn't issue instant waybills finally assigns one.
type WebhookOrderWaybillID struct {
	// Event is WebhookEventOrderWaybillID.
	Event WebhookEvent `json:"event"`
	// OrderID of the order that changed.
	OrderID string `json:"order_id"`
	// CourierTrackingID is Biteship's tracking id.
	CourierTrackingID string `json:"courier_tracking_id"`
	// CourierWaybillID is the new air waybill.
	CourierWaybillID string `json:"courier_waybill_id"`
	// Status of the order at the time of the change.
	Status OrderStatus `json:"status"`
}

// ErrWebhookUnauthorized is what ValidateWebhook returns when a request doesn't prove it
// comes from Biteship: the secret header is missing or holds something else.
var ErrWebhookUnauthorized = errors.New("biteship: webhook secret header is missing or wrong")

// ValidateWebhook checks that an incoming webhook request carries your secret. headerName
// and secret are the "signature key" and "secret" you set on the webhook in the Biteship
// dashboard; Biteship sends the secret, as is, in a header with that name.
//
// That's all Biteship offers: the body isn't signed, so this proves who is calling and
// nothing about the payload. Use an HTTPS URL, and treat the payload as a hint to go and
// fetch the order with GetOrder when the change matters (a price, a delivery).
//
// This only looks at the header, so it also refuses the empty request Biteship sends when
// you save the webhook if that one arrives without it (see WebhookMiddleware, which lets
// an empty body through).
func ValidateWebhook(r *http.Request, headerName, secret string) error {
	// an empty secret would match a request that sends no header at all
	if headerName == "" || secret == "" {
		return errors.New("biteship: validate webhook: header name and secret must not be empty")
	}

	// hashing first makes both sides the same length, so the comparison's timing doesn't
	// give away how long the secret is either
	got := sha256.Sum256([]byte(r.Header.Get(headerName)))
	want := sha256.Sum256([]byte(secret))
	if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
		return ErrWebhookUnauthorized
	}
	return nil
}

// WebhookMiddleware puts ValidateWebhook in front of a handler: a request without the right
// secret gets a 401 and never reaches next. It works with anything built on net/http:
//
//	mux.Handle("POST /webhooks/biteship", biteship.WebhookMiddleware("X-My-Secret", secret)(handler))
//
// To answer a failed check your own way, call ValidateWebhook inside the handler instead.
//
// A request with an empty body is let through unchecked. That's the request Biteship sends
// when you save the webhook, and it only saves on a 2xx. The docs say it carries the secret
// header; in practice it has arrived without one, and failing it means the webhook can never
// be installed. There's no event in an empty body to act on, so next just has to answer it
// with a 2xx and do nothing else.
func WebhookMiddleware(headerName, secret string) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if hasEmptyBody(r) {
				next.ServeHTTP(w, r)
				return
			}
			if err := ValidateWebhook(r, headerName, secret); err != nil {
				// no body: whoever is poking at the endpoint doesn't need to know why
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// hasEmptyBody reports whether a request carries nothing but whitespace. Whatever it reads
// to find out stays readable, so the handler still gets the whole payload.
func hasEmptyBody(r *http.Request) bool {
	if r.Body == nil || r.Body == http.NoBody {
		return true
	}

	buffered := bufio.NewReader(r.Body)
	r.Body = struct {
		io.Reader
		io.Closer
	}{buffered, r.Body}

	// a real payload starts within the first bytes; past this much whitespace it's
	// somebody stalling, and they can go through the secret check like everyone else
	for i := 0; i < 1024; i++ {
		b, err := buffered.ReadByte()
		if err != nil {
			// a read that failed halfway isn't "empty", only a clean end is
			return errors.Is(err, io.EOF)
		}
		if b != ' ' && b != '\t' && b != '\r' && b != '\n' {
			// can't fail right after a ReadByte that worked
			_ = buffered.UnreadByte()
			return false
		}
	}
	return false
}
