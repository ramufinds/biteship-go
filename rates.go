package biteship

import (
	"context"
	"encoding/json"
	"net/http"
)

// Rates all come from one endpoint, POST /v1/rates/couriers. What changes is how you say
// where the shipment starts and ends, and the docs split that into five types of request.
// Each has its own method and request here, holding only the fields that type uses:
//
//	GetRatesByAreaID      most accurate, but can't price instant couriers
//	GetRatesByPostalCode  easiest, a postal code can span two districts though
//	GetRatesByCoordinate  the only one instant couriers (gojek, grab, ...) price with
//	GetRatesByMix         one way for the origin, another for the destination
//	GetRatesByType        Biteship picks the origin out of your saved locations
//
// They all take the same shipment fields (Couriers, Items, insurance, COD) and all answer
// with a GetRatesResponse.

// --- Read ---

// GetRatesResponse is the response of POST /v1/rates/couriers, whichever way the shipment
// was located. Object is "courier_pricing".
type GetRatesResponse struct {
	BaseResponse
	// Origin as Biteship resolved it.
	Origin AreaLocation `json:"origin"`
	// Stops for multi-drop shipments. Not on the docs page; the Postman collection shows it
	// as null. Undocumented, left raw.
	Stops []json.RawMessage `json:"stops,omitempty"`
	// Destination as Biteship resolved it.
	Destination AreaLocation `json:"destination"`
	// Pricing has one entry per courier service that can take this shipment.
	Pricing []CourierPricing `json:"pricing"`
}

// CourierPricing is the price and capabilities of one courier service for a route.
// Also used by GET /v1/draft_orders/:id/rates.
type CourierPricing struct {
	// AvailableCollectionMethod lists how the courier can collect the package. Not always sent.
	AvailableCollectionMethod []CollectionMethod `json:"available_collection_method"`
	// AvailableForCashOnDelivery is true when this service supports COD.
	AvailableForCashOnDelivery bool `json:"available_for_cash_on_delivery"`
	// AvailableForProofOfDelivery is true when this service supports proof of delivery.
	AvailableForProofOfDelivery bool `json:"available_for_proof_of_delivery"`
	// AvailableForInstantWaybillID is true when the waybill id comes back right after ordering.
	AvailableForInstantWaybillID bool `json:"available_for_instant_waybill_id"`
	// AvailableForInsurance is true when this service supports insurance.
	AvailableForInsurance bool `json:"available_for_insurance"`
	// Company is the courier code, pass it as CreateOrderRequest.CourierCompany.
	Company string `json:"company"`
	// CourierName is the display name, e.g. "JNE".
	CourierName string `json:"courier_name"`
	// CourierCode is the courier code, same as Company.
	CourierCode string `json:"courier_code"`
	// CourierServiceName is the display name of the service, e.g. "Reguler".
	CourierServiceName string `json:"courier_service_name"`
	// CourierServiceCode is the service code, pass it as CreateOrderRequest.CourierType.
	CourierServiceCode string `json:"courier_service_code"`
	// Currency of the prices, usually "IDR".
	Currency string `json:"currency"`
	// Description of the service.
	Description string `json:"description"`
	// Duration is the human readable estimate, e.g. "2 - 3 days".
	Duration string `json:"duration"`
	// ShipmentDurationRange is the estimate without the unit, e.g. "2 - 3".
	ShipmentDurationRange string `json:"shipment_duration_range"`
	// ShipmentDurationUnit is the unit of ShipmentDurationRange, e.g. "days" or "hours".
	ShipmentDurationUnit string `json:"shipment_duration_unit"`
	// ServiceType groups services by speed, e.g. "standard", "same_day", "overnight".
	ServiceType string `json:"service_type"`
	// ShippingType is "parcel" or "freight".
	ShippingType string `json:"shipping_type"`
	// ShippingFee is the base fee before custom rate adjustments, insurance and COD.
	ShippingFee int64 `json:"shipping_fee"`
	// ShippingFeeDiscount from your custom rate settings. Only sent when one is active.
	ShippingFeeDiscount int64 `json:"shipping_fee_discount"`
	// ShippingFeeSurcharge from your custom rate settings. Only sent when one is active.
	ShippingFeeSurcharge int64 `json:"shipping_fee_surcharge"`
	// InsuranceFee when CourierInsurance was set.
	InsuranceFee int64 `json:"insurance_fee"`
	// CashOnDeliveryFee when COD was requested.
	CashOnDeliveryFee int64 `json:"cash_on_delivery_fee"`
	// Price is the final amount you pay: fee, adjustments, insurance and COD included.
	Price int64 `json:"price"`
	// TaxLines is undocumented (always [] in the examples), so it's left raw.
	TaxLines []json.RawMessage `json:"tax_lines"`
	// Type is the courier's own service type code.
	Type string `json:"type"`
}

