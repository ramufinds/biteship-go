package biteship

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"testing"
)

const testLocationID = "61d565c69a3211036a05f3f8"

// the locations pages document no error at all, so every error case here uses the generic
// shape from the Errors page
const locationErrorBody = `{"success": false, "error": "Required parameter is missing"}`

func TestCreateLocation(t *testing.T) {
	req := CreateLocationRequest{
		Name:         "Apotik Gambir",
		ContactName:  "Ahmad",
		ContactPhone: "08123456789",
		Address:      "Jl. Gambir Selatan no 5. Blok F 92. Jakarta Pusat.",
		Note:         "Dekat tulisan warung Bu Indah",
		PostalCode:   10110,
		Latitude:     -6.232123121,
		Longitude:    102.22189911,
		Type:         LocationTypeOrigin,
	}

	tests := []struct {
		name    string
		status  int
		body    string
		wantMsg string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "locations_create")},
		{name: "biteship error", status: http.StatusBadRequest, body: locationErrorBody, wantMsg: "Required parameter is missing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/locations",
				reqBody: fixture(t, "locations_create_request"),
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.CreateLocation(context.Background(), req)

			if tt.status != http.StatusOK {
				wantError(t, err, tt.status, 0, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			// the docs really do send "Apotik" and get "Apotek" back
			want := LocationResponse{
				BaseResponse: BaseResponse{Success: true},
				Location: Location{
					ID:           testLocationID,
					Name:         "Apotek Gambir",
					ContactName:  "Ahmad",
					ContactPhone: "08123456789",
					Address:      "Jl. Gambir Selatan no 5. Blok F 92. Jakarta Pusat.",
				},
			}
			if !reflect.DeepEqual(*res, want) {
				t.Errorf("res = %+v\nwant %+v", *res, want)
			}
		})
	}
}

func TestGetLocation(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantMsg string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "locations_get")},
		{name: "biteship error", status: http.StatusNotFound, body: locationErrorBody, wantMsg: "Required parameter is missing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/locations/" + testLocationID,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetLocation(context.Background(), testLocationID)

			if tt.status != http.StatusOK {
				wantError(t, err, tt.status, 0, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !res.Success || res.ID != testLocationID || res.Name != "Apotek Gambir" || res.ContactName != "Ahmad" || res.ContactPhone != "08123456789" {
				t.Errorf("res = %+v", *res)
			}
		})
	}
}

// Biteship's Postman collection shows a retrieved location with far more than the five
// fields on the docs page
func TestGetLocationFromPostman(t *testing.T) {
	const id = "5f0000000000000000000002"
	c := newTestClient(t, exchange{
		method:  http.MethodGet,
		path:    "/v1/locations/" + id,
		status:  http.StatusOK,
		resBody: fixture(t, "postman_locations_get"),
	})

	res, err := c.GetLocation(context.Background(), id)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	want := LocationResponse{
		BaseResponse: BaseResponse{Success: true, Message: "Success"},
		Location: Location{
			ID:             id,
			Name:           "Apotik Gambir",
			ContactName:    "Ahmad",
			ContactPhone:   "08123456789",
			Address:        "Jl. Gambir Selatan no 5. Blok F 92. Jakarta Pusat.",
			Note:           "Dekat tulisan warung Bu Indah",
			Coordinate:     Coordinate{Latitude: -6.232123121, Longitude: 102.22189911},
			PostalCode:     10110,
			ConnectedUsers: []json.RawMessage{},
			Owned:          true,
			Status:         "active",
			Stores:         []json.RawMessage{},
			CreatedAt:      "2026-11-08T14:34:31.058Z",
			UpdatedAt:      "2026-11-08T14:34:31.058Z",
			Type:           LocationTypeOrigin,
		},
	}
	if !reflect.DeepEqual(*res, want) {
		t.Errorf("res = %+v\nwant %+v", *res, want)
	}
}

func TestUpdateLocation(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantMsg string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "locations_update")},
		{name: "biteship error", status: http.StatusBadRequest, body: locationErrorBody, wantMsg: "Required parameter is missing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method: http.MethodPost,
				path:   "/v1/locations/" + testLocationID,
				// one field set, one field sent
				reqBody: `{"name": "Apotik Monas"}`,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.UpdateLocation(context.Background(), testLocationID, UpdateLocationRequest{Name: "Apotik Monas"})

			if tt.status != http.StatusOK {
				wantError(t, err, tt.status, 0, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !res.Success || res.ID != testLocationID || res.Name != "Apotek Monas" {
				t.Errorf("res = %+v", *res)
			}
		})
	}
}

// the docs page shows update answering with the location, the Postman collection with a
// message only: that one mustn't fail, it just leaves the location empty
func TestUpdateLocationMessageOnly(t *testing.T) {
	c := newTestClient(t, exchange{
		method:  http.MethodPost,
		path:    "/v1/locations/" + testLocationID,
		reqBody: `{"name": "Apotik Monas"}`,
		status:  http.StatusOK,
		resBody: fixture(t, "postman_locations_update"),
	})

	res, err := c.UpdateLocation(context.Background(), testLocationID, UpdateLocationRequest{Name: "Apotik Monas"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if !res.Success || res.Message != "Location detail has been updated" || res.ID != "" || res.Name != "" {
		t.Errorf("res = %+v", *res)
	}
}

func TestDeleteLocation(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantMsg string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "locations_delete")},
		{name: "biteship error", status: http.StatusNotFound, body: locationErrorBody, wantMsg: "Required parameter is missing"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodDelete,
				path:    "/v1/locations/" + testLocationID,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.DeleteLocation(context.Background(), testLocationID)

			if tt.status != http.StatusOK {
				wantError(t, err, tt.status, 0, tt.wantMsg)
				if res != nil {
					t.Errorf("res = %+v, want nil", res)
				}
				return
			}

			if err != nil {
				t.Fatalf("err = %v", err)
			}
			want := DeleteLocationResponse{
				BaseResponse: BaseResponse{Success: true, Message: "Location successfully been removed"},
				ID:           testLocationID,
			}
			if !reflect.DeepEqual(*res, want) {
				t.Errorf("res = %+v\nwant %+v", *res, want)
			}
		})
	}
}
