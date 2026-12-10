package biteship

import (
	"context"
	"encoding/json"
	"net/http"
)

// TrackingResponse is the response of GET /v1/trackings/:id, where id is
// ShipmentCourier.TrackingID (not the waybill), and of the public tracking by waybill.
// Object is "tracking".
type TrackingResponse struct {
	BaseResponse
	Tracking
}

// Tracking is the journey of one shipment.
type Tracking struct {
	// ID of the tracking.
	ID string `json:"id"`
	// WaybillID is the courier's air waybill (resi).
	WaybillID string `json:"waybill_id"`
	// Courier carrying the shipment.
	Courier TrackingCourier `json:"courier"`
	// Origin of the shipment.
	Origin TrackingParty `json:"origin"`
	// Destination of the shipment.
	Destination TrackingParty `json:"destination"`
	// History of events, oldest first.
	History []TrackingHistory `json:"history"`
	// Link to the courier's own tracking page.
	Link string `json:"link"`
	// OrderID of the Biteship order this tracking belongs to.
	OrderID string `json:"order_id"`
	// Status right now.
	Status OrderStatus `json:"status"`
}

// TrackingCourier is the courier as shown on a tracking.
type TrackingCourier struct {
	// Company is the courier code, e.g. "jne".
	Company string `json:"company"`
	// Name of the driver. Deprecated, use DriverName.
	Name string `json:"name"`
	// Phone of the driver. Deprecated, use DriverPhone.
	Phone string `json:"phone"`
	// DriverName once a driver is assigned.
	DriverName string `json:"driver_name"`
	// DriverPhone once a driver is assigned.
	DriverPhone string `json:"driver_phone"`
	// DriverPhotoURL once a driver is assigned. GetPublicTracking fills it, GetTracking
	// has been seen leaving it out.
	DriverPhotoURL string `json:"driver_photo_url"`
	// DriverPlateNumber of the driver's vehicle. Same as the photo: GetPublicTracking only.
	DriverPlateNumber string `json:"driver_plate_number"`
}

// TrackingParty is the trimmed origin or destination on a tracking.
type TrackingParty struct {
	// ContactName of the sender or receiver.
	ContactName string `json:"contact_name"`
	// Address of the sender or receiver.
	Address string `json:"address"`
}

// UnmarshalJSON decodes a tracking and papers over one thing: the docs' field table calls
// the envelope text "message" but their JSON example spells it "messsage". Whichever one
// Biteship really sends ends up in Message.
func (r *TrackingResponse) UnmarshalJSON(data []byte) error {
	// same fields, none of the methods, so this doesn't call itself
	type plain TrackingResponse
	if err := json.Unmarshal(data, (*plain)(r)); err != nil {
		return err
	}
	if r.Message == "" {
		var typo struct {
			Message string `json:"messsage"`
		}
		// the body already decoded fine a moment ago, there's no new error to find
		_ = json.Unmarshal(data, &typo)
		r.Message = typo.Message
	}
	return nil
}

// --- Read ---

// GetTracking retrieves the journey of a shipment (GET /v1/trackings/:id). The id is
// ShipmentCourier.TrackingID from the order, not the courier's waybill, so this only works
// for orders made through the Orders API. Live keys count every call against the monthly
// Tracking quota (ErrCodePlanMonthlyLimitReached).
func (c *Client) GetTracking(ctx context.Context, id string) (*TrackingResponse, error) {
	const action = "get tracking"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res TrackingResponse
	if err := c.do(ctx, action, http.MethodGet, "/v1/trackings/"+escaped, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetPublicTracking tracks a shipment by the courier's own waybill
// (GET /v1/trackings/:waybill_id/couriers/:courier_code). courierCode is the courier's
// code, e.g. "jne": Courier.CourierCode, or ShipmentCourier.Company of an order. It works
// for your own Biteship orders too, and for those it's the fuller of the two calls: it
// fills the driver's photo and plate number, which GetTracking leaves out.
//
// The docs no longer have a page for this endpoint: all that's left is one line on the
// Tracking error page, which names the path and says it shares the Tracking quota and its
// error codes. The shape here (waybill, status, link, courier with driver, history, the
// same as GetTracking) is what the live API has been answering with.
func (c *Client) GetPublicTracking(ctx context.Context, waybillID, courierCode string) (*TrackingResponse, error) {
	const action = "get public tracking"
	waybill, err := pathID(action, waybillID)
	if err != nil {
		return nil, err
	}
	courier, err := pathID(action, courierCode)
	if err != nil {
		return nil, err
	}

	var res TrackingResponse
	if err := c.do(ctx, action, http.MethodGet, "/v1/trackings/"+waybill+"/couriers/"+courier, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
