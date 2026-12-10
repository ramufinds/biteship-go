package biteship

import (
	"context"
	"net/http"
	"testing"
)

func TestSearchAreas(t *testing.T) {
	tests := []struct {
		name      string
		params    SearchAreasParams
		wantQuery string
		status    int
		body      string
		wantCode  ErrorCode
		wantMsg   string
	}{
		{
			name:      "success",
			params:    SearchAreasParams{Countries: "ID", Input: "Jakarta Selatan", Type: MapsSearchTypeSingle},
			wantQuery: "countries=ID&input=Jakarta+Selatan&type=single",
			status:    http.StatusOK,
			body:      fixture(t, "maps_search_areas"),
		},
		{
			name:      "empty params are left out",
			params:    SearchAreasParams{Input: "Pesanggrahan"},
			wantQuery: "input=Pesanggrahan",
			status:    http.StatusOK,
			body:      fixture(t, "maps_search_areas"),
		},
		{
			name:      "quota reached",
			params:    SearchAreasParams{Countries: "ID", Input: "Jakarta Selatan", Type: MapsSearchTypeSingle},
			wantQuery: "countries=ID&input=Jakarta+Selatan&type=single",
			status:    http.StatusUnprocessableEntity,
			body:      `{"success": false, "code": 42200000, "error": "You have reached your monthly Maps API limit."}`,
			wantCode:  ErrCodePlanMonthlyLimitReached,
			wantMsg:   "You have reached your monthly Maps API limit.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodGet,
				path:    "/v1/maps/areas",
				query:   tt.wantQuery,
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.SearchAreas(context.Background(), tt.params)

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
			if !res.Success {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			if len(res.Areas) != 3 {
				t.Fatalf("len(areas) = %d, want 3", len(res.Areas))
			}
			want := Area{
				ID:                               "IDNP6IDNC148IDND843IDZ12250",
				Name:                             "Pesanggrahan, Jakarta Selatan, DKI Jakarta. 12250",
				CountryName:                      "Indonesia",
				CountryCode:                      "ID",
				AdministrativeDivisionLevel1Name: "DKI Jakarta",
				AdministrativeDivisionLevel1Type: "province",
				AdministrativeDivisionLevel2Name: "Jakarta Selatan",
				AdministrativeDivisionLevel2Type: "city",
				AdministrativeDivisionLevel3Name: "Pesanggrahan",
				AdministrativeDivisionLevel3Type: "district",
				PostalCode:                       12250,
			}
			if res.Areas[0] != want {
				t.Errorf("areas[0] = %+v\nwant %+v", res.Areas[0], want)
			}
			if res.Areas[2].PostalCode != 12270 {
				t.Errorf("areas[2] = %+v", res.Areas[2])
			}
		})
	}
}
