package biteship

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

const testDraftOrderID = "ef18275c-02a9-4887-a56b-f374edb96ec4"

// checkDraftOrder covers what create, retrieve and update all answer with in the docs:
// the same ready draft with sicepat reg on it.
func checkDraftOrder(t *testing.T, d DraftOrder) {
	t.Helper()

	if d.ID != testDraftOrderID || d.OrderID != "" || d.Status != DraftOrderStatusReady || d.Price != 11500 || d.Currency != "IDR" {
		t.Errorf("draft order = %+v", d)
	}
	if d.ReferenceID != "example/35ef876e-3902-4186-873a-e9012ea1e354" || d.InvoiceID != "1209839012839012" || d.UserID != "6448e9d77ff7510bbadfa605" {
		t.Errorf("ids = %q %q %q", d.ReferenceID, d.InvoiceID, d.UserID)
	}
	if d.CreatedAt != "2024-09-19T03:40:22.802Z" || d.ReadyAt != "2024-09-19T03:40:22.802Z" || d.PlacedAt != "" || d.ConfirmedAt != "" || d.DeletedAt != "" {
		t.Errorf("timestamps = %+v", d)
	}

	wantOrigin := ShipmentOrigin{
		ContactName:      "John Doe",
		ContactPhone:     "081234567901",
		ContactEmail:     "johndoe@example.com",
		Address:          "CITOS - Cilandak Town Square, Kota Jakarta Selatan, Jakarta 12430",
		PostalCode:       12430,
		AreaID:           "IDNP6IDNC148IDND836IDNZ12430",
		ProvinceName:     "DKI Jakarta",
		CityName:         "Jakarta Selatan",
		DistrictName:     "Cilandak",
		CollectionMethod: CollectionMethodPickup,
	}
	if d.Origin != wantOrigin {
		t.Errorf("origin = %+v\nwant %+v", d.Origin, wantOrigin)
	}
	dest := d.Destination
	if dest.ContactName != "Jake Doe" || dest.AreaID != "IDNP6IDNC147IDND835IDNZ10210" || dest.DistrictName != "Tanah Abang" || dest.PostalCode != 10210 {
		t.Errorf("destination = %+v", dest)
	}
	// amount, type and payment method are all null until COD is asked for
	if dest.CashOnDelivery != (CashOnDelivery{AmountCurrency: "IDR"}) {
		t.Errorf("cash on delivery = %+v", dest.CashOnDelivery)
	}
	if d.Courier.Company != "sicepat" || d.Courier.Type != "reg" || d.Courier.TrackingID != "" || d.Courier.WaybillID != "" {
		t.Errorf("courier = %+v", d.Courier)
	}
	if d.Courier.Insurance != (Insurance{AmountCurrency: "IDR", FeeCurrency: "IDR"}) {
		t.Errorf("insurance = %+v", d.Courier.Insurance)
	}
	// drafts send a full timestamp here, orders don't, hence the string
	if d.Delivery != (Delivery{Datetime: "2024-09-19T03:40:22.810Z", Type: DeliveryTypeNow, DistanceUnit: "kilometer"}) {
		t.Errorf("delivery = %+v", d.Delivery)
	}
	if len(d.Items) != 1 || d.Items[0].Name != "Black Leather Bag" || d.Items[0].Value != 30 || d.Items[0].Weight != 1 {
		t.Errorf("items = %+v", d.Items)
	}
	if d.Metadata != nil || len(d.Extra) != 0 || len(d.Tags) != 0 || len(d.TaxLines) != 0 {
		t.Errorf("metadata = %v, extra = %v, tags = %v, tax lines = %v", d.Metadata, d.Extra, d.Tags, d.TaxLines)
	}
}

func TestCreateDraftOrder(t *testing.T) {
	// the docs' "with courier" example
	req := CreateDraftOrderRequest{
		OriginContactName:       "Amir",
		OriginContactPhone:      "081234567890",
		OriginAddress:           "Plaza Senayan, Jalan Asia Afrik...",
		OriginNote:              "Deket pintu masuk STC",
		OriginPostalCode:        12440,
		DestinationContactName:  "John Doe",
		DestinationContactPhone: "088888888888",
		DestinationContactEmail: "johndoe@example.com",
		DestinationAddress:      "Lebak Bulus MRT...",
		DestinationPostalCode:   12950,
		DestinationNote:         "Near the gas station",
		CourierCompany:          "sicepat",
		CourierType:             "reg",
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
		{name: "success", status: http.StatusCreated, body: fixture(t, "draft_orders_create")},
		{name: "bad request", status: http.StatusBadRequest, body: `{"success": false, "error": "Bad request.", "code": 40011001}`, wantCode: ErrCodeDraftOrderBadRequest, wantMsg: "Bad request."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/draft_orders",
				reqBody: fixture(t, "draft_orders_create_request"),
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.CreateDraftOrder(context.Background(), req)

			if tt.status != http.StatusCreated {
				wantError(t, err, tt.status, tt.wantCode, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if res.BaseResponse != (BaseResponse{Success: true, Object: "draft_order", Code: 20111002}) {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			checkDraftOrder(t, res.DraftOrder)
			if res.Items[0].Currency != "IDR" {
				t.Errorf("item currency = %q", res.Items[0].Currency)
			}
		})
	}
}

func TestGetDraftOrder(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "draft_orders_get")},
		{
			name:     "not found",
			status:   http.StatusNotFound,
			body:     `{"success": false, "error": "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' is not found.", "code": 40411007}`,
			wantCode: ErrCodeDraftOrderNotFound,
			wantMsg:  "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' is not found.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/draft_orders/" + testDraftOrderID,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetDraftOrder(context.Background(), testDraftOrderID)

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
			if res.BaseResponse != (BaseResponse{Success: true, Object: "draft_order", Code: 20011004}) {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			checkDraftOrder(t, res.DraftOrder)
			// retrieve is the only endpoint that adds the currency to proof of delivery
			if res.Destination.ProofOfDelivery != (ProofOfDelivery{FeeCurrency: "IDR"}) {
				t.Errorf("proof of delivery = %+v", res.Destination.ProofOfDelivery)
			}
		})
	}
}

