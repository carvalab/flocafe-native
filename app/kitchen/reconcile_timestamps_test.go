package kitchen_test

import (
	"database/sql"
	"testing"

	"app/kitchen"
)

func orderTimes(t *testing.T, db *sql.DB, orderID int64) (status string, cooking, ready, served sql.NullString) {
	t.Helper()
	if err := db.QueryRow(`SELECT status, cooking_started_at, ready_at, served_at FROM orders WHERE id = ?`, orderID).
		Scan(&status, &cooking, &ready, &served); err != nil {
		t.Fatal(err)
	}
	return status, cooking, ready, served
}

// FloCafe main/services/orders.ts:446-477: the reconcile sets cooking_started_at,
// ready_at and served_at with the status it writes.
func TestOrderReconcileSetsKdsTimestamps(t *testing.T) {
	db, grill, cold, _, _, orderID := seed(t)
	move := func(item int64, status, expected string) {
		t.Helper()
		if _, err := kitchen.UpdateItemStatusAs(ownerActor, item, status, expected); err != nil {
			t.Fatalf("item %d to %s: %v", item, status, err)
		}
	}

	move(grill, "preparing", "pending")
	move(cold, "preparing", "pending")
	status, cooking, ready, served := orderTimes(t, db, orderID)
	if status != "preparing" || !cooking.Valid || cooking.String == "" || ready.Valid || served.Valid {
		t.Fatalf("preparing: status=%q cooking=%v ready=%v served=%v", status, cooking, ready, served)
	}
	firstCooking := cooking.String

	move(grill, "ready", "preparing")
	move(cold, "ready", "preparing")
	status, cooking, ready, served = orderTimes(t, db, orderID)
	if status != "ready" || !ready.Valid || ready.String == "" || served.Valid || cooking.String != firstCooking {
		t.Fatalf("ready: status=%q cooking=%v ready=%v served=%v", status, cooking, ready, served)
	}

	move(cold, "served", "ready")
	move(grill, "served", "ready")
	status, cooking, ready, served = orderTimes(t, db, orderID)
	if status != "served" || !served.Valid || served.String == "" || !ready.Valid || cooking.String != firstCooking {
		t.Fatalf("served: status=%q cooking=%v ready=%v served=%v", status, cooking, ready, served)
	}

	// ready from served clears served_at (FloCafe main/services/orders.ts:449-460).
	move(cold, "ready", "served")
	status, _, ready, served = orderTimes(t, db, orderID)
	if status != "ready" || served.Valid || !ready.Valid {
		t.Fatalf("ready from served: status=%q ready=%v served=%v", status, ready, served)
	}
	move(cold, "served", "ready")

	// preparing from served keeps the first cooking_started_at and clears ready_at and served_at
	// (FloCafe main/services/orders.ts:463-476).
	if _, err := db.Exec(`UPDATE orders SET cooking_started_at = '2026-01-01 00:00:00' WHERE id = ?`, orderID); err != nil {
		t.Fatal(err)
	}
	move(grill, "preparing", "served")
	status, cooking, ready, served = orderTimes(t, db, orderID)
	if status != "preparing" || cooking.String != "2026-01-01 00:00:00" || ready.Valid || served.Valid {
		t.Fatalf("back to preparing: status=%q cooking=%v ready=%v served=%v", status, cooking, ready, served)
	}
}
