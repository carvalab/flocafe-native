package pos

import (
	"math"
	"testing"

	"app/settings"
	"app/store"
)

// TestQuoteUsesTaxOverrides proves the POS quote applies the tax_overrides
// rows saved from the Tax settings tab: a product override beats the product
// tax category, and a charge override sets the packaging charge category
// (FloCafe main/services/tax.ts getActiveTaxOverride at :248 and
// getConfiguredChargeTaxCategories at :284).
func TestQuoteUsesTaxOverrides(t *testing.T) {
	copyDB(t)
	t.Setenv("FLO_PRINTER", "")
	base := settings.TaxConfig{
		Mode: "manual", Inclusive: false,
		Groups: []settings.TaxGroup{
			{ID: "g1", Label: "Standard", Components: []settings.TaxComponent{{Label: "Tax", Type: "percent", Value: "10"}}},
			{ID: "g2", Label: "Reduced", Components: []settings.TaxComponent{{Label: "Tax", Type: "percent", Value: "5"}}},
		},
		Defaults: settings.TaxDefaults{Product: "g1", Packaging: "g1", Delivery: "g1", ServiceCharge: "g1"},
	}
	if _, err := settings.SaveTaxConfig(base, "owner-1"); err != nil {
		t.Fatal(err)
	}
	const productID = "prod-demo-butter-chicken"
	quote := func() float64 {
		t.Helper()
		res, err := QuoteOrder(QuoteInput{Items: []QuoteItem{{ProductID: productID, Quantity: 1}}, OrderType: "takeaway"})
		if err != nil {
			t.Fatal(err)
		}
		return res.TaxAmount
	}
	// Default product category is standard 10% of 320.
	if got := quote(); math.Abs(got-32) > 0.005 {
		t.Fatalf("tax without override = %.2f, want 32.00", got)
	}

	withOverride := base
	withOverride.Overrides = []settings.TaxOverride{{EntityType: "product", EntityID: productID, CategoryID: "reduced"}}
	if _, err := settings.SaveTaxConfig(withOverride, "owner-1"); err != nil {
		t.Fatal(err)
	}
	// Product override to reduced 5% of 320.
	if got := quote(); math.Abs(got-16) > 0.005 {
		t.Fatalf("tax with product override = %.2f, want 16.00", got)
	}

	// Charge override: packaging charge 20 uses standard 10% = 2.00; product
	// still reduced 5% = 16.00; total tax 18.00.
	if err := setChargesSetting(t); err != nil {
		t.Fatal(err)
	}
	withCharge := withOverride
	withCharge.Overrides = append(append([]settings.TaxOverride{}, withOverride.Overrides...),
		settings.TaxOverride{EntityType: "packaging", CategoryID: "standard"})
	if _, err := settings.SaveTaxConfig(withCharge, "owner-1"); err != nil {
		t.Fatal(err)
	}
	res, err := QuoteOrder(QuoteInput{Items: []QuoteItem{{ProductID: productID, Quantity: 1}}, OrderType: "takeaway"})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(res.PackagingCharge-20) > 0.005 {
		t.Fatalf("packaging charge = %.2f, want 20.00", res.PackagingCharge)
	}
	if math.Abs(res.ChargeTaxAmount-2) > 0.005 || math.Abs(res.TaxAmount-18) > 0.005 {
		t.Fatalf("charge tax = %.2f, tax = %.2f; want 2.00 and 18.00", res.ChargeTaxAmount, res.TaxAmount)
	}
}

func setChargesSetting(t *testing.T) error {
	t.Helper()
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES ('custom_charges', ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		`[{"id":"packaging_charge","name":"Packaging","type":"fixed","value":20,"calculation_basis":"gross","order_types":["takeaway","dine_in"],"is_optional":false,"is_default_active":true,"is_active":true}]`,
		store.NowDB())
	return err
}
