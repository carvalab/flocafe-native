package pos

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	"app/internal/testdb"
)

// FloCafe main/routes/orders.ts:2483 and main/routes/bills.ts:761: an open
// order has no bill until GenerateBill runs.
func TestOpenOrderHasNoBillUntilGenerated(t *testing.T) {
	dbFile := testdb.Copy(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	started, err := StartOrderAs(testOwner, QuoteInput{
		Items:     []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1}},
		OrderType: "takeaway",
	}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if started.BillID != 0 {
		t.Fatalf("startOrder bill = %d, want 0", started.BillID)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	countBills := func(orderID int64) int {
		t.Helper()
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM bills WHERE order_id = ?`, orderID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := countBills(started.OrderID); n != 0 {
		t.Fatalf("open order bills = %d, want 0", n)
	}
	first, err := GenerateBill(testOwner, started.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	if first.BillID == 0 || first.BillNumber == "" || first.Total != started.Total || first.Balance != started.Total {
		t.Fatalf("generated bill = %+v, want total %v", first, started.Total)
	}
	second, err := GenerateBill(testOwner, started.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	if second.BillID != first.BillID || second.BillNumber != first.BillNumber {
		t.Fatalf("second generate = %+v, want same bill %d", second, first.BillID)
	}
	if n := countBills(started.OrderID); n != 1 {
		t.Fatalf("bills after generate = %d, want 1", n)
	}
	cancelled, err := StartOrderAs(testOwner, QuoteInput{
		Items:     []QuoteItem{{ProductID: "prod-demo-cola", Quantity: 1}},
		OrderType: "takeaway",
	}, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CancelOrder(testOwner, cancelled.OrderID, "changed mind", "", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := GenerateBill(testOwner, cancelled.OrderID); err == nil ||
		!strings.Contains(err.Error(), "Cannot generate a bill for a cancelled order") {
		t.Fatalf("generate on cancelled order error = %v", err)
	}
}

var _ = os.Getenv
