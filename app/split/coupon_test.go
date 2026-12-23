package split

import (
	"database/sql"
	"testing"

	"app/pos"
)

// FloCafe main/routes/bills.ts copies coupon_code to every check it splits off.
func TestSplitChecksCarryTheCoupon(t *testing.T) {
	dbFile := copyDB(t)
	enableSplitChecks(t, dbFile)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 1000, Total: 1000, PayableTotal: 1000,
		Items: []pos.OrderItemInput{
			{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 500, Quantity: 2, Subtotal: 1000, Total: 1000, TaxBreakdownJSON: "[]", TaxType: "none"},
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
	if _, err := db.Exec(`UPDATE bills SET coupon_code = 'WELCOME' WHERE id = ?`, created.BillID); err != nil {
		t.Fatal(err)
	}
	var itemID int64
	if err := db.QueryRow("SELECT id FROM order_items WHERE order_id = ?", created.OrderID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	if _, err := SplitCheck(created.BillID, []CheckInput{
		{Label: "Guest 1", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
		{Label: "Guest 2", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
	}); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM bills WHERE order_id = ? AND coupon_code = 'WELCOME'`, created.OrderID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("checks with the coupon = %d, want 2", n)
	}
}
