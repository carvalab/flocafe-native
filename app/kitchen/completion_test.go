package kitchen_test

import (
	"database/sql"
	"encoding/json"
	"testing"

	"app/kitchen"

	_ "github.com/ncruces/go-sqlite3/driver"
)

const ownerActor = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func execDB(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
}

func orderState(t *testing.T, db *sql.DB, orderID int64) (status string, completedAt sql.NullString) {
	t.Helper()
	if err := db.QueryRow(`SELECT status, completed_at FROM orders WHERE id = ?`, orderID).Scan(&status, &completedAt); err != nil {
		t.Fatal(err)
	}
	return status, completedAt
}

func serveAll(t *testing.T, itemIDs ...int64) {
	t.Helper()
	for _, id := range itemIDs {
		for _, st := range []string{"preparing", "ready", "served"} {
			if _, err := kitchen.UpdateItemStatusAs(ownerActor, id, st, ""); err != nil {
				t.Fatalf("item %d to %s: %v", id, st, err)
			}
		}
	}
}

func tableInDB(t *testing.T, db *sql.DB, name string) bool {
	t.Helper()
	var n string
	return db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n) == nil
}

// FloCafe main/db.ts:12670-12725, called from main/routes/kds.ts:672-673: a
// paid order with every kitchen item served closes, in the served move's own
// transaction.
func TestServeClosesSettledOrder(t *testing.T) {
	db, grill, cold, _, _, orderID := seed(t)
	execDB(t, db, `UPDATE orders SET type = 'takeaway', total = 30 WHERE id = ?`, orderID)
	execDB(t, db, `INSERT INTO bills (bill_number, order_id, subtotal, total, paid_amount, balance, payment_status)
		VALUES ('B-KDS-1', ?, 30, 30, 30, 0, 'paid')`, orderID)

	serveAll(t, grill)
	// The parent order follows its items (main/services/orders.ts:361): one
	// served and one pending item puts the order in preparing, not completed.
	if got, _ := orderState(t, db, orderID); got != "preparing" {
		t.Fatalf("order %q with one served and one pending item, want preparing", got)
	}
	serveAll(t, cold)
	got, completedAt := orderState(t, db, orderID)
	if got != "completed" {
		t.Fatalf("order status = %q after every item was served and the bill paid, want completed", got)
	}
	if !completedAt.Valid || completedAt.String == "" {
		t.Fatal("completed_at was not set")
	}
}

// The refusals of main/db.ts:12670-12700 and 12564-12645: the order stays
// open unless it is settled, refund-free, not dine-in with a table, and has
// no active kitchen item.
func TestServeKeepsOrderOpen(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, db *sql.DB, orderID int64)
	}{
		{"unpaid bill", func(t *testing.T, db *sql.DB, orderID int64) {
			execDB(t, db, `INSERT INTO bills (bill_number, order_id, subtotal, total, paid_amount, balance, payment_status)
				VALUES ('B-OPEN', ?, 30, 30, 0, 30, 'open')`, orderID)
		}},
		{"balance left", func(t *testing.T, db *sql.DB, orderID int64) {
			execDB(t, db, `INSERT INTO bills (bill_number, order_id, subtotal, total, paid_amount, balance, payment_status)
				VALUES ('B-BAL', ?, 30, 30, 25, 5, 'paid')`, orderID)
		}},
		{"refunded bill", func(t *testing.T, db *sql.DB, orderID int64) {
			execDB(t, db, `INSERT INTO bills (bill_number, order_id, subtotal, total, paid_amount, balance, payment_status)
				VALUES ('B-REF', ?, 30, 30, 30, 0, 'paid')`, orderID)
			var billID int64
			if err := db.QueryRow(`SELECT id FROM bills WHERE bill_number = 'B-REF'`).Scan(&billID); err != nil {
				t.Fatal(err)
			}
			execDB(t, db, `INSERT INTO refunds (bill_id, amount_cents, method, approved_by, created_by, reason, created_at)
				VALUES (?, 500, 'cash', ?, ?, 'test', datetime('now'))`, billID, ownerActor, ownerActor)
		}},
		{"no bill", func(t *testing.T, db *sql.DB, orderID int64) {}},
		{"dine-in with table", func(t *testing.T, db *sql.DB, orderID int64) {
			execDB(t, db, `UPDATE orders SET type = 'dine_in', table_id = 'tbl-1c27b5d3' WHERE id = ?`, orderID)
			execDB(t, db, `INSERT INTO bills (bill_number, order_id, subtotal, total, paid_amount, balance, payment_status)
				VALUES ('B-DINE', ?, 30, 30, 30, 0, 'paid')`, orderID)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db, grill, cold, _, _, orderID := seed(t)
			execDB(t, db, `UPDATE orders SET type = 'takeaway', total = 30 WHERE id = ?`, orderID)
			c.setup(t, db, orderID)
			serveAll(t, grill, cold)
			// Order status reconcile sets served; completion stays refused.
			if got, _ := orderState(t, db, orderID); got != "served" {
				t.Fatalf("order status = %q, want served", got)
			}
		})
	}
}

func storeColumnSet(db *sql.DB, table string) (map[string]bool, error) {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		out[name] = true
	}
	return out, rows.Err()
}

