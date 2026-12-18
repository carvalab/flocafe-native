package settings

import (
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"app/tax"
)

func openTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func manualFixture() TaxConfig {
	return TaxConfig{
		Mode: "manual", Inclusive: true,
		Groups: []TaxGroup{
			{ID: "g1", Label: "Standard", Components: []TaxComponent{
				{Label: "GST", Type: "percent", Value: "18"},
				{Label: "Levy", Type: "fixed", Value: "2.5"},
			}},
			{ID: "g2", Label: "Reduced", Components: []TaxComponent{
				{Label: "", Type: "percent", Value: "5"},
			}},
		},
		Defaults: TaxDefaults{Product: "g1", Packaging: "g1", Delivery: "g2", ServiceCharge: "g1"},
	}
}

func TestTaxConfigSaveManualAndRead(t *testing.T) {
	db := openTestDB(t)
	cfg := manualFixture()
	got, err := SaveTaxConfig(cfg, "owner-1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.Mode != "manual" || got.Publisher != "local" {
		t.Fatalf("mode = %+v", got)
	}
	if got.PackID != "manual-in" || !strings.HasPrefix(got.PackVersion, "1.0.") {
		t.Errorf("pack = %s @ %s", got.PackID, got.PackVersion)
	}
	if !got.Inclusive {
		t.Error("inclusivePricingDefault should be true")
	}
	if len(got.Groups) != 2 {
		t.Fatalf("groups = %+v", got.Groups)
	}
	std := got.Groups[0]
	if std.ID != "standard" || std.Label != "Standard" || len(std.Components) != 2 {
		t.Fatalf("standard group = %+v", std)
	}
	if std.Components[0].Label != "GST" || std.Components[0].Type != "percent" || std.Components[0].Value != "18" {
		t.Errorf("percent component = %+v", std.Components[0])
	}
	if std.Components[1].Type != "fixed" || std.Components[1].Value != "2.5" {
		t.Errorf("fixed component = %+v", std.Components[1])
	}
	red := got.Groups[1]
	if red.ID != "reduced" || red.Components[0].Label != "Reduced" || red.Components[0].Value != "5" {
		t.Errorf("reduced group = %+v", red)
	}
	if got.UnclassifiedCategoryID != "unclassified" {
		t.Errorf("unclassified = %q", got.UnclassifiedCategoryID)
	}
	if got.Defaults.Product != "standard" || got.Defaults.Packaging != "standard" ||
		got.Defaults.Delivery != "reduced" || got.Defaults.ServiceCharge != "standard" {
		t.Errorf("defaults = %+v", got.Defaults)
	}
	if got.TaxRounding.Scope != "line" || got.TaxRounding.Method != tax.HalfUp || got.TaxRounding.DecimalPlaces != 2 {
		t.Errorf("taxRounding = %+v", got.TaxRounding)
	}
	if got.PayableRounding.Increment != "0.01" || got.PayableRounding.Method != tax.HalfUp {
		t.Errorf("payableRounding = %+v", got.PayableRounding)
	}

	// FloCafe-shaped pack JSON in the DB (main/routes/tax-packs.ts:1281-1422).
	var packJSON string
	if err := db.QueryRow(`SELECT version.pack_json FROM country_packs AS pack
		JOIN country_pack_versions AS version ON version.id = pack.active_version_id
		WHERE pack.id = 'manual-in'`).Scan(&packJSON); err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(packJSON), &raw); err != nil {
		t.Fatal(err)
	}
	if raw["publisher"] != "local" || raw["jurisdiction"] != "*" || raw["currency"] != "INR" ||
		raw["minFloVersion"] != "2.4.0" || raw["taxPoint"] != "finalized_at" ||
		raw["unclassifiedCategoryId"] != "unclassified" || raw["schemaVersion"].(float64) != 1 {
		t.Errorf("pack fields = %v", raw)
	}
	defs := raw["defaultCategories"].(map[string]any)
	if defs["addon"] != "standard" || defs["product"] != "standard" {
		t.Errorf("defaultCategories = %v", defs)
	}
	cats := raw["categories"].([]any)
	if len(cats) != 3 {
		t.Errorf("categories = %d, want 2 + unclassified", len(cats))
	}
	unclassified := cats[2].(map[string]any)
	if unclassified["id"] != "unclassified" || len(unclassified["ruleIds"].([]any)) != 0 {
		t.Errorf("unclassified = %v", unclassified)
	}
	rules := raw["rules"].([]any)
	if len(rules) != 3 {
		t.Fatalf("rules = %d, want 3", len(rules))
	}
	levy := rules[1].(map[string]any)
	if levy["type"] != "fixed" || levy["amount"] != "2.5" || levy["appliesPer"] != "line" {
		t.Errorf("fixed rule = %v", levy)
	}
	var enabled string
	if err := db.QueryRow(`SELECT value FROM settings WHERE key = 'taxes_enabled'`).Scan(&enabled); err != nil || enabled != "true" {
		t.Errorf("taxes_enabled = %q, %v", enabled, err)
	}
	var catRows, ruleRows int
	_ = db.QueryRow(`SELECT COUNT(*) FROM tax_categories WHERE pack_version_id = ?`, got.PackID+"@"+got.PackVersion).Scan(&catRows)
	_ = db.QueryRow(`SELECT COUNT(*) FROM tax_rules WHERE pack_version_id = ?`, got.PackID+"@"+got.PackVersion).Scan(&ruleRows)
	if catRows != 3 || ruleRows != 3 {
		t.Errorf("tax_categories/tax_rules rows = %d/%d, want 3/3", catRows, ruleRows)
	}
	var auditRows int
	_ = db.QueryRow(`SELECT COUNT(*) FROM tax_config_audit WHERE action = 'save_manual_config'`).Scan(&auditRows)
	if auditRows != 1 {
		t.Errorf("audit rows = %d, want 1", auditRows)
	}

	// Read back through GetTaxConfig.
	read, err := GetTaxConfig()
	if err != nil {
		t.Fatal(err)
	}
	if read.Mode != "manual" || !read.Inclusive || len(read.Groups) != 2 || read.PackVersion != got.PackVersion {
		t.Errorf("read = %+v", read)
	}
}

