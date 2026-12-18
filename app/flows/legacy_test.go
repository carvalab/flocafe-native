package flows

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"app/machine"
	_ "github.com/ncruces/go-sqlite3/driver"
)

func openLegacyDB(t *testing.T, schema string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+filepath.Join(t.TempDir(), "legacy.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestMovePartiallyPaidBillLegacyAlias(t *testing.T) {
	db := openLegacyDB(t, `CREATE TABLE bills (id INTEGER PRIMARY KEY, payment_status TEXT DEFAULT 'unpaid')`)
	if _, err := db.Exec(`INSERT INTO bills (id, payment_status) VALUES (1, 'partially_paid'), (2, 'partially_paid'), (3, 'partially_paid')`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	// Refund of a partially_paid bill.
	next, _, err := Move(ctx, db, BillFlow, 1, BillCtx{RefundableCents: 1000, KitchenDelivered: true},
		machine.Event{Name: "refund", Data: AmountData{AmountCents: 1000}})
	if err != nil || next != "refunded" {
		t.Fatalf("refund partially_paid = %q, %v; want refunded", next, err)
	}
	// Full pay of a partially_paid bill.
	next, _, err = Move(ctx, db, BillFlow, 2, BillCtx{BalanceCents: 500, KitchenDelivered: true},
		machine.Event{Name: "pay", Data: AmountData{AmountCents: 500}})
	if err != nil || next != "paid" {
		t.Fatalf("pay partially_paid = %q, %v; want paid", next, err)
	}
	// Partial pay normalizes the legacy alias to partial.
	next, _, err = Move(ctx, db, BillFlow, 3, BillCtx{BalanceCents: 1000, KitchenDelivered: true},
		machine.Event{Name: "pay", Data: AmountData{AmountCents: 400}})
	if err != nil || next != "partial" {
		t.Fatalf("partial pay partially_paid = %q, %v; want partial", next, err)
	}
	var got string
	if err := db.QueryRow(`SELECT payment_status FROM bills WHERE id = 1`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "refunded" {
		t.Fatalf("stored status = %q, want refunded", got)
	}
}

func TestMoveCompletedItemRefund(t *testing.T) {
	db := openLegacyDB(t, `CREATE TABLE order_items (id INTEGER PRIMARY KEY, status TEXT DEFAULT 'pending')`)
	if _, err := db.Exec(`INSERT INTO order_items (id, status) VALUES (1, 'completed'), (2, 'completed')`); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	next, _, err := Move(ctx, db, ItemFlow, 1, ItemCtx{CanRefund: true}, machine.Event{Name: "refund"})
	if err != nil || next != "refunded" {
		t.Fatalf("refund completed item = %q, %v; want refunded", next, err)
	}
	// Bulk order cancel also reaches completed items in FloCafe (NOT IN list).
	next, _, err = Move(ctx, db, ItemFlow, 2, ItemCtx{}, machine.Event{Name: "cancel_all"})
	if err != nil || next != "cancelled" {
		t.Fatalf("cancel_all completed item = %q, %v; want cancelled", next, err)
	}
	var got string
	if err := db.QueryRow(`SELECT status FROM order_items WHERE id = 1`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "refunded" {
		t.Fatalf("stored status = %q, want refunded", got)
	}
}