// recordItemStatusChange (FloCafe main/services/orders.ts:502-528) writes the
// audit_log row on schema v161. Schema v80 has no audit_log, so it writes
// nothing and adds no table.
func TestItemStatusAuditRow(t *testing.T) {
	db, grill, _, _, _, orderID := seed(t)
	if _, err := kitchen.UpdateItemStatusAs(chefID, grill, "preparing", "pending"); err != nil {
		t.Fatal(err)
	}
	if !tableInDB(t, db, "audit_log") {
		// v80: no FloCafe audit_log table, and none was created.
		return
	}
	var action, category, entityType, entityID, entityName, severity, outcome, source, actorType, actorID, actorName, actorRole, orderRef string
	var changesJSON, detailsJSON sql.NullString
	err := db.QueryRow(`SELECT action, category, entity_type, entity_id, entity_name, severity, outcome, source,
		actor_type, actor_id, actor_name, actor_role, order_ref, changes_json, details_json
		FROM audit_log WHERE action = 'order_item.status_changed' AND entity_id = ?`, int64Text(grill)).
		Scan(&action, &category, &entityType, &entityID, &entityName, &severity, &outcome, &source,
			&actorType, &actorID, &actorName, &actorRole, &orderRef, &changesJSON, &detailsJSON)
	if err != nil {
		t.Fatalf("audit row: %v", err)
	}
	checks := map[string]string{
		"category": category, "entity_type": entityType, "entity_name": entityName, "severity": severity,
		"outcome": outcome, "source": source, "actor_type": actorType, "actor_id": actorID,
		"actor_name": actorName, "actor_role": actorRole, "order_ref": orderRef,
	}
	want := map[string]string{
		"category": "orders", "entity_type": "order_item", "entity_name": "Steak", "severity": "info",
		"outcome": "success", "source": "kds", "actor_type": "staff", "actor_id": chefID,
		"actor_name": "Kds Chef", "actor_role": "chef", "order_ref": int64Text(orderID),
	}
	for k, w := range want {
		if checks[k] != w {
			t.Errorf("%s = %q, want %q", k, checks[k], w)
		}
	}
	var changes map[string]map[string]string
	if err := json.Unmarshal([]byte(changesJSON.String), &changes); err != nil {
		t.Fatalf("changes_json %q: %v", changesJSON.String, err)
	}
	if changes["status"]["from"] != "pending" || changes["status"]["to"] != "preparing" {
		t.Errorf("changes_json = %s, want status from pending to preparing", changesJSON.String)
	}
	var details map[string]float64
	if err := json.Unmarshal([]byte(detailsJSON.String), &details); err != nil {
		t.Fatalf("details_json %q: %v", detailsJSON.String, err)
	}
	if int64(details["order_id"]) != orderID {
		t.Errorf("details_json = %s, want order_id %d", detailsJSON.String, orderID)
	}
}

func int64Text(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// FloCafe main/services/orders.ts:361-498, called from main/routes/kds.ts:666-670
// in the item move's own transaction: the parent order follows its items.
func TestOrderStatusFollowsItems(t *testing.T) {
	db, grill, cold, _, _, orderID := seed(t)

	move := func(item int64, status, expected, wantOrder string) {
		t.Helper()
		if _, err := kitchen.UpdateItemStatusAs(ownerActor, item, status, expected); err != nil {
			t.Fatalf("item %d to %s: %v", item, status, err)
		}
		if got, _ := orderState(t, db, orderID); got != wantOrder {
			t.Fatalf("after item %d -> %s: order status = %q, want %q", item, status, got, wantOrder)
		}
	}

	move(grill, "preparing", "pending", "preparing")
	// One item ready and one pending keeps the order preparing.
	move(grill, "ready", "preparing", "preparing")
	move(cold, "preparing", "pending", "preparing")
	// When the last item turns ready, the order turns ready.
	move(cold, "ready", "preparing", "ready")
	// A refused move (stale expected status) writes neither the item nor the
	// order: both run in the same transaction (main/routes/kds.ts:661-674).
	if _, err := kitchen.UpdateItemStatusAs(ownerActor, grill, "served", "pending"); err == nil {
		t.Fatal("stale expected status was accepted")
	}
	if got, _ := orderState(t, db, orderID); got != "ready" {
		t.Fatalf("after a refused move: order status = %q, want ready", got)
	}
}

// FloCafe main/db.ts:12710-12712: closing a settled order releases its table
// through releaseTableIfUnoccupied (main/db.ts:12647-12668). The table turns
// available, or held when it has a held order.
func TestServeClosesSettledOrderAndFreesTable(t *testing.T) {
	cases := []struct {
		name, want string
		held       bool
	}{
		{"available", "available", false},
		{"held", "held", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			db, grill, cold, _, _, orderID := seed(t)
			execDB(t, db, `UPDATE orders SET type = 'takeaway', table_id = 'tbl-1c27b5d3', total = 30 WHERE id = ?`, orderID)
			execDB(t, db, `UPDATE tables SET status = 'occupied' WHERE id = 'tbl-1c27b5d3'`)
			execDB(t, db, `INSERT INTO bills (bill_number, order_id, subtotal, total, paid_amount, balance, payment_status)
				VALUES ('B-TBL', ?, 30, 30, 30, 0, 'paid')`, orderID)
			if c.held {
				execDB(t, db, `INSERT INTO held_orders (id, table_id, items, created_at, updated_at)
					VALUES ('held-tbl', 'tbl-1c27b5d3', '[]', datetime('now'), datetime('now'))`)
			}
			serveAll(t, grill, cold)
			if got, _ := orderState(t, db, orderID); got != "completed" {
				t.Fatalf("order status = %q, want completed", got)
			}
			var tableStatus string
			if err := db.QueryRow(`SELECT status FROM tables WHERE id = 'tbl-1c27b5d3'`).Scan(&tableStatus); err != nil {
				t.Fatal(err)
			}
			if tableStatus != c.want {
				t.Fatalf("table status = %q, want %q", tableStatus, c.want)
			}
		})
	}
}
