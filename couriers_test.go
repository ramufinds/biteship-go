package biteship

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func TestGetCouriers(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "couriers_get")},
		// the couriers page documents no error of its own, this is the generic shape from the Errors page
		{name: "biteship error", status: http.StatusUnauthorized, body: `{"success": false, "error": "Required parameter is missing"}`, wantMsg: "Required parameter is missing"},
		{name: "non json error", status: http.StatusInternalServerError, body: "upstream timed out", wantMsg: "Internal Server Error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/couriers",
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetCouriers(context.Background())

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
			if !res.Success || res.Object != "courier" {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			if len(res.Couriers) != 2 {
				t.Fatalf("len(couriers) = %d, want 2", len(res.Couriers))
			}
			want := Courier{
				AvailableForInstantWaybillID: true,
				CourierName:                  "Grab",
				CourierCode:                  "grab",
				CourierServiceName:           "Instant",
				CourierServiceCode:           "instant",
				Tier:                         "premium",
				Description:                  "On Demand Instant (bike)",
				ServiceType:                  "same_day",
				ShippingType:                 "parcel",
				ShipmentDurationRange:        "1 - 3",
				ShipmentDurationUnit:         "hours",
			}
			if !reflect.DeepEqual(res.Couriers[0], want) {
				t.Errorf("couriers[0] = %+v\nwant %+v", res.Couriers[0], want)
			}
			if res.Couriers[1].CourierServiceCode != "same_day" {
				t.Errorf("couriers[1] = %+v", res.Couriers[1])
			}
		})
	}
}

// available_collection_method isn't on the docs page; this entry is from Biteship's Postman collection
func TestGetCouriersCollectionMethods(t *testing.T) {
	const body = `{
		"success": true,
		"object": "courier",
		"couriers": [
			{
				"available_collection_method": ["pickup", "drop_off"],
				"available_for_cash_on_delivery": false,
				"available_for_proof_of_delivery": false,
				"available_for_instant_waybill_id": true,
				"courier_name": "Gojek",
				"courier_code": "gojek",
				"courier_service_name": "Instant",
				"courier_service_code": "instant",
				"tier": "premium",
				"description": "On Demand Instant (bike)",
				"service_type": "instant",
				"shipping_type": "parcel",
				"shipment_duration_range": "1 - 3",
				"shipment_duration_unit": "hours"
			}
		]
	}`
	c := newTestClient(t, exchange{method: http.MethodGet, path: "/v1/couriers", status: http.StatusOK, resBody: body})

	res, err := c.GetCouriers(context.Background())
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	want := []CollectionMethod{CollectionMethodPickup, CollectionMethodDropOff}
	if len(res.Couriers) != 1 || !reflect.DeepEqual(res.Couriers[0].AvailableCollectionMethod, want) {
		t.Errorf("couriers = %+v", res.Couriers)
	}
}
