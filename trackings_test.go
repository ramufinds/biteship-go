package biteship

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestGetTracking(t *testing.T) {
	const id = "6051861741a37414e6637fab"

	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "trackings_get")},
		{name: "courier has no tracking", status: http.StatusBadRequest, body: `{"success": false, "error": "Courier tracking not available", "code": 40003002}`, wantCode: ErrCodeTrackingNotAvailable, wantMsg: "Courier tracking not available"},
		{name: "quota reached", status: http.StatusUnprocessableEntity, body: `{"success": false, "code": 42200000, "error": "You have reached your monthly Tracking API limit."}`, wantCode: ErrCodePlanMonthlyLimitReached, wantMsg: "You have reached your monthly Tracking API limit."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/trackings/" + id,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetTracking(context.Background(), id)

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
			// the fixture keeps the docs' "messsage" key, which still has to land in Message
			if res.BaseResponse != (BaseResponse{Success: true, Message: "Successfully get tracking info", Object: "tracking"}) {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			if res.ID != id || res.WaybillID != "0123082100003094" || res.OrderID != "6251863341sa3714e6637fab" || res.Status != OrderStatusDelivered || res.Link != "https://example.com/01803918209312093" {
				t.Errorf("tracking = %+v", res.Tracking)
			}
			wantCourier := TrackingCourier{
				Company:           "grab",
				Name:              "John Doe",
				Phone:             "0888888888",
				DriverName:        "John Doe",
				DriverPhone:       "0888888888",
				DriverPhotoURL:    "https://picsum.photos/200",
				DriverPlateNumber: "B 1234 ABC",
			}
			if res.Courier != wantCourier {
				t.Errorf("courier = %+v\nwant %+v", res.Courier, wantCourier)
			}
			if res.Origin != (TrackingParty{ContactName: "John Doe", Address: "Jl. Medan Merdeka Barat, Gambir, Jakarta Pusat"}) {
				t.Errorf("origin = %+v", res.Origin)
			}
			if res.Destination != (TrackingParty{ContactName: "Doe John", Address: "Jl. Medan Merdeka Timur, Gambir, Jakarta Pusat"}) {
				t.Errorf("destination = %+v", res.Destination)
			}

			wantStatuses := []OrderStatus{OrderStatusConfirmed, OrderStatusAllocated, OrderStatusPickingUp, OrderStatusPicked, OrderStatusDroppingOff, OrderStatusDelivered}
			if len(res.History) != len(wantStatuses) {
				t.Fatalf("len(history) = %d, want %d", len(res.History), len(wantStatuses))
			}
			for i, want := range wantStatuses {
				if res.History[i].Status != want {
					t.Errorf("history[%d].status = %s, want %s", i, res.History[i].Status, want)
				}
			}
			wantFirst := TrackingHistory{
				Note:        "Order has been confirmed. Locating nearest driver to pick up.",
				ServiceType: "instant",
				UpdatedAt:   "2021-03-16T18:17:00+07:00",
				Status:      OrderStatusConfirmed,
			}
			if res.History[0] != wantFirst {
				t.Errorf("history[0] = %+v\nwant %+v", res.History[0], wantFirst)
			}
		})
	}
}

func TestGetPublicTracking(t *testing.T) {
	const waybill = "0123082100003094"

	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		// the docs have no example for this endpoint, the tracking one stands in for it
		{name: "success", status: http.StatusOK, body: fixture(t, "trackings_get")},
		{name: "courier has no tracking", status: http.StatusBadRequest, body: `{"success": false, "error": "Courier tracking not available", "code": 40003002}`, wantCode: ErrCodeTrackingNotAvailable, wantMsg: "Courier tracking not available"},
		{name: "quota reached", status: http.StatusUnprocessableEntity, body: `{"success": false, "code": 42200000, "error": "You have reached your monthly Tracking API limit."}`, wantCode: ErrCodePlanMonthlyLimitReached, wantMsg: "You have reached your monthly Tracking API limit."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/trackings/" + waybill + "/couriers/grab",
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetPublicTracking(context.Background(), waybill, "grab")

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
			if !res.Success || res.WaybillID != waybill || res.Courier.Company != "grab" || res.Status != OrderStatusDelivered || len(res.History) != 6 {
				t.Errorf("res = %+v", res)
			}
		})
	}
}

// the docs disagree with themselves on "message" vs "messsage", so both have to decode
func TestTrackingResponseMessageKey(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{name: "as the field table spells it", body: `{"success": true, "message": "Successfully get tracking info"}`, want: "Successfully get tracking info"},
		{name: "as the example spells it", body: `{"success": true, "messsage": "Successfully get tracking info"}`, want: "Successfully get tracking info"},
		{name: "correct spelling wins", body: `{"success": true, "message": "right", "messsage": "typo"}`, want: "right"},
		{name: "neither", body: `{"success": true}`, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var res TrackingResponse
			if err := json.Unmarshal([]byte(tt.body), &res); err != nil {
				t.Fatalf("err = %v", err)
			}
			if !res.Success || res.Message != tt.want {
				t.Errorf("envelope = %+v, want message %q", res.BaseResponse, tt.want)
			}
		})
	}
}
