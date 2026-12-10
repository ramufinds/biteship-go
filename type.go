package biteship

import (
	"encoding/json"
	"net/http"
	"time"
)

// Client is safe to share across goroutines. Its fields are set once in NewRESTClient
// and only read afterwards, which is why they're unexported.
type Client struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

// ClientOptions tunes a Client. Every field is optional, the zero value works.
type ClientOptions struct {
	// HTTPClient to send requests with. Nil falls back to DefaultHTTPClient.
	HTTPClient *http.Client
	// BaseURL overrides where requests go. Empty falls back to BaseURL.
	// Sandbox and production share the same URL (the API key picks the mode), so this
	// is only for pointing at an httptest.Server or a proxy.
	BaseURL string
}

var (
	// DefaultHTTPTimeout is how long DefaultHTTPClient waits for a whole request, response
	// body included.
	DefaultHTTPTimeout = 80 * time.Second

	// DefaultHTTPClient is what a Client sends with when ClientOptions.HTTPClient is nil.
	DefaultHTTPClient = &http.Client{Timeout: DefaultHTTPTimeout}
)

// A few conventions used across every type in this package:
//   - Money is int64 in IDR. Biteship never sends fractions of a rupiah.
//   - Weight is in grams, dimensions in cm, both float64 because nothing stops a 0.5 cm box.
//   - Request fields all carry omitempty so a zero value never reaches Biteship as "0" or "".
//     Required ones are marked in their comment; Biteship validates them and answers with
//     a specific ErrorCode when they're missing.
//   - Datetimes in responses are strings on purpose. Biteship mixes formats
//     ("2029-09-24T12:00+07:00" has no seconds and isn't RFC 3339), and one bad
//     time.Time would fail decoding the whole response.
//   - Response fields that Biteship marks nullable are plain values, so null decodes to
//     the zero value. Pointers are only used where "missing" and "zero" mean different things.

// Bool returns a pointer to v, for the few optional request fields where false has to be
// told apart from "not set" (see ShippingLabelSettings).
func Bool(v bool) *bool {
	return &v
}

// BaseResponse is the envelope Biteship puts on every successful response.
// Embed it in each response type.
type BaseResponse struct {
	// Success is true when the call went through. Failed calls come back as *Error instead.
	Success bool `json:"success"`
	// Message is a short human readable status, e.g. "Order successfully created".
	Message string `json:"message,omitempty"`
	// Object names what the response holds: "order", "tracking", "courier_pricing", ...
	Object string `json:"object,omitempty"`
	// Code is Biteship's internal success code (e.g. 20111002). Not all endpoints send it.
	Code int `json:"code,omitempty"`
}

// Coordinate is a latitude/longitude pair. Instant couriers (gojek, grab, ...) need it on
// both origin and destination.
type Coordinate struct {
	// Latitude in decimal degrees, e.g. -6.2253114.
	Latitude float64 `json:"latitude"`
	// Longitude in decimal degrees, e.g. 106.7993735.
	Longitude float64 `json:"longitude"`
}

// Item is one line of goods you're shipping. Used by rates, orders and draft orders.
type Item struct {
	// Name of the item. Required.
	Name string `json:"name,omitempty"`
	// Description of the item.
	Description string `json:"description,omitempty"`
	// Category of the item. Biteship defaults to ItemCategoryOthers.
	Category ItemCategory `json:"category,omitempty"`
	// SKU is your own stock keeping unit.
	SKU string `json:"sku,omitempty"`
	// Value of one unit in IDR. Required. J&T Cargo needs it for its mandatory insurance.
	Value int64 `json:"value,omitempty"`
	// Quantity of this item. Required.
	Quantity int `json:"quantity,omitempty"`
	// Weight of one unit in grams. Required.
	Weight float64 `json:"weight,omitempty"`
	// Height in cm.
	Height float64 `json:"height,omitempty"`
	// Length in cm.
	Length float64 `json:"length,omitempty"`
	// Width in cm.
	Width float64 `json:"width,omitempty"`
}

