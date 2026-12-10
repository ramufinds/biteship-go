package biteship

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

// A shipping label is the ready-to-print PDF for an order. One order at a time comes back
// right away (GetShippingLabel); up to 50 orders in one PDF is a background job you start
// (CreateBulkShippingLabel) and then poll (GetBulkShippingLabel).
//
// The whole API needs the Grow plan or higher, below that every call fails with
// ErrCodePlanFeatureUnavailable.

// ShippingLabelSettings decide what gets printed on a label. Everything is optional: what
// you leave out falls back to your defaults in the Biteship dashboard, and then to
// Biteship's own (10x15cm, standard template, everything shown, receiver name censored).
//
// The switches are pointers because false is a real choice here, not "unset". Use Bool:
//
//	biteship.ShippingLabelSettings{ShippingFeeShown: biteship.Bool(false)}
type ShippingLabelSettings struct {
	// PaperSize of the label.
	PaperSize PaperSize `json:"paper_size,omitempty"`
	// Template of the label, LabelTemplateStandard is the only one for now.
	Template LabelTemplate `json:"template,omitempty"`
	// InsuranceShown prints the insurance information.
	InsuranceShown *bool `json:"insurance_shown,omitempty"`
	// InsuranceFeeShown prints the insured amount. Off while InsuranceShown is on, the label
	// just says YES instead of the amount.
	InsuranceFeeShown *bool `json:"insurance_fee_shown,omitempty"`
	// ShippingFeeShown prints the shipping fee.
	ShippingFeeShown *bool `json:"shipping_fee_shown,omitempty"`
	// ItemsShown prints the items section.
	ItemsShown *bool `json:"items_shown,omitempty"`
	// ItemDescriptionShown prints each item's description.
	ItemDescriptionShown *bool `json:"item_description_shown,omitempty"`
	// ItemSKUShown prints each item's SKU.
	ItemSKUShown *bool `json:"item_sku_shown,omitempty"`
	// OriginPhoneShown prints the sender's phone.
	OriginPhoneShown *bool `json:"origin_phone_shown,omitempty"`
	// OriginAddressShown prints the sender's address.
	OriginAddressShown *bool `json:"origin_address_shown,omitempty"`
	// ReceiverPhoneShown prints the recipient's phone.
	ReceiverPhoneShown *bool `json:"receiver_phone_shown,omitempty"`
	// ReceiverAddressShown prints the recipient's address.
	ReceiverAddressShown *bool `json:"receiver_address_shown,omitempty"`
	// CensorReceiverName masks part of the recipient's name.
	CensorReceiverName *bool `json:"censor_receiver_name,omitempty"`
}

// query spells the settings out as query params, which is how the single label endpoint
// takes them. Only what was set goes in.
func (s ShippingLabelSettings) query() url.Values {
	query := url.Values{}
	if s.PaperSize != "" {
		query.Set("paper_size", string(s.PaperSize))
	}
	if s.Template != "" {
		query.Set("template", string(s.Template))
	}

	switches := []struct {
		name  string
		value *bool
	}{
		{"insurance_shown", s.InsuranceShown},
		{"insurance_fee_shown", s.InsuranceFeeShown},
		{"shipping_fee_shown", s.ShippingFeeShown},
		{"items_shown", s.ItemsShown},
		{"item_description_shown", s.ItemDescriptionShown},
		{"item_sku_shown", s.ItemSKUShown},
		{"origin_phone_shown", s.OriginPhoneShown},
		{"origin_address_shown", s.OriginAddressShown},
		{"receiver_phone_shown", s.ReceiverPhoneShown},
		{"receiver_address_shown", s.ReceiverAddressShown},
		{"censor_receiver_name", s.CensorReceiverName},
	}
	for _, sw := range switches {
		if sw.value != nil {
			query.Set(sw.name, strconv.FormatBool(*sw.value))
		}
	}
	return query
}

// AppliedShippingLabelSettings are the settings a label was really made with, after Biteship
// filled in every default. Same fields as ShippingLabelSettings, as plain values since
// nothing is unset anymore.
type AppliedShippingLabelSettings struct {
	// PaperSize of the label.
	PaperSize PaperSize `json:"paper_size"`
	// Template of the label.
	Template LabelTemplate `json:"template"`
	// InsuranceShown is true when the insurance information is printed.
	InsuranceShown bool `json:"insurance_shown"`
	// InsuranceFeeShown is true when the insured amount is printed.
	InsuranceFeeShown bool `json:"insurance_fee_shown"`
	// ShippingFeeShown is true when the shipping fee is printed.
	ShippingFeeShown bool `json:"shipping_fee_shown"`
	// ItemsShown is true when the items section is printed.
	ItemsShown bool `json:"items_shown"`
	// ItemDescriptionShown is true when item descriptions are printed.
	ItemDescriptionShown bool `json:"item_description_shown"`
	// ItemSKUShown is true when item SKUs are printed.
	ItemSKUShown bool `json:"item_sku_shown"`
	// OriginPhoneShown is true when the sender's phone is printed.
	OriginPhoneShown bool `json:"origin_phone_shown"`
	// OriginAddressShown is true when the sender's address is printed.
	OriginAddressShown bool `json:"origin_address_shown"`
	// ReceiverPhoneShown is true when the recipient's phone is printed.
	ReceiverPhoneShown bool `json:"receiver_phone_shown"`
	// ReceiverAddressShown is true when the recipient's address is printed.
	ReceiverAddressShown bool `json:"receiver_address_shown"`
	// CensorReceiverName is true when the recipient's name is masked.
	CensorReceiverName bool `json:"censor_receiver_name"`
}

