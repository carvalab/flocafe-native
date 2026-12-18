package pos

import (
	"bytes"
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"app/catalog"
	"app/store"
)

func TestCheckoutAndKOTPrintVariantAndAddons(t *testing.T) {
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ensureAddonFixtureTables(t, db)
	if _, err := db.Exec(`INSERT OR IGNORE INTO categories (id, name, slug, sort_order, is_active, created_at, updated_at)
		VALUES ('cat-demo-main', 'Main', 'main', 1, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT OR REPLACE INTO products (id, category_id, name, price, sku, is_active, tax_type, tax_rate, created_at, updated_at)
		VALUES ('prod-print-latte', 'cat-demo-main', 'Latte', 180, 'LAT', 1, 'none', 0, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO product_variants (id, product_id, name, sku, price, is_active, sort_order, created_at, updated_at)
		VALUES ('var-print-large', 'prod-print-latte', 'Large', 'LAT-L', 220, 1, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO addon_groups (id, name, is_required, min_selection, max_selection,
		allow_multiple_quantities, is_active, sort_order, created_at, updated_at)
		VALUES ('ag-print', 'Extras', 0, 0, 2, 1, 1, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	addonCols, err := store.ColumnSet(db, "addons")
	if err != nil {
		t.Fatal(err)
	}
	addonSQL := `INSERT INTO addons (id, addon_group_id, name, price, is_active, sort_order, created_at, updated_at)
		VALUES ('ad-print-shot', 'ag-print', 'Extra shot', 40, 1, 1, datetime('now'), datetime('now'))`
	if addonCols["max_quantity"] {
		addonSQL = `INSERT INTO addons (id, addon_group_id, name, price, max_quantity, is_active, sort_order, created_at, updated_at)
			VALUES ('ad-print-shot', 'ag-print', 'Extra shot', 40, NULL, 1, 1, datetime('now'), datetime('now'))`
	}
	if _, err := db.Exec(addonSQL); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO addon_group_product (product_id, addon_group_id) VALUES ('prod-print-latte', 'ag-print')`); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	qty := 2
	res, err := Checkout(QuoteInput{Items: []QuoteItem{{
		ProductID: "prod-print-latte", Quantity: 1, VariantID: "var-print-large",
		Addons: []catalog.AddonSelection{{ID: "ad-print-shot", Quantity: &qty}},
	}}}, "tbl-1c27b5d3", "1", 1000)
	if err != nil {
		t.Fatal(err)
	}
	_, ticket, err := TicketBytes(res.BillID)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Latte (Large) [LAT-L]", "  + Extra shot x2"} {
		if !bytes.Contains(ticket, []byte(want)) {
			t.Errorf("ticket missing %q:\n%s", want, ticket)
		}
	}
	kot, err := PrintKOT(res.OrderID, nil)
	if err != nil {
		t.Fatal(err)
	}
	if kot.Path == "" {
		t.Fatal("KOT path empty")
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(kot.Path), filepath.Base(kot.Path)))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Latte (Large) [LAT-L]", "  + Extra shot x2"} {
		if !bytes.Contains(data, []byte(want)) {
			t.Errorf("KOT missing %q:\n%s", want, data)
		}
	}
}
