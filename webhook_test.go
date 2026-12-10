package biteship

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidateWebhook(t *testing.T) {
	const (
		headerName = "X-Shop-Secret"
		secret     = "s3cr3t-from-the-dashboard"
	)

	tests := []struct {
		name string
		// header and value the request carries, no header when both are empty
		header, value string
		// what the receiving side is configured with
		wantHeader, wantSecret string
		wantErr                bool
		wantUnauthorized       bool
	}{
		{name: "right secret", header: headerName, value: secret, wantHeader: headerName, wantSecret: secret},
		{name: "header name in another case", header: "x-shop-secret", value: secret, wantHeader: headerName, wantSecret: secret},
		{name: "wrong secret", header: headerName, value: "guess", wantHeader: headerName, wantSecret: secret, wantErr: true, wantUnauthorized: true},
		{name: "right secret plus a tail", header: headerName, value: secret + "x", wantHeader: headerName, wantSecret: secret, wantErr: true, wantUnauthorized: true},
		{name: "secret under another header", header: "X-Other", value: secret, wantHeader: headerName, wantSecret: secret, wantErr: true, wantUnauthorized: true},
		{name: "no header", wantHeader: headerName, wantSecret: secret, wantErr: true, wantUnauthorized: true},
		// a forgotten env var mustn't turn into "everything passes"
		{name: "no secret configured", wantHeader: headerName, wantSecret: "", wantErr: true},
		{name: "no secret configured and an empty header sent", header: headerName, value: "", wantHeader: headerName, wantSecret: "", wantErr: true},
		{name: "no header name configured", header: headerName, value: secret, wantHeader: "", wantSecret: secret, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/webhooks/biteship", strings.NewReader(fixture(t, "webhook_order_status")))
			if tt.header != "" {
				r.Header.Set(tt.header, tt.value)
			}

			err := ValidateWebhook(r, tt.wantHeader, tt.wantSecret)

			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want an error: %v", err, tt.wantErr)
			}
			if got := errors.Is(err, ErrWebhookUnauthorized); got != tt.wantUnauthorized {
				t.Errorf("err = %v, is ErrWebhookUnauthorized = %v, want %v", err, got, tt.wantUnauthorized)
			}
		})
	}
}

func TestWebhookMiddleware(t *testing.T) {
	const (
		headerName = "X-Shop-Secret"
		secret     = "s3cr3t-from-the-dashboard"
	)

	tests := []struct {
		name       string
		value      string
		body       string
		wantStatus int
		wantCalled bool
	}{
		{name: "right secret reaches the handler", value: secret, body: `{"event": "order.status"}`, wantStatus: http.StatusNoContent, wantCalled: true},
		// the check Biteship runs when the webhook is saved: no body at all, and the secret
		// only if Biteship feels like it, so it has to get through either way
		{name: "installation request with the secret", value: secret, body: "", wantStatus: http.StatusNoContent, wantCalled: true},
		{name: "installation request without the secret", value: "", body: "", wantStatus: http.StatusNoContent, wantCalled: true},
		{name: "whitespace only counts as empty", value: "", body: " \r\n\t", wantStatus: http.StatusNoContent, wantCalled: true},
		{name: "wrong secret is stopped", value: "guess", body: `{"event": "order.status"}`, wantStatus: http.StatusUnauthorized},
		{name: "no secret is stopped", value: "", body: `{"event": "order.status"}`, wantStatus: http.StatusUnauthorized},
		{name: "a payload behind leading whitespace is still checked", value: "", body: "\n  " + `{"event": "order.status"}`, wantStatus: http.StatusUnauthorized},
		{name: "endless whitespace doesn't count as empty", value: "", body: strings.Repeat(" ", 4096), wantStatus: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			handler := WebhookMiddleware(headerName, secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				// peeking at the body in the middleware mustn't cost the handler any of the payload
				got, err := io.ReadAll(r.Body)
				if err != nil || strings.TrimSpace(string(got)) != strings.TrimSpace(tt.body) {
					t.Errorf("handler read %q (err %v), want %q", got, err, tt.body)
				}
				w.WriteHeader(http.StatusNoContent)
			}))

			r := httptest.NewRequest(http.MethodPost, "/webhooks/biteship", strings.NewReader(tt.body))
			if tt.value != "" {
				r.Header.Set(headerName, tt.value)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if called != tt.wantCalled {
				t.Errorf("handler called = %v, want %v", called, tt.wantCalled)
			}
			if !tt.wantCalled && w.Body.Len() != 0 {
				t.Errorf("body = %q, a rejection shouldn't explain itself", w.Body.String())
			}
		})
	}
}

