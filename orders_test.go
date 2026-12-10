package biteship

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

const testOrderID = "5dd599ebdefcd4158eb8470b"

func TestCreateOrder(t *testing.T) {
	// the docs' first example, minus its empty "metadata": {} which omitempty drops
	req := CreateOrderRequest{
		ShipperContactName:      "Amir",
		ShipperContactPhone:     "088888888888",
		ShipperContactEmail:     "biteship@test.com",
		ShipperOrganization:     "Biteship Org Test",
		OriginContactName:       "Amir",
		OriginContactPhone:      "088888888888",
		OriginAddress:           "Plaza Senayan, Jalan Asia Afrik...",
		OriginNote:              "Deket pintu masuk STC",
		OriginPostalCode:        12440,
		DestinationContactName:  "John Doe",
		DestinationContactPhone: "088888888888",
		DestinationContactEmail: "jon@test.com",
		DestinationAddress:      "Lebak Bulus MRT...",
		DestinationPostalCode:   12950,
		DestinationNote:         "Near the gas station",
		CourierCompany:          "jne",
		CourierType:             "reg",
		CourierInsurance:        500000,
		DeliveryType:            DeliveryTypeNow,
		OrderNote:               "Please be careful",
		Items: []Item{{
			Name:        "Black L",
			Description: "White Shirt",
			Category:    ItemCategoryFashion,
			Value:       165000,
			Quantity:    1,
			Height:      10,
			Length:      10,
			Weight:      200,
			Width:       10,
		}},
	}

	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "orders_create")},
		{
			name:     "reference id already used",
			status:   http.StatusBadRequest,
			body:     fixture(t, "orders_create_error"),
			wantCode: ErrCodeOrderReferenceIDUsed,
			wantMsg:  "Reference id has already been used before. Please input other reference id",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/orders",
				reqBody: fixture(t, "orders_create_request"),
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.CreateOrder(context.Background(), req)

			if tt.status != http.StatusOK {
				wantError(t, err, tt.status, tt.wantCode, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}

				// details is where Biteship says which order took the reference id
				var apiErr *Error
				errors.As(err, &apiErr)
				var details struct {
					OrderID     string `json:"order_id"`
					WaybillID   string `json:"waybill_id"`
					ReferenceID string `json:"reference_id"`
				}
				if err := json.Unmarshal(apiErr.Details, &details); err != nil {
					t.Fatalf("details = %s: %v", apiErr.Details, err)
				}
				if details.OrderID != "660105377589b8dea565208b" || details.WaybillID != "1028309128390" || details.ReferenceID != "66010548c90b557a9e2dd7a4" {
					t.Errorf("details = %+v", details)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !res.Success || res.Message != "Order successfully created" || res.Object != "order" {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			if res.ID != testOrderID || res.DraftOrderID != "" || res.Status != OrderStatusConfirmed || res.Price != 48000 || res.Currency != "IDR" || res.Note != "Please be careful" {
				t.Errorf("order = %+v", res.Order)
			}
			if res.Shipper != (Shipper{Name: "Biteship Indonesia", Email: "Biteship@gmail.com", Phone: "08123456789", Organization: "Biteship"}) {
				t.Errorf("shipper = %+v", res.Shipper)
			}
			if o := res.Origin; o.ContactName != "Akbar" || o.PostalCode != 12440 || o.Coordinate != (Coordinate{Latitude: -6.2253114, Longitude: 106.7993735}) {
				t.Errorf("origin = %+v", o)
			}
			d := res.Destination
			if d.ContactName != "Bambang" || d.ContactEmail != "mirsa@biteship.com" || d.PostalCode != 12950 {
				t.Errorf("destination = %+v", d)
			}
			if d.ProofOfDelivery != (ProofOfDelivery{}) {
				t.Errorf("proof of delivery = %+v, want the zero value", d.ProofOfDelivery)
			}
			wantCOD := CashOnDelivery{ID: "77bb0f60b029822ecb1411da", Amount: 500000, AmountCurrency: "IDR", Fee: 20000, FeeCurrency: "IDR", Type: CashOnDelivery7Days}
			if d.CashOnDelivery != wantCOD {
				t.Errorf("cash on delivery = %+v\nwant %+v", d.CashOnDelivery, wantCOD)
			}
			cr := res.Courier
			if cr.TrackingID != "6de509ebdefgh4158ij3451c" || cr.WaybillID != "WYB-1112223333443" || cr.Company != "anteraja" || cr.Type != "reg" || cr.DriverName != "" {
				t.Errorf("courier = %+v", cr)
			}
			if cr.Insurance != (Insurance{Amount: 500000, AmountCurrency: "IDR", Fee: 2500, FeeCurrency: "IDR"}) {
				t.Errorf("insurance = %+v", cr.Insurance)
			}
			if res.Delivery != (Delivery{Datetime: "2029-09-24T12:00+07:00", Type: DeliveryTypeNow, Distance: 9.8, DistanceUnit: "kilometer"}) {
				t.Errorf("delivery = %+v", res.Delivery)
			}
			if len(res.Items) != 1 || res.Items[0] != (ResponseItem{Name: "Black L", Description: "Feast/Bangkok'19 Invasion", Value: 165000, Quantity: 1, Length: 10, Width: 10, Height: 10, Weight: 200}) {
				t.Errorf("items = %+v", res.Items)
			}
		})
	}
}

