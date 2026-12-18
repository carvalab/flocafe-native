package pos

import (
	"database/sql"
	"strings"
	"testing"
)

const settleTable = "tbl-1c27b5d3"

// paymentOrder creates a served dine-in order on an occupied table with one
// unpaid bill, the state before the cashier takes payment.
func paymentOrder(t *testing.T) (string, int64, int64) {
	t.Helper()
	dbFile := copyDB(t)
	created, err := CreateOrder(CreateOrderInput{
		TableID: settleTable, OrderType: "dine_in", Subtotal: 120, Total: 120, PayableTotal: 120,
		Items: []OrderItemInput{
			{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 120,
				Quantity: 1, Subtotal: 120, Total: 120, TaxBreakdownJSON: "[]", TaxType: "none"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE orders SET status = 'served' WHERE id = ?`, created.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE tables SET status = 'occupied' WHERE id = ?`, settleTable); err != nil {
		t.Fatal(err)
	}
	return dbFile, created.OrderID, created.BillID
}

func openSettleDB(t *testing.T, dbFile string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func settleHasColumn(t *testing.T, db *sql.DB, table, column string) bool {
	t.Helper()
	cols, err := columnSetForTest(db, table)
	if err != nil {
		t.Fatal(err)
	}
	return cols[column]
}

func columnSetForTest(db *sql.DB, table string) (map[string]bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		out[name] = true
	}
	return out, rows.Err()
}

func settleOrderRow(t *testing.T, db *sql.DB, orderID int64) (string, sql.NullString) {
	t.Helper()
	var status string
	var completedAt sql.NullString
	if err := db.QueryRow(`SELECT status, completed_at FROM orders WHERE id = ?`, orderID).
		Scan(&status, &completedAt); err != nil {
		t.Fatal(err)
	}
	return status, completedAt
}

func settleTableStatus(t *testing.T, db *sql.DB) string {
	t.Helper()
	var status string
	if err := db.QueryRow(`SELECT status FROM tables WHERE id = ?`, settleTable).Scan(&status); err != nil {
		t.Fatal(err)
	}
	return status
}

// FloCafe main/routes/bills.ts:3146-3210, called after payment at :3614: a
// released order with every bill settled becomes completed, gets completed_at
// and frees its table. An awaiting_payment checkout stage turns paid first.
func TestPayBillCompletesSettledOrder(t *testing.T) {
	dbFile, orderID, billID := paymentOrder(t)
	db := openSettleDB(t, dbFile)
	hasStage := settleHasColumn(t, db, "orders", "checkout_stage")
	if hasStage {
		if _, err := db.Exec(`UPDATE orders SET dispatch_policy = 'immediate', checkout_stage = 'awaiting_payment' WHERE id = ?`, orderID); err != nil {
			t.Fatal(err)
		}
	}
	paid, err := PayBill(billID, 200)
	if err != nil {
		t.Fatal(err)
	}
	if paid.PaymentStatus != "paid" {
		t.Fatalf("bill status = %q, want paid", paid.PaymentStatus)
	}
	status, completedAt := settleOrderRow(t, db, orderID)
	if status != "completed" {
		t.Fatalf("order status = %q after full payment, want completed", status)
	}
	if !completedAt.Valid || strings.TrimSpace(completedAt.String) == "" {
		t.Fatal("completed_at was not set")
	}
	if got := settleTableStatus(t, db); got != "available" {
		t.Fatalf("table status = %q after the paid order completed, want available", got)
	}
	if hasStage {
		var stage string
		if err := db.QueryRow(`SELECT checkout_stage FROM orders WHERE id = ?`, orderID).Scan(&stage); err != nil {
			t.Fatal(err)
		}
		if stage != "paid" {
			t.Fatalf("checkout_stage = %q, want paid", stage)
		}
	}
}

// FloCafe main/routes/bills.ts:3178-3180: one unpaid sibling bill keeps the
// order open and its table occupied.
func TestPayBillKeepsOrderOpenWithUnpaidSibling(t *testing.T) {
	dbFile, orderID, billID := paymentOrder(t)
	db := openSettleDB(t, dbFile)
	if _, err := db.Exec(`INSERT INTO bills (bill_number, order_id, subtotal, total, paid_amount, balance, payment_status)
		VALUES ('INV-SIBLING', ?, 10, 10, 0, 10, 'unpaid')`, orderID); err != nil {
		t.Fatal(err)
	}
	if _, err := PayBill(billID, 200); err != nil {
		t.Fatal(err)
	}
	status, completedAt := settleOrderRow(t, db, orderID)
	if status != "served" {
		t.Fatalf("order status = %q with an unpaid sibling bill, want served", status)
	}
	if completedAt.Valid {
		t.Fatalf("completed_at = %q with an unpaid sibling bill, want NULL", completedAt.String)
	}
	if got := settleTableStatus(t, db); got != "occupied" {
		t.Fatalf("table status = %q with an unpaid sibling bill, want occupied", got)
	}
}

// FloCafe main/routes/bills.ts:3188-3190 and main/services/scheduled-orders.ts:133:
// an order whose release_status is not released does not complete.
func TestPayBillKeepsUnreleasedOrderOpen(t *testing.T) {
	dbFile, orderID, billID := paymentOrder(t)
	db := openSettleDB(t, dbFile)
	if _, err := db.Exec(`UPDATE orders SET release_status = 'scheduled' WHERE id = ?`, orderID); err != nil {
		t.Fatal(err)
	}
	if _, err := PayBill(billID, 200); err != nil {
		t.Fatal(err)
	}
	status, completedAt := settleOrderRow(t, db, orderID)
	if status != "served" {
		t.Fatalf("unreleased order status = %q after payment, want served", status)
	}
	if completedAt.Valid {
		t.Fatalf("unreleased order completed_at = %q, want NULL", completedAt.String)
	}
	if got := settleTableStatus(t, db); got != "occupied" {
		t.Fatalf("table status for an unreleased order = %q, want occupied", got)
	}
}
