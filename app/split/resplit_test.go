package split

import (
	"database/sql"
	"strings"
	"testing"

	"app/pos"
)

// TestResplitSplitsAnUnpaidPartAgain mirrors FloCafe's re-split branch
// (main/routes/bills.ts:2159-2162, 2470): an untouched unpaid group child
// divides again from its own bill_items rows, keeps the group id, and leaves
// the sibling bill as it is.
func TestResplitSplitsAnUnpaidPartAgain(t *testing.T) {
	dbFile := copyDB(t)
	enableSplitChecks(t, dbFile)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 1500, Total: 1500, PayableTotal: 1500,
		Items: []pos.OrderItemInput{{
			ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken",
			UnitPrice: 500, Quantity: 3, Subtotal: 1500, Total: 1500, TaxBreakdownJSON: "[]", TaxType: "none",
		}},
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
	first, err := SplitCheck(created.BillID, []CheckInput{
		{Label: "Guest 1", Items: []CheckItem{{ItemID: itemID, Quantity: 2}}},
		{Label: "Guest 2", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	groupID := first.SplitGroupID
	if len(first.Parts) != 2 || groupID == "" {
		t.Fatalf("first split = %+v", first)
	}
	guest1, guest2 := first.Parts[0], first.Parts[1]
	sameMoney(t, "guest1 total", guest1.Total, 1000, 2)
	sameMoney(t, "guest2 total", guest2.Total, 500, 2)

	// PlanItems on a split child offers only that check's own units.
	plans, err := PlanItems(guest1.BillID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(plans) != 2 || len(plans[0].Items) != 1 || plans[0].Items[0].Quantity != 1 ||
		plans[1].Items[0].Quantity != 1 || plans[0].Items[0].ItemID != itemID {
		t.Fatalf("plans for Guest 1 = %+v", plans)
	}

	again, err := SplitCheck(guest1.BillID, []CheckInput{
		{Label: "Guest 1a", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
		{Label: "Guest 1b", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
	})
	if err != nil {
		t.Fatalf("re-split: %v", err)
	}
	if !again.IsSplit || again.SplitGroupID != groupID || len(again.Parts) != 3 {
		t.Fatalf("group after re-split = %+v", again)
	}
	byLabel := map[string]PartView{}
	for _, p := range again.Parts {
		byLabel[p.Label] = p
	}
	for _, label := range []string{"Guest 1a", "Guest 1b"} {
		p, ok := byLabel[label]
		if !ok {
			t.Fatalf("missing part %q in %+v", label, again.Parts)
		}
		sameMoney(t, label+" total", p.Total, 500, 2)
		sameMoney(t, label+" subtotal", p.Subtotal, 500, 2)
		if p.PaymentStatus != "unpaid" || p.BillID != guest1.BillID && p.Label == "Guest 1a" {
			t.Errorf("part %q = %+v", label, p)
		}
	}
	// The re-split check keeps the source bill id and gets a new sibling id.
	if again.Parts[0].BillID != guest1.BillID || again.Parts[0].Label != "Guest 1a" {
		t.Fatalf("parts[0] = %+v, want source bill %d relabelled Guest 1a", again.Parts[0], guest1.BillID)
	}
	sibling, ok := byLabel["Guest 2"]
	if !ok || sibling.BillID != guest2.BillID || sibling.Label != "Guest 2" {
		t.Fatalf("sibling = %+v, want untouched %+v", sibling, guest2)
	}
	sameMoney(t, "sibling total", sibling.Total, 500, 2)
	var qty int
	if err := db.QueryRow(`SELECT quantity FROM bill_items WHERE bill_id = ?`, sibling.BillID).Scan(&qty); err != nil {
		t.Fatal(err)
	}
	if qty != 1 {
		t.Fatalf("sibling bill_items quantity = %d, want 1", qty)
	}
	var bills int
	if err := db.QueryRow(`SELECT COUNT(*) FROM bills WHERE split_group_id = ?`, groupID).Scan(&bills); err != nil {
		t.Fatal(err)
	}
	if bills != 3 {
		t.Fatalf("bills in group = %d, want 3", bills)
	}
	var total float64
	if err := db.QueryRow(`SELECT SUM(total) FROM bills WHERE split_group_id = ?`, groupID).Scan(&total); err != nil {
		t.Fatal(err)
	}
	sameMoney(t, "group total", total, 1500, 2)

	// A paid part never splits again (main/routes/bills.ts:2121-2127).
	if _, err := PayPart(guest1.BillID, 500); err != nil {
		t.Fatal(err)
	}
	_, err = SplitCheck(guest1.BillID, []CheckInput{
		{Label: "A", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
		{Label: "B", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
	})
	if err == nil || !strings.Contains(err.Error(), "A check can only be split before any payment is recorded") {
		t.Fatalf("re-split paid part error = %v", err)
	}
	// Checks must cover exactly the part's own allocation.
	_, err = SplitCheck(sibling.BillID, []CheckInput{
		{Label: "A", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
		{Label: "B", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
	})
	if err == nil {
		t.Fatal("re-split with more units than the part holds must fail")
	}
}
