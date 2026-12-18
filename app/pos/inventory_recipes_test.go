package pos

import (
	"database/sql"
	"encoding/json"
	"strings"
	"testing"

	"app/inventory"
	"app/refunds"
	"app/store"
)

func setupRecipeStockFixture(t *testing.T) *sql.DB {
	t.Helper()
	db := setupAddonStockFixture(t)
	if err := inventory.EnsureSchema(db); err != nil {
		t.Fatal(err)
	}
	ensureCol := func(table, col, def string) {
		cols, err := store.ColumnSet(db, table)
		if err != nil {
			t.Fatal(err)
		}
		if !cols[col] {
			if _, err := db.Exec("ALTER TABLE " + table + " ADD COLUMN " + col + " " + def); err != nil {
				t.Fatal(err)
			}
		}
	}
	ensureCol("order_items", "recipe_snapshot", "TEXT DEFAULT NULL")
	if _, err := db.Exec(`DELETE FROM recipe_items`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM recipes`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM supplies`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO supplies (id, name, base_unit, stock_quantity, is_active, created_at, updated_at)
		VALUES ('sup-rec-beans', 'Beans', 'g', 1000, 1, datetime('now'), datetime('now')),
		('sup-rec-milk', 'Milk', 'ml', 5000, 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE product_variants SET track_inventory = 0, stock_quantity = 0,
		recipe_multiplier = 2 WHERE id = 'var-stock-large'`); err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.SaveRecipe(inventory.RecipeInput{
		ProductID: "prod-demo-butter-chicken",
		Items: []inventory.RecipeItemInput{
			{SupplyID: "sup-rec-beans", Quantity: 18, Unit: "g"},
			{SupplyID: "sup-rec-milk", Quantity: 200, Unit: "ml"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestSaleCancelVoidAndRefundMoveRecipeSupplyStock(t *testing.T) {
	db := setupRecipeStockFixture(t)
	owner := gapOwnerID(t, store.DBPath())
	input := QuoteInput{
		Items:     []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 2, VariantID: "var-stock-large"}},
		OrderType: "takeaway",
	}
	// Sale: 2 servings x variant portion 2 x (18 g beans, 200 ml milk).
	created, err := StartOrder(input, "tbl-1c27b5d3", "1")
	if err != nil {
		t.Fatal(err)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = 'sup-rec-beans'`); got != 928 {
		t.Fatalf("beans after sale = %v, want 928", got)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = 'sup-rec-milk'`); got != 4200 {
		t.Fatalf("milk after sale = %v, want 4200", got)
	}
	var itemID int64
	var snapshot string
	if err := db.QueryRow(`SELECT id, COALESCE(recipe_snapshot, '') FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`,
		created.OrderID).Scan(&itemID, &snapshot); err != nil {
		t.Fatal(err)
	}
	snap := inventory.ParseRecipeSnapshot(snapshot)
	componentQty := func(id string) float64 {
		if snap == nil {
			return -1
		}
		for _, c := range snap.Components {
			if c.SupplyID == id {
				return c.Quantity
			}
		}
		return -1
	}
	if snap == nil || len(snap.Components) != 2 || componentQty("sup-rec-beans") != 72 || componentQty("sup-rec-milk") != 800 {
		t.Fatalf("stored recipe snapshot = %s", snapshot)
	}
	if _, err := db.Exec(`UPDATE order_items SET recipe_snapshot = ? WHERE id = ?`, snapshot, itemID); err != nil {
		t.Fatal(err)
	}
	var beanDelta, milkDelta, beanAfter float64
	var beanType, beanReason, refType, refID, unit string
	if err := db.QueryRow(`SELECT quantity_delta, movement_type, reason, reference_type, reference_id, stock_after, unit
		FROM supply_movements WHERE supply_id = 'sup-rec-beans' ORDER BY id DESC LIMIT 1`).
		Scan(&beanDelta, &beanType, &beanReason, &refType, &refID, &beanAfter, &unit); err != nil {
		t.Fatal(err)
	}
	if beanDelta != -72 || beanType != "recipe_depletion" || beanReason != "Recipe depletion" ||
		refType != "order_item" || refID != itoa64(itemID) || beanAfter != 928 || unit != "g" {
		t.Fatalf("beans movement = %v %q %q %q/%q after %v unit %q", beanDelta, beanType, beanReason, refType, refID, beanAfter, unit)
	}
	if err := db.QueryRow(`SELECT quantity_delta FROM supply_movements WHERE supply_id = 'sup-rec-milk' ORDER BY id DESC LIMIT 1`).
		Scan(&milkDelta); err != nil || milkDelta != -800 {
		t.Fatalf("milk movement delta = %v, %v; want -800", milkDelta, err)
	}

	// Cancel of a pending item restores the snapshot (main/routes/orders.ts:1450-1456).
	if _, err := RemoveOrderItem(owner, created.OrderID, itemID, "customer changed mind", "", ""); err != nil {
		t.Fatal(err)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = 'sup-rec-beans'`); got != 1000 {
		t.Fatalf("beans after cancel = %v, want 1000", got)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = 'sup-rec-milk'`); got != 5000 {
		t.Fatalf("milk after cancel = %v, want 5000", got)
	}
	var restoreDelta float64
	var restoreType, restoreReason, restoreRefType, restoreRefID string
	if err := db.QueryRow(`SELECT quantity_delta, movement_type, reason, reference_type, reference_id
		FROM supply_movements WHERE supply_id = 'sup-rec-beans' ORDER BY id DESC LIMIT 1`).
		Scan(&restoreDelta, &restoreType, &restoreReason, &restoreRefType, &restoreRefID); err != nil {
		t.Fatal(err)
	}
	if restoreDelta != 72 || restoreType != "recipe_restore" || restoreReason != "Recipe restore" ||
		restoreRefType != "order_item" || !strings.HasPrefix(restoreRefID, itoa64(itemID)+":") {
		t.Fatalf("restore movement = %v %q %q %q/%q", restoreDelta, restoreType, restoreReason, restoreRefType, restoreRefID)
	}

	// A void restores nothing (main/routes/orders.ts:6619-6637).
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
	if got := stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = 'sup-rec-beans'`); got != 928 {
		t.Fatalf("beans after void = %v, want 928", got)
	}
	var voidRestores int
	if err := db.QueryRow(`SELECT COUNT(*) FROM supply_movements WHERE movement_type = 'recipe_restore'
		AND reference_id LIKE ?`, itoa64(item2)+":%").Scan(&voidRestores); err != nil {
		t.Fatal(err)
	}
	if voidRestores != 0 {
		t.Fatalf("recipe restore rows after void = %d, want 0", voidRestores)
	}

	// A refund restores no recipe supply stock (main/services/refund.ts:712-735).
	paid, err := Checkout(input, "tbl-1c27b5d3", "1", 100000)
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
	beansBeforeRefund := stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = 'sup-rec-beans'`)
	recipeRestoresBefore, err := countRecipeRestores(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := refunds.Create(owner, refunds.Input{
		BillID: paid.BillID, OrderItemID: item3, Method: "cash", Reason: "returned", ApproverID: owner, Pin: "1234",
	}); err != nil {
		t.Fatal(err)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = 'sup-rec-beans'`); got != beansBeforeRefund {
		t.Fatalf("beans after refund = %v, want %v", got, beansBeforeRefund)
	}
	recipeRestoresAfter, err := countRecipeRestores(db)
	if err != nil {
		t.Fatal(err)
	}
	if recipeRestoresAfter != recipeRestoresBefore {
		t.Fatalf("recipe restore rows after refund = %d, want %d", recipeRestoresAfter, recipeRestoresBefore)
	}
}

