package biteship

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

// OrderResponse is what create, retrieve and update order return, and what confirming
// a draft order returns. Object is "order".
type OrderResponse struct {
	BaseResponse
	Order
}

// Order is a shipment booked with a courier. Biteship says to treat every field as nullable,
// so expect zero values on anything the courier hasn't filled yet.
type Order struct {
	// ID of the order. Use it with retrieve, update and cancel.
	ID string `json:"id"`
	// DraftOrderID is set when the order came from confirming a draft order.
	DraftOrderID string `json:"draft_order_id"`
	// ShortID is a shorter human friendly id. Only on retrieve.
	ShortID string `json:"short_id"`
	// Shipper the order is sent on behalf of.
	Shipper Shipper `json:"shipper"`
	// Origin of the shipment.
	Origin ShipmentOrigin `json:"origin"`
	// Destination of the shipment.
	Destination ShipmentDestination `json:"destination"`
	// Stops for multi-drop shipments. Undocumented, left raw.
	Stops []json.RawMessage `json:"stops,omitempty"`
	// Courier handling the order, waybill and driver included.
	Courier ShipmentCourier `json:"courier"`
	// Delivery timing and distance.
	Delivery Delivery `json:"delivery"`
	// Voucher applied to the order, if any. Only on retrieve.
	Voucher *Voucher `json:"voucher,omitempty"`
	// ReferenceID you sent on create.
	ReferenceID string `json:"reference_id"`
	// InvoiceID of the Biteship invoice for this order. Only on retrieve.
	InvoiceID string `json:"invoice_id"`
	// Items in the shipment.
	Items []ResponseItem `json:"items"`
	// Extra features applied to the order. Undocumented (always [] in the examples), left raw.
	Extra []json.RawMessage `json:"extra"`
	// Metadata you sent on create, given back untouched.
	Metadata map[string]any `json:"metadata"`
	// Tags you sent on create.
	Tags []string `json:"tags"`
	// Note is the OrderNote you sent.
	Note string `json:"note"`
	// Currency of Price, usually "IDR".
	Currency string `json:"currency"`
	// TaxLines is undocumented (always [] in the examples), left raw.
	TaxLines []json.RawMessage `json:"tax_lines"`
	// Price is the total you're charged for this order, in IDR.
	Price int64 `json:"price"`
	// Status of the order.
	Status OrderStatus `json:"status"`
	// TicketStatus of an open support ticket on this order, if any. Only on retrieve.
	TicketStatus string `json:"ticket_status"`
	// ReturnID of the return shipment made for this order, if any. Not on the docs pages;
	// the Postman collection shows it (as null) on every order.
	ReturnID string `json:"return_id,omitempty"`
}

// ShipmentOrigin is the origin as returned on orders and draft orders.
type ShipmentOrigin struct {
	// ContactName of the person at the pickup point.
	ContactName string `json:"contact_name"`
	// ContactPhone of the person at the pickup point.
	ContactPhone string `json:"contact_phone"`
	// ContactEmail of the person at the pickup point.
	ContactEmail string `json:"contact_email"`
	// Address of the pickup point.
	Address string `json:"address"`
	// Note about the pickup point. Biteship stores "-" when none was sent.
	Note string `json:"note"`
	// PostalCode of the pickup point.
	PostalCode int `json:"postal_code"`
	// Coordinate of the pickup point, zero when not given.
	Coordinate Coordinate `json:"coordinate"`
	// AreaID of the pickup point. Draft orders only.
	AreaID string `json:"area_id,omitempty"`
	// ProvinceName of the pickup point. Draft orders only.
	ProvinceName string `json:"province_name,omitempty"`
	// CityName of the pickup point. Draft orders only.
	CityName string `json:"city_name,omitempty"`
	// DistrictName of the pickup point. Draft orders only.
	DistrictName string `json:"district_name,omitempty"`
	// CollectionMethod chosen for this shipment. Sent on draft orders and on the order a
	// confirmed draft turns into, and only on the origin.
	CollectionMethod CollectionMethod `json:"collection_method,omitempty"`
	// AdministrativeDivisionLevel1Name is the province of the postal code. The docs pages
	// don't show the four area names on an order, but a real GET /v1/orders/:id sends them
	// and Biteship's Postman collection shows them too.
	AdministrativeDivisionLevel1Name string `json:"administrative_division_level_1_name,omitempty"`
	// AdministrativeDivisionLevel2Name is the city or regency. Undocumented, see level 1.
	AdministrativeDivisionLevel2Name string `json:"administrative_division_level_2_name,omitempty"`
	// AdministrativeDivisionLevel3Name is the district (kecamatan). Undocumented, see level 1.
	AdministrativeDivisionLevel3Name string `json:"administrative_division_level_3_name,omitempty"`
	// AdministrativeDivisionLevel4Name is the subdistrict (kelurahan). Undocumented, see level 1.
	AdministrativeDivisionLevel4Name string `json:"administrative_division_level_4_name,omitempty"`
}

