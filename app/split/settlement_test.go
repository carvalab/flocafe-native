package split

import (
	"database/sql"
	"testing"

	"app/pos"
)

// FloCafe main/routes/bills.ts:3614: paying a part bill reconciles its order.
// One unpaid part keeps the order open; paying the last part completes it and
// frees the table.
func TestPayPartCompletesOrderWhenLastBillPaid(t *testing.T) {
	dbFile := copyDB(t)
	enableSplitChecks(t, dbFile)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 1000, Total: 1000, PayableTotal: 1000,
		Items: []pos.OrderItemInput{
			{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 500, Quantity: 2,
				Subtotal: 1000, Total: 1000, TaxBreakdownJSON: "[]", TaxType: "none"},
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
	if _, err := db.Exec(`UPDATE tables SET status = 'occupied' WHERE id = 'tbl-1c27b5d3'`); err != nil {
		t.Fatal(err)
	}
	var itemID int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ?`, created.OrderID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	view, err := SplitCheck(created.BillID, []CheckInput{
		{Label: "Guest 1", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
		{Label: "Guest 2", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
	})
	if err != nil || len(view.Parts) != 2 {
		t.Fatalf("split view = %+v err=%v", view, err)
	}
	orderState := func() (string, sql.NullString, string) {
		t.Helper()
		var status, table string
		var completed sql.NullString
		if err := db.QueryRow(`SELECT status, completed_at FROM orders WHERE id = ?`, created.OrderID).
			Scan(&status, &completed); err != nil {
			t.Fatal(err)
		}
		if err := db.QueryRow(`SELECT status FROM tables WHERE id = 'tbl-1c27b5d3'`).Scan(&table); err != nil {
			t.Fatal(err)
		}
		return status, completed, table
	}
	if _, err := PayPart(view.Parts[0].BillID, 600); err != nil {
		t.Fatal(err)
	}
	status, completed, table := orderState()
	if status == "completed" || completed.Valid {
		t.Fatalf("after part 1 paid: status=%q completed_at=%v, want open", status, completed)
	}
	if table != "occupied" {
		t.Fatalf("table after part 1 paid = %q, want occupied", table)
	}
	if _, err := PayPart(view.Parts[1].BillID, 600); err != nil {
		t.Fatal(err)
	}
	status, completed, table = orderState()
	if status != "completed" || !completed.Valid || completed.String == "" {
		t.Fatalf("after last part paid: status=%q completed_at=%v, want completed", status, completed)
	}
	if table != "available" {
		t.Fatalf("table after last part paid = %q, want available", table)
	}
}