func TestGetDraftOrderRates(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "draft_orders_rates")},
		{
			name:     "already confirmed",
			status:   http.StatusUnprocessableEntity,
			body:     `{"success": false, "error": "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' has been confirmed.", "code": 42211006}`,
			wantCode: ErrCodeDraftOrderAlreadyConfirmed,
			wantMsg:  "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' has been confirmed.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/draft_orders/" + testDraftOrderID + "/rates",
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetDraftOrderRates(context.Background(), testDraftOrderID)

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
			if res.BaseResponse != (BaseResponse{Success: true, Message: "Success to retrieve courier pricing", Object: "courier_pricing", Code: 20001003}) {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			if res.Origin.PostalCode != 12430 || res.Origin.AdministrativeDivisionLevel4Name != "Cilandak Barat" || res.Origin.LocationID != "" || res.Origin.Latitude != 0 {
				t.Errorf("origin = %+v", res.Origin)
			}
			if res.Destination.PostalCode != 10210 || res.Destination.AdministrativeDivisionLevel3Name != "Tanah Abang" {
				t.Errorf("destination = %+v", res.Destination)
			}
			if len(res.Stops) != 0 {
				t.Errorf("stops = %v", res.Stops)
			}
			if len(res.Pricing) != 5 {
				t.Fatalf("len(pricing) = %d, want 5", len(res.Pricing))
			}
			grab := res.Pricing[0]
			if grab.Company != "grab" || grab.CourierServiceCode != "instant" || grab.Duration != "1 - 3 Hours" || grab.Price != 11000 || grab.Type != "instant" || grab.AvailableForCashOnDelivery || !grab.AvailableForInsurance {
				t.Errorf("grab = %+v", grab)
			}
			if !reflect.DeepEqual(grab.AvailableCollectionMethod, []CollectionMethod{CollectionMethodPickup}) {
				t.Errorf("grab collection methods = %v", grab.AvailableCollectionMethod)
			}
			// the last entry in the docs comes without available_collection_method
			ninja := res.Pricing[4]
			if ninja.Company != "ninja" || ninja.Price != 7777 || ninja.AvailableCollectionMethod != nil {
				t.Errorf("ninja = %+v", ninja)
			}
		})
	}
}

func TestUpdateDraftOrder(t *testing.T) {
	tests := []struct {
		name     string
		req      UpdateDraftOrderRequest
		wantBody string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{
			name:     "set the courier",
			req:      UpdateDraftOrderRequest{CourierCompany: "sicepat", CourierType: "reg"},
			wantBody: `{"courier_company": "sicepat", "courier_type": "reg"}`,
			status:   http.StatusOK,
			body:     fixture(t, "draft_orders_update"),
		},
		{
			name: "move origin and destination",
			req: UpdateDraftOrderRequest{
				OriginCoordinate:      &Coordinate{Latitude: -6.1751, Longitude: 106.8650},
				DestinationCoordinate: &Coordinate{Latitude: -6.2115, Longitude: 106.8452},
			},
			wantBody: `{
				"origin_coordinate": {"latitude": -6.1751, "longitude": 106.8650},
				"destination_coordinate": {"latitude": -6.2115, "longitude": 106.8452}
			}`,
			status: http.StatusOK,
			body:   fixture(t, "draft_orders_update"),
		},
		{
			name:     "already confirmed",
			req:      UpdateDraftOrderRequest{CourierCompany: "sicepat", CourierType: "reg"},
			wantBody: `{"courier_company": "sicepat", "courier_type": "reg"}`,
			status:   http.StatusUnprocessableEntity,
			body:     `{"success": false, "error": "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' has been confirmed.", "code": 42211006}`,
			wantCode: ErrCodeDraftOrderAlreadyConfirmed,
			wantMsg:  "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' has been confirmed.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/draft_orders/" + testDraftOrderID,
				reqBody: tt.wantBody,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.UpdateDraftOrder(context.Background(), testDraftOrderID, tt.req)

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
			if res.BaseResponse != (BaseResponse{Success: true, Object: "draft_order", Code: 20011003}) {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			checkDraftOrder(t, res.DraftOrder)
		})
	}
}

