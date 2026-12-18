package split

import (
	"database/sql"
	"testing"

	"app/pos"
	"app/settings"
)

// enableSplitChecks turns on split_checks_enabled on a test DB copy. Both the
// dev DB and the v161 fixture ship it off (main/routes/settings.ts:192).
func enableSplitChecks(t *testing.T, dbFile string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO settings (key, value) VALUES ('split_checks_enabled', 'true')
		ON CONFLICT(key) DO UPDATE SET value = 'true'`); err != nil {
		t.Fatal(err)
	}
}

// TestSplitCheckRefusedWhenSettingOff mirrors FloCafe's route refusal
// (main/routes/bills.ts:2094-2096: 403 "Split checks are not enabled").
func TestSplitCheckRefusedWhenSettingOff(t *testing.T) {
	dbFile := copyDB(t)
	enabled, err := settings.SplitChecksEnabled()
	if err != nil {
		t.Fatal(err)
	}
	if enabled {
		if err := settings.SetSplitChecksEnabled(false); err != nil {
			t.Fatal(err)
		}
	}
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 1000, Total: 1000, PayableTotal: 1000,
		Items: []pos.OrderItemInput{{
			ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken",
			UnitPrice: 500, Quantity: 2, Subtotal: 1000, Total: 1000, TaxBreakdownJSON: "[]", TaxType: "none",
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
	_, err = SplitCheck(created.BillID, []CheckInput{
		{Label: "Guest 1", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
		{Label: "Guest 2", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
	})
	if err == nil || err.Error() != "Split checks are not enabled" {
		t.Fatalf("split with setting off error = %v, want Split checks are not enabled", err)
	}
	var bills int
	if err := db.QueryRow("SELECT COUNT(*) FROM bills WHERE order_id = ?", created.OrderID).Scan(&bills); err != nil {
		t.Fatal(err)
	}
	if bills != 1 {
		t.Fatalf("bills after refused split = %d, want 1", bills)
	}
	if err := settings.SetSplitChecksEnabled(true); err != nil {
		t.Fatal(err)
	}
	if enabled, err := settings.SplitChecksEnabled(); err != nil || !enabled {
		t.Fatalf("setting after enable = %v, %v", enabled, err)
	}
	view, err := SplitCheck(created.BillID, []CheckInput{
		{Label: "Guest 1", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
		{Label: "Guest 2", Items: []CheckItem{{ItemID: itemID, Quantity: 1}}},
	})
	if err != nil {
		t.Fatalf("split with setting on: %v", err)
	}
	if !view.IsSplit || len(view.Parts) != 2 {
		t.Fatalf("view = %+v", view)
	}
}