// ShippingLabel is the label of one order. It's a snapshot of the order from when the label
// was first generated: asking again with the same settings gives the same file back.
type ShippingLabel struct {
	// ID of the label.
	ID string `json:"id"`
	// UserID of the Biteship account that owns the label.
	UserID string `json:"user_id"`
	// OrderID of the order on the label.
	OrderID string `json:"order_id"`
	// OrganizationID of the Biteship organization that owns the label.
	OrganizationID string `json:"organization_id"`
	AppliedShippingLabelSettings
	// FileURL is where to download the PDF.
	FileURL string `json:"file_url"`
	// CreatedAt timestamp.
	CreatedAt string `json:"created_at"`
	// UpdatedAt timestamp.
	UpdatedAt string `json:"updated_at"`
}

// BulkShippingLabelResponse is what creating and retrieving a bulk label return.
type BulkShippingLabelResponse struct {
	BaseResponse
	// BulkLabel is the job, and the file once it's done.
	BulkLabel BulkShippingLabel `json:"bulk_label"`
}

// BulkShippingLabel is a background job that puts the labels of several orders into one PDF.
type BulkShippingLabel struct {
	// ID of the job, use it with GetBulkShippingLabel.
	ID string `json:"id"`
	// UserID of the Biteship account that owns the job.
	UserID string `json:"user_id"`
	// OrganizationID of the Biteship organization that owns the job.
	OrganizationID string `json:"organization_id"`
	// Status of the job.
	Status BulkShippingLabelStatus `json:"status"`
	// OrderIDs as Biteship took them: duplicates removed and sorted. The pages of the PDF
	// follow this order, not the one you sent.
	OrderIDs []string `json:"order_ids"`
	// Settings every label in the file is made with.
	Settings AppliedShippingLabelSettings `json:"settings"`
	// FileURL is where to download the combined PDF. Empty until the job is completed.
	FileURL string `json:"file_url"`
	// ErrorMessage names the orders that couldn't be generated, and why. A completed job
	// can still have one: it only needs a single label to work out.
	ErrorMessage string `json:"error_message"`
	// ProcessedCount is how many labels are generated so far.
	ProcessedCount int `json:"processed_count"`
	// OrderCount is how many orders the job covers.
	OrderCount int `json:"order_count"`
	// CreatedAt timestamp.
	CreatedAt string `json:"created_at"`
	// UpdatedAt timestamp.
	UpdatedAt string `json:"updated_at"`
}

// --- Create ---

// CreateBulkShippingLabelRequest is the body of POST /v1/bulk_shipping_labels.
type CreateBulkShippingLabelRequest struct {
	// OrderIDs of the orders to print, 1 to 50 at the time of writing. Required. An id that
	// doesn't exist or isn't yours doesn't fail the request: that order is skipped and
	// named in BulkShippingLabel.ErrorMessage.
	OrderIDs []string `json:"order_ids,omitempty"`
	// Settings for every label in the file. Nil uses your dashboard defaults.
	Settings *ShippingLabelSettings `json:"settings,omitempty"`
}

// CreateBulkShippingLabel starts a job that combines the labels of several orders into one
// PDF (POST /v1/bulk_shipping_labels). It returns right away, normally with a pending job;
// poll GetBulkShippingLabel for the file. Asking again for the same orders with the same
// settings doesn't start a second job, you get the existing one back in whatever status
// it has reached. Live orders only.
func (c *Client) CreateBulkShippingLabel(ctx context.Context, req CreateBulkShippingLabelRequest) (*BulkShippingLabelResponse, error) {
	var res BulkShippingLabelResponse
	if err := c.do(ctx, "create bulk shipping label", http.MethodPost, "/v1/bulk_shipping_labels", req, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// --- Read ---

// GetShippingLabelParams are the query params of GET /v1/orders/:order_id/shipping_labels:
// the label settings, all optional.
type GetShippingLabelParams ShippingLabelSettings

// GetShippingLabelResponse is the response of GET /v1/orders/:order_id/shipping_labels.
// Message is "Shipping label created successfully" the first time and "Shipping label
// retrieved successfully" after that; both are a success.
type GetShippingLabelResponse struct {
	BaseResponse
	// ShippingLabel is the label, FileURL included.
	ShippingLabel ShippingLabel `json:"shipping_label"`
}

// GetShippingLabel returns the label PDF of one order (GET /v1/orders/:order_id/shipping_labels).
// The first call for an order generates the file, so it can answer with
// ErrCodeTemporarilyUnavailable while that's still running: try again shortly. Biteship
// allows 20 calls per 10 seconds here (ErrCodeRateLimited).
func (c *Client) GetShippingLabel(ctx context.Context, orderID string, params GetShippingLabelParams) (*GetShippingLabelResponse, error) {
	const action = "get shipping label"
	escaped, err := pathID(action, orderID)
	if err != nil {
		return nil, err
	}

	path := withQuery("/v1/orders/"+escaped+"/shipping_labels", ShippingLabelSettings(params).query())
	var res GetShippingLabelResponse
	if err := c.do(ctx, action, http.MethodGet, path, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// GetBulkShippingLabel returns where a bulk label job stands, and the PDF once it's
// completed (GET /v1/bulk_shipping_labels/:bulk_label_id). Poll it every few seconds until
// Status is completed or failed.
func (c *Client) GetBulkShippingLabel(ctx context.Context, id string) (*BulkShippingLabelResponse, error) {
	const action = "get bulk shipping label"
	escaped, err := pathID(action, id)
	if err != nil {
		return nil, err
	}

	var res BulkShippingLabelResponse
	if err := c.do(ctx, action, http.MethodGet, "/v1/bulk_shipping_labels/"+escaped, nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
