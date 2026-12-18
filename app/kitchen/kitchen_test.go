package kitchen_test

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	"app/internal/testdb"
	"app/kitchen"
	"app/store"

	_ "github.com/ncruces/go-sqlite3/driver"
)

const (
	chefID   = "u-chef-kds"
	serverID = "u-server-kds"
)

// seed writes the golden fixture: two stations on two categories, one chef
// assigned to the grill station, and one open order with a kitchen item, a
// second station's item, a voided item and a cancelled item.
func seed(t *testing.T) (db *sql.DB, itemGrill, itemCold, itemVoid, itemCancelled, orderID int64) {
	t.Helper()
	testdb.Copy(t)
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	hasCol := func(table, col string) bool {
		cols, err := store.ColumnSet(db, table)
		return err == nil && cols[col]
	}
	exec := func(q string, args ...any) sql.Result {
		t.Helper()
		res, err := db.Exec(q, args...)
		if err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
		return res
	}
	mustExec := func(q string, args ...any) {
		t.Helper()
		exec(q, args...)
	}
	lastID := func(q string, args ...any) int64 {
		t.Helper()
		id, _ := exec(q, args...).LastInsertId()
		return id
	}
	mustExec(`INSERT OR REPLACE INTO users (id, name, email, password, role, pin_hash, is_active, created_at, updated_at)
		VALUES (?, 'Kds Chef', 'kds-chef@test.local', 'x', 'chef', 'x', 1, datetime('now'), datetime('now'))`, chefID)
	mustExec(`INSERT OR REPLACE INTO users (id, name, email, password, role, pin_hash, is_active, created_at, updated_at)
		VALUES (?, 'Kds Server', 'kds-server@test.local', 'x', 'server', 'x', 1, datetime('now'), datetime('now'))`, serverID)
	mustExec(`INSERT OR REPLACE INTO categories (id, name, is_active, created_at, updated_at)
		VALUES ('cat-kds-grill', 'Grill', 1, datetime('now'), datetime('now'))`)
	mustExec(`INSERT OR REPLACE INTO categories (id, name, is_active, created_at, updated_at)
		VALUES ('cat-kds-cold', 'Cold', 1, datetime('now'), datetime('now'))`)
	mustExec(`INSERT OR REPLACE INTO products (id, category_id, name, price, is_active, created_at, updated_at)
		VALUES ('prod-kds-steak', 'cat-kds-grill', 'Steak', 10, 1, datetime('now'), datetime('now'))`)
	mustExec(`INSERT OR REPLACE INTO products (id, category_id, name, price, is_active, created_at, updated_at)
		VALUES ('prod-kds-salad', 'cat-kds-cold', 'Salad', 5, 1, datetime('now'), datetime('now'))`)
	for _, st := range []struct{ id, name, cats string }{
		{"st-kds-grill", "Grill Station", `["cat-kds-grill"]`},
		{"st-kds-cold", "Cold Station", `["cat-kds-cold"]`},
	} {
		mustExec(`INSERT OR REPLACE INTO kitchen_stations (id, name, category_ids, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, 1, 1, datetime('now'), datetime('now'))`, st.id, st.name, st.cats)
	}
	mustExec(`DELETE FROM station_users WHERE user_id = ?`, chefID)
	mustExec(`INSERT INTO station_users (user_id, station_id, created_at) VALUES (?, 'st-kds-grill', datetime('now'))`, chefID)
	mustExec(`UPDATE users SET station_assignments_configured = 1 WHERE id = ?`, chefID)

	orderID = lastID(`INSERT INTO orders (order_number, type, status, created_at, updated_at)
		VALUES ('KDS-1', 'dine_in', 'pending', datetime('now'), datetime('now'))`)
	if hasCol("orders", "release_status") {
		mustExec(`UPDATE orders SET release_status = 'released' WHERE id = ?`, orderID)
	}
	itemGrill = insertItem(t, db, hasCol, orderID, "prod-kds-steak", "Steak", "pending", true, "")
	itemCold = insertItem(t, db, hasCol, orderID, "prod-kds-salad", "Salad", "pending", true, "")
	// Voided 20 min ago: past the 15 min grace period, so the board drops it
	// (isVoidedItemKdsVisible, main/db.ts:12505).
	itemVoid = insertItem(t, db, hasCol, orderID, "prod-kds-steak", "Steak", "voided", true, "2000-01-01 00:00:00")
	itemCancelled = insertItem(t, db, hasCol, orderID, "prod-kds-steak", "Steak", "cancelled", true, "")
	return db, itemGrill, itemCold, itemVoid, itemCancelled, orderID
}

