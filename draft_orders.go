package biteship

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
)

// A draft order holds an order without booking a courier or charging you. Typical flow:
// create the draft, show GET /v1/draft_orders/:id/rates to your user, update it with the
// chosen courier (status goes placed -> ready), then confirm it into a real Order.

// DraftOrderResponse is what create, retrieve, update and delete draft order return.
// Object is "draft_order".
type DraftOrderResponse struct {
	BaseResponse
	DraftOrder
}

// DraftOrder is an order that hasn't been booked or charged yet.
type DraftOrder struct {
	// ID of the draft order (a UUID).
	ID string `json:"id"`
	// OrderID of the real order, empty until the draft is confirmed.
	OrderID string `json:"order_id"`
	// Origin of the shipment.
	Origin ShipmentOrigin `json:"origin"`
	// Destination of the shipment.
	Destination ShipmentDestination `json:"destination"`
	// Courier picked for the draft, empty fields while it's still placed.
	Courier ShipmentCourier `json:"courier"`
	// Delivery timing and distance.
	Delivery Delivery `json:"delivery"`
	// Extra features. Undocumented, left raw.
	Extra []json.RawMessage `json:"extra"`
	// Tags you sent.
	Tags []string `json:"tags"`
	// Metadata you sent, given back untouched.
	Metadata map[string]any `json:"metadata"`
	// Items in the shipment.
	Items []ResponseItem `json:"items"`
	// Currency of Price, usually "IDR".
	Currency string `json:"currency"`
	// TaxLines is undocumented, left raw.
	TaxLines []json.RawMessage `json:"tax_lines"`
	// Price the order will cost once confirmed, in IDR. 0 until a courier is set.
	Price int64 `json:"price"`
	// Status of the draft.
	Status DraftOrderStatus `json:"status"`
	// ReferenceID you sent.
	ReferenceID string `json:"reference_id"`
	// InvoiceID of the Biteship invoice tied to the draft.
	InvoiceID string `json:"invoice_id"`
	// UserID of the Biteship account that owns the draft.
	UserID string `json:"user_id"`
	// CreatedAt timestamp.
	CreatedAt string `json:"created_at"`
	// UpdatedAt timestamp.
	UpdatedAt string `json:"updated_at"`
	// PlacedAt is when the draft entered placed, empty if never.
	PlacedAt string `json:"placed_at"`
	// ReadyAt is when the draft entered ready, empty if never.
	ReadyAt string `json:"ready_at"`
	// ConfirmedAt is when the draft was confirmed, empty if never.
	ConfirmedAt string `json:"confirmed_at"`
	// DeletedAt is when the draft was deleted, empty if never.
	DeletedAt string `json:"deleted_at"`
}

// --- Create ---

// CreateDraftOrderRequest is the body of POST /v1/draft_orders.
// Same shape as CreateOrderRequest, except the courier fields are optional here.
type CreateDraftOrderRequest struct {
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
	// OriginNote helps the courier find the place.
	OriginNote string `json:"origin_note,omitempty"`
	// OriginPostalCode of the pickup point.
	OriginPostalCode int `json:"origin_postal_code,omitempty"`
	// OriginCoordinate of the pickup point. Needed for instant couriers.
	OriginCoordinate *Coordinate `json:"origin_coordinate,omitempty"`
	// OriginAreaID from GET /v1/maps/areas.
	OriginAreaID string `json:"origin_area_id,omitempty"`
	// OriginCollectionMethod is pickup (default) or drop_off.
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
	// DestinationCoordinate of the delivery point. Needed for instant couriers.
	DestinationCoordinate *Coordinate `json:"destination_coordinate,omitempty"`
	// DestinationAreaID from GET /v1/maps/areas.
	DestinationAreaID string `json:"destination_area_id,omitempty"`
	// DestinationCashOnDelivery is the COD amount in IDR, up to IDR 15.000.000 at the time of writing.
	DestinationCashOnDelivery int64 `json:"destination_cash_on_delivery,omitempty"`
	// DestinationCashOnDeliveryType is the COD disbursement window.
	DestinationCashOnDeliveryType CashOnDeliveryType `json:"destination_cash_on_delivery_type,omitempty"`
	// DestinationProofOfDelivery asks the courier for a proof of delivery.
	DestinationProofOfDelivery bool `json:"destination_proof_of_delivery,omitempty"`
	// DestinationProofOfDeliveryNote tells the courier what to capture. Required when proof of delivery is on.
	DestinationProofOfDeliveryNote string `json:"destination_proof_of_delivery_note,omitempty"`

	// CourierCompany is the courier code. Optional on a draft, set it before confirming.
	CourierCompany string `json:"courier_company,omitempty"`
	// CourierType is the service code. Optional on a draft, set it before confirming.
	CourierType string `json:"courier_type,omitempty"`
	// CourierInsurance is the value to insure in IDR.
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
	// ReferenceID is your own order id, unique per draft order (see ErrCodeDraftOrderReferenceIDTaken).
	ReferenceID string `json:"reference_id,omitempty"`
	// Tags to filter by later.
	Tags []string `json:"tags,omitempty"`
	// Items being shipped. Required.
	Items []Item `json:"items,omitempty"`
}

