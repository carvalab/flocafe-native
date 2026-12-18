package pos

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	"app/internal/testdb"
)

const testOwner = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func testdbPath() string { return os.Getenv("FLO_DB") }

// FloCafe main/routes/orders.ts:4183: cancelling an order keeps its totals and
// stores the user's reason.
func TestCancelOrderKeepsTotalsAndReason(t *testing.T) {
	dbFile := testdb.Copy(t)
	created, err := CreateOrderAs(testOwner, CreateOrderInput{
		OrderType: "takeaway", Subtotal: 60, TaxAmount: 6, Total: 66, PayableTotal: 66,
		TaxBreakdownJSON: `[[{"title":"GST","rate":10,"amount":6}]]`,
		Items: []OrderItemInput{{ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 60,
			Quantity: 1, Subtotal: 60, TaxAmount: 6, TaxBreakdownJSON: `[{"title":"GST","rate":10,"amount":6}]`,
			TaxType: "exclusive", Total: 66}},
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err := CancelOrder(testOwner, created.OrderID, "customer changed mind", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "cancelled" || res.Subtotal != 60 || res.TaxAmount != 6 || res.Total != 66 {
		t.Fatalf("cancel result = %+v", res)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var status, reason, cancelledAt string
	var subtotal, tax, total float64
	if err := db.QueryRow(`SELECT status, COALESCE(cancellation_reason,''), COALESCE(cancelled_at,''),
		subtotal, tax_amount, total FROM orders WHERE id = ?`, created.OrderID).
		Scan(&status, &reason, &cancelledAt, &subtotal, &tax, &total); err != nil {
		t.Fatal(err)
	}
	if status != "cancelled" || reason != "customer changed mind" || cancelledAt == "" {
		t.Fatalf("order status=%q reason=%q cancelled_at=%q", status, reason, cancelledAt)
	}
	if subtotal != 60 || tax != 6 || total != 66 {
		t.Fatalf("totals changed: subtotal=%v tax=%v total=%v", subtotal, tax, total)
	}
	var itemStatus string
	if err := db.QueryRow(`SELECT status FROM order_items WHERE order_id = ?`, created.OrderID).Scan(&itemStatus); err != nil {
		t.Fatal(err)
	}
	if itemStatus != "cancelled" {
		t.Fatalf("item status = %q, want cancelled", itemStatus)
	}
	again, err := CancelOrder(testOwner, created.OrderID, "again", "", "")
	if err != nil || again.Changed || again.Total != 66 {
		t.Fatalf("second cancel = %+v, %v", again, err)
	}
}

// FloCafe main/routes/orders.ts:4000-4052: an order in progress needs a
// manager PIN to cancel.
func TestCancelOrderInProgressNeedsManagerPIN(t *testing.T) {
	testdb.Copy(t)
	created, err := CreateOrderAs(testOwner, CreateOrderInput{
		OrderType: "takeaway", Subtotal: 60, Total: 60, PayableTotal: 60,
		Items: []OrderItemInput{{ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 60,
			Quantity: 1, Subtotal: 60, Total: 60, TaxBreakdownJSON: "[]", TaxType: "none"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+testdbPath())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE order_items SET status = 'preparing' WHERE order_id = ?`, created.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := CancelOrder(testOwner, created.OrderID, "no pin", "", ""); err == nil ||
		!strings.Contains(err.Error(), "Manager PIN required to cancel order in progress") {
		t.Fatalf("cancel without PIN error = %v", err)
	}
	if _, err := CancelOrder(testOwner, created.OrderID, "bad pin", testOwner, "0000"); err == nil ||
		!strings.Contains(err.Error(), "Invalid manager PIN") {
		t.Fatalf("cancel with wrong PIN error = %v", err)
	}
	res, err := CancelOrder(testOwner, created.OrderID, "with pin", testOwner, "1234")
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != "cancelled" || res.ApprovedBy != testOwner {
		t.Fatalf("cancel with PIN = %+v", res)
	}
}
