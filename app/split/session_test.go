package split

import (
	"database/sql"
	"fmt"
	"strings"
	"testing"

	"app/cashsessions"
	"app/pos"
)

const testOwnerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

// FloCafe main/routes/bills.ts:3530: every payment line carries the open
// session id, so the shift close counts split-check payments.
func TestSplitPaymentCarriesOpenCashSession(t *testing.T) {
	dbFile := copyDB(t)
	enableSplitChecks(t, dbFile)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	sess, err := cashsessions.Open(testOwnerID, 100000)
	if err != nil {
		t.Fatal(err)
	}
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
	var itemID int64
	if err := db.QueryRow("SELECT id FROM order_items WHERE order_id = ?", created.OrderID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	view, err := SplitCheck(created.BillID, []CheckInput{
		{Label: "Guest 1", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
		{Label: "Guest 2", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PayPartWithMethodAs(testOwnerID, view.Parts[0].BillID, "cash", 0, view.Parts[0].Total); err != nil {
		t.Fatal(err)
	}
	if _, err := PayPartWithMethodAs(testOwnerID, view.Parts[1].BillID, "card", 0, view.Parts[1].Total); err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf(`"cash_session_id":%d`, sess.ID)
	for i, part := range view.Parts {
		var details string
		if err := db.QueryRow("SELECT payment_details FROM bills WHERE id = ?", part.BillID).Scan(&details); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(details, want) {
			t.Fatalf("part %d payment_details = %s, want %s", i, details, want)
		}
		if !strings.Contains(details, `"collected_by":"`+testOwnerID+`"`) {
			t.Fatalf("part %d does not say who took the payment: %s", i, details)
		}
	}
	closed, err := cashsessions.Close(testOwnerID, sess.ID, 150000, "")
	if err != nil {
		t.Fatal(err)
	}
	// Opening float 1000 + 500 cash from Guest 1 = 1500; counted 1500 gives zero variance.
	if closed.ExpectedCashCents != 150000 {
		t.Fatalf("expected cash = %d, want 150000", closed.ExpectedCashCents)
	}
}
