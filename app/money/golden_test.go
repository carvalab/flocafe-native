package money

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"app/tax"
)

type goldenFile struct {
	Cases []struct {
		ID                  string                    `json:"id"`
		Pack                string                    `json:"pack"`
		Tenant              Tenant                    `json:"tenant"`
		OrderType           string                    `json:"orderType"`
		Items               []ItemInput               `json:"items"`
		OrderDiscount       *DiscountInput            `json:"orderDiscount"`
		ChargeDefinitions   []ChargeDefinition        `json:"chargeDefinitions"`
		ChargeTaxCategories map[string]ChargeCategory `json:"chargeTaxCategories"`
		Expected            Result                    `json:"expected"`
	} `json:"cases"`
}

func sameMoney(t *testing.T, label string, got, want float64, decimals int) {
	t.Helper()
	g := strconv.FormatFloat(got, 'f', decimals, 64)
	w := strconv.FormatFloat(want, 'f', decimals, 64)
	if g != w {
		t.Errorf("%s = %s, want %s", label, g, w)
	}
}

func TestGoldenMatchesFloCafe(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "golden.json"))
	if err != nil {
		t.Fatal(err)
	}
	var gf goldenFile
	if err := json.Unmarshal(raw, &gf); err != nil {
		t.Fatal(err)
	}
	if len(gf.Cases) < 8 {
		t.Fatalf("golden has %d cases, want 8+", len(gf.Cases))
	}
	sawZeroDecimal := false
	for _, c := range gf.Cases {
		c := c
		t.Run(c.ID, func(t *testing.T) {
			packRaw, err := os.ReadFile(filepath.Join("..", "testdata", "packs", c.Pack+".json"))
			if err != nil {
				t.Fatal(err)
			}
			var pack tax.CountryPack
			if err := json.Unmarshal(packRaw, &pack); err != nil {
				t.Fatal(err)
			}
			if c.Tenant.Currency == "JPY" {
				sawZeroDecimal = true
			}
			got, err := ComputeOrder(Input{
				Tenant: c.Tenant, Pack: &pack, Items: c.Items, OrderType: c.OrderType,
				OrderDiscount: c.OrderDiscount, ChargeDefinitions: c.ChargeDefinitions,
				ChargeTaxCategories: c.ChargeTaxCategories,
			})
			if err != nil {
				t.Fatal(err)
			}
			w := c.Expected
			if got.Decimals != w.Decimals {
				t.Fatalf("decimals = %d, want %d", got.Decimals, w.Decimals)
			}
			d := got.Decimals
			sameMoney(t, "subtotal", got.Subtotal, w.Subtotal, d)
			sameMoney(t, "orderDiscount", got.OrderDiscount, w.OrderDiscount, d)
			sameMoney(t, "discountedSubtotal", got.DiscountedSubtotal, w.DiscountedSubtotal, d)
			sameMoney(t, "serviceCharge", got.ServiceCharge, w.ServiceCharge, d)
			sameMoney(t, "packagingCharge", got.PackagingCharge, w.PackagingCharge, d)
			sameMoney(t, "otherCharges", got.OtherCharges, w.OtherCharges, d)
			sameMoney(t, "chargeTaxAmount", got.ChargeTaxAmount, w.ChargeTaxAmount, d)
			sameMoney(t, "taxAmount", got.TaxAmount, w.TaxAmount, d)
			sameMoney(t, "exclusiveTaxAmount", got.ExclusiveTaxAmount, w.ExclusiveTaxAmount, d)
			sameMoney(t, "preRoundTotal", got.PreRoundTotal, w.PreRoundTotal, d)
			sameMoney(t, "total", got.Total, w.Total, d)
			sameMoney(t, "roundOff", got.RoundOff, w.RoundOff, d)
			sameMoney(t, "payableTotal", got.PayableTotal, w.PayableTotal, d)
			if len(got.AppliedCharges) != len(w.AppliedCharges) {
				t.Fatalf("applied charges = %d, want %d", len(got.AppliedCharges), len(w.AppliedCharges))
			}
			for i := range w.AppliedCharges {
				sameMoney(t, fmt.Sprintf("charge[%d].amount", i), got.AppliedCharges[i].Amount, w.AppliedCharges[i].Amount, d)
				if got.AppliedCharges[i].ID != w.AppliedCharges[i].ID || got.AppliedCharges[i].Waived != w.AppliedCharges[i].Waived {
					t.Errorf("charge[%d] = %+v, want %+v", i, got.AppliedCharges[i], w.AppliedCharges[i])
				}
			}
			if len(got.TaxBreakdown) != len(w.TaxBreakdown) {
				t.Fatalf("tax breakdown = %+v, want %+v", got.TaxBreakdown, w.TaxBreakdown)
			}
			for i := range w.TaxBreakdown {
				if got.TaxBreakdown[i].Title != w.TaxBreakdown[i].Title || got.TaxBreakdown[i].Rate != w.TaxBreakdown[i].Rate {
					t.Errorf("tax breakdown[%d] = %+v, want %+v", i, got.TaxBreakdown[i], w.TaxBreakdown[i])
				}
				sameMoney(t, fmt.Sprintf("tax breakdown[%d].amount", i), got.TaxBreakdown[i].Amount, w.TaxBreakdown[i].Amount, d)
			}
			if len(got.Items) != len(w.Items) {
				t.Fatalf("items = %d, want %d", len(got.Items), len(w.Items))
			}
			for i := range w.Items {
				g, wi := got.Items[i], w.Items[i]
				if g.LineID != wi.LineID || g.TaxType != wi.TaxType {
					t.Errorf("item[%d] id/type = %s/%s, want %s/%s", i, g.LineID, g.TaxType, wi.LineID, wi.TaxType)
				}
				sameMoney(t, fmt.Sprintf("item[%d].subtotal", i), g.Subtotal, wi.Subtotal, d)
				sameMoney(t, fmt.Sprintf("item[%d].taxAmount", i), g.TaxAmount, wi.TaxAmount, d)
				sameMoney(t, fmt.Sprintf("item[%d].total", i), g.Total, wi.Total, d)
			}
		})
	}
	if !sawZeroDecimal {
		t.Fatal("golden has no 0-decimal currency case")
	}
}