func insertItem(t *testing.T, db *sql.DB, hasCol func(string, string) bool, orderID int64,
	productID, name, status string, requiresKitchen bool, voidedAt string) int64 {
	t.Helper()
	var res sql.Result
	var err error
	if hasCol("order_items", "requires_kitchen") {
		res, err = db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity,
			subtotal, total, status, requires_kitchen, voided_at, created_at, updated_at)
			VALUES (?, ?, ?, 10, 1, 10, 10, ?, ?, NULLIF(?, ''), datetime('now'), datetime('now'))`,
			orderID, productID, name, status, requiresKitchen, voidedAt)
	} else {
		res, err = db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity,
			subtotal, total, status, voided_at, created_at, updated_at)
			VALUES (?, ?, ?, 10, 1, 10, 10, ?, NULLIF(?, ''), datetime('now'), datetime('now'))`,
			orderID, productID, name, status, voidedAt)
	}
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func wantErr(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func storedStatus(t *testing.T, db *sql.DB, itemID int64) string {
	t.Helper()
	var s string
	if err := db.QueryRow(`SELECT status FROM order_items WHERE id = ?`, itemID).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

// The moves of FloCafe's PATCH /api/kds/items/:id/status (main/routes/kds.ts:508).
func TestItemStatusMoves(t *testing.T) {
	db, item, _, _, _, _ := seed(t)
	steps := []struct{ status, expected, want string }{
		{"preparing", "", "preparing"},
		{"ready", "preparing", "ready"},
		{"served", "ready", "served"},
		{"pending", "", "pending"}, // KDS accepts any of the four statuses
	}
	for _, st := range steps {
		got, err := kitchen.UpdateItemStatusAs(chefID, item, st.status, st.expected)
		if err != nil {
			t.Fatalf("move to %s: %v", st.status, err)
		}
		if got.Status != st.want || storedStatus(t, db, item) != st.want {
			t.Fatalf("move to %s: returned %q stored %q", st.status, got.Status, storedStatus(t, db, item))
		}
	}
}

// The refusals of main/routes/kds.ts:508-727, in FloCafe's order and words.
func TestItemStatusRefusals(t *testing.T) {
	db, item, itemCold, itemVoid, itemCancelled, _ := seed(t)
	hasReq := func() bool {
		cols, err := store.ColumnSet(db, "order_items")
		return err == nil && cols["requires_kitchen"]
	}

	_, err := kitchen.UpdateItemStatusAs(serverID, item, "preparing", "")
	wantErr(t, err, "Insufficient permissions")

	_, err = kitchen.UpdateItemStatusAs(chefID, item, "", "")
	wantErr(t, err, "Status is required")
	_, err = kitchen.UpdateItemStatusAs(chefID, item, "cooking", "")
	wantErr(t, err, "Invalid status. Use: pending, preparing, ready, served")
	_, err = kitchen.UpdateItemStatusAs(chefID, item, "preparing", "cooking")
	wantErr(t, err, "Invalid expected status. Use: pending, preparing, ready, served")

	_, err = kitchen.UpdateItemStatusAs(chefID, 999999, "preparing", "")
	wantErr(t, err, "Order item not found")

	_, err = kitchen.UpdateItemStatusAs(chefID, itemVoid, "preparing", "")
	wantErr(t, err, "This item has been voided and can no longer be updated")
	_, err = kitchen.UpdateItemStatusAs(chefID, itemCancelled, "preparing", "")
	wantErr(t, err, "This terminal item cannot be updated from KDS")

	// An item of another station's category is not the chef's to move
	// (isKdsStationItemAllowed, main/db.ts:6262).
	_, err = kitchen.UpdateItemStatusAs(chefID, itemCold, "preparing", "")
	wantErr(t, err, "Not authorized to update this item")
	if storedStatus(t, db, item) != "pending" || storedStatus(t, db, itemCold) != "pending" {
		t.Fatalf("a refused call must not write; status = %q", storedStatus(t, db, item))
	}

	if hasReq() {
		made := insertItem(t, db, func(tb, c string) bool { return true }, 1, "prod-kds-steak", "Ready made", "pending", false, "")
		_, err = kitchen.UpdateItemStatusAs(chefID, made, "preparing", "")
		wantErr(t, err, "Ready-made items do not go through the kitchen and cannot be updated from KDS")
	}
}

// A second screen that expects the old status gets FloCafe's conflict answer
// (STATUS_CONFLICT, main/routes/kds.ts:718).
func TestItemStatusConflict(t *testing.T) {
	db, item, _, _, _, _ := seed(t)
	if _, err := kitchen.UpdateItemStatusAs(chefID, item, "preparing", "pending"); err != nil {
		t.Fatal(err)
	}
	// Screen B still shows the item as pending.
	_, err := kitchen.UpdateItemStatusAs(chefID, item, "ready", "pending")
	wantErr(t, err, "Item status changed; refresh and try again")
	if got := storedStatus(t, db, item); got != "preparing" {
		t.Fatalf("conflict wrote %q, want preparing", got)
	}
	// Screen B refreshes and the move with the fresh status succeeds.
	if _, err := kitchen.UpdateItemStatusAs(chefID, item, "ready", "preparing"); err != nil {
		t.Fatal(err)
	}
	if got := storedStatus(t, db, item); got != "ready" {
		t.Fatalf("status = %q, want ready", got)
	}
}

// Station routing: the chef sees the grill station's items only
// (main/routes/kds.ts:114-287, main/db.ts:6195-6281).
func TestStationFilter(t *testing.T) {
	_, itemGrill, itemCold, itemVoid, itemCancelled, orderID := seed(t)
	view, err := kitchen.ListOrdersAs(chefID)
	if err != nil {
		t.Fatal(err)
	}
	if len(view.Orders) != 1 || view.Orders[0].ID != orderID {
		t.Fatalf("orders = %+v, want one order %d", view.Orders, orderID)
	}
	ids := []int64{}
	for _, it := range view.Orders[0].Items {
		ids = append(ids, it.ID)
	}
	if len(ids) != 1 || ids[0] != itemGrill {
		t.Fatalf("chef items = %v, want only %d (not cold %d, voided %d, cancelled %d)", ids, itemGrill, itemCold, itemVoid, itemCancelled)
	}
	if view.Counts["pending"] != 1 {
		t.Fatalf("counts = %v, want one pending", view.Counts)
	}
	// The cold station belongs to another chef.
	_, err = kitchen.GetDisplayAs(chefID, "st-kds-cold")
	wantErr(t, err, "You are not assigned to this kitchen station")
	// The chef's own station shows the ticket.
	display, err := kitchen.GetDisplayAs(chefID, "st-kds-grill")
	if err != nil {
		t.Fatal(err)
	}
	if display.Station.ID != "st-kds-grill" || len(display.Orders) != 1 || len(display.Orders[0].Items) != 1 {
		t.Fatalf("display = %+v", display)
	}
	_, err = kitchen.GetDisplayAs(chefID, "")
	wantErr(t, err, "station_id is required")
	_, err = kitchen.GetDisplayAs(chefID, "st-kds-missing")
	wantErr(t, err, "Kitchen station not found")
}

// An owner is unrestricted: sees both stations' items.
func TestOwnerSeesEveryStation(t *testing.T) {
	_, _, _, _, _, _ = seed(t)
	view, err := kitchen.ListOrdersAs("f6b9ae83-0e5e-49aa-acf9-d867be72185f")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, o := range view.Orders {
		n += len(o.Items)
	}
	if n < 2 {
		t.Fatalf("owner items = %d, want the grill and cold items", n)
	}
}