// Biteship's Postman collection shows a COD order answering with camelCase currency keys
// and a COD status, neither of which is on the docs page.
func TestCreateOrderWithCODFromPostman(t *testing.T) {
	c := newTestClient(t, exchange{
		method:  http.MethodPost,
		path:    "/v1/orders",
		reqBody: `{"destination_cash_on_delivery": 100000, "destination_cash_on_delivery_type": "7_days"}`,
		status:  http.StatusOK,
		resBody: fixture(t, "postman_orders_create_cod"),
	})

	res, err := c.CreateOrder(context.Background(), CreateOrderRequest{
		DestinationCashOnDelivery:     100000,
		DestinationCashOnDeliveryType: CashOnDelivery7Days,
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	want := CashOnDelivery{
		ID:             "5f000000000000000000000e",
		PaymentMethod:  "cash",
		Amount:         100000,
		AmountCurrency: "IDR",
		Fee:            3000,
		FeeCurrency:    "IDR",
		Type:           CashOnDelivery7Days,
		Status:         "pending",
		PaymentStatus:  "pending",
	}
	if res.Destination.CashOnDelivery != want {
		t.Errorf("cash on delivery = %+v\nwant %+v", res.Destination.CashOnDelivery, want)
	}
	if res.ID != "5f000000000000000000000d" || res.Status != OrderStatusAllocated || res.Price != 74000 || res.ReturnID != "" {
		t.Errorf("order = %+v", res.Order)
	}
}

func TestGetOrder(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "orders_get")},
		{name: "not found", status: http.StatusBadRequest, body: `{"success": false, "error": "Order not found", "code": 40002057}`, wantCode: ErrCodeOrderNotFound, wantMsg: "Order not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/orders/" + testOrderID,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetOrder(context.Background(), testOrderID)

			if tt.status != http.StatusOK {
				wantError(t, err, tt.status, tt.wantCode, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !res.Success || res.Message != "Order successfully retrieved" || res.Object != "order" {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			if res.ID != testOrderID || res.ShortID != "URf_UO2nY3V" || res.Status != OrderStatusAllocated || res.Price != 27500 || res.TicketStatus != "" {
				t.Errorf("order = %+v", res.Order)
			}
			// every field of the voucher is null in the example, the object itself isn't
			if res.Voucher == nil || *res.Voucher != (Voucher{}) {
				t.Errorf("voucher = %+v, want an empty one", res.Voucher)
			}
			// "extra" and "metadata" are null on this endpoint, "tags" is []
			if res.Extra != nil || res.Metadata != nil || res.Tags == nil || len(res.Tags) != 0 {
				t.Errorf("extra = %v, metadata = %v, tags = %v", res.Extra, res.Metadata, res.Tags)
			}
			cr := res.Courier
			if cr.Company != "jnt" || cr.Type != "instant" || cr.ShipmentFee != 25000 || cr.RoutingCode != "123-JKT45A-67" || cr.Link != "https://example.com/10298309123809" {
				t.Errorf("courier = %+v", cr)
			}
			if cr.DriverName != "John Doe" || cr.DriverPhone != "0888888888" || cr.DriverPhotoURL != "https://picsum.photos/200" || cr.DriverPlateNumber != "B 1234 ABC" {
				t.Errorf("driver = %+v", cr)
			}
			if len(cr.History) != 2 {
				t.Fatalf("len(history) = %d, want 2", len(cr.History))
			}
			wantEvent := TrackingHistory{
				Note:        "Courier has been allocated. Waiting to pick up.",
				ServiceType: "-",
				UpdatedAt:   "2021-01-11T15:49:25+07:00",
				Status:      OrderStatusAllocated,
			}
			if cr.History[1] != wantEvent {
				t.Errorf("history[1] = %+v\nwant %+v", cr.History[1], wantEvent)
			}
			if res.Delivery.Distance != 15.2 || res.Destination.CashOnDelivery.Amount != 0 {
				t.Errorf("delivery = %+v, cod = %+v", res.Delivery, res.Destination.CashOnDelivery)
			}
		})
	}
}

// the Postman example of a retrieved order carries what the docs page leaves out: the area
// names of both postal codes, the collection method and return_id
func TestGetOrderFromPostman(t *testing.T) {
	const id = "5f0000000000000000000007"
	c := newTestClient(t, exchange{
		method:  http.MethodGet,
		path:    "/v1/orders/" + id,
		status:  http.StatusOK,
		resBody: fixture(t, "postman_orders_get"),
	})

	res, err := c.GetOrder(context.Background(), id)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if res.ID != id || res.ShortID != "example02" || res.Status != OrderStatusConfirmed || res.Price != 73500 || res.ReturnID != "" {
		t.Errorf("order = %+v", res.Order)
	}
	o := res.Origin
	if o.AdministrativeDivisionLevel1Name != "DKI Jakarta" || o.AdministrativeDivisionLevel2Name != "Jakarta Pusat" || o.AdministrativeDivisionLevel3Name != "Tanah Abang" || o.AdministrativeDivisionLevel4Name != "Gelora" {
		t.Errorf("origin area names = %+v", o)
	}
	if o.CollectionMethod != CollectionMethodPickup || o.PostalCode != 10270 {
		t.Errorf("origin = %+v", o)
	}
	d := res.Destination
	if d.AdministrativeDivisionLevel1Name == "" || d.AdministrativeDivisionLevel4Name == "" || d.PostalCode != 12440 {
		t.Errorf("destination = %+v", d)
	}
	// no COD on this order, but the block is there and its currencies are camelCase
	if d.CashOnDelivery.Amount != 0 || d.CashOnDelivery.AmountCurrency != "IDR" || d.CashOnDelivery.FeeCurrency != "IDR" || d.CashOnDelivery.PaymentStatus != "pending" {
		t.Errorf("cash on delivery = %+v", d.CashOnDelivery)
	}
}

func TestGetCancellationReasons(t *testing.T) {
	tests := []struct {
		name      string
		params    GetCancellationReasonsParams
		wantQuery string
		status    int
		body      string
		wantMsg   string
	}{
		{name: "in english", params: GetCancellationReasonsParams{Lang: "en"}, wantQuery: "lang=en", status: http.StatusOK, body: fixture(t, "orders_cancellation_reasons")},
		{name: "default language", params: GetCancellationReasonsParams{}, wantQuery: "", status: http.StatusOK, body: fixture(t, "orders_cancellation_reasons")},
		// no error is documented for this one, this is the generic shape from the Errors page
		{name: "biteship error", params: GetCancellationReasonsParams{Lang: "en"}, wantQuery: "lang=en", status: http.StatusUnauthorized, body: `{"success": false, "error": "Required parameter is missing"}`, wantMsg: "Required parameter is missing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/orders/cancellation_reasons",
				query:   tt.wantQuery,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetCancellationReasons(context.Background(), tt.params)

			if tt.status != http.StatusOK {
				wantError(t, err, tt.status, 0, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !res.Success || res.Message != "Order cancellation reasons successfully retrieved" {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			want := []CancellationReason{
				{Code: CancellationReasonChangeCourier, Reason: "Want to change courier"},
				{Code: CancellationReasonPickupDelay, Reason: "Pickup time too long"},
				{Code: CancellationReasonChangeAddress, Reason: "Want to change address"},
				{Code: CancellationReasonOthers, Reason: "Order cancelled by merchant for other reason"},
			}
			if len(res.CancellationReasons) != len(want) {
				t.Fatalf("len(reasons) = %d, want %d", len(res.CancellationReasons), len(want))
			}
			for i := range want {
				if res.CancellationReasons[i] != want[i] {
					t.Errorf("reasons[%d] = %+v, want %+v", i, res.CancellationReasons[i], want[i])
				}
			}
		})
	}
}

func TestUpdateOrder(t *testing.T) {
	req := UpdateOrderRequest{
		DestinationContactPhone: "081234567890",
		DestinationCoordinate:   &Coordinate{Latitude: -6.28927, Longitude: 106.77492},
		Tags:                    []string{"vip"},
	}
	// only what was set goes out, everything else stays as Biteship has it
	const wantBody = `{
		"destination_contact_phone": "081234567890",
		"destination_coordinate": {"latitude": -6.28927, "longitude": 106.77492},
		"tags": ["vip"]
	}`

	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		// the docs have no page for update, so the retrieve example stands in for its response
		{name: "success", status: http.StatusOK, body: fixture(t, "orders_get")},
		{
			name:     "already confirmed",
			status:   http.StatusBadRequest,
			body:     `{"success": false, "error": "Order has already been confirmed therefore cannot edit order. Please create a new order instead.", "code": 40002044}`,
			wantCode: ErrCodeOrderAlreadyConfirmed,
			wantMsg:  "Order has already been confirmed therefore cannot edit order. Please create a new order instead.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/orders/" + testOrderID,
				reqBody: wantBody,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.UpdateOrder(context.Background(), testOrderID, req)

			if tt.status != http.StatusOK {
				wantError(t, err, tt.status, tt.wantCode, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !res.Success || res.ID != testOrderID || res.Status != OrderStatusAllocated {
				t.Errorf("res = %+v", res)
			}
		})
	}
}

func TestCancelOrder(t *testing.T) {
	const id = "5dd5a396248481164a225af4"

	tests := []struct {
		name     string
		req      CancelOrderRequest
		wantBody string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{
			name:     "with a custom reason",
			req:      CancelOrderRequest{CancellationReasonCode: CancellationReasonOthers, CancellationReason: "Accidentally ordered"},
			wantBody: `{"cancellation_reason_code": "others", "cancellation_reason": "Accidentally ordered"}`,
			status:   http.StatusOK,
			body:     fixture(t, "orders_cancel"),
		},
		{
			name:     "with a code only",
			req:      CancelOrderRequest{CancellationReasonCode: CancellationReasonChangeCourier},
			wantBody: `{"cancellation_reason_code": "change_courier"}`,
			status:   http.StatusOK,
			body:     fixture(t, "orders_cancel"),
		},
		{
			name:     "too late to cancel",
			req:      CancelOrderRequest{CancellationReasonCode: CancellationReasonChangeCourier},
			wantBody: `{"cancellation_reason_code": "change_courier"}`,
			status:   http.StatusBadRequest,
			body:     `{"success": false, "error": "Cannot cancel order because order already delivered", "code": 40002053}`,
			wantCode: ErrCodeOrderCannotCancel,
			wantMsg:  "Cannot cancel order because order already delivered",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/orders/" + id + "/cancel",
				reqBody: tt.wantBody,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.CancelOrder(context.Background(), id, tt.req)

			if tt.status != http.StatusOK {
				wantError(t, err, tt.status, tt.wantCode, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			want := CancelOrderResponse{
				BaseResponse:           BaseResponse{Success: true, Message: "Order successfully deleted", Object: "order"},
				ID:                     id,
				Status:                 OrderStatusCancelled,
				CancellationReasonCode: CancellationReasonOthers,
				CancellationReason:     "Accidentally ordered",
			}
			if *res != want {
				t.Errorf("res = %+v\nwant %+v", *res, want)
			}
		})
	}
}