// ResponseItem is an Item as Biteship echoes it back on orders and draft orders.
type ResponseItem struct {
	// Name of the item.
	Name string `json:"name"`
	// Description of the item.
	Description string `json:"description"`
	// Category of the item. Not every endpoint echoes it: the order from a confirmed draft
	// and a deleted draft do.
	Category ItemCategory `json:"category,omitempty"`
	// SKU you sent, if any.
	SKU string `json:"sku"`
	// Value of one unit in IDR.
	Value int64 `json:"value"`
	// Currency of Value, usually "IDR". Only draft orders send it.
	Currency string `json:"currency,omitempty"`
	// Quantity of this item.
	Quantity int `json:"quantity"`
	// Weight of one unit in grams.
	Weight float64 `json:"weight"`
	// Height in cm.
	Height float64 `json:"height"`
	// Length in cm.
	Length float64 `json:"length"`
	// Width in cm.
	Width float64 `json:"width"`
}

// AreaLocation is a fully resolved place, as returned by rates and draft order rates.
// Level 1 to 4 are province, city, district and subdistrict in Indonesia.
type AreaLocation struct {
	// LocationID is set when the place came from one of your saved locations.
	LocationID string `json:"location_id"`
	// Latitude in decimal degrees, 0 when Biteship didn't resolve one.
	Latitude float64 `json:"latitude"`
	// Longitude in decimal degrees, 0 when Biteship didn't resolve one.
	Longitude float64 `json:"longitude"`
	// PostalCode of the place.
	PostalCode int `json:"postal_code"`
	// CountryName, e.g. "Indonesia".
	CountryName string `json:"country_name"`
	// CountryCode in ISO 3166-1 alpha-2, e.g. "ID".
	CountryCode string `json:"country_code"`
	// AdministrativeDivisionLevel1Name is the province, e.g. "DKI Jakarta".
	AdministrativeDivisionLevel1Name string `json:"administrative_division_level_1_name"`
	// AdministrativeDivisionLevel1Type, e.g. "province".
	AdministrativeDivisionLevel1Type string `json:"administrative_division_level_1_type"`
	// AdministrativeDivisionLevel2Name is the city or regency, e.g. "Jakarta Selatan".
	AdministrativeDivisionLevel2Name string `json:"administrative_division_level_2_name"`
	// AdministrativeDivisionLevel2Type, e.g. "city".
	AdministrativeDivisionLevel2Type string `json:"administrative_division_level_2_type"`
	// AdministrativeDivisionLevel3Name is the district (kecamatan).
	AdministrativeDivisionLevel3Name string `json:"administrative_division_level_3_name"`
	// AdministrativeDivisionLevel3Type, e.g. "district".
	AdministrativeDivisionLevel3Type string `json:"administrative_division_level_3_type"`
	// AdministrativeDivisionLevel4Name is the subdistrict (kelurahan).
	AdministrativeDivisionLevel4Name string `json:"administrative_division_level_4_name"`
	// AdministrativeDivisionLevel4Type, e.g. "subdistrict".
	AdministrativeDivisionLevel4Type string `json:"administrative_division_level_4_type"`
	// Address is the full address, when Biteship has one.
	Address string `json:"address"`
}

// Shipper is who the package is sent on behalf of (shows up on the label).
type Shipper struct {
	// Name of the shipper.
	Name string `json:"name"`
	// Email of the shipper.
	Email string `json:"email"`
	// Phone of the shipper.
	Phone string `json:"phone"`
	// Organization is the shipper's company or store name.
	Organization string `json:"organization"`
}

// Insurance is the courier insurance attached to a shipment.
type Insurance struct {
	// Amount is the insured value.
	Amount int64 `json:"amount"`
	// AmountCurrency, usually "IDR".
	AmountCurrency string `json:"amount_currency"`
	// Fee charged for the insurance.
	Fee int64 `json:"fee"`
	// FeeCurrency, usually "IDR".
	FeeCurrency string `json:"fee_currency"`
	// Note from Biteship about the insurance.
	Note string `json:"note"`
}

