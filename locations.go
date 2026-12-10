package biteship

import (
	"context"
	"encoding/json"
	"net/http"
)

// A location is a saved address (warehouse, store, frequent customer). Its id can replace
// the origin or destination fields on orders, and RatesTypeOriginSuggestionToClosestDestination
// picks from your saved origins.

// LocationResponse is what create, retrieve and update location return.
type LocationResponse struct {
	BaseResponse
	Location
}

// Location is a saved address. The docs pages only show the first five fields in responses;
// Biteship's Postman collection shows the rest as well.
type Location struct {
	// ID of the location, use it as origin_location_id / destination_location_id on orders.
	ID string `json:"id"`
	// Name of the location.
	Name string `json:"name"`
	// ContactName of the person in charge.
	ContactName string `json:"contact_name"`
	// ContactPhone of the person in charge.
	ContactPhone string `json:"contact_phone"`
	// Address of the location.
	Address string `json:"address"`

	// Everything below is missing from the examples on the docs pages. Biteship's Postman
	// collection shows create and retrieve sending it.

	// Note you gave to help find the place.
	Note string `json:"note,omitempty"`
	// Coordinate of the location, zero when it was saved without one.
	Coordinate Coordinate `json:"coordinate"`
	// PostalCode of the location.
	PostalCode int `json:"postal_code,omitempty"`
	// ConnectedUsers of the location. Always [] in the examples, so it's left raw.
	ConnectedUsers []json.RawMessage `json:"connected_users,omitempty"`
	// Owned isn't explained anywhere: the examples show false right after create and true
	// on retrieve.
	Owned bool `json:"owned,omitempty"`
	// Status of the location, "active" in the examples.
	Status string `json:"status,omitempty"`
	// Stores tied to the location. Always [] in the examples, so it's left raw.
	Stores []json.RawMessage `json:"stores,omitempty"`
	// CreatedAt timestamp.
	CreatedAt string `json:"created_at,omitempty"`
	// UpdatedAt timestamp.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Type says whether you ship from or to this place.
	Type LocationType `json:"type,omitempty"`
}

// --- Create ---

// CreateLocationRequest is the body of POST /v1/locations.
type CreateLocationRequest struct {
	// Name of the location, e.g. "Main Warehouse". Required.
	Name string `json:"name,omitempty"`
	// ContactName of the person in charge there. Required.
	ContactName string `json:"contact_name,omitempty"`
	// ContactPhone of the person in charge. Required.
	ContactPhone string `json:"contact_phone,omitempty"`
	// Address in full, house or building number included. Required.
	Address string `json:"address,omitempty"`
	// Note to help find the place, e.g. "white house, blue gate".
	Note string `json:"note,omitempty"`
	// PostalCode of the location. Required. The docs say string but their example sends a
	// number; int matches the rest of the API.
	PostalCode int `json:"postal_code,omitempty"`
	// Latitude of the location. Required.
	Latitude float64 `json:"latitude,omitempty"`
	// Longitude of the location. Required.
	Longitude float64 `json:"longitude,omitempty"`
	// Type says whether you ship from or to this place. Required.
	Type LocationType `json:"type,omitempty"`
}

// CreateLocation saves an address for later use (POST /v1/locations). Your plan caps how
// many origin locations an account can hold.
func (c *Client) CreateLocation(ctx context.Context, req CreateLocationRequest) (*LocationResponse, error) {
	var res LocationResponse
	if err := c.do(ctx, "create location", http.MethodPost, "/v1/locations", req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Read ---

// GetLocation retrieves a saved location (GET /v1/locations/:id).
func (c *Client) GetLocation(ctx context.Context, id string) (*LocationResponse, error) {
	const action = "get location"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res LocationResponse
	if err := c.do(ctx, action, http.MethodGet, "/v1/locations/"+escaped, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Update ---

// UpdateLocationRequest is the body of POST /v1/locations/:id. Every field is optional,
// only the ones you set get sent.
type UpdateLocationRequest CreateLocationRequest

// UpdateLocation changes the fields set in req and leaves the rest alone (POST /v1/locations/:id).
//
// Don't count on getting the location back: the docs page shows it in the response, the
// Postman collection shows only a message ("Location detail has been updated"). Call
// GetLocation when you need the saved state.
func (c *Client) UpdateLocation(ctx context.Context, id string, req UpdateLocationRequest) (*LocationResponse, error) {
	const action = "update location"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res LocationResponse
	if err := c.do(ctx, action, http.MethodPost, "/v1/locations/"+escaped, req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Delete ---

// DeleteLocationResponse is the response of DELETE /v1/locations/:id.
type DeleteLocationResponse struct {
	BaseResponse
	// ID of the location that was removed. The docs page sends it, the Postman collection
	// doesn't, so it can be empty.
	ID string `json:"id,omitempty"`
}

// DeleteLocation removes a saved location (DELETE /v1/locations/:id).
func (c *Client) DeleteLocation(ctx context.Context, id string) (*DeleteLocationResponse, error) {
	const action = "delete location"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res DeleteLocationResponse
	if err := c.do(ctx, action, http.MethodDelete, "/v1/locations/"+escaped, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