// CreateDraftOrder saves a shipment without booking or charging anything (POST /v1/draft_orders).
// With a courier it starts out ready, without one it's placed until you update it.
func (c *Client) CreateDraftOrder(ctx context.Context, req CreateDraftOrderRequest) (*DraftOrderResponse, error) {
	var res DraftOrderResponse
	if err := c.do(ctx, "create draft order", http.MethodPost, "/v1/draft_orders", req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Read ---

// GetDraftOrder retrieves a draft order (GET /v1/draft_orders/:id).
func (c *Client) GetDraftOrder(ctx context.Context, id string) (*DraftOrderResponse, error) {
	const action = "get draft order"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res DraftOrderResponse
	if err := c.do(ctx, action, http.MethodGet, "/v1/draft_orders/"+escaped, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetDraftOrderRatesResponse is the response of GET /v1/draft_orders/:id/rates.
// Same as GetRatesResponse but for the draft's own origin, destination and items.
type GetDraftOrderRatesResponse struct {
	BaseResponse
	// Origin as Biteship resolved it.
	Origin AreaLocation `json:"origin"`
	// Stops for multi-drop shipments. Undocumented, left raw.
	Stops []json.RawMessage `json:"stops"`
	// Destination as Biteship resolved it.
	Destination AreaLocation `json:"destination"`
	// Pricing has one entry per courier service that can take this draft.
	Pricing []CourierPricing `json:"pricing"`
}

// GetDraftOrderRates prices the draft with every courier that can take it
// (GET /v1/draft_orders/:id/rates). Feed the chosen CourierPricing.Company and
// CourierServiceCode back through UpdateDraftOrder.
func (c *Client) GetDraftOrderRates(ctx context.Context, id string) (*GetDraftOrderRatesResponse, error) {
	const action = "get draft order rates"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res GetDraftOrderRatesResponse
	if err := c.do(ctx, action, http.MethodGet, "/v1/draft_orders/"+escaped+"/rates", nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Update ---

// UpdateDraftOrderRequest is the body of POST /v1/draft_orders/:id. Every field is optional,
// only the ones you set get sent. Usually used to set CourierCompany and CourierType.
type UpdateDraftOrderRequest CreateDraftOrderRequest

// UpdateDraftOrder changes the fields set in req and leaves the rest alone
// (POST /v1/draft_orders/:id). Setting the courier moves the draft to ready; moving the
// origin or destination can clear the courier again and drop it back to placed.
func (c *Client) UpdateDraftOrder(ctx context.Context, id string, req UpdateDraftOrderRequest) (*DraftOrderResponse, error) {
	const action = "update draft order"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res DraftOrderResponse
	if err := c.do(ctx, action, http.MethodPost, "/v1/draft_orders/"+escaped, req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// ConfirmDraftOrder turns a ready draft into a real order: this is the call that books the
// courier and charges you (POST /v1/draft_orders/:id/confirm). The ID in the response is
// the new order's id; the draft's own id moves to DraftOrderID.
func (c *Client) ConfirmDraftOrder(ctx context.Context, id string) (*OrderResponse, error) {
	const action = "confirm draft order"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res OrderResponse
	if err := c.do(ctx, action, http.MethodPost, "/v1/draft_orders/"+escaped+"/confirm", nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Delete ---

// DeleteDraftOrder removes a draft for good (DELETE /v1/draft_orders/:id). A confirmed draft
// can't be deleted anymore (ErrCodeDraftOrderAlreadyConfirmed), cancel its order instead.
//
// The docs page shows no response at all. Biteship's Postman collection shows the draft
// coming back with status deleted, so that's what this decodes, and a nil error is what
// really says the draft is gone: the response is empty if Biteship sent no body.
func (c *Client) DeleteDraftOrder(ctx context.Context, id string) (*DraftOrderResponse, error) {
	const action = "delete draft order"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res DraftOrderResponse
	err = c.do(ctx, action, http.MethodDelete, "/v1/draft_orders/"+escaped, nil, &res)
	// with the docs page silent on the body, a 2xx with nothing in it is still a clean delete
	if err != nil && !errors.Is(err, errEmptyBody) {
		return nil, err
	}
	return &res, nil
}