func TestTaxConfigManualValidation(t *testing.T) {
	cases := map[string]struct {
		mutate func(*TaxConfig)
		want   string
	}{
		"no categories": {func(c *TaxConfig) { c.Groups = nil }, "At least one tax category is required"},
		"no label":      {func(c *TaxConfig) { c.Groups[0].Label = "  " }, "Category 1 needs a name"},
		"no component":  {func(c *TaxConfig) { c.Groups[0].Components = nil }, `"Standard" needs at least one tax component`},
		"bad number":    {func(c *TaxConfig) { c.Groups[0].Components[0].Value = "abc" }, `"GST" needs a valid number`},
		"negative":      {func(c *TaxConfig) { c.Groups[0].Components[0].Value = "-1" }, `"GST" must be zero or a positive number`},
		"over 100":      {func(c *TaxConfig) { c.Groups[0].Components[0].Value = "101" }, `"GST" cannot exceed 100%`},
		"no default":    {func(c *TaxConfig) { c.Defaults.Product = "" }, "Choose a default category for products"},
		"unknown default": {func(c *TaxConfig) { c.Defaults.Delivery = "nope" },
			"Default category for delivery charges does not match any category above"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			openTestDB(t)
			cfg := manualFixture()
			tc.mutate(&cfg)
			_, err := SaveTaxConfig(cfg, "owner-1")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %s", err, tc.want)
			}
		})
	}
}