// ShipmentDestination is the destination as returned on orders and draft orders.
type ShipmentDestination struct {
	ShipmentOrigin
	// ProofOfDelivery setup and, once delivered, the link to the proof.
	ProofOfDelivery ProofOfDelivery `json:"proof_of_delivery"`
	// CashOnDelivery setup, zero amount when COD isn't used.
	CashOnDelivery CashOnDelivery `json:"cash_on_delivery"`
}

// ShipmentCourier is the courier side of an order or draft order.
type ShipmentCourier struct {
	// TrackingID is Biteship's tracking id, use it with GET /v1/trackings/:id.
	// This is not the courier's waybill.
	TrackingID string `json:"tracking_id"`
	// WaybillID is the courier's air waybill (resi). Can arrive later via the order.waybill_id webhook.
	WaybillID string `json:"waybill_id"`
	// Company is the courier code, e.g. "jne".
	Company string `json:"company"`
	// Type is the service code, e.g. "reg".
	Type string `json:"type"`
	// Link to the courier's own tracking page.
	Link string `json:"link"`
	// RoutingCode is the courier's sorting code, printed on some labels.
	RoutingCode string `json:"routing_code"`
	// Name of the driver. Deprecated, use DriverName.
	Name string `json:"name"`
	// Phone of the driver. Deprecated, use DriverPhone.
	Phone string `json:"phone"`
	// DriverName once a driver is assigned. Mostly instant couriers.
	DriverName string `json:"driver_name"`
	// DriverPhone once a driver is assigned.
	DriverPhone string `json:"driver_phone"`
	// DriverPhotoURL once a driver is assigned.
	DriverPhotoURL string `json:"driver_photo_url"`
	// DriverPlateNumber of the driver's vehicle.
	DriverPlateNumber string `json:"driver_plate_number"`
	// ShipmentFee is the courier fee part of the price. Only on retrieve.
	ShipmentFee int64 `json:"shipment_fee"`
	// Insurance attached to the shipment.
	Insurance Insurance `json:"insurance"`
	// History of tracking events. Only on retrieve.
	History []TrackingHistory `json:"history,omitempty"`
}

// Voucher is a discount applied to an order.
type Voucher struct {
	// ID of the voucher.
	ID string `json:"id"`
	// Name of the voucher.
	Name string `json:"name"`
	// Value of the discount, meaning depends on Type.
	Value int64 `json:"value"`
	// Type of discount, e.g. fixed amount or percentage.
	Type string `json:"type"`
}

// --- Create ---

