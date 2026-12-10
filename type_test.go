package biteship

import (
	"encoding/json"
	"testing"
)

// the docs pages and Biteship's Postman collection spell the COD currency keys differently
func TestCashOnDeliveryCurrencyKeys(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantAmount string
		wantFee    string
	}{
		{name: "snake case, as the docs pages have it", body: `{"amount": 1000, "amount_currency": "IDR", "fee_currency": "IDR"}`, wantAmount: "IDR", wantFee: "IDR"},
		{name: "camel case, as the Postman collection has it", body: `{"amount": 1000, "amountCurrency": "IDR", "feeCurrency": "IDR"}`, wantAmount: "IDR", wantFee: "IDR"},
		{name: "snake case wins when both are there", body: `{"amount": 1000, "amount_currency": "IDR", "amountCurrency": "USD", "fee_currency": "IDR", "feeCurrency": "USD"}`, wantAmount: "IDR", wantFee: "IDR"},
		{name: "neither", body: `{"amount": 1000}`},
		{name: "nulls", body: `{"amount": null, "amount_currency": null, "amountCurrency": null}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var cod CashOnDelivery
			if err := json.Unmarshal([]byte(tt.body), &cod); err != nil {
				t.Fatalf("err = %v", err)
			}
			if cod.AmountCurrency != tt.wantAmount || cod.FeeCurrency != tt.wantFee {
				t.Errorf("cod = %+v, want currencies %q and %q", cod, tt.wantAmount, tt.wantFee)
			}
		})
	}

	// a block that isn't an object still has to fail, not decode to nothing
	var cod CashOnDelivery
	if err := json.Unmarshal([]byte(`"nope"`), &cod); err == nil {
		t.Error("a string decoded into CashOnDelivery without an error")
	}
}