// decodes each documented payload the way a handler would: peek at "event", then decode
// the same bytes into the matching type
func TestWebhookPayloads(t *testing.T) {
	t.Run("order.status", func(t *testing.T) {
		raw := []byte(fixture(t, "webhook_order_status"))

		var peek WebhookPayload
		if err := json.Unmarshal(raw, &peek); err != nil || peek.Event != WebhookEventOrderStatus {
			t.Fatalf("event = %q, err = %v", peek.Event, err)
		}

		var got WebhookOrderStatus
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("err = %v", err)
		}
		want := WebhookOrderStatus{
			Event:                    WebhookEventOrderStatus,
			OrderID:                  "5dd6da88f43bd430ecd5aa2e",
			CourierTrackingID:        "XYZ-123-PQS",
			CourierWaybillID:         "SKS-XXXXX",
			CourierCompany:           "JNE",
			CourierType:              "REG",
			CourierDriverName:        "Maulana Imran",
			CourierDriverPhone:       "088888888888",
			CourierDriverPhotoURL:    "https://picsum.photos/200",
			CourierDriverPlateNumber: "B 1234 AAA",
			CourierLink:              "https://xxx-yyy-zzz.com",
			OrderPrice:               100000,
			Status:                   OrderStatusConfirmed,
		}
		if got != want {
			t.Errorf("payload = %+v\nwant %+v", got, want)
		}
	})

	t.Run("order.price", func(t *testing.T) {
		raw := []byte(fixture(t, "webhook_order_price"))

		var peek WebhookPayload
		if err := json.Unmarshal(raw, &peek); err != nil || peek.Event != WebhookEventOrderPrice {
			t.Fatalf("event = %q, err = %v", peek.Event, err)
		}

		var got WebhookOrderPrice
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("err = %v", err)
		}
		// ShipmentFee comes from Biteship's misspelled "shippment_fee"
		want := WebhookOrderPrice{
			Event:              WebhookEventOrderPrice,
			OrderID:            "ASjsd92Asd2d1ASdj91",
			CourierTrackingID:  "ASjsd92Asd2d1ASdj91",
			CourierWaybillID:   "Abc-123",
			Price:              100000,
			ShipmentFee:        10000,
			CashOnDeliveryFee:  100000,
			ProofOfDeliveryFee: 2000,
			Status:             OrderStatusPicked,
		}
		if got != want {
			t.Errorf("payload = %+v\nwant %+v", got, want)
		}
	})

	t.Run("order.waybill_id", func(t *testing.T) {
		raw := []byte(fixture(t, "webhook_order_waybill_id"))

		var peek WebhookPayload
		if err := json.Unmarshal(raw, &peek); err != nil || peek.Event != WebhookEventOrderWaybillID {
			t.Fatalf("event = %q, err = %v", peek.Event, err)
		}

		var got WebhookOrderWaybillID
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatalf("err = %v", err)
		}
		want := WebhookOrderWaybillID{
			Event:             WebhookEventOrderWaybillID,
			OrderID:           "AbSASD12213dadas",
			CourierTrackingID: "AbSASD12213dadas",
			CourierWaybillID:  "abc-1234",
			Status:            OrderStatusPicked,
		}
		if got != want {
			t.Errorf("payload = %+v\nwant %+v", got, want)
		}
	})
}