// CreateOrderRequest is the body of POST /v1/orders.
//
// Origin and destination each need at least one of: postal code, coordinate or area id.
// Instant couriers need coordinates on both sides.
type CreateOrderRequest struct {
	// ShipperContactName is who the package is sent on behalf of, printed on the label.
	ShipperContactName string `json:"shipper_contact_name,omitempty"`
	// ShipperContactPhone of the shipper.
	ShipperContactPhone string `json:"shipper_contact_phone,omitempty"`
	// ShipperContactEmail of the shipper.
	ShipperContactEmail string `json:"shipper_contact_email,omitempty"`
	// ShipperOrganization is the shipper's company or store name.
	ShipperOrganization string `json:"shipper_organization,omitempty"`

	// OriginContactName is the person at the pickup point. Required.
	OriginContactName string `json:"origin_contact_name,omitempty"`
	// OriginContactPhone of the person at the pickup point. Required.
	OriginContactPhone string `json:"origin_contact_phone,omitempty"`
	// OriginContactEmail of the person at the pickup point.
	OriginContactEmail string `json:"origin_contact_email,omitempty"`
	// OriginAddress is the full pickup address. Required.
	OriginAddress string `json:"origin_address,omitempty"`
	// OriginNote helps the courier find the place, e.g. "green gate, next to the mosque".
	OriginNote string `json:"origin_note,omitempty"`
	// OriginPostalCode of the pickup point.
	OriginPostalCode int `json:"origin_postal_code,omitempty"`
	// OriginCoordinate of the pickup point. A pointer so it's left out entirely when nil.
	OriginCoordinate *Coordinate `json:"origin_coordinate,omitempty"`
	// OriginAreaID from GET /v1/maps/areas.
	OriginAreaID string `json:"origin_area_id,omitempty"`
	// OriginLocationID of a saved location, from the Locations API.
	OriginLocationID string `json:"origin_location_id,omitempty"`
	// OriginCollectionMethod is pickup (default) or drop_off. Pick one the rates said is available.
	OriginCollectionMethod CollectionMethod `json:"origin_collection_method,omitempty"`

	// DestinationContactName is the receiver. Required.
	DestinationContactName string `json:"destination_contact_name,omitempty"`
	// DestinationContactPhone of the receiver. Required.
	DestinationContactPhone string `json:"destination_contact_phone,omitempty"`
	// DestinationContactEmail of the receiver.
	DestinationContactEmail string `json:"destination_contact_email,omitempty"`
	// DestinationAddress is the full delivery address. Required.
	DestinationAddress string `json:"destination_address,omitempty"`
	// DestinationNote helps the courier find the place.
	DestinationNote string `json:"destination_note,omitempty"`
	// DestinationPostalCode of the delivery point.
	DestinationPostalCode int `json:"destination_postal_code,omitempty"`
	// DestinationCoordinate of the delivery point.
	DestinationCoordinate *Coordinate `json:"destination_coordinate,omitempty"`
	// DestinationAreaID from GET /v1/maps/areas.
	DestinationAreaID string `json:"destination_area_id,omitempty"`
	// DestinationLocationID of a saved location, from the Locations API.
	DestinationLocationID string `json:"destination_location_id,omitempty"`
	// DestinationCashOnDelivery is the COD amount in IDR, up to IDR 15.000.000 at the time of writing.
	DestinationCashOnDelivery int64 `json:"destination_cash_on_delivery,omitempty"`
	// DestinationCashOnDeliveryType is the COD disbursement window, defaults to 7 days.
	DestinationCashOnDeliveryType CashOnDeliveryType `json:"destination_cash_on_delivery_type,omitempty"`
	// DestinationProofOfDelivery asks the courier for a proof of delivery.
	DestinationProofOfDelivery bool `json:"destination_proof_of_delivery,omitempty"`
	// DestinationProofOfDeliveryNote tells the courier what to capture. Required when proof of delivery is on.
	DestinationProofOfDeliveryNote string `json:"destination_proof_of_delivery_note,omitempty"`

	// CourierCompany is the courier code, e.g. "jne". Required.
	CourierCompany string `json:"courier_company,omitempty"`
	// CourierType is the service code, e.g. "reg". Required. Take it from CourierPricing.CourierServiceCode.
	CourierType string `json:"courier_type,omitempty"`
	// CourierInsurance is the value to insure in IDR, e.g. 1000000.
	CourierInsurance int64 `json:"courier_insurance,omitempty"`
	// DeliveryType is now or scheduled. Required.
	DeliveryType DeliveryType `json:"delivery_type,omitempty"`
	// DeliveryDate for scheduled delivery, "YYYY-MM-DD".
	DeliveryDate string `json:"delivery_date,omitempty"`
	// DeliveryTime for scheduled delivery, "HH:mm".
	DeliveryTime string `json:"delivery_time,omitempty"`

	// OrderNote is a free note about the whole shipment.
	OrderNote string `json:"order_note,omitempty"`
	// Metadata is free form data Biteship stores and gives back to you untouched.
	Metadata map[string]any `json:"metadata,omitempty"`
	// ReferenceID is your own order id. Must be unique, a reuse fails with ErrCodeOrderReferenceIDUsed.
	ReferenceID string `json:"reference_id,omitempty"`
	// Tags to filter orders by later in the dashboard.
	Tags []string `json:"tags,omitempty"`
	// Items being shipped. Required.
	Items []Item `json:"items,omitempty"`
}

