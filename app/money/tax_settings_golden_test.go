package money

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"app/tax"
)

// TestGoldenTaxSettingsMatchesFloCafe checks manual tax packs (groups of
// percent and fixed components, inclusive/exclusive, merchant category
// overrides, charge category overrides) against FloCafe's own tax code. The
// golden file is written by app/scripts/golden-tax-settings-from-flocafe.ts
// through FloCafe's POST /api/tax-packs/manual-config and tax.ts.
func TestGoldenTaxSettingsMatchesFloCafe(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-tax-settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var gf struct {
		Pack  tax.CountryPack `json:"pack"`
		Cases []struct {
			ID                  string                    `json:"id"`
			OrderType           string                    `json:"orderType"`
			Items               []ItemInput               `json:"items"`
			OrderDiscount       *DiscountInput            `json:"orderDiscount"`
			ChargeDefinitions   []ChargeDefinition        `json:"chargeDefinitions"`
			ChargeTaxCategories map[string]ChargeCategory `json:"chargeTaxCategories"`
			Expected            Result                    `json:"expected"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &gf); err != nil {
		t.Fatal(err)
	}
	if len(gf.Cases) < 5 {
		t.Fatalf("cases = %d, want 5", len(gf.Cases))
	}
	tenant := Tenant{Country: "IN", BusinessType: "restaurant", Currency: "INR", TaxesEnabled: true}
	for _, c := range gf.Cases {
		c := c
		t.Run(c.ID, func(t *testing.T) {
			pack := gf.Pack
			got, err := ComputeOrder(Input{
				Tenant: tenant, Pack: &pack, Items: c.Items, OrderType: c.OrderType,
				OrderDiscount: c.OrderDiscount, ChargeDefinitions: c.ChargeDefinitions,
				ChargeTaxCategories: c.ChargeTaxCategories,
			})
			if err != nil {
				t.Fatal(err)
			}
			w := c.Expected
			d := w.Decimals
			if got.Decimals != d {
				t.Fatalf("decimals = %d, want %d", got.Decimals, d)
			}
			sameMoney(t, "subtotal", got.Subtotal, w.Subtotal, d)
			sameMoney(t, "orderDiscount", got.OrderDiscount, w.OrderDiscount, d)
			sameMoney(t, "discountedSubtotal", got.DiscountedSubtotal, w.DiscountedSubtotal, d)
			sameMoney(t, "serviceCharge", got.ServiceCharge, w.ServiceCharge, d)
			sameMoney(t, "packagingCharge", got.PackagingCharge, w.PackagingCharge, d)
			sameMoney(t, "chargeTaxAmount", got.ChargeTaxAmount, w.ChargeTaxAmount, d)
			sameMoney(t, "taxAmount", got.TaxAmount, w.TaxAmount, d)
			sameMoney(t, "exclusiveTaxAmount", got.ExclusiveTaxAmount, w.ExclusiveTaxAmount, d)
			sameMoney(t, "preRoundTotal", got.PreRoundTotal, w.PreRoundTotal, d)
			sameMoney(t, "total", got.Total, w.Total, d)
			sameMoney(t, "roundOff", got.RoundOff, w.RoundOff, d)
			sameMoney(t, "payableTotal", got.PayableTotal, w.PayableTotal, d)
			if len(got.TaxBreakdown) != len(w.TaxBreakdown) {
				t.Fatalf("tax breakdown = %+v, want %+v", got.TaxBreakdown, w.TaxBreakdown)
			}
			for i := range w.TaxBreakdown {
				if got.TaxBreakdown[i].Title != w.TaxBreakdown[i].Title || got.TaxBreakdown[i].Rate != w.TaxBreakdown[i].Rate {
					t.Errorf("tax breakdown[%d] = %+v, want %+v", i, got.TaxBreakdown[i], w.TaxBreakdown[i])
				}
				sameMoney(t, "tax breakdown amount", got.TaxBreakdown[i].Amount, w.TaxBreakdown[i].Amount, d)
			}
			if len(got.Items) != len(w.Items) {
				t.Fatalf("items = %d, want %d", len(got.Items), len(w.Items))
			}
			for i := range w.Items {
				g, wi := got.Items[i], w.Items[i]
				if g.TaxType != wi.TaxType {
					t.Errorf("item[%d] type = %s, want %s", i, g.TaxType, wi.TaxType)
				}
				sameMoney(t, "item tax", g.TaxAmount, wi.TaxAmount, d)
				sameMoney(t, "item total", g.Total, wi.Total, d)
			}
		})
	}
}
