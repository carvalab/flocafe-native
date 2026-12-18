package flows

import (
	"context"
	"database/sql"
	"strings"
	"testing"

	"app/internal/testdb"
	"app/store"
)

func tableStatus(t *testing.T, db *sql.DB, id string) string {
	t.Helper()
	var status string
	if err := db.QueryRow(`SELECT status FROM tables WHERE id = ?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

func insertActiveOrder(t *testing.T, db *sql.DB, tableID string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO orders (order_number, table_id, type, status, created_at, updated_at)
		VALUES ('T-1', ?, 'dine_in', 'pending', ?, ?)`, tableID, store.NowDB(), store.NowDB()); err != nil {
		t.Fatal(err)
	}
}

func TestTableSetStatusPortsFloCafeGuards(t *testing.T) {
	testdb.Copy(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	id := "tbl-1c27b5d3"

	// Manual status works and updates updated_at (main/routes/tables.ts:907-916).
	if _, err := TableSetStatus(ctx, db, id, "cleaning", "2026-01-02 03:04:05"); err != nil {
		t.Fatalf("cleaning: %v", err)
	}
	if got := tableStatus(t, db, id); got != "cleaning" {
		t.Fatalf("status = %q, want cleaning", got)
	}
	var updated string
	if err := db.QueryRow(`SELECT updated_at FROM tables WHERE id = ?`, id).Scan(&updated); err != nil {
		t.Fatal(err)
	}
	if updated != "2026-01-02 03:04:05" {
		t.Fatalf("updated_at = %q", updated)
	}

	// An active order allows only occupied (tables.ts:891-896).
	insertActiveOrder(t, db, id)
	_, err = TableSetStatus(ctx, db, id, "available", "")
	if err == nil || !strings.Contains(err.Error(), "Cannot change table status while it has an active order") {
		t.Fatalf("available with active order err = %v", err)
	}
	if _, err := TableSetStatus(ctx, db, id, "occupied", ""); err != nil {
		t.Fatalf("occupied with active order: %v", err)
	}

	// A held order allows only held when there is no active order (tables.ts:898-903).
	if _, err := db.Exec(`UPDATE orders SET status = 'completed' WHERE table_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO held_orders (id, table_id, items, created_at, updated_at)
		VALUES ('ho-test', ?, '[]', ?, ?)`, id, store.NowDB(), store.NowDB()); err != nil {
		t.Fatal(err)
	}
	_, err = TableSetStatus(ctx, db, id, "available", "")
	if err == nil || !strings.Contains(err.Error(), "Cannot change table status while it has a held order") {
		t.Fatalf("available with held order err = %v", err)
	}
	if _, err := TableSetStatus(ctx, db, id, "held", ""); err != nil {
		t.Fatalf("held with held order: %v", err)
	}

	// A deactivated table refuses any status change (tables.ts:874-878).
	if _, err := db.Exec(`UPDATE tables SET is_active = 0 WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	_, err = TableSetStatus(ctx, db, id, "held", "")
	if err == nil || !strings.Contains(err.Error(), "Cannot change status of a deactivated table") {
		t.Fatalf("inactive status change err = %v", err)
	}
	_, err = TableSetStatus(ctx, db, id, "bogus", "")
	if err == nil || !strings.Contains(err.Error(), "Invalid status") {
		t.Fatalf("bogus status err = %v", err)
	}
}

func TestTableArchiveAndHoldStatusWrites(t *testing.T) {
	testdb.Copy(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	id := "tbl-1c27b5d3"

	// held-orders save writes held (main/routes/held-orders.ts:357).
	if _, err := TableHold(ctx, db, id, ""); err != nil {
		t.Fatalf("hold: %v", err)
	}
	if got := tableStatus(t, db, id); got != "held" {
		t.Fatalf("status = %q, want held", got)
	}
	// Delete held order writes available only from held (main/routes/held-orders.ts:419).
	if _, err := TableClearHold(ctx, db, id, ""); err != nil {
		t.Fatalf("clear_hold: %v", err)
	}
	if got := tableStatus(t, db, id); got != "available" {
		t.Fatalf("status = %q, want available", got)
	}
	// Clear hold leaves another status alone, like the WHERE status = held write.
	if _, err := db.Exec(`UPDATE tables SET status = 'cleaning' WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := TableClearHold(ctx, db, id, ""); err != nil {
		t.Fatalf("clear_hold on cleaning: %v", err)
	}
	if got := tableStatus(t, db, id); got != "cleaning" {
		t.Fatalf("status = %q, want cleaning", got)
	}

	// Archive refuses with an active order or a held order (tables.ts:608-624).
	insertActiveOrder(t, db, id)
	_, err = TableArchive(ctx, db, id, "")
	if err == nil || !strings.Contains(err.Error(), "Cannot deactivate table with active orders") {
		t.Fatalf("archive with active order err = %v", err)
	}
	if _, err := db.Exec(`UPDATE orders SET status = 'completed' WHERE table_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO held_orders (id, table_id, items, created_at, updated_at)
		VALUES ('ho-archive', ?, '[]', ?, ?)`, id, store.NowDB(), store.NowDB()); err != nil {
		t.Fatal(err)
	}
	_, err = TableArchive(ctx, db, id, "")
	if err == nil || !strings.Contains(err.Error(), "Cannot deactivate table with held orders") {
		t.Fatalf("archive with held order err = %v", err)
	}
	if _, err := db.Exec(`DELETE FROM held_orders WHERE table_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := TableArchive(ctx, db, id, ""); err != nil {
		t.Fatalf("archive: %v", err)
	}
	if got := tableStatus(t, db, id); got != "available" {
		t.Fatalf("archived status = %q, want available", got)
	}
}

func TestReleaseTablePrefersHeldOrder(t *testing.T) {
	testdb.Copy(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	id := "tbl-1c27b5d3"
	if _, err := db.Exec(`UPDATE tables SET status = 'occupied' WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO held_orders (id, table_id, items, created_at, updated_at)
		VALUES ('ho-release', ?, '[]', ?, ?)`, id, store.NowDB(), store.NowDB()); err != nil {
		t.Fatal(err)
	}
	next, err := ReleaseTableIfUnoccupied(ctx, db, id, "")
	if err != nil || next != "held" {
		t.Fatalf("release with held = %q, %v; want held", next, err)
	}
	if _, err := db.Exec(`DELETE FROM held_orders WHERE table_id = ?`, id); err != nil {
		t.Fatal(err)
	}
	next, err = ReleaseTableIfUnoccupied(ctx, db, id, "")
	if err != nil || next != "available" {
		t.Fatalf("release without held = %q, %v; want available", next, err)
	}
}
