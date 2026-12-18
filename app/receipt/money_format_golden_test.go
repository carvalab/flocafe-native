package receipt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// FloCafe formats receipt money with the store country's locale
// (main/printers/thermal.ts:1592-1608, main/countries.ts:46): en-IN groups
// 1,00,000.00. Golden written by scripts/golden-money-format-from-flocafe.ts.
func TestMoneyFormatGoldenFromFloCafe(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-money-format.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases []struct {
			ID           string  `json:"id"`
			Amount       float64 `json:"amount"`
			Country      string  `json:"country"`
			Currency     string  `json:"currency"`
			Symbol       string  `json:"symbol"`
			TrimDecimals bool    `json:"trimDecimals"`
			Thermal      string  `json:"thermal"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	if len(golden.Cases) < 10 {
		t.Fatalf("golden has %d cases, want 10+", len(golden.Cases))
	}
	for _, c := range golden.Cases {
		b := Business{Country: c.Country, Currency: c.Currency, CurrencySymbol: c.Symbol, TrimDecimals: c.TrimDecimals}
		if got := formatAmount(c.Amount, b); got != c.Thermal {
			t.Errorf("%s: formatAmount(%v, %s %s) = %q, want %q", c.ID, c.Amount, c.Country, c.Currency, got, c.Thermal)
		}
	}
}
