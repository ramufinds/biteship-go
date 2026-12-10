package biteship

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

// the item every rates example in the docs ships
func docsShoes(quantity int) []Item {
	return []Item{{
		Name:        "Shoes",
		Description: "Black colored size 45",
		Value:       199000,
		Length:      30,
		Width:       15,
		Height:      20,
		Weight:      200,
		Quantity:    quantity,
	}}
}

// one row per example body on the docs' rates page: each method has to send exactly that
func TestGetRatesRequests(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name    string
		fixture string
		call    func(c *Client) (*GetRatesResponse, error)
	}{
		{
			name:    "by area id",
			fixture: "rates_by_area_id_request",
			call: func(c *Client) (*GetRatesResponse, error) {
				return c.GetRatesByAreaID(ctx, GetRatesByAreaIDRequest{
					OriginAreaID:      "IDNP6IDNC148IDND836IDZ12410",
					DestinationAreaID: "IDNP6IDNC148IDND836IDZ12430",
					Couriers:          "paxel,jne,sicepat",
					Items:             docsShoes(2),
				})
			},
		},
		{
			name:    "by postal code",
			fixture: "rates_by_postal_code_request",
			call: func(c *Client) (*GetRatesResponse, error) {
				return c.GetRatesByPostalCode(ctx, GetRatesByPostalCodeRequest{
					OriginPostalCode:      12440,
					DestinationPostalCode: 12240,
					Couriers:              "anteraja,jne,sicepat",
					Items:                 docsShoes(2),
				})
			},
		},
		{
			name:    "by coordinate",
			fixture: "rates_by_coordinate_request",
			call: func(c *Client) (*GetRatesResponse, error) {
				return c.GetRatesByCoordinate(ctx, GetRatesByCoordinateRequest{
					OriginLatitude:       -6.3031123,
					OriginLongitude:      106.7794934999,
					DestinationLatitude:  -6.2441792,
					DestinationLongitude: 106.783529,
					Couriers:             "grab,jne,tiki",
					Items:                docsShoes(2),
				})
			},
		},
		{
			name:    "by mix",
			fixture: "rates_by_mix_request",
			call: func(c *Client) (*GetRatesResponse, error) {
				return c.GetRatesByMix(ctx, GetRatesByMixRequest{
					OriginPostalCode:     12440,
					DestinationLatitude:  -6.2441792,
					DestinationLongitude: 106.783529,
					Couriers:             "paxel,jne,sicepat",
					Items:                docsShoes(2),
				})
			},
		},
		{
			name:    "by type",
			fixture: "rates_by_type_request",
			call: func(c *Client) (*GetRatesResponse, error) {
				return c.GetRatesByType(ctx, GetRatesByTypeRequest{
					Type:                 RatesTypeOriginSuggestionToClosestDestination,
					DestinationLatitude:  -6.2441792,
					DestinationLongitude: 106.783529,
					Couriers:             "paxel,jne,sicepat",
					Items:                docsShoes(2),
				})
			},
		},
		{
			name:    "with insurance",
			fixture: "rates_with_insurance_request",
			call: func(c *Client) (*GetRatesResponse, error) {
				return c.GetRatesByPostalCode(ctx, GetRatesByPostalCodeRequest{
					OriginPostalCode:      12440,
					DestinationPostalCode: 12240,
					Couriers:              "sicepat,jne",
					Items:                 docsShoes(1),
					CourierInsurance:      199000,
				})
			},
		},
		{
			name:    "with cash on delivery",
			fixture: "rates_with_cod_request",
			call: func(c *Client) (*GetRatesResponse, error) {
				return c.GetRatesByPostalCode(ctx, GetRatesByPostalCodeRequest{
					OriginPostalCode:              12440,
					DestinationPostalCode:         12240,
					Couriers:                      "sicepat,jne",
					Items:                         docsShoes(1),
					DestinationCashOnDelivery:     199000,
					DestinationCashOnDeliveryType: CashOnDelivery7Days,
				})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/rates/couriers",
				reqBody: fixture(t, tt.fixture),
				status:  http.StatusOK,
				resBody: fixture(t, "rates_get"),
			})

			res, err := tt.call(c)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !res.Success || len(res.Pricing) != 4 {
				t.Errorf("res = %+v", res)
			}
		})
	}
}