// CreateOrder books a courier and charges your balance (POST /v1/orders). There's no
// idempotency key: set ReferenceID so a retry fails with ErrCodeOrderReferenceIDUsed
// instead of booking twice.
func (c *Client) CreateOrder(ctx context.Context, req CreateOrderRequest) (*OrderResponse, error) {
	var res OrderResponse
	if err := c.do(ctx, "create order", http.MethodPost, "/v1/orders", req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Read ---

// GetOrder retrieves an order with its tracking history (GET /v1/orders/:id).
func (c *Client) GetOrder(ctx context.Context, id string) (*OrderResponse, error) {
	const action = "get order"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res OrderResponse
	if err := c.do(ctx, action, http.MethodGet, "/v1/orders/"+escaped, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetCancellationReasonsParams are the query params of GET /v1/orders/cancellation_reasons.
type GetCancellationReasonsParams struct {
	// Lang of the reason texts, "id" (default) or "en".
	Lang string `url:"lang"`
}

// GetCancellationReasonsResponse is the response of GET /v1/orders/cancellation_reasons.
type GetCancellationReasonsResponse struct {
	BaseResponse
	// CancellationReasons lists every code with its text in the requested language.
	CancellationReasons []CancellationReason `json:"cancellation_reasons"`
}

// CancellationReason pairs a code with its human readable text.
type CancellationReason struct {
	// Code to send in CancelOrderRequest.
	Code CancellationReasonCode `json:"code"`
	// Reason is the text to show your user.
	Reason string `json:"reason"`
}

// GetCancellationReasons lists the reason codes CancelOrder accepts, with a text for each
// to show your user (GET /v1/orders/cancellation_reasons).
func (c *Client) GetCancellationReasons(ctx context.Context, params GetCancellationReasonsParams) (*GetCancellationReasonsResponse, error) {
	query := url.Values{}
	if params.Lang != "" {
		query.Set("lang", params.Lang)
	}

	var res GetCancellationReasonsResponse
	if err := c.do(ctx, "get cancellation reasons", http.MethodGet, withQuery("/v1/orders/cancellation_reasons", query), nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Update ---

// UpdateOrderRequest is the body of POST /v1/orders/:id. Same fields as CreateOrderRequest,
// but every field is optional and only the ones you set get sent.
// Biteship only allows this before the order is confirmed (see ErrCodeOrderAlreadyConfirmed).
//
// The docs list this endpoint and its error codes but have no page for it, so the body and
// the response are assumed to mirror create.
type UpdateOrderRequest CreateOrderRequest

// UpdateOrder changes the fields set in req and leaves the rest alone (POST /v1/orders/:id).
func (c *Client) UpdateOrder(ctx context.Context, id string, req UpdateOrderRequest) (*OrderResponse, error) {
	const action = "update order"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res OrderResponse
	if err := c.do(ctx, action, http.MethodPost, "/v1/orders/"+escaped, req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Delete ---

// CancelOrderRequest is the body of POST /v1/orders/:id/cancel.
type CancelOrderRequest struct {
	// CancellationReasonCode is why you're cancelling. Required.
	CancellationReasonCode CancellationReasonCode `json:"cancellation_reason_code,omitempty"`
	// CancellationReason is your own text, use it with CancellationReasonOthers.
	CancellationReason string `json:"cancellation_reason,omitempty"`
}

// CancelOrderResponse is the response of POST /v1/orders/:id/cancel. Object is "order".
type CancelOrderResponse struct {
	BaseResponse
	// ID of the cancelled order.
	ID string `json:"id"`
	// Status after cancelling, OrderStatusCancelled.
	Status OrderStatus `json:"status"`
	// CancellationReasonCode you sent.
	CancellationReasonCode CancellationReasonCode `json:"cancellation_reason_code"`
	// CancellationReason you sent, if any.
	CancellationReason string `json:"cancellation_reason"`
}

// CancelOrder cancels an order the courier hasn't picked up yet (POST /v1/orders/:id/cancel).
// This replaces DELETE /v1/orders/:id, which Biteship has deprecated.
func (c *Client) CancelOrder(ctx context.Context, id string, req CancelOrderRequest) (*CancelOrderResponse, error) {
	const action = "cancel order"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res CancelOrderResponse
	if err := c.do(ctx, action, http.MethodPost, "/v1/orders/"+escaped+"/cancel", req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
