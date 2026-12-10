package biteship

import (
	"context"
	"net/http"
	"net/url"
)

// --- Read ---

// SearchAreasParams are the query params of GET /v1/maps/areas.
// Meant for address autocomplete: call it once the user stops typing, not on every key.
// The url tags only document the param names, nothing in the stdlib reads them; build the
// query with url.Values.
type SearchAreasParams struct {
	// Countries limits results to a country code, e.g. "ID".
	Countries string `url:"countries"`
	// Input is the text to search, e.g. "Jakarta Selatan".
	Input string `url:"input"`
	// Type of search, MapsSearchTypeSingle.
	Type MapsSearchType `url:"type"`
}

// SearchAreasResponse is the response of GET /v1/maps/areas.
type SearchAreasResponse struct {
	BaseResponse
	// Areas matching the input, best match first.
	Areas []Area `json:"areas"`
}

// Area is one result of an area search. Its ID goes into the *_area_id fields of rates and orders.
type Area struct {
	// ID of the area, e.g. "IDNP6IDNC148IDND836IDZ12410".
	ID string `json:"id"`
	// Name is the full label, postal code included, e.g. "Lebak Bulus, Cilandak, Jakarta Selatan. DKI Jakarta. 12440".
	Name string `json:"name"`
	// CountryName, e.g. "Indonesia".
	CountryName string `json:"country_name"`
	// CountryCode, e.g. "ID".
	CountryCode string `json:"country_code"`
	// AdministrativeDivisionLevel1Name is the province.
	AdministrativeDivisionLevel1Name string `json:"administrative_division_level_1_name"`
	// AdministrativeDivisionLevel1Type, e.g. "province".
	AdministrativeDivisionLevel1Type string `json:"administrative_division_level_1_type"`
	// AdministrativeDivisionLevel2Name is the city or regency.
	AdministrativeDivisionLevel2Name string `json:"administrative_division_level_2_name"`
	// AdministrativeDivisionLevel2Type, e.g. "city".
	AdministrativeDivisionLevel2Type string `json:"administrative_division_level_2_type"`
	// AdministrativeDivisionLevel3Name is the district (kecamatan).
	AdministrativeDivisionLevel3Name string `json:"administrative_division_level_3_name"`
	// AdministrativeDivisionLevel3Type, e.g. "district".
	AdministrativeDivisionLevel3Type string `json:"administrative_division_level_3_type"`
	// PostalCode of the area.
	PostalCode int `json:"postal_code"`
}

// SearchAreas looks areas up by free text (GET /v1/maps/areas). Params left empty aren't
// sent. Live keys count every call against the monthly Maps quota (ErrCodePlanMonthlyLimitReached).
func (c *Client) SearchAreas(ctx context.Context, params SearchAreasParams) (*SearchAreasResponse, error) {
	query := url.Values{}
	if params.Countries != "" {
		query.Set("countries", params.Countries)
	}
	if params.Input != "" {
		query.Set("input", params.Input)
	}
	if params.Type != "" {
		query.Set("type", string(params.Type))
	}

	var res SearchAreasResponse
	if err := c.do(ctx, "search areas", http.MethodGet, withQuery("/v1/maps/areas", query), nil, &res); err != nil {
		return nil, err
	}
	return &res, nil
}
