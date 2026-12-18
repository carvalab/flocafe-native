package refunds_test

import (
	"database/sql"
	"testing"

	"app/pos"
	"app/refunds"
)

// FloCafe main/services/refund.ts:804-806: an item refund reconciles the
// parent order status in the refund transaction.
func TestItemRefundReconcilesOrderStatus(t *testing.T) {
	dbFile := copyDB(t)
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 80, Total: 80, PayableTotal: 80,
		Items: []pos.OrderItemInput{
			{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 40, Quantity: 1, Subtotal: 40, Total: 40, TaxBreakdownJSON: "[]", TaxType: "none"},
			{ProductID: "prod-demo-cola", ProductName: "Cola", UnitPrice: 40, Quantity: 1, Subtotal: 40, Total: 40, TaxBreakdownJSON: "[]", TaxType: "none"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pos.PayBillAs(ownerID, created.BillID, 80); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id`, created.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	// One ready item and one served item derive ready.
	if _, err := db.Exec(`UPDATE order_items SET status = 'ready' WHERE id = ?`, ids[0]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE order_items SET status = 'served' WHERE id = ?`, ids[1]); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE orders SET status = 'ready' WHERE id = ?`, created.OrderID); err != nil {
		t.Fatal(err)
	}
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: created.BillID, OrderItemID: ids[0], Method: "cash", Reason: "returned",
		ApproverID: ownerID, Pin: "1234",
	}); err != nil {
		t.Fatal(err)
	}
	var status string
	var served sql.NullString
	if err := db.QueryRow(`SELECT status, served_at FROM orders WHERE id = ?`, created.OrderID).Scan(&status, &served); err != nil {
		t.Fatal(err)
	}
	if status != "served" || !served.Valid {
		t.Fatalf("order after item refund: status=%q served_at=%v, want served", status, served)
	}
}