func TestTaxConfigOverrides(t *testing.T) {
	db := openTestDB(t)
	if _, err := SaveTaxConfig(manualFixture(), "owner-1"); err != nil {
		t.Fatal(err)
	}
	var productID, addonID string
	if err := db.QueryRow(`SELECT id FROM products WHERE deleted_at IS NULL ORDER BY name LIMIT 1`).Scan(&productID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO addon_groups (id, name, is_required, min_selection, max_selection, is_active, sort_order) VALUES ('ag-test', 'Extras', 0, 0, 3, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO addons (id, addon_group_id, name, price, is_active, sort_order) VALUES ('addon-test', 'ag-test', 'Extra cheese', 10, 1, 1)`); err != nil {
		t.Fatal(err)
	}
	addonID = "addon-test"
	cfg := manualFixture()
	cfg.Overrides = []TaxOverride{
		{EntityType: "product", EntityID: productID, CategoryID: "reduced"},
		{EntityType: "addon", EntityID: addonID, CategoryID: "reduced"},
		{EntityType: "packaging", CategoryID: "reduced"},
	}
	got, err := SaveTaxConfig(cfg, "owner-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Overrides) != 3 {
		t.Fatalf("overrides = %+v", got.Overrides)
	}
	byType := map[string]TaxOverride{}
	for _, o := range got.Overrides {
		byType[o.EntityType] = o
	}
	if byType["product"].CategoryID != "reduced" || byType["product"].EntityName == "" {
		t.Errorf("product override = %+v", byType["product"])
	}
	if byType["packaging"].EntityID != "" || byType["packaging"].CategoryID != "reduced" {
		t.Errorf("packaging override = %+v", byType["packaging"])
	}
	products, charges := TaxOverridesForActivePack(db, "IN", true)
	if products[productID] != "reduced" || charges["packaging"] != "reduced" {
		t.Errorf("active overrides = %v %v", products, charges)
	}
	offProducts, offCharges := TaxOverridesForActivePack(db, "IN", false)
	if len(offProducts) != 0 || len(offCharges) != 0 {
		t.Error("overrides must not apply when taxes are off")
	}

	// Validation errors (main/routes/tax-packs.ts:322).
	bad := map[string]struct {
		o    TaxOverride
		want string
	}{
		"bad entity":  {TaxOverride{EntityType: "bill", CategoryID: "reduced"}, "entity_type must be one of"},
		"no category": {TaxOverride{EntityType: "packaging"}, "category_id is required"},
		"unknown cat": {TaxOverride{EntityType: "packaging", CategoryID: "nope"}, `Unknown category "nope"`},
		"missing id":  {TaxOverride{EntityType: "product", CategoryID: "reduced"}, "entity_id is required for product overrides"},
		"charge id":   {TaxOverride{EntityType: "delivery", EntityID: "x", CategoryID: "reduced"}, "entity_id must be empty for delivery overrides"},
		"no product":  {TaxOverride{EntityType: "product", EntityID: "missing", CategoryID: "reduced"}, "Product not found"},
		"no addon":    {TaxOverride{EntityType: "addon", EntityID: "missing", CategoryID: "reduced"}, "Add-on not found"},
	}
	for name, tc := range bad {
		t.Run(name, func(t *testing.T) {
			c := manualFixture()
			c.Overrides = []TaxOverride{tc.o}
			_, err := SaveTaxConfig(c, "owner-1")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want %s", err, tc.want)
			}
		})
	}
	// Duplicate target.
	dup := manualFixture()
	dup.Overrides = []TaxOverride{
		{EntityType: "packaging", CategoryID: "reduced"},
		{EntityType: "packaging", CategoryID: "standard"},
	}
	if _, err := SaveTaxConfig(dup, "owner-1"); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate error = %v", err)
	}
	// Removing overrides deletes the rows.
	removed := manualFixture()
	got, err = SaveTaxConfig(removed, "owner-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Overrides) != 0 {
		t.Errorf("overrides after removal = %+v", got.Overrides)
	}
}

func TestTaxConfigModesAndReplaceOfficial(t *testing.T) {
	db := openTestDB(t)
	if _, err := SaveTaxConfig(manualFixture(), "owner-1"); err != nil {
		t.Fatal(err)
	}
	// Off keeps the pack and turns taxes off (main/frontend TaxConfigurationPanel turnTaxesOff).
	off := TaxConfig{Mode: "off"}
	got, err := SaveTaxConfig(off, "owner-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Enabled || got.Mode != "off" {
		t.Errorf("off mode = %+v", got)
	}
	var enabled string
	_ = db.QueryRow(`SELECT value FROM settings WHERE key = 'taxes_enabled'`).Scan(&enabled)
	if enabled != "false" {
		t.Errorf("taxes_enabled = %q", enabled)
	}

	// Official mode with no official pack installed reports the cloud gap.
	if _, err := SaveTaxConfig(TaxConfig{Mode: "official"}, "owner-1"); err == nil {
		t.Fatal("official mode accepted without an official pack")
	}

	// An active official pack requires confirmation before a manual pack replaces it.
	if _, err := db.Exec(`UPDATE country_packs SET id = 'in-official', publisher = 'cafe', country = 'IN' WHERE id = 'manual-in'`); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveTaxConfig(TaxConfig{Mode: "manual", Groups: manualFixture().Groups, Defaults: manualFixture().Defaults}, "owner-1"); err == nil ||
		!strings.Contains(err.Error(), "An official tax pack is already active") {
		t.Fatalf("replace official error = %v", err)
	}
	cfg := manualFixture()
	cfg.OverrideOfficial = true
	got, err = SaveTaxConfig(cfg, "owner-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Mode != "manual" || got.PackID != "manual-in" {
		t.Errorf("after replace = %+v", got)
	}
	var status string
	_ = db.QueryRow(`SELECT status FROM country_packs WHERE id = 'in-official'`).Scan(&status)
	if status != "installed" {
		t.Errorf("official pack status = %q, want installed", status)
	}
}
