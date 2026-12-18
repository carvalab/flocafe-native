package pos

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"app/catalog"
	"app/refunds"
	"app/store"
)

func setupAddonStockFixture(t *testing.T) *sql.DB {
	t.Helper()
	dbFile := copyDB(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	ensureAddonFixtureTables(t, db)
	if _, err := db.Exec(`UPDATE products SET track_inventory = 0, stock_quantity = 0 WHERE id = 'prod-demo-butter-chicken'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM product_variants WHERE id = 'var-stock-large'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO product_variants (id, product_id, name, sku, price,
		track_inventory, stock_quantity, is_active, sort_order, created_at, updated_at)
		VALUES ('var-stock-large', 'prod-demo-butter-chicken', 'Large', 'BC-L', 320, 1, 5, 1, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM addon_group_product WHERE product_id = 'prod-demo-butter-chicken'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM addons WHERE id = 'ad-stock-shot'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM addon_groups WHERE id = 'ag-stock'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO addon_groups (id, name, is_required, min_selection, max_selection,
		allow_multiple_quantities, is_active, sort_order, created_at, updated_at)
		VALUES ('ag-stock', 'Extras', 0, 0, 5, 1, 1, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO addons (id, addon_group_id, name, price, max_quantity,
		track_inventory, stock_quantity, is_active, sort_order, created_at, updated_at)
		VALUES ('ad-stock-shot', 'ag-stock', 'Stock Shot', 40, NULL, 1, 8, 1, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO addon_group_product (product_id, addon_group_id)
		VALUES ('prod-demo-butter-chicken', 'ag-stock')`); err != nil {
		t.Fatal(err)
	}
	return db
}

func stockValue(t *testing.T, db *sql.DB, query string, args ...any) float64 {
	t.Helper()
	var v float64
	if err := db.QueryRow(query, args...).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func intPtr(v int) *int { return &v }

func TestSaleCancelAndRefundMoveVariantAndAddonStock(t *testing.T) {
	db := setupAddonStockFixture(t)
	owner := gapOwnerID(t, store.DBPath())
	qty := 2
	input := QuoteInput{
		Items: []QuoteItem{{
			ProductID: "prod-demo-butter-chicken", Quantity: 2, VariantID: "var-stock-large",
			Addons: []catalog.AddonSelection{{ID: "ad-stock-shot", Quantity: &qty}},
		}},
		OrderType: "takeaway",
	}
	created, err := StartOrder(input, "tbl-1c27b5d3", "1")
	if err != nil {
		t.Fatal(err)
	}
	// Sale: variant 5 - 2 = 3; add-on 8 - (2 item x 2 add-on) = 4.
	if got := stockValue(t, db, `SELECT stock_quantity FROM product_variants WHERE id = 'var-stock-large'`); got != 3 {
		t.Fatalf("variant stock after sale = %v, want 3", got)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM addons WHERE id = 'ad-stock-shot'`); got != 4 {
		t.Fatalf("addon stock after sale = %v, want 4", got)
	}
	var itemID int64
	var invDeducted float64
	var invProd, invVar sql.NullString
	if err := db.QueryRow(`SELECT id, inventory_deducted_quantity, inventory_product_id, inventory_variant_id
		FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`, created.OrderID).
		Scan(&itemID, &invDeducted, &invProd, &invVar); err != nil {
		t.Fatal(err)
	}
	if invDeducted != 2 || invProd.String != "prod-demo-butter-chicken" || invVar.String != "var-stock-large" {
		t.Fatalf("item inventory = %v %q %q", invDeducted, invProd.String, invVar.String)
	}
	var addonDeducted float64
	if err := db.QueryRow(`SELECT inventory_deducted_quantity FROM order_item_addons WHERE order_item_id = ?`, itemID).Scan(&addonDeducted); err != nil {
		t.Fatal(err)
	}
	if addonDeducted != 4 {
		t.Fatalf("addon inventory_deducted_quantity = %v, want 4", addonDeducted)
	}
	var variantMvs, addonMvs int
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_movements WHERE movement_type = 'sale'
		AND variant_id = 'var-stock-large' AND reference_id = ? AND quantity_delta = -2 AND stock_after = 3`,
		itemID).Scan(&variantMvs); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_movements WHERE movement_type = 'sale'
		AND addon_id = 'ad-stock-shot' AND reference_id = ? AND quantity_delta = -4 AND stock_after = 4`,
		itemID).Scan(&addonMvs); err != nil {
		t.Fatal(err)
	}
	if variantMvs != 1 || addonMvs != 1 {
		t.Fatalf("sale movements variant=%d addon=%d, want 1 each", variantMvs, addonMvs)
	}

	// Cancel restores both pools and writes cancel_restore rows.
	itemCols, err := store.ColumnSet(db, "order_items")
	if err != nil {
		t.Fatal(err)
	}
	if itemCols["requires_kitchen"] {
		if _, err := db.Exec(`UPDATE order_items SET requires_kitchen = 0 WHERE id = ?`, itemID); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := RemoveOrderItem(owner, created.OrderID, itemID, "customer changed mind", "", ""); err != nil {
		t.Fatal(err)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM product_variants WHERE id = 'var-stock-large'`); got != 5 {
		t.Fatalf("variant stock after cancel = %v, want 5", got)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM addons WHERE id = 'ad-stock-shot'`); got != 8 {
		t.Fatalf("addon stock after cancel = %v, want 8", got)
	}
	var restored int
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_movements WHERE movement_type = 'cancel_restore'
		AND reason = 'customer changed mind' AND reference_type = 'order_item'`).Scan(&restored); err != nil {
		t.Fatal(err)
	}
	if restored != 2 {
		t.Fatalf("cancel_restore movements = %d, want 2 (variant and addon)", restored)
	}

	// A void of an in-progress item restores nothing (main/routes/orders.ts:6619-6637).
	order2, err := StartOrder(input, "tbl-1c27b5d3", "1")
	if err != nil {
		t.Fatal(err)
	}
	var item2 int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`, order2.OrderID).Scan(&item2); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE order_items SET status = 'preparing' WHERE id = ?`, item2); err != nil {
		t.Fatal(err)
	}
	if _, err := RemoveOrderItem(owner, order2.OrderID, item2, "spilled", "", "1234"); err != nil {
		t.Fatal(err)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM product_variants WHERE id = 'var-stock-large'`); got != 3 {
		t.Fatalf("variant stock after void = %v, want 3 (void restores nothing)", got)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM addons WHERE id = 'ad-stock-shot'`); got != 4 {
		t.Fatalf("addon stock after void = %v, want 4 (void restores nothing)", got)
	}
	var voidRestores int
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_movements WHERE movement_type = 'cancel_restore'
		AND reference_id LIKE ?`, fmt.Sprintf("%d:%%", item2)).Scan(&voidRestores); err != nil {
		t.Fatal(err)
	}
	if voidRestores != 0 {
		t.Fatalf("void restore movements = %d, want 0", voidRestores)
	}

	// A paid served item refund restores both pools.
	paid, err := Checkout(input, "tbl-1c27b5d3", "1", 10000)
	if err != nil {
		t.Fatal(err)
	}
	var item3 int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`, paid.OrderID).Scan(&item3); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE order_items SET status = 'served' WHERE id = ?`, item3); err != nil {
		t.Fatal(err)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM product_variants WHERE id = 'var-stock-large'`); got != 1 {
		t.Fatalf("variant stock after paid sale = %v, want 1", got)
	}
	if _, err := refunds.Create(owner, refunds.Input{
		BillID: paid.BillID, OrderItemID: item3, Method: "cash", Reason: "returned", ApproverID: owner, Pin: "1234",
	}); err != nil {
		t.Fatal(err)
	}
	// A refund restores add-on pools only (main/services/refund.ts:712-735).
	if got := stockValue(t, db, `SELECT stock_quantity FROM product_variants WHERE id = 'var-stock-large'`); got != 1 {
		t.Fatalf("variant stock after refund = %v, want 1 (refund keeps the product pool)", got)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM addons WHERE id = 'ad-stock-shot'`); got != 4 {
		t.Fatalf("addon stock after refund = %v, want 4", got)
	}
	var refundRestores, refundVariant int
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_movements WHERE movement_type = 'cancel_restore'
		AND reason = 'returned' AND reference_type = 'order_item'`).Scan(&refundRestores); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM inventory_movements WHERE movement_type = 'cancel_restore'
		AND reason = 'returned' AND variant_id IS NOT NULL`).Scan(&refundVariant); err != nil {
		t.Fatal(err)
	}
	if refundRestores != 1 || refundVariant != 0 {
		t.Fatalf("refund restore movements = %d (variant %d), want 1 add-on row and no variant row", refundRestores, refundVariant)
	}
}

func TestSaleRefusesOutOfStockVariantAndAddon(t *testing.T) {
	db := setupAddonStockFixture(t)
	if _, err := db.Exec(`UPDATE product_variants SET stock_quantity = 1 WHERE id = 'var-stock-large'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE addons SET stock_quantity = 1 WHERE id = 'ad-stock-shot'`); err != nil {
		t.Fatal(err)
	}
	var ordersBefore int
	if err := db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&ordersBefore); err != nil {
		t.Fatal(err)
	}
	// Add-on out of stock: 2 items require 2 units, only 1 available.
	if _, err := StartOrder(QuoteInput{Items: []QuoteItem{{
		ProductID: "prod-demo-butter-chicken", Quantity: 2, VariantID: "var-stock-large",
		Addons: []catalog.AddonSelection{{ID: "ad-stock-shot"}},
	}}, OrderType: "takeaway"}, "tbl-1c27b5d3", "1"); err == nil ||
		err.Error() != `Add-on "Stock Shot" is out of stock (requested 2, available 1)` {
		t.Fatalf("addon out of stock err = %v", err)
	}
	// Variant out of stock: 2 items from 1 unit.
	if _, err := StartOrder(QuoteInput{Items: []QuoteItem{{
		ProductID: "prod-demo-butter-chicken", Quantity: 2, VariantID: "var-stock-large",
	}}, OrderType: "takeaway"}, "tbl-1c27b5d3", "1"); err == nil ||
		!strings.Contains(err.Error(), `Insufficient stock for "Butter Chicken" (Large)`) {
		t.Fatalf("variant out of stock err = %v", err)
	}
	var orders int
	if err := db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&orders); err != nil {
		t.Fatal(err)
	}
	if orders != ordersBefore {
		t.Fatalf("orders = %d, want %d (refused sales rolled back)", orders, ordersBefore)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM product_variants WHERE id = 'var-stock-large'`); got != 1 {
		t.Fatalf("variant stock after refused sale = %v, want 1", got)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM addons WHERE id = 'ad-stock-shot'`); got != 1 {
		t.Fatalf("addon stock after refused sale = %v, want 1", got)
	}
}