// ProofOfDelivery is the photo/signature proof the courier collects at the destination.
type ProofOfDelivery struct {
	// Use is true when proof of delivery was requested.
	Use bool `json:"use"`
	// Fee charged for it, in IDR.
	Fee int64 `json:"fee"`
	// FeeCurrency, usually "IDR". Only retrieving a draft order sends it.
	FeeCurrency string `json:"fee_currency,omitempty"`
	// Note you gave the courier about what to capture.
	Note string `json:"note"`
	// Link to the proof once the package is delivered.
	Link string `json:"link"`
}

// CashOnDelivery is the COD setup of a shipment.
type CashOnDelivery struct {
	// ID of the COD record. Orders only.
	ID string `json:"id,omitempty"`
	// PaymentMethod used for COD, e.g. "cash". Sent on draft orders; the Postman collection
	// shows it on every order too.
	PaymentMethod string `json:"payment_method,omitempty"`
	// Amount the courier collects from the receiver, in IDR.
	Amount int64 `json:"amount"`
	// AmountCurrency, usually "IDR". Biteship spells the key two ways, see UnmarshalJSON.
	AmountCurrency string `json:"amount_currency"`
	// Fee Biteship charges for COD, in IDR. Orders only.
	Fee int64 `json:"fee,omitempty"`
	// FeeCurrency, usually "IDR". Orders only. Spelled two ways like AmountCurrency.
	FeeCurrency string `json:"fee_currency,omitempty"`
	// Note about the COD.
	Note string `json:"note"`
	// Type is the disbursement window.
	Type CashOnDeliveryType `json:"type"`
	// Status of the COD, e.g. "pending" once COD is in use. Orders only.
	Status string `json:"status,omitempty"`
	// PaymentStatus of the COD, e.g. "pending". Orders only.
	PaymentStatus string `json:"payment_status,omitempty"`
}

// UnmarshalJSON decodes a COD block whichever way its currency keys are spelled. The docs
// pages write amount_currency and fee_currency; Biteship's Postman collection shows orders
// answering with amountCurrency and feeCurrency, next to snake_case keys everywhere else.
func (c *CashOnDelivery) UnmarshalJSON(data []byte) error {
	// same fields, none of the methods, so this doesn't call itself
	type plain CashOnDelivery
	if err := json.Unmarshal(data, (*plain)(c)); err != nil {
		return err
	}

	var camel struct {
		AmountCurrency string `json:"amountCurrency"`
		FeeCurrency    string `json:"feeCurrency"`
	}
	// the block already decoded fine a moment ago, there's no new error to find
	_ = json.Unmarshal(data, &camel)
	if c.AmountCurrency == "" {
		c.AmountCurrency = camel.AmountCurrency
	}
	if c.FeeCurrency == "" {
		c.FeeCurrency = camel.FeeCurrency
	}
	return nil
}

// Delivery describes when and how far the shipment goes.
type Delivery struct {
	// Datetime of the (scheduled) pickup. Orders send "2029-09-24T12:00+07:00", draft orders
	// "2024-09-19T03:40:22.810Z", which is why it's kept as a string (see the note at the
	// top of this file).
	Datetime string `json:"datetime"`
	// Note about the delivery.
	Note string `json:"note"`
	// Type is now or scheduled.
	Type DeliveryType `json:"type"`
	// Distance between origin and destination. Only instant couriers fill it.
	Distance float64 `json:"distance"`
	// DistanceUnit of Distance, e.g. "kilometer".
	DistanceUnit string `json:"distance_unit"`
}

// TrackingHistory is one event in a shipment's journey.
type TrackingHistory struct {
	// Note is the courier's description of the event.
	Note string `json:"note"`
	// ServiceType of the shipment at that point, may be empty.
	ServiceType string `json:"service_type"`
	// UpdatedAt is when the event happened, e.g. "2021-03-16T18:17:00+07:00".
	UpdatedAt string `json:"updated_at"`
	// Status at that point in time.
	Status OrderStatus `json:"status"`
}
