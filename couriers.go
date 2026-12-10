package biteship

import (
	"context"
	"net/http"
)

// --- Read ---

// GetCouriersResponse is the response of GET /v1/couriers. Object is "courier".
type GetCouriersResponse struct {
	BaseResponse
	// Couriers has one entry per courier service, so a courier with 3 services shows up 3 times.
	Couriers []Courier `json:"couriers"`
}

// Courier is one service of one courier company.
type Courier struct {
	// AvailableCollectionMethod lists how the courier can collect the package. Missing from
	// the docs page, Biteship's Postman collection shows it on every service.
	AvailableCollectionMethod []CollectionMethod `json:"available_collection_method,omitempty"`
	// AvailableForCashOnDelivery is true when this service supports COD.
	AvailableForCashOnDelivery bool `json:"available_for_cash_on_delivery"`
	// AvailableForProofOfDelivery is true when this service supports proof of delivery.
	AvailableForProofOfDelivery bool `json:"available_for_proof_of_delivery"`
	// AvailableForInstantWaybillID is true when the waybill id comes back right after ordering.
	AvailableForInstantWaybillID bool `json:"available_for_instant_waybill_id"`
	// CourierName is the display name, e.g. "Grab".
	CourierName string `json:"courier_name"`
	// CourierCode is what goes into the Couriers list of a rates request and into
	// CreateOrderRequest.CourierCompany.
	CourierCode string `json:"courier_code"`
	// CourierServiceName is the display name of the service, e.g. "Instant".
	CourierServiceName string `json:"courier_service_name"`
	// CourierServiceCode is what goes into CreateOrderRequest.CourierType.
	CourierServiceCode string `json:"courier_service_code"`
	// Tier of the courier product in Biteship's catalog, e.g. "premium". Nothing to do with
	// your own subscription plan.
	Tier string `json:"tier"`
	// Description of the service.
	Description string `json:"description"`
	// ServiceType groups services by speed, e.g. "same_day", "standard".
	ServiceType string `json:"service_type"`
	// ShippingType is "parcel" or "freight".
	ShippingType string `json:"shipping_type"`
	// ShipmentDurationRange is the estimate without the unit, e.g. "1 - 3".
	ShipmentDurationRange string `json:"shipment_duration_range"`
	// ShipmentDurationUnit is the unit of ShipmentDurationRange, e.g. "hours".
	ShipmentDurationUnit string `json:"shipment_duration_unit"`
}

// GetCouriers lists every courier service Biteship supports (GET /v1/couriers), whether or
// not you've switched it on in the dashboard.
func (c *Client) GetCouriers(ctx context.Context) (*GetCouriersResponse, error) {
	var res GetCouriersResponse
	if err := c.do(ctx, "get couriers", http.MethodGet, "/v1/couriers", nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
