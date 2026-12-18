package tables

import (
	"database/sql"
	"strings"
	"testing"

	"app/internal/testdb"
	"app/store"
)

func ownerID(t *testing.T, db *sql.DB) string {
	t.Helper()
	var id string
	if err := db.QueryRow(`SELECT id FROM users WHERE role = 'owner' AND is_active = 1 AND pin_hash IS NOT NULL LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func open(t *testing.T) *sql.DB {
	t.Helper()
	testdb.Copy(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestCreateUpdateStatusArchive(t *testing.T) {
	db := open(t)
	owner := ownerID(t, db)
	created, err := Create(owner, TableInput{Number: "T-10", Capacity: 4, Floor: "Patio", Section: "A"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(created.ID, "tbl-") || created.Number != "T-10" || created.Name != "T-10" ||
		created.Status != "available" || created.Floor != "Patio" || !created.Active {
		t.Fatalf("created = %+v", created)
	}
	if _, err := Create(owner, TableInput{Number: "T-10", Capacity: 2}); err == nil ||
		!strings.Contains(err.Error(), "Table number already exists") {
		t.Fatalf("duplicate err = %v", err)
	}
	if _, err := Create(owner, TableInput{Number: "T-9", Capacity: -1}); err == nil ||
		!strings.Contains(err.Error(), "Capacity must be a positive whole number") {
		t.Fatalf("capacity err = %v", err)
	}
	updated, err := Update(owner, TableInput{ID: created.ID, Number: "T-11", Capacity: 6, Floor: "Terrace", Section: "B"})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Number != "T-11" || updated.Capacity != 6 || updated.Floor != "Terrace" || updated.Section != "B" {
		t.Fatalf("updated = %+v", updated)
	}
	if err := SetStatus(owner, created.ID, "cleaning", ""); err != nil {
		t.Fatal(err)
	}
	got, err := getTable(owner, created.ID)
	if err != nil || got.Status != "cleaning" {
		t.Fatalf("status after cleaning = %+v, %v", got, err)
	}
	if err := SetStatus(owner, created.ID, "bogus", ""); err == nil ||
		!strings.Contains(err.Error(), "Invalid status") {
		t.Fatalf("bogus status err = %v", err)
	}
	if err := Deactivate(owner, created.ID); err != nil {
		t.Fatal(err)
	}
	got, err = getTable(owner, created.ID)
	if err != nil || got.Active || got.Status != "available" {
		t.Fatalf("after deactivate = %+v, %v", got, err)
	}
	if _, err := Create(owner, TableInput{Number: "T-11", Capacity: 2}); err == nil ||
		!strings.Contains(err.Error(), "already exists but is deactivated") {
		t.Fatalf("inactive duplicate err = %v", err)
	}
	if err := Reactivate(owner, created.ID); err != nil {
		t.Fatal(err)
	}
	got, _ = getTable(owner, created.ID)
	if !got.Active {
		t.Fatalf("reactivate = %+v", got)
	}
}

func TestManualStatusAndArchiveGuardsWithOrders(t *testing.T) {
	db := open(t)
	owner := ownerID(t, db)
	tableID := "tbl-1c27b5d3"
	if _, err := db.Exec(`INSERT INTO orders (order_number, table_id, type, status, created_at, updated_at)
		VALUES ('T-20', ?, 'dine_in', 'pending', ?, ?)`, tableID, store.NowDB(), store.NowDB()); err != nil {
		t.Fatal(err)
	}
	if err := SetStatus(owner, tableID, "available", ""); err == nil ||
		!strings.Contains(err.Error(), "Cannot change table status while it has an active order") {
		t.Fatalf("status with active err = %v", err)
	}
	if err := SetStatus(owner, tableID, "occupied", ""); err != nil {
		t.Fatal(err)
	}
	if err := Deactivate(owner, tableID); err == nil ||
		!strings.Contains(err.Error(), "Cannot deactivate table with active orders") {
		t.Fatalf("archive with active err = %v", err)
	}
	if _, err := db.Exec(`UPDATE orders SET status = 'completed' WHERE table_id = ?`, tableID); err != nil {
		t.Fatal(err)
	}
	heldID, err := SaveHeldOrder(owner, HeldInput{TableID: tableID, Items: `[{"id":"line-1","product":{"id":"prod-demo-butter-chicken"},"quantity":1,"addons":[]}]`})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := getTable(owner, tableID)
	if got.Status != "held" || !got.Held {
		t.Fatalf("held table = %+v", got)
	}
	if err := SetStatus(owner, tableID, "available", ""); err == nil ||
		!strings.Contains(err.Error(), "Cannot change table status while it has a held order") {
		t.Fatalf("status with held err = %v", err)
	}
	if err := Deactivate(owner, tableID); err == nil ||
		!strings.Contains(err.Error(), "Cannot deactivate table with held orders") {
		t.Fatalf("archive with held err = %v", err)
	}
	deleted, err := DeleteHeldOrder(owner, tableID, "wrong-id")
	if err != nil || deleted {
		t.Fatalf("delete wrong held = %v, %v", deleted, err)
	}
	deleted, err = DeleteHeldOrder(owner, tableID, heldID)
	if err != nil || !deleted {
		t.Fatalf("delete held = %v, %v", deleted, err)
	}
	got, _ = getTable(owner, tableID)
	if got.Status != "available" || got.Held {
		t.Fatalf("after held delete = %+v", got)
	}
}

func TestMoveOrderMovesStatusAndOrder(t *testing.T) {
	db := open(t)
	owner := ownerID(t, db)
	source := "tbl-1c27b5d3"
	target, err := Create(owner, TableInput{Number: "T-30", Capacity: 4})
	if err != nil {
		t.Fatal(err)
	}
	res, err := db.Exec(`INSERT INTO orders (order_number, table_id, type, status, created_at, updated_at)
		VALUES ('T-31', ?, 'dine_in', 'pending', ?, ?)`, source, store.NowDB(), store.NowDB())
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	if err := SetStatus(owner, source, "occupied", ""); err != nil {
		t.Fatal(err)
	}
	if err := MoveOrder(owner, source, target.ID, orderID); err != nil {
		t.Fatal(err)
	}
	var movedTable string
	if err := db.QueryRow(`SELECT table_id FROM orders WHERE id = ?`, orderID).Scan(&movedTable); err != nil {
		t.Fatal(err)
	}
	if movedTable != target.ID {
		t.Fatalf("order table = %q, want %q", movedTable, target.ID)
	}
	src, _ := getTable(owner, source)
	dst, _ := getTable(owner, target.ID)
	if src.Status != "available" || dst.Status != "occupied" {
		t.Fatalf("source=%s target=%s", src.Status, dst.Status)
	}
	if dst.ActiveOrder == nil || dst.ActiveOrder.ID != orderID {
		t.Fatalf("target active order = %+v", dst.ActiveOrder)
	}
	// A target with an active order refuses a move.
	if err := MoveOrder(owner, source, target.ID, orderID); err == nil {
		t.Fatal("expected move refusal without source order")
	}
}

func TestReserveAndFloorRenameDelete(t *testing.T) {
	db := open(t)
	owner := ownerID(t, db)
	tableID := "tbl-1c27b5d3"
	if err := SetStatus(owner, tableID, "reserved", ""); err != nil {
		t.Fatal(err)
	}
	if err := SetStatus(owner, tableID, "available", "cust-x"); err == nil ||
		!strings.Contains(err.Error(), "can only be set for a reserved table") {
		t.Fatalf("reservation customer err = %v", err)
	}
	if _, err := db.Exec(`UPDATE tables SET floor = 'Ground' WHERE id = ?`, tableID); err != nil {
		t.Fatal(err)
	}
	if n, err := RenameFloor(owner, "Ground", "Mezzanine"); err != nil || n != 1 {
		t.Fatalf("rename floor = %d, %v", n, err)
	}
	if n, err := DeleteFloor(owner, "Mezzanine"); err != nil || n != 1 {
		t.Fatalf("delete floor = %d, %v", n, err)
	}
}

func TestHeldOrdersSaveListValidationAndDelete(t *testing.T) {
	db := open(t)
	owner := ownerID(t, db)
	created, err := Create(owner, TableInput{Number: "Held-1", Capacity: 4})
	if err != nil {
		t.Fatal(err)
	}
	valid := `[{"id":"line-1","product":{"id":"prod-demo-butter-chicken"},"quantity":1,"addons":[]}]`
	// FloCafe held-orders.ts:66-102 validation.
	if _, err := SaveHeldOrder(owner, HeldInput{TableID: created.ID, Items: `[{"id":"line-1","quantity":1}]`}); err == nil ||
		!strings.Contains(err.Error(), "valid product") {
		t.Fatalf("item without product err = %v", err)
	}
	if _, err := SaveHeldOrder(owner, HeldInput{TableID: created.ID, Items: `[]`}); err == nil ||
		!strings.Contains(err.Error(), "between 1 and 100") {
		t.Fatalf("empty items err = %v", err)
	}
	if _, err := SaveHeldOrder(owner, HeldInput{TableID: created.ID, Items: valid, OrderNotes: strings.Repeat("x", 201)}); err == nil ||
		!strings.Contains(err.Error(), "Order notes exceed maximum length of 200 characters") {
		t.Fatalf("long notes err = %v", err)
	}
	if _, err := SaveHeldOrder(owner, HeldInput{TableID: created.ID, Items: valid, WaivedChargeIDs: []string{"Bad Id"}}); err == nil ||
		!strings.Contains(err.Error(), "valid charge ids") {
		t.Fatalf("bad charge id err = %v", err)
	}
	first, err := SaveHeldOrder(owner, HeldInput{
		TableID: created.ID, Items: valid, GuestCount: 2, OrderNotes: "window",
		WaivedChargeIDs: []string{"service_charge"}, OptedInChargeIDs: []string{"service_charge", "service_charge"},
	})
	if err != nil {
		t.Fatal(err)
	}
	page, err := ListHeldOrders(owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Orders) != 1 || page.SkippedCount != 0 {
		t.Fatalf("held orders = %+v", page)
	}
	got := page.Orders[0]
	hasCharges := hasColumn(db, "held_orders", "waived_charge_ids")
	wantCharges := 0
	if hasCharges {
		wantCharges = 1
	}
	if got.ID != first || got.TableID != created.ID || len(got.Items) != 1 || got.GuestCount != 2 ||
		got.OrderNotes != "window" || got.WaivedChargeIDs == nil || len(got.WaivedChargeIDs) != wantCharges ||
		got.OptedInChargeIDs == nil || len(got.OptedInChargeIDs) != wantCharges {
		t.Fatalf("held order = %+v", got)
	}
	// Saving again on the same table replaces the held row and its id.
	second, err := SaveHeldOrder(owner, HeldInput{TableID: created.ID, Items: valid})
	if err != nil {
		t.Fatal(err)
	}
	if second == first {
		t.Fatal("replace should write a new held order id")
	}
	page, _ = ListHeldOrders(owner)
	if len(page.Orders) != 1 || page.Orders[0].ID != second || page.Orders[0].GuestCount != 1 {
		t.Fatalf("after replace = %+v", page.Orders)
	}
	// A malformed stored row is skipped and counted (held-orders.ts:245-266).
	if _, err := db.Exec(`INSERT INTO held_orders (id, table_id, items, created_at, updated_at)
		VALUES ('ho-bad', 'tbl-bad', 'not-json', ?, ?)`, store.NowDB(), store.NowDB()); err != nil {
		t.Fatal(err)
	}
	page, err = ListHeldOrders(owner)
	if err != nil || len(page.Orders) != 1 || page.SkippedCount != 1 {
		t.Fatalf("malformed row = %+v, %v", page, err)
	}
	if _, err := db.Exec(`DELETE FROM held_orders WHERE id = 'ho-bad'`); err != nil {
		t.Fatal(err)
	}
	// An active order blocks a held cart (held-orders.ts:280-292).
	other, err := Create(owner, TableInput{Number: "Held-2", Capacity: 2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO orders (order_number, table_id, type, status, created_at, updated_at)
		VALUES ('T-HELD', ?, 'dine_in', 'pending', ?, ?)`, other.ID, store.NowDB(), store.NowDB()); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveHeldOrder(owner, HeldInput{TableID: other.ID, Items: valid}); err == nil ||
		!strings.Contains(err.Error(), "Table already has an active order") {
		t.Fatalf("active order err = %v", err)
	}
	if deleted, err := DeleteHeldOrder(owner, created.ID, "wrong-id"); err != nil || deleted {
		t.Fatalf("wrong id delete = %v, %v", deleted, err)
	}
	if deleted, err := DeleteHeldOrder(owner, created.ID, second); err != nil || !deleted {
		t.Fatalf("delete = %v, %v", deleted, err)
	}
	got2, _ := getTable(owner, created.ID)
	if got2.Status != "available" || got2.Held {
		t.Fatalf("table after delete = %+v", got2)
	}
}