func TestGetRatesResponses(t *testing.T) {
	req := GetRatesByPostalCodeRequest{
		OriginPostalCode:      12440,
		DestinationPostalCode: 12240,
		Couriers:              "anteraja,jne,sicepat",
		Items:                 docsShoes(2),
	}

	tests := []struct {
		name     string
		status   int
		body     string
		wantCode ErrorCode
		wantMsg  string
	}{
		{name: "success", status: http.StatusOK, body: fixture(t, "rates_get")},
		{name: "biteship error", status: http.StatusBadRequest, body: `{"success": false, "error": "No courier available for requested location", "code": 40001010}`, wantCode: ErrCodeRatesNoCourierAvailable, wantMsg: "No courier available for requested location"},
		{name: "quota reached", status: http.StatusUnprocessableEntity, body: `{"success": false, "code": 42200000, "error": "You have reached your monthly Rates API limit."}`, wantCode: ErrCodePlanMonthlyLimitReached, wantMsg: "You have reached your monthly Rates API limit."},
		{name: "non json error", status: http.StatusBadGateway, body: "<html>bad gateway</html>", wantMsg: "Bad Gateway"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, exchange{
				method:  http.MethodPost,
				path:    "/v1/rates/couriers",
				reqBody: fixture(t, "rates_by_postal_code_request"),
				status:  tt.status,
				resBody: tt.body,
			})

			res, err := c.GetRatesByPostalCode(context.Background(), req)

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
			if res.BaseResponse != (BaseResponse{Success: true, Message: "Success to retrieve courier pricing", Object: "courier_pricing", Code: 20001007}) {
				t.Errorf("envelope = %+v", res.BaseResponse)
			}
			o := res.Origin
			if o.LocationID != "5dad2bf246d52d72b87378f6" || o.Latitude != -6.3031123 || o.Longitude != 106.7794934999 || o.PostalCode != 12440 || o.AdministrativeDivisionLevel2Name != "Jakarta Selatan" || o.AdministrativeDivisionLevel4Name != "Lebak bulus" {
				t.Errorf("origin = %+v", o)
			}
			if res.Destination.PostalCode != 12240 || res.Destination.Latitude != -6.2441792 {
				t.Errorf("destination = %+v", res.Destination)
			}
			if len(res.Pricing) != 4 {
				t.Fatalf("len(pricing) = %d, want 4", len(res.Pricing))
			}

			jne := res.Pricing[0]
			if jne.Company != "jne" || jne.CourierCode != "jne" || jne.CourierServiceName != "City to City (CTC)" || jne.CourierServiceCode != "ctc" || jne.Type != "ctc" || jne.Currency != "IDR" {
				t.Errorf("jne = %+v", jne)
			}
			if jne.Duration != "2 - 3 days" || jne.ShipmentDurationRange != "2 - 3" || jne.ShipmentDurationUnit != "days" || jne.ServiceType != "standard" || jne.ShippingType != "parcel" {
				t.Errorf("jne timing = %+v", jne)
			}
			if jne.ShippingFee != 9000 || jne.InsuranceFee != 0 || jne.CashOnDeliveryFee != 2000 || jne.Price != 11000 {
				t.Errorf("jne fees = %+v", jne)
			}
			if !jne.AvailableForCashOnDelivery || !jne.AvailableForProofOfDelivery || !jne.AvailableForInstantWaybillID || jne.AvailableForInsurance {
				t.Errorf("jne capabilities = %+v", jne)
			}
			if !reflect.DeepEqual(jne.AvailableCollectionMethod, []CollectionMethod{CollectionMethodPickup}) {
				t.Errorf("jne collection methods = %v", jne.AvailableCollectionMethod)
			}

			// the custom rate fields: a surcharge on one service, a discount on another
			if best := res.Pricing[2]; best.CourierServiceCode != "best" || best.ShippingFee != 40000 || best.ShippingFeeSurcharge != 2000 || best.InsuranceFee != 1000 || best.Price != 45000 {
				t.Errorf("sicepat best = %+v", best)
			}
			wahana := res.Pricing[3]
			if wahana.Company != "wahana" || wahana.ShippingFee != 4000 || wahana.ShippingFeeDiscount != 4000 || wahana.Price != 1000 {
				t.Errorf("wahana = %+v", wahana)
			}
			if !reflect.DeepEqual(wahana.AvailableCollectionMethod, []CollectionMethod{CollectionMethodDropOff}) {
				t.Errorf("wahana collection methods = %v", wahana.AvailableCollectionMethod)
			}
		})
	}
}