// getRates is the one call behind every GetRatesBy method. It's a POST only because the
// item list doesn't fit a query string; nothing is created.
func (c *Client) getRates(ctx context.Context, action string, req any) (*GetRatesResponse, error) {
	var res GetRatesResponse
	if err := c.do(ctx, action, http.MethodPost, "/v1/rates/couriers", req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetRatesByAreaIDRequest locates both ends by area id, from GET /v1/maps/areas.
type GetRatesByAreaIDRequest struct {
	// OriginAreaID is the area id of the origin. Required.
	OriginAreaID string `json:"origin_area_id,omitempty"`
	// DestinationAreaID is the area id of the destination. Required.
	DestinationAreaID string `json:"destination_area_id,omitempty"`
	// Couriers is a comma separated list of courier codes, e.g. "jne,sicepat". Required.
	// GET /v1/couriers lists the codes.
	Couriers string `json:"couriers,omitempty"`
	// Items being shipped. Required, Biteship prices on their total weight and size.
	Items []Item `json:"items,omitempty"`
	// CourierInsurance is the value to insure, in IDR. Adds InsuranceFee to each price.
	CourierInsurance int64 `json:"courier_insurance,omitempty"`
	// DestinationCashOnDelivery is the COD amount in IDR, up to IDR 15.000.000 at the time of writing.
	// Needs DestinationCashOnDeliveryType too.
	DestinationCashOnDelivery int64 `json:"destination_cash_on_delivery,omitempty"`
	// DestinationCashOnDeliveryType is the COD disbursement window.
	DestinationCashOnDeliveryType CashOnDeliveryType `json:"destination_cash_on_delivery_type,omitempty"`
}

// GetRatesByAreaID prices a shipment between two areas from the Maps API
// (POST /v1/rates/couriers). The most accurate of the three, since couriers price by
// district and that's what an area id pins down. Instant couriers don't show up here,
// they need GetRatesByCoordinate.
func (c *Client) GetRatesByAreaID(ctx context.Context, req GetRatesByAreaIDRequest) (*GetRatesResponse, error) {
	return c.getRates(ctx, "get rates by area id", req)
}

// GetRatesByPostalCodeRequest locates both ends by postal code.
type GetRatesByPostalCodeRequest struct {
	// OriginPostalCode of the pickup point. Required.
	OriginPostalCode int `json:"origin_postal_code,omitempty"`
	// DestinationPostalCode of the delivery point. Required.
	DestinationPostalCode int `json:"destination_postal_code,omitempty"`
	// Couriers is a comma separated list of courier codes, e.g. "jne,sicepat". Required.
	// GET /v1/couriers lists the codes.
	Couriers string `json:"couriers,omitempty"`
	// Items being shipped. Required, Biteship prices on their total weight and size.
	Items []Item `json:"items,omitempty"`
	// CourierInsurance is the value to insure, in IDR. Adds InsuranceFee to each price.
	CourierInsurance int64 `json:"courier_insurance,omitempty"`
	// DestinationCashOnDelivery is the COD amount in IDR, up to IDR 15.000.000 at the time of writing.
	// Needs DestinationCashOnDeliveryType too.
	DestinationCashOnDelivery int64 `json:"destination_cash_on_delivery,omitempty"`
	// DestinationCashOnDeliveryType is the COD disbursement window.
	DestinationCashOnDeliveryType CashOnDeliveryType `json:"destination_cash_on_delivery_type,omitempty"`
}

// GetRatesByPostalCode prices a shipment between two postal codes (POST /v1/rates/couriers).
// The least work for your customer. A postal code can cover two districts, so a price can
// be slightly off from what the courier ends up charging.
func (c *Client) GetRatesByPostalCode(ctx context.Context, req GetRatesByPostalCodeRequest) (*GetRatesResponse, error) {
	return c.getRates(ctx, "get rates by postal code", req)
}

// GetRatesByCoordinateRequest locates both ends by latitude and longitude.
type GetRatesByCoordinateRequest struct {
	// OriginLatitude of the pickup point. Required.
	OriginLatitude float64 `json:"origin_latitude,omitempty"`
	// OriginLongitude of the pickup point. Required.
	OriginLongitude float64 `json:"origin_longitude,omitempty"`
	// DestinationLatitude of the delivery point. Required.
	DestinationLatitude float64 `json:"destination_latitude,omitempty"`
	// DestinationLongitude of the delivery point. Required.
	DestinationLongitude float64 `json:"destination_longitude,omitempty"`
	// Couriers is a comma separated list of courier codes, e.g. "grab,jne". Required.
	// GET /v1/couriers lists the codes.
	Couriers string `json:"couriers,omitempty"`
	// Items being shipped. Required, Biteship prices on their total weight and size.
	Items []Item `json:"items,omitempty"`
	// CourierInsurance is the value to insure, in IDR. Adds InsuranceFee to each price.
	CourierInsurance int64 `json:"courier_insurance,omitempty"`
	// DestinationCashOnDelivery is the COD amount in IDR, up to IDR 15.000.000 at the time of writing.
	// Needs DestinationCashOnDeliveryType too.
	DestinationCashOnDelivery int64 `json:"destination_cash_on_delivery,omitempty"`
	// DestinationCashOnDeliveryType is the COD disbursement window.
	DestinationCashOnDeliveryType CashOnDeliveryType `json:"destination_cash_on_delivery_type,omitempty"`
}

// GetRatesByCoordinate prices a shipment between two points on the map
// (POST /v1/rates/couriers). It's the only way to get instant couriers (gojek, grab, paxel,
// lalamove, borzo). It prices standard couriers as well, though the docs rate it the least
// accurate of the three for those.
func (c *Client) GetRatesByCoordinate(ctx context.Context, req GetRatesByCoordinateRequest) (*GetRatesResponse, error) {
	return c.getRates(ctx, "get rates by coordinate", req)
}

// GetRatesByMixRequest locates the origin one way and the destination another, e.g. your
// warehouse by postal code and the customer by the pin they dropped. Fill in one way per
// side: an area id, a postal code, or a latitude with its longitude.
type GetRatesByMixRequest struct {
	// OriginAreaID is the area id of the origin, from GET /v1/maps/areas.
	OriginAreaID string `json:"origin_area_id,omitempty"`
	// DestinationAreaID is the area id of the destination, from GET /v1/maps/areas.
	DestinationAreaID string `json:"destination_area_id,omitempty"`
	// OriginLatitude of the pickup point.
	OriginLatitude float64 `json:"origin_latitude,omitempty"`
	// OriginLongitude of the pickup point.
	OriginLongitude float64 `json:"origin_longitude,omitempty"`
	// DestinationLatitude of the delivery point.
	DestinationLatitude float64 `json:"destination_latitude,omitempty"`
	// DestinationLongitude of the delivery point.
	DestinationLongitude float64 `json:"destination_longitude,omitempty"`
	// OriginPostalCode of the pickup point.
	OriginPostalCode int `json:"origin_postal_code,omitempty"`
	// DestinationPostalCode of the delivery point.
	DestinationPostalCode int `json:"destination_postal_code,omitempty"`
	// Couriers is a comma separated list of courier codes, e.g. "jne,sicepat". Required.
	// GET /v1/couriers lists the codes.
	Couriers string `json:"couriers,omitempty"`
	// Items being shipped. Required, Biteship prices on their total weight and size.
	Items []Item `json:"items,omitempty"`
	// CourierInsurance is the value to insure, in IDR. Adds InsuranceFee to each price.
	CourierInsurance int64 `json:"courier_insurance,omitempty"`
	// DestinationCashOnDelivery is the COD amount in IDR, up to IDR 15.000.000 at the time of writing.
	// Needs DestinationCashOnDeliveryType too.
	DestinationCashOnDelivery int64 `json:"destination_cash_on_delivery,omitempty"`
	// DestinationCashOnDeliveryType is the COD disbursement window.
	DestinationCashOnDeliveryType CashOnDeliveryType `json:"destination_cash_on_delivery_type,omitempty"`
}

// GetRatesByMix prices a shipment whose origin and destination are located in different
// ways (POST /v1/rates/couriers).
func (c *Client) GetRatesByMix(ctx context.Context, req GetRatesByMixRequest) (*GetRatesResponse, error) {
	return c.getRates(ctx, "get rates by mix", req)
}

// GetRatesByTypeRequest gives only the destination and lets Type decide the origin. You need
// saved origin locations for this (the Locations API or the dashboard).
//
// The docs only show the destination as a latitude and longitude here. The area id and the
// postal code are offered because the endpoint takes them everywhere else.
type GetRatesByTypeRequest struct {
	// Type says how Biteship picks the origin. Required.
	Type RatesType `json:"type,omitempty"`
	// DestinationAreaID is the area id of the destination, from GET /v1/maps/areas.
	DestinationAreaID string `json:"destination_area_id,omitempty"`
	// DestinationLatitude of the delivery point.
	DestinationLatitude float64 `json:"destination_latitude,omitempty"`
	// DestinationLongitude of the delivery point.
	DestinationLongitude float64 `json:"destination_longitude,omitempty"`
	// DestinationPostalCode of the delivery point.
	DestinationPostalCode int `json:"destination_postal_code,omitempty"`
	// Couriers is a comma separated list of courier codes, e.g. "jne,sicepat". Required.
	// GET /v1/couriers lists the codes.
	Couriers string `json:"couriers,omitempty"`
	// Items being shipped. Required, Biteship prices on their total weight and size.
	Items []Item `json:"items,omitempty"`
	// CourierInsurance is the value to insure, in IDR. Adds InsuranceFee to each price.
	CourierInsurance int64 `json:"courier_insurance,omitempty"`
	// DestinationCashOnDelivery is the COD amount in IDR, up to IDR 15.000.000 at the time of writing.
	// Needs DestinationCashOnDeliveryType too.
	DestinationCashOnDelivery int64 `json:"destination_cash_on_delivery,omitempty"`
	// DestinationCashOnDeliveryType is the COD disbursement window.
	DestinationCashOnDeliveryType CashOnDeliveryType `json:"destination_cash_on_delivery_type,omitempty"`
}

// GetRatesByType prices a shipment to a destination from an origin Biteship chooses
// (POST /v1/rates/couriers). With RatesTypeOriginSuggestionToClosestDestination that's
// the saved location closest to the destination; GetRatesResponse.Origin says which.
func (c *Client) GetRatesByType(ctx context.Context, req GetRatesByTypeRequest) (*GetRatesResponse, error) {
	return c.getRates(ctx, "get rates by type", req)
}
