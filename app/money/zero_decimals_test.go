package money

import "testing"

// FloCafe getCurrencyFractionDigits (main/countries.ts:638): JPY, KRW and CLP have 0 decimals.
func TestZeroDecimalCurrenciesUseWholeUnits(t *testing.T) {
	for _, currency := range []string{"JPY", "KRW", "CLP"} {
		t.Run(currency, func(t *testing.T) {
			got, err := ComputeOrder(Input{
				Tenant: Tenant{Currency: currency},
				Items:  []ItemInput{{ProductID: "p1", Name: "Tea", UnitPrice: 333.5, Quantity: 1}},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got.Decimals != 0 {
				t.Fatalf("decimals = %d, want 0", got.Decimals)
			}
			if got.Total != 334 {
				t.Fatalf("total = %v, want 334 (whole units)", got.Total)
			}
			if got.PayableTotal != 334 {
				t.Fatalf("payableTotal = %v, want 334 (whole units)", got.PayableTotal)
			}
		})
	}
}
