package orders

import (
	"database/sql"
	"strings"
	"testing"

	"app/pos"
)

const waiterOwner = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func seedRoleUser(t *testing.T, dbFile, id, role string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT OR REPLACE INTO users (id, name, email, password, role, is_active)
		VALUES (?, ?, ?, 'x', ?, 1)`, id, id, id+"@test.local", role); err != nil {
		t.Fatal(err)
	}
}

func newDineIn(t *testing.T, item pos.OrderItemInput) pos.OrderCreated {
	t.Helper()
	if item.TaxType == "" {
		item.TaxType = "none"
	}
	if item.TaxBreakdownJSON == "" {
		item.TaxBreakdownJSON = "[]"
	}
	if item.Total == 0 {
		item.Total = item.UnitPrice * float64(item.Quantity)
	}
	if item.Subtotal == 0 {
		item.Subtotal = item.Total
	}
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: item.Subtotal,
		Total: item.Total, PayableTotal: item.Total, Items: []pos.OrderItemInput{item},
	})
	if err != nil {
		t.Fatal(err)
	}
	return created
}

// FloCafe GET /api/orders (main/routes/orders.ts:741) with the waiter app's
// filters (status=pending,preparing,ready,served, type=dine_in) and items
// hydrated (main/db.ts batchHydrateOrders).
func TestListOpenOrdersWithItems(t *testing.T) {
	dbFile := copyDB(t)
	open := newDineIn(t, pos.OrderItemInput{
		ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 320, Quantity: 2,
		SpecialInstructions: "no chili", VariantSelectionJSON: `{"id":"v1","name":"Large"}`,
		Addons: []pos.OrderItemAddon{{Name: "Oat milk", Price: 30, Quantity: 1}},
	})
	// Terminal orders stay out of the waiter's open list.
	done := seed(t, dbFile, "ORD-DONE", "completed", "2026-01-01 00:00:00", 320, 0, 0, true)
	cancelled := seed(t, dbFile, "ORD-CANC", "cancelled", "2026-01-01 00:00:01", 320, 0, 0, false)
	_ = done
	_ = cancelled

	list, err := ListOpenOrders(waiterOwner, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != open.OrderID {
		t.Fatalf("open orders = %+v, want only order %d", list, open.OrderID)
	}
	o := list[0]
	if o.OrderNumber != open.OrderNumber || o.TableID != "tbl-1c27b5d3" || o.TableName != "1" || o.Type != "dine_in" || o.Status != "pending" {
		t.Fatalf("order fields = %+v", o)
	}
	if len(o.Items) != 1 {
		t.Fatalf("items = %+v", o.Items)
	}
	it := o.Items[0]
	if it.ProductName != "Butter Chicken" || it.Quantity != 2 || it.Status != "pending" ||
		it.SpecialInstructions != "no chili" || it.VariantName != "Large" {
		t.Fatalf("item = %+v", it)
	}
	if len(it.Addons) != 1 || it.Addons[0] != "Oat milk" {
		t.Fatalf("item addons = %+v", it.Addons)
	}

	// A table filter narrows the list like FloCafe's table_id query.
	none, err := ListOpenOrders(waiterOwner, "missing")
	if err != nil || len(none) != 0 {
		t.Fatalf("filtered list = %+v err=%v", none, err)
	}
	// FloCafe GET /api/orders requires orders.read (orders.ts:744).
	seedRoleUser(t, dbFile, "u-chef-open", "chef")
	if _, err := ListOpenOrders("u-chef-open", ""); err == nil || !strings.Contains(err.Error(), "Insufficient permissions") {
		t.Fatalf("chef list open orders err = %v", err)
	}
	if _, err := ListOpenOrders("", ""); err == nil {
		t.Fatal("empty actor accepted")
	}
}

// FloCafe PATCH /api/order-items/:id/status (main/routes/order-items.ts:74).
func TestSetItemStatusPortsFloCafe(t *testing.T) {
	dbFile := copyDB(t)
	created := newDineIn(t, pos.OrderItemInput{
		ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 320, Quantity: 1,
	})
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var itemID int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ?`, created.OrderID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	itemStatus := func() string {
		var s string
		if err := db.QueryRow(`SELECT status FROM order_items WHERE id = ?`, itemID).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	orderStatus := func() string {
		var s string
		if err := db.QueryRow(`SELECT status FROM orders WHERE id = ?`, created.OrderID).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	// Permission: kitchen.status.update (order-items.ts:76).
	seedRoleUser(t, dbFile, "u-server-status", "server")
	if _, err := SetItemStatus("u-server-status", itemID, "preparing", "pending"); err == nil || !strings.Contains(err.Error(), "Insufficient permissions") {
		t.Fatalf("server role err = %v", err)
	}
	// Valid status list (order-items.ts:109, 116).
	if _, err := SetItemStatus(waiterOwner, itemID, "cooking", ""); err == nil || !strings.Contains(err.Error(), "Invalid status. Use: pending, preparing, ready, served") {
		t.Fatalf("invalid status err = %v", err)
	}
	if _, err := SetItemStatus(waiterOwner, itemID, "preparing", "cooking"); err == nil || !strings.Contains(err.Error(), "Invalid expected status. Use: pending, preparing, ready, served") {
		t.Fatalf("invalid expected err = %v", err)
	}
	if _, err := SetItemStatus(waiterOwner, 999999, "ready", ""); err == nil || !strings.Contains(err.Error(), "Order item not found") {
		t.Fatalf("missing item err = %v", err)
	}
	// Expected status mismatch refuses and writes nothing (order-items.ts:328-337, 477-480).
	if _, err := SetItemStatus(waiterOwner, itemID, "served", "ready"); err == nil || !strings.Contains(err.Error(), "Item status changed; refresh and try again") {
		t.Fatalf("expected mismatch err = %v", err)
	}
	if itemStatus() != "pending" {
		t.Fatalf("item changed on conflict: %s", itemStatus())
	}

	// pending -> preparing -> ready (expected status each time) and order status follows items.
	if res, err := SetItemStatus(waiterOwner, itemID, "preparing", "pending"); err != nil || res.Status != "preparing" || res.OrderStatus != "preparing" {
		t.Fatalf("preparing = %+v err=%v", res, err)
	}
	if itemStatus() != "preparing" || orderStatus() != "preparing" {
		t.Fatalf("after preparing: item=%s order=%s", itemStatus(), orderStatus())
	}
	if res, err := SetItemStatus(waiterOwner, itemID, "ready", "preparing"); err != nil || res.Status != "ready" || res.OrderStatus != "ready" {
		t.Fatalf("ready = %+v err=%v", res, err)
	}
	if res, err := SetItemStatus(waiterOwner, itemID, "served", "ready"); err != nil || res.Status != "served" || res.OrderStatus != "served" {
		t.Fatalf("served = %+v err=%v", res, err)
	}
	if itemStatus() != "served" || orderStatus() != "served" {
		t.Fatalf("after served: item=%s order=%s", itemStatus(), orderStatus())
	}
}

// kitchen.status.update is KITCHEN only by default (FloCafe
// shared/permissions.ts:378, main/routes/kds.ts:510). A server user gets the
// refusal; when the store grants the permission, the same user passes.
func TestServedRequiresKitchenStatusUpdate(t *testing.T) {
	dbFile := copyDB(t)
	seedRoleUser(t, dbFile, "u-server-gate", "server")
	created := newDineIn(t, pos.OrderItemInput{
		ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 60, Quantity: 1,
	})
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var itemID int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ?`, created.OrderID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	itemStatus := func() string {
		var s string
		if err := db.QueryRow(`SELECT status FROM order_items WHERE id = ?`, itemID).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	if _, err := SetItemStatus("u-server-gate", itemID, "ready", "pending"); err == nil || !strings.Contains(err.Error(), "Insufficient permissions") {
		t.Fatalf("server served err = %v, want Insufficient permissions", err)
	}
	if itemStatus() != "pending" {
		t.Fatalf("server changed the item: %s", itemStatus())
	}

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS user_permission_overrides (
		user_id TEXT NOT NULL, permission_id TEXT NOT NULL, effect TEXT NOT NULL,
		updated_by TEXT NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, PRIMARY KEY (user_id, permission_id))`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT OR REPLACE INTO user_permission_overrides
		(user_id, permission_id, effect, updated_by)
		VALUES ('u-server-gate', 'kitchen.status.update', 'allow', ?)`, waiterOwner); err != nil {
		t.Fatal(err)
	}
	if _, err := SetItemStatus("u-server-gate", itemID, "preparing", "pending"); err != nil {
		t.Fatalf("granted server preparing: %v", err)
	}
	if _, err := SetItemStatus("u-server-gate", itemID, "ready", "preparing"); err != nil {
		t.Fatalf("granted server ready: %v", err)
	}
	if res, err := SetItemStatus("u-server-gate", itemID, "served", "ready"); err != nil || res.Status != "served" {
		t.Fatalf("granted server served = %+v err=%v", res, err)
	}
	if itemStatus() != "served" {
		t.Fatalf("granted server item = %s, want served", itemStatus())
	}
}

func TestSetItemStatusRefusals(t *testing.T) {
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	cases := []struct {
		status string
		want   string
	}{
		{"voided", "This item has been voided and can no longer be updated"},
		{"void_adjustment", "This bill adjustment cannot be updated from KDS"},
		{"completed", "This terminal item cannot be updated from KDS"},
		{"cancelled", "This terminal item cannot be updated from KDS"},
		{"refunded", "This terminal item cannot be updated from KDS"},
	}
	for i, tc := range cases {
		created := newDineIn(t, pos.OrderItemInput{
			ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 60, Quantity: 1,
		})
		var itemID int64
		if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ?`, created.OrderID).Scan(&itemID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE order_items SET status = ? WHERE id = ?`, tc.status, itemID); err != nil {
			t.Fatal(err)
		}
		if _, err := SetItemStatus(waiterOwner, itemID, "ready", ""); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("case %d (%s): err = %v, want %q", i, tc.status, err, tc.want)
		}
	}

	// A ready-made item does not go through the kitchen (order-items.ts:315).
	created := newDineIn(t, pos.OrderItemInput{
		ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 60, Quantity: 1,
	})
	var itemID int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ?`, created.OrderID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	var hasKitchen bool
	_ = db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('order_items') WHERE name = 'requires_kitchen'`).Scan(&hasKitchen)
	if hasKitchen {
		if _, err := db.Exec(`UPDATE order_items SET requires_kitchen = 0 WHERE id = ?`, itemID); err != nil {
			t.Fatal(err)
		}
		if _, err := SetItemStatus(waiterOwner, itemID, "ready", ""); err == nil || !strings.Contains(err.Error(), "Ready-made items do not go through the kitchen") {
			t.Fatalf("ready-made err = %v", err)
		}
		// A scheduled order that is not released refuses (order-items.ts:285).
		if _, err := db.Exec(`UPDATE order_items SET requires_kitchen = 1 WHERE id = ?`, itemID); err != nil {
			t.Fatal(err)
		}
		var hasRelease bool
		_ = db.QueryRow(`SELECT COUNT(*) FROM pragma_table_info('orders') WHERE name = 'release_status'`).Scan(&hasRelease)
		if hasRelease {
			if _, err := db.Exec(`UPDATE orders SET release_status = 'scheduled' WHERE id = ?`, created.OrderID); err != nil {
				t.Fatal(err)
			}
			if _, err := SetItemStatus(waiterOwner, itemID, "ready", ""); err == nil || !strings.Contains(err.Error(), "Scheduled order") {
				t.Fatalf("unreleased err = %v", err)
			}
		}
	}
	// Orphaned item: parent order is gone.
	if _, err := db.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal, total, status)
		VALUES (999999, 'prod-demo-cola', 'Cola', 60, 1, 60, 60, 'pending')`); err != nil {
		t.Fatal(err)
	}
	var orphanID int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = 999999`).Scan(&orphanID); err != nil {
		t.Fatal(err)
	}
	if _, err := SetItemStatus(waiterOwner, orphanID, "ready", ""); err == nil || !strings.Contains(err.Error(), "Order item is not attached to an order") {
		t.Fatalf("orphan err = %v", err)
	}
}
