package biteship

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

const testBulkLabelID = "69ae6df7b49b9700925c2229"

// every default as the docs list them, which is also what all three examples answer with
var docsLabelSettings = AppliedShippingLabelSettings{
	PaperSize:            PaperSize10x15cm,
	Template:             LabelTemplateStandard,
	InsuranceShown:       true,
	InsuranceFeeShown:    true,
	ShippingFeeShown:     true,
	ItemsShown:           true,
	ItemDescriptionShown: true,
	ItemSKUShown:         true,
	OriginPhoneShown:     true,
	OriginAddressShown:   true,
	ReceiverPhoneShown:   true,
	ReceiverAddressShown: true,
	CensorReceiverName:   true,
}

func TestCreateBulkShippingLabel(t *testing.T) {
	orderIDs := []string{"69946bae0b2c6f002659f21a", "69946bae0b2c6f002659f21b", "69946bae0b2c6f002659f21c"}

	// the body of the docs' curl example, with the order ids its response goes on to show
	req := CreateBulkShippingLabelRequest{
		OrderIDs: orderIDs,
		Settings: &ShippingLabelSettings{
			PaperSize:          PaperSize10x15cm,
			ItemsShown:         Bool(true),
			CensorReceiverName: Bool(true),
		},
	}
	const wantBody = `{
		"order_ids": ["69946bae0b2c6f002659f21a", "69946bae0b2c6f002659f21b", "69946bae0b2c6f002659f21c"],
		"settings": {
			"paper_size": "10x15cm",
			"items_shown": true,
			"censor_receiver_name": true
		}
	}`

	tests := []struct {
		name       string
		status     int
		body       string
		wantErr    bool
		wantCode   ErrorCode
		wantMsg    string
		wantStatus BulkShippingLabelStatus
		wantURL    string
	}{
		{name: "job accepted", status: http.StatusAccepted, body: fixture(t, "bulk_shipping_labels_create"), wantStatus: BulkShippingLabelStatusPending},
		// same orders and settings as a job that exists: a 200 with that job, here one that's done
		{name: "job already exists", status: http.StatusOK, body: fixture(t, "bulk_shipping_labels_get"), wantStatus: BulkShippingLabelStatusCompleted, wantURL: "<<FILE_URL>>"},
		{
			name:     "invalid body",
			status:   http.StatusBadRequest,
			body:     `{"success": false, "code": 40000000, "error": "Invalid request body", "details": [{"field": "order_ids", "message": "must contain 1 to 50 items"}]}`,
			wantErr:  true,
			wantCode: ErrCodeInvalidRequest,
			wantMsg:  "Invalid request body",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/bulk_shipping_labels",
				reqBody: wantBody,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.CreateBulkShippingLabel(context.Background(), req)

			if tt.wantErr {
				wantError(t, err, tt.status, tt.wantCode, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				// the docs say details lists the invalid fields but not in what shape, so
				// all that's checked is that it survives for the caller to read
				var apiErr *Error
				errors.As(err, &apiErr)
				if !json.Valid(apiErr.Details) || len(apiErr.Details) == 0 {
					t.Errorf("details = %s", apiErr.Details)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !res.Success {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			job := res.BulkLabel
			if job.ID != testBulkLabelID || job.Status != tt.wantStatus || job.FileURL != tt.wantURL || job.ErrorMessage != "" || job.OrderCount != 3 {
				t.Errorf("job = %+v", job)
			}
			if !reflect.DeepEqual(job.OrderIDs, orderIDs) {
				t.Errorf("order ids = %v", job.OrderIDs)
			}
			if job.Settings != docsLabelSettings {
				t.Errorf("settings = %+v", job.Settings)
			}
		})
	}
}

func TestCreateBulkShippingLabelWithoutSettings(t *testing.T) {
	c := newTestClient(t, exchange{
		method: http.MethodPost,
		path:   "/v1/bulk_shipping_labels",
		// no "settings" key at all, so the dashboard defaults apply
		reqBody: `{"order_ids": ["69946bae0b2c6f002659f21a"]}`,
		status:  http.StatusAccepted,
		resBody: fixture(t, "bulk_shipping_labels_create"),
	})

	if _, err := c.CreateBulkShippingLabel(context.Background(), CreateBulkShippingLabelRequest{OrderIDs: []string{"69946bae0b2c6f002659f21a"}}); err != nil {
		t.Fatalf("err = %v", err)
	}
}

func TestGetShippingLabel(t *testing.T) {
	const orderID = "69946bae0b2c6f002659f21a"

	tests := []struct {
		name      string
		params    GetShippingLabelParams
		wantQuery string
		status    int
		body      string
		wantCode  ErrorCode
		wantMsg   string
	}{
		{
			// the query of the docs' curl example
			name:      "success",
			params:    GetShippingLabelParams{PaperSize: PaperSize10x15cm, ItemsShown: Bool(true), CensorReceiverName: Bool(true)},
			wantQuery: "censor_receiver_name=true&items_shown=true&paper_size=10x15cm",
			status:    http.StatusOK,
			body:      fixture(t, "shipping_labels_get"),
		},
		{
			name:      "no settings means no query",
			params:    GetShippingLabelParams{},
			wantQuery: "",
			status:    http.StatusOK,
			body:      fixture(t, "shipping_labels_get"),
		},
		{
			// false has to reach Biteship, it isn't the same as leaving the setting out
			name: "every setting, switched off",
			params: GetShippingLabelParams{
				PaperSize:            PaperSizeA4,
				Template:             LabelTemplateStandard,
				InsuranceShown:       Bool(false),
				InsuranceFeeShown:    Bool(false),
				ShippingFeeShown:     Bool(false),
				ItemsShown:           Bool(false),
				ItemDescriptionShown: Bool(false),
				ItemSKUShown:         Bool(false),
				OriginPhoneShown:     Bool(false),
				OriginAddressShown:   Bool(false),
				ReceiverPhoneShown:   Bool(false),
				ReceiverAddressShown: Bool(false),
				CensorReceiverName:   Bool(false),
			},
			wantQuery: "censor_receiver_name=false&insurance_fee_shown=false&insurance_shown=false&item_description_shown=false&item_sku_shown=false&items_shown=false&origin_address_shown=false&origin_phone_shown=false&paper_size=a4&receiver_address_shown=false&receiver_phone_shown=false&shipping_fee_shown=false&template=standard",
			status:    http.StatusOK,
			body:      fixture(t, "shipping_labels_get"),
		},
		{
			name:     "still being generated",
			status:   http.StatusServiceUnavailable,
			body:     `{"success": false, "code": 50300000, "error": "Shipping label is being generated"}`,
			wantCode: ErrCodeTemporarilyUnavailable,
			wantMsg:  "Shipping label is being generated",
		},
		{
			name:     "rate limited",
			status:   http.StatusTooManyRequests,
			body:     `{"success": false, "code": 42900000, "error": "Rate limit exceeded"}`,
			wantCode: ErrCodeRateLimited,
			wantMsg:  "Rate limit exceeded",
		},
		{
			name:     "not on this plan",
			status:   http.StatusUnprocessableEntity,
			body:     `{"success": false, "code": 42200002, "error": "This feature is not available on your current subscription plan. Please upgrade to continue.", "feature_key": "order.features.is_eligible_for_shipping_label_api", "required_tier": "grow"}`,
			wantCode: ErrCodePlanFeatureUnavailable,
			wantMsg:  "This feature is not available on your current subscription plan. Please upgrade to continue.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/orders/" + orderID + "/shipping_labels",
				query:   tt.wantQuery,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetShippingLabel(context.Background(), orderID, tt.params)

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
			want := GetShippingLabelResponse{
				BaseResponse: BaseResponse{Success: true, Message: "Shipping label retrieved successfully", Code: 20000000},
				ShippingLabel: ShippingLabel{
					ID:                           "69a8f0c2b49b9700925c1f10",
					UserID:                       "5f9a1c2e8b3d4a0012345678",
					OrderID:                      orderID,
					OrganizationID:               "5f9a1c2e8b3d4a0012345679",
					AppliedShippingLabelSettings: docsLabelSettings,
					// the docs don't show a real url
					FileURL:   "<<FILE_URL>>",
					CreatedAt: "2026-01-01T00:00:00.000Z",
					UpdatedAt: "2026-01-01T00:00:00.000Z",
				},
			}
			if *res != want {
				t.Errorf("res = %+v\nwant %+v", *res, want)
			}
		})
	}
}

func TestGetBulkShippingLabel(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "bulk_shipping_labels_get")},
		{name: "not found", status: http.StatusNotFound, body: `{"success": false, "code": 40400000, "error": "Bulk shipping label not found"}`, wantCode: ErrCodeNotFound, wantMsg: "Bulk shipping label not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/bulk_shipping_labels/" + testBulkLabelID,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetBulkShippingLabel(context.Background(), testBulkLabelID)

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
			if res.BaseResponse != (BaseResponse{Success: true, Message: "Bulk shipping label retrieved successfully", Code: 20000000}) {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			job := res.BulkLabel
			if job.ID != testBulkLabelID || job.UserID != "5f9a1c2e8b3d4a0012345678" || job.OrganizationID != "5f9a1c2e8b3d4a0012345679" {
				t.Errorf("job ids = %+v", job)
			}
			if job.Status != BulkShippingLabelStatusCompleted || job.FileURL != "<<FILE_URL>>" || job.ErrorMessage != "" || job.ProcessedCount != 3 || job.OrderCount != 3 {
				t.Errorf("job = %+v", job)
			}
			if job.Settings != docsLabelSettings || job.CreatedAt != "2026-01-01T00:00:00.000Z" {
				t.Errorf("settings = %+v, created at = %q", job.Settings, job.CreatedAt)
			}
		})
	}
}