func TestConfirmDraftOrder(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "draft_orders_confirm")},
		{
			name:     "not ready",
			status:   http.StatusUnprocessableEntity,
			body:     `{"success": false, "error": "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' is not ready to be confirmed for it is on placed status.", "code": 42211008}`,
			wantCode: ErrCodeDraftOrderNotReady,
			wantMsg:  "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' is not ready to be confirmed for it is on placed status.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/draft_orders/" + testDraftOrderID + "/confirm",
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.ConfirmDraftOrder(context.Background(), testDraftOrderID)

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
			// what comes back is the new order, with its own id
			if res.BaseResponse != (BaseResponse{Success: true, Message: "Order successfully created", Object: "order"}) {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			if res.ID != "66eba364e2e5a64816928197" || res.DraftOrderID != testDraftOrderID || res.Status != OrderStatusConfirmed || res.Price != 11500 || res.ReferenceID != "0000000000" {
				t.Errorf("order = %+v", res.Order)
			}
			if res.Origin.CollectionMethod != CollectionMethodPickup || res.Origin.PostalCode != 12430 {
				t.Errorf("origin = %+v", res.Origin)
			}
			wantCOD := CashOnDelivery{PaymentMethod: "cash", AmountCurrency: "IDR", FeeCurrency: "IDR", PaymentStatus: "pending"}
			if res.Destination.CashOnDelivery != wantCOD {
				t.Errorf("cash on delivery = %+v\nwant %+v", res.Destination.CashOnDelivery, wantCOD)
			}
			cr := res.Courier
			if cr.TrackingID != "66eba364e2e5a642a092819a" || cr.WaybillID != "000000000000" || cr.Company != "sicepat" || cr.Type != "reg" || cr.Link != "https://track.biteship.com?waybill_id=000000000000" {
				t.Errorf("courier = %+v", cr)
			}
			if res.Delivery.Datetime != "2024-09-19T11:07+07:00" {
				t.Errorf("delivery = %+v", res.Delivery)
			}
			if len(res.Items) != 1 || res.Items[0].Category != ItemCategoryOthers || res.Items[0].Name != "Black Leather Bag" {
				t.Errorf("items = %+v", res.Items)
			}
			if res.Stops == nil || len(res.Stops) != 0 {
				t.Errorf("stops = %v, want an empty list", res.Stops)
			}
		})
	}
}

func TestDeleteDraftOrder(t *testing.T) {
	// this one comes from Biteship's Postman collection, the docs page shows no response
	const deletedID = "00000000-0000-4000-8000-000000000001"

	tests := []struct {
		name       string
		status     int
		body       string
		wantStatus DraftOrderStatus
		wantCode   ErrorCode
		wantMsg    string
	}{
		{name: "deleted draft comes back", status: http.StatusOK, body: fixture(t, "draft_orders_delete"), wantStatus: DraftOrderStatusDeleted},
		// and since the docs page promises nothing, a bare 2xx has to count as deleted too
		{name: "empty body", status: http.StatusOK, body: ""},
		{
			name:     "already confirmed",
			status:   http.StatusUnprocessableEntity,
			body:     `{"success": false, "error": "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' has been confirmed.", "code": 42211006}`,
			wantCode: ErrCodeDraftOrderAlreadyConfirmed,
			wantMsg:  "Draft order with 'id=ef18275c-02a9-4887-a56b-f374edb96ec4' has been confirmed.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodDelete,
				path:    "/v1/draft_orders/" + testDraftOrderID,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.DeleteDraftOrder(context.Background(), testDraftOrderID)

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
			if res == nil {
				t.Fatal("res = nil, want a response even for an empty body")
			}
			if res.Status != tt.wantStatus {
				t.Errorf("status = %q, want %q", res.Status, tt.wantStatus)
			}
			if tt.wantStatus == "" {
				return
			}

			if res.BaseResponse != (BaseResponse{Success: true, Message: "Draft order deleted.", Object: "draft_order", Code: 20000000}) {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			if res.ID != deletedID || res.DeletedAt != "2026-11-02T09:33:47.489Z" || res.PlacedAt != "2026-11-02T09:18:23.811Z" || res.ReadyAt != "" {
				t.Errorf("draft order = %+v", res.DraftOrder)
			}
			// a draft that never got a courier: no price, no pickup time, no collection method
			if res.Price != 0 || res.Courier.Company != "" || res.Delivery.Datetime != "" || res.Origin.CollectionMethod != "" {
				t.Errorf("price = %d, courier = %+v, delivery = %+v", res.Price, res.Courier, res.Delivery)
			}
			if len(res.Items) != 1 || res.Items[0].Category != ItemCategoryFashion || res.Items[0].Currency != "IDR" {
				t.Errorf("items = %+v", res.Items)
			}
		})
	}
}
