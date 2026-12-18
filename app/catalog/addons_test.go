package catalog

import (
	"database/sql"
	"testing"

	"app/internal/testdb"
	"app/store"
)

func addonTestDB(t *testing.T) *sql.DB {
	t.Helper()
	dbFile := testdb.Copy(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func insertAddonGroup(t *testing.T, db *sql.DB, id, name string, required bool, minSel int, maxSel any, allowMulti bool, active bool, sortOrder int) {
	t.Helper()
	var req, multi, act int
	if required {
		req = 1
	}
	if allowMulti {
		multi = 1
	}
	if active {
		act = 1
	}
	if _, err := db.Exec(`INSERT INTO addon_groups (id, name, description, is_required, min_selection,
		max_selection, allow_multiple_quantities, is_active, sort_order, created_at, updated_at)
		VALUES (?, ?, NULL, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`,
		id, name, req, minSel, maxSel, multi, act, sortOrder); err != nil {
		t.Fatal(err)
	}
}

func insertAddon(t *testing.T, db *sql.DB, id, groupID, name string, price float64, active bool, sortOrder int) {
	t.Helper()
	cols, err := store.ColumnSet(db, "addons")
	if err != nil {
		t.Fatal(err)
	}
	act := 0
	if active {
		act = 1
	}
	names := []string{"id", "addon_group_id", "name", "price", "is_active", "sort_order", "created_at", "updated_at"}
	vals := []any{id, groupID, name, price, act, sortOrder, "2026-01-01 00:00:00", "2026-01-01 00:00:00"}
	if cols["max_quantity"] {
		names = append(names, "max_quantity")
		vals = append(vals, nil)
	}
	if cols["track_inventory"] {
		names = append(names, "track_inventory", "stock_quantity")
		vals = append(vals, 0, 0)
	}
	q := `INSERT INTO addons (` + joinComma(names) + `) VALUES (` + placeholders(len(names)) + `)`
	if _, err := db.Exec(q, vals...); err != nil {
		t.Fatal(err)
	}
}

func joinComma(items []string) string {
	out := ""
	for i, s := range items {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}

func placeholders(n int) string {
	out := ""
	for i := 0; i < n; i++ {
		if i > 0 {
			out += ", "
		}
		out += "?"
	}
	return out
}

func linkAddonGroup(t *testing.T, db *sql.DB, productID, groupID string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO addon_group_product (product_id, addon_group_id) VALUES (?, ?)`, productID, groupID); err != nil {
		t.Fatal(err)
	}
}

func seedOptionsProduct(t *testing.T, db *sql.DB) Product {
	t.Helper()
	prod, err := SaveProduct(ProductInput{
		Name: "Latte", Price: 180, CategoryID: "cat-demo-main", Active: true,
		Variants: []VariantInput{
			{Name: "Small", SKU: "LAT-S", Price: 150, Active: true},
			{Name: "Large", SKU: "LAT-L", Price: 220, Active: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	insertAddonGroup(t, db, "ag-size", "Size", false, 0, 1, false, true, 1)
	insertAddon(t, db, "ad-shot", "ag-size", "Extra shot", 40, true, 1)
	insertAddonGroup(t, db, "ag-required", "Milk", true, 1, 2, true, true, 2)
	insertAddon(t, db, "ad-oat", "ag-required", "Oat milk", 30, true, 1)
	insertAddon(t, db, "ad-almond", "ag-required", "Almond milk", 35, true, 2)
	insertAddon(t, db, "ad-old", "ag-required", "Old milk", 10, false, 3)
	insertAddonGroup(t, db, "ag-hidden", "Hidden", false, 0, 1, false, false, 3)
	insertAddon(t, db, "ad-hidden", "ag-hidden", "Hidden shot", 5, true, 1)
	linkAddonGroup(t, db, prod.ID, "ag-size")
	linkAddonGroup(t, db, prod.ID, "ag-required")
	linkAddonGroup(t, db, prod.ID, "ag-hidden")
	return prod
}

func TestReadProductOptions(t *testing.T) {
	db := addonTestDB(t)
	prod := seedOptionsProduct(t, db)

	opts, err := GetProductOptions(prod.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(opts.Variants) != 2 || opts.Variants[0].Name != "Small" || opts.Variants[0].Price != 150 || opts.Variants[1].Name != "Large" {
		t.Fatalf("variants = %+v", opts.Variants)
	}
	if len(opts.AddonGroups) != 2 {
		t.Fatalf("groups = %+v, want 2 active linked groups", opts.AddonGroups)
	}
	if opts.AddonGroups[0].ID != "ag-size" || opts.AddonGroups[1].ID != "ag-required" {
		t.Fatalf("group order = %s, %s", opts.AddonGroups[0].ID, opts.AddonGroups[1].ID)
	}
	milk := opts.AddonGroups[1]
	if !milk.Required || milk.MinSelection != 1 || milk.MaxSelection == nil || *milk.MaxSelection != 2 || !milk.AllowMultipleQuantities {
		t.Fatalf("group rules = %+v", milk)
	}
	var names []string
	for _, a := range milk.Addons {
		names = append(names, a.Name)
	}
	if len(names) != 2 || names[0] != "Oat milk" || names[1] != "Almond milk" {
		t.Fatalf("addons = %v, want active only in sort order", names)
	}
	// Category-linked groups are included when FloCafe's link table exists.
	if tableExists(db, "category_addon_groups") {
		insertAddonGroup(t, db, "ag-cat", "Extras", false, 0, 2, true, true, 4)
		insertAddon(t, db, "ad-cat", "ag-cat", "Extra shot", 20, true, 1)
		if _, err := db.Exec(`INSERT INTO category_addon_groups (category_id, addon_group_id) VALUES ('cat-demo-main', 'ag-cat')`); err != nil {
			t.Fatal(err)
		}
		opts, err = GetProductOptions(prod.ID)
		if err != nil {
			t.Fatal(err)
		}
		ids := []string{}
		for _, g := range opts.AddonGroups {
			ids = append(ids, g.ID)
		}
		if len(ids) != 3 || ids[2] != "ag-cat" {
			t.Fatalf("groups with category link = %v", ids)
		}
	}
}

func intPtr(v int) *int { return &v }

func TestResolveSelectionValidation(t *testing.T) {
	db := addonTestDB(t)
	prod := seedOptionsProduct(t, db)
	if len(prod.Variants) != 2 {
		t.Fatalf("seeded variants = %+v", prod.Variants)
	}
	small := prod.Variants[0]
	large := prod.Variants[1]
	// A second product with its own variant for the foreign-variant refusal.
	other, err := SaveProduct(ProductInput{
		Name: "Other", Price: 100, CategoryID: "cat-demo-main", Active: true,
		Variants: []VariantInput{{Name: "Only", Price: 100, Active: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	insertAddonGroup(t, db, "ag-unlinked", "Unlinked", false, 0, 1, false, true, 6)
	insertAddon(t, db, "ad-unlinked", "ag-unlinked", "Unlinked shot", 5, true, 1)

	valid, err := ResolveSelection(db, prod.ID, large.ID, []AddonSelection{
		{ID: "ad-oat", Quantity: intPtr(1)},
		{ID: "ad-almond"},
	}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if valid.Variant == nil || valid.Variant.ID != large.ID || valid.Variant.Price != 220 || valid.Variant.SKU != "LAT-L" {
		t.Fatalf("variant = %+v", valid.Variant)
	}
	if len(valid.Addons) != 2 || valid.Addons[0].Quantity != 1 || valid.Addons[1].Quantity != 1 || valid.Addons[0].Price != 30 {
		t.Fatalf("addons = %+v", valid.Addons)
	}

	cases := []struct {
		name    string
		variant string
		addons  []AddonSelection
		want    string
	}{
		{"missing variant", "", []AddonSelection{{ID: "ad-oat"}}, "A variant must be selected for Latte"},
		{"unknown variant", "nope", []AddonSelection{{ID: "ad-oat"}}, "Variant nope was not found"},
		{"foreign variant", other.Variants[0].ID, []AddonSelection{{ID: "ad-oat"}}, `Variant "Only" is not an option for Latte`},
		{"empty addon id", small.ID, []AddonSelection{{ID: ""}}, "Each add-on must reference a valid catalog add-on ID"},
		{"unknown addon", small.ID, []AddonSelection{{ID: "missing"}}, `Add-on "missing" was not found`},
		{"inactive addon", small.ID, []AddonSelection{{ID: "ad-old"}, {ID: "ad-oat"}}, `Add-on "Old milk" is not available`},
		{"inactive group addon", small.ID, []AddonSelection{{ID: "ad-oat"}, {ID: "ad-hidden"}}, `Add-on "Hidden shot" is not available`},
		{"unlinked group", small.ID, []AddonSelection{{ID: "ad-oat"}, {ID: "ad-unlinked"}}, `Add-on "Unlinked shot" is not available for this product`},
		{"zero quantity", small.ID, []AddonSelection{{ID: "ad-oat", Quantity: intPtr(0)}}, `Invalid add-on quantity for "Oat milk": must be a positive integer`},
		{"group max", small.ID, []AddonSelection{{ID: "ad-oat"}, {ID: "ad-almond"}, {ID: "ad-oat"}}, `Total add-on quantity for group "Milk" exceeds maximum allowed (2)`},
		{"required min", small.ID, nil, `Selection for group "Milk" requires at least 1 item(s)`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ResolveSelection(db, prod.ID, tc.variant, tc.addons, 1)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
		})
	}

	// A second group without multiple quantities refuses x2.
	insertAddonGroup(t, db, "ag-single", "Single", false, 0, 1, false, true, 5)
	insertAddon(t, db, "ad-single", "ag-single", "Single shot", 15, true, 1)
	linkAddonGroup(t, db, prod.ID, "ag-single")
	_, err = ResolveSelection(db, prod.ID, small.ID, []AddonSelection{
		{ID: "ad-oat"}, {ID: "ad-single", Quantity: intPtr(2)},
	}, 1)
	if err == nil || err.Error() != `Add-on group "Single" does not allow multiple quantities` {
		t.Fatalf("single group err = %v", err)
	}

	// max_quantity and stock tracking only exist on newer schemas.
	cols := columnSet(db, "addons")
	if cols["max_quantity"] {
		if _, err := db.Exec(`UPDATE addons SET max_quantity = 1 WHERE id = 'ad-oat'`); err != nil {
			t.Fatal(err)
		}
		_, err = ResolveSelection(db, prod.ID, small.ID, []AddonSelection{
			{ID: "ad-oat", Quantity: intPtr(2)},
		}, 1)
		if err == nil || err.Error() != `Add-on "Oat milk" exceeds its maximum quantity (1)` {
			t.Fatalf("max quantity err = %v", err)
		}
	}
	if _, err := db.Exec(`UPDATE addons SET track_inventory = 1, stock_quantity = 1 WHERE id = 'ad-almond'`); err != nil {
		t.Fatal(err)
	}
	_, err = ResolveSelection(db, prod.ID, small.ID, []AddonSelection{
		{ID: "ad-oat"}, {ID: "ad-almond"},
	}, 2)
	if err == nil || err.Error() != `Add-on "Almond milk" is out of stock (requested 2, available 1)` {
		t.Fatalf("stock err = %v", err)
	}

	// Variant inactive on its own product.
	inactive, err := SaveProduct(ProductInput{
		Name: "Inactive variant product", Price: 50, CategoryID: "cat-demo-main", Active: true,
		Variants: []VariantInput{{Name: "Gone", Price: 50, Active: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE product_variants SET is_active = 0 WHERE id = ?`, inactive.Variants[0].ID); err != nil {
		t.Fatal(err)
	}
	_, err = ResolveSelection(db, inactive.ID, inactive.Variants[0].ID, nil, 1)
	if err == nil || err.Error() != `Variant "Gone" is not available` {
		t.Fatalf("inactive variant err = %v", err)
	}
	// A product with no active variants and no variant id sells at its base.
	plain, err := SaveProduct(ProductInput{Name: "Plain", Price: 90, CategoryID: "cat-demo-main", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	sel, err := ResolveSelection(db, plain.ID, "", nil, 1)
	if err != nil || sel.Variant != nil {
		t.Fatalf("plain selection = %+v, %v", sel, err)
	}
	// Linked group IDs include every link of the product.
	ids, err := linkedGroupIDs(db, prod.ID, "cat-demo-main")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"ag-size", "ag-required", "ag-single"} {
		found := false
		for _, id := range ids {
			if id == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("linked groups %v missing %s", ids, want)
		}
	}
}
