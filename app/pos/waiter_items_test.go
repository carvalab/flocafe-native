package pos

import (
	"database/sql"
	"strings"
	"testing"
)

// FloCafe POST /api/orders/:id/items (main/routes/orders.ts:3181) refuses an
// order that can no longer take items.
func TestSendToKitchenRefusesClosedOrSettledOpenOrder(t *testing.T) {
	dbFile := copyDB(t)
	addr, _ := fakePrinter(t, 1)
	saveKOTSettings(t, addr, true, false)

	first, err := SendToKitchen(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1}}}, "tbl-1c27b5d3", "1", 0)
	if err != nil {
		t.Fatal(err)
	}
	// FloCafe POST /api/orders leaves the order without a bill until generate.
	if _, err := GenerateBill(testOwner, first.OrderID); err != nil {
		t.Fatal(err)
	}
	next := QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-cola", Quantity: 1}}}

	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// Terminal order status (orders.ts:3264-3270).
	if _, err := db.Exec(`UPDATE orders SET status = 'completed' WHERE id = ?`, first.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := SendToKitchen(next, "tbl-1c27b5d3", "1", first.OrderID); err == nil || !strings.Contains(err.Error(), "Cannot add items to a completed or cancelled order") {
		t.Fatalf("completed order err = %v", err)
	}
	if _, err := db.Exec(`UPDATE orders SET status = 'cancelled' WHERE id = ?`, first.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := SendToKitchen(next, "tbl-1c27b5d3", "1", first.OrderID); err == nil || !strings.Contains(err.Error(), "Cannot add items to a completed or cancelled order") {
		t.Fatalf("cancelled order err = %v", err)
	}
	if _, err := db.Exec(`UPDATE orders SET status = 'pending' WHERE id = ?`, first.OrderID); err != nil {
		t.Fatal(err)
	}
	// Split check (orders.ts:3255-3263).
	var splitCols int
	rows, err := db.Query(`SELECT COUNT(*) FROM pragma_table_info('bills') WHERE name = 'split_group_id'`)
	if err == nil && rows.Next() {
		_ = rows.Scan(&splitCols)
	}
	rows.Close()
	if splitCols > 0 {
		if _, err := db.Exec(`UPDATE bills SET split_group_id = 'split-1' WHERE order_id = ?`, first.OrderID); err != nil {
			t.Fatal(err)
		}
		if _, err := SendToKitchen(next, "tbl-1c27b5d3", "1", first.OrderID); err == nil || !strings.Contains(err.Error(), "Items cannot be changed after a check has been split") {
			t.Fatalf("split err = %v", err)
		}
		if _, err := db.Exec(`UPDATE bills SET split_group_id = NULL WHERE order_id = ?`, first.OrderID); err != nil {
			t.Fatal(err)
		}
	}
	// Paid / refunded bill (orders.ts:3271-3286).
	if _, err := db.Exec(`UPDATE bills SET payment_status = 'paid' WHERE order_id = ?`, first.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := SendToKitchen(next, "tbl-1c27b5d3", "1", first.OrderID); err == nil || !strings.Contains(err.Error(), "Cannot add items to a paid order") {
		t.Fatalf("paid err = %v", err)
	}
	if _, err := db.Exec(`UPDATE bills SET payment_status = 'refunded' WHERE order_id = ?`, first.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := SendToKitchen(next, "tbl-1c27b5d3", "1", first.OrderID); err == nil || !strings.Contains(err.Error(), "Cannot add items to a refunded order") {
		t.Fatalf("refunded err = %v", err)
	}
	// A missing order is refused, not created.
	if _, err := SendToKitchen(next, "tbl-1c27b5d3", "1", 999999); err == nil || !strings.Contains(err.Error(), "Order not found") {
		t.Fatalf("missing order err = %v", err)
	}
}