func countRecipeRestores(db *sql.DB) (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM supply_movements WHERE movement_type = 'recipe_restore'`).Scan(&n)
	return n, err
}

func TestInactiveRecipeAndPlainProductDepleteNothing(t *testing.T) {
	db := setupRecipeStockFixture(t)
	if _, err := inventory.SaveRecipe(inventory.RecipeInput{
		ProductID: "prod-demo-butter-chicken", IsActive: boolPtr(false),
		Items: []inventory.RecipeItemInput{{SupplyID: "sup-rec-beans", Quantity: 18, Unit: "g"}},
	}); err != nil {
		t.Fatal(err)
	}
	created, err := StartOrder(QuoteInput{
		Items:     []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1, VariantID: "var-stock-large"}},
		OrderType: "takeaway",
	}, "tbl-1c27b5d3", "1")
	if err != nil {
		t.Fatal(err)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = 'sup-rec-beans'`); got != 1000 {
		t.Fatalf("beans after inactive-recipe sale = %v, want 1000", got)
	}
	var snapshot sql.NullString
	if err := db.QueryRow(`SELECT recipe_snapshot FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`,
		created.OrderID).Scan(&snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Valid && snapshot.String != "" {
		b, _ := json.Marshal(snapshot.String)
		t.Fatalf("inactive recipe must store no snapshot, got %s", b)
	}
	if _, err := db.Exec(`DELETE FROM recipes`); err != nil {
		t.Fatal(err)
	}
	if _, err := StartOrder(QuoteInput{
		Items:     []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1, VariantID: "var-stock-large"}},
		OrderType: "takeaway",
	}, "tbl-1c27b5d3", "1"); err != nil {
		t.Fatal(err)
	}
	if got := stockValue(t, db, `SELECT stock_quantity FROM supplies WHERE id = 'sup-rec-beans'`); got != 1000 {
		t.Fatalf("beans after product-without-recipe sale = %v, want 1000", got)
	}
}
