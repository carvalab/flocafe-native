package split

import (
	"app/internal/testdb"
	"database/sql"
	"os"
	"strings"
	"testing"

	"app/payments"
	"app/pos"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func TestSplitCheckSavesFloCafeRowsAndPaysParts(t *testing.T) {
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
	if !view.IsSplit || len(view.Parts) != 2 {
		t.Fatalf("view = %+v", view)
	}
	for _, p := range view.Parts {
		sameMoney(t, "part total", p.Total, 500, 2)
		if p.Label == "" || p.PaymentStatus != "unpaid" || p.BillNumber == created.BillNumber && p.Label == "Guest 2" {
			t.Errorf("part = %+v", p)
		}
	}
	var groupID, label string
	var qty int
	if err := db.QueryRow(`SELECT b.split_group_id, b.split_label, bi.quantity FROM bills b
		JOIN bill_items bi ON bi.bill_id = b.id WHERE b.id = ?`, view.Parts[0].BillID).Scan(&groupID, &label, &qty); err != nil {
		t.Fatal(err)
	}
	if groupID == "" || label != "Guest 1" || qty != 1 {
		t.Fatalf("saved rows group=%q label=%q qty=%d", groupID, label, qty)
	}
	var billCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM bills WHERE split_group_id = ? AND order_id = ?", groupID, created.OrderID).Scan(&billCount); err != nil {
		t.Fatal(err)
	}
	if billCount != 2 {
		t.Fatalf("bills in group = %d, want 2", billCount)
	}
	paid, err := PayPart(view.Parts[0].BillID, 600)
	if err != nil {
		t.Fatal(err)
	}
	sameMoney(t, "change", paid.Change, 100, 2)
	if paid.PaymentStatus != "paid" || paid.Balance != 0 || !strings.HasSuffix(paid.TicketPath, ".bin") {
		t.Fatalf("paid = %+v", paid)
	}
	if st, err := os.Stat(paid.TicketPath); err != nil || st.Size() == 0 {
		t.Fatalf("ticket file: %v", err)
	}
	var status, details string
	var paidAmount, balance float64
	if err := db.QueryRow("SELECT payment_status, payment_details, paid_amount, balance FROM bills WHERE id = ?", view.Parts[0].BillID).
		Scan(&status, &details, &paidAmount, &balance); err != nil {
		t.Fatal(err)
	}
	if status != "paid" || paidAmount != 500 || balance != 0 || !strings.Contains(details, `"requested_amount":600`) ||
		!strings.Contains(details, `"change_amount":100`) || !strings.Contains(details, `"cash_session_id":0`) {
		t.Fatalf("payment row status=%s details=%s paid=%v balance=%v", status, details, paidAmount, balance)
	}
	if _, err := PayPart(view.Parts[0].BillID, 1); err == nil {
		t.Fatal("expected already-paid error")
	}
	if _, err := SplitCheck(created.BillID, []CheckInput{{Label: "Only", Items: []CheckItem{{ItemID: itemID, Quantity: 2}}}}); err == nil {
		t.Fatal("expected split validation error")
	}
}

func TestPayPartWithCustomMethod(t *testing.T) {
	dbFile := copyDB(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	method, err := payments.Save(payments.MethodInput{Name: "UPI", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 500, Total: 500, PayableTotal: 500,
		Items: []pos.OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 500, Quantity: 1, Subtotal: 500, Total: 500, TaxBreakdownJSON: "[]", TaxType: "none"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	paid, err := PayPartWithMethod(created.BillID, "custom", method.ID, 200)
	if err != nil {
		t.Fatal(err)
	}
	sameMoney(t, "applied", paid.Applied, 200, 2)
	if paid.PaymentStatus != "partial" || paid.Balance != 300 || paid.Change != 0 {
		t.Fatalf("paid = %+v", paid)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var details string
	if err := db.QueryRow("SELECT payment_details FROM bills WHERE id = ?", created.BillID).Scan(&details); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(details, `"method":"UPI"`) || !strings.Contains(details, `"payment_method_id":`) {
		t.Fatalf("details = %s", details)
	}
	if strings.Contains(details, "tendered_amount") {
		t.Fatalf("custom payment must not carry cash tender fields: %s", details)
	}
	if _, err := PayPartWithMethod(created.BillID, "custom", 99999, 100); err == nil {
		t.Fatal("expected unknown method error")
	}
}

func TestPayPartRefusesUndeliveredKitchenWhenRequired(t *testing.T) {
	dbFile := copyDB(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for k, v := range map[string]string{
		"require_kitchen_delivered_before_settlement": "true",
		"billing_type":  "postpaid",
		"service_model": "restaurant",
		"kds_enabled":   "true",
	} {
		if _, err := db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value`, k, v); err != nil {
			t.Fatal(err)
		}
	}
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 500, Total: 500, PayableTotal: 500,
		Items: []pos.OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 500, Quantity: 1, Subtotal: 500, Total: 500, TaxBreakdownJSON: "[]", TaxType: "none"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PayPart(created.BillID, 600); err == nil || !strings.Contains(err.Error(), "Kitchen items must be delivered before billing") {
		t.Fatalf("pay with undelivered kitchen items error = %v, want kitchen delivery refusal", err)
	}
	var status string
	var paid float64
	if err := db.QueryRow("SELECT payment_status, COALESCE(paid_amount,0) FROM bills WHERE id = ?", created.BillID).Scan(&status, &paid); err != nil {
		t.Fatal(err)
	}
	if status != "unpaid" || paid != 0 {
		t.Fatalf("refused pay changed bill status=%q paid=%v", status, paid)
	}
	if _, err := db.Exec(`UPDATE order_items SET status = 'served' WHERE order_id = ?`, created.OrderID); err != nil {
		t.Fatal(err)
	}
	paidRes, err := PayPart(created.BillID, 600)
	if err != nil {
		t.Fatalf("pay after delivery: %v", err)
	}
	if paidRes.PaymentStatus != "paid" {
		t.Fatalf("status = %q, want paid", paidRes.PaymentStatus)
	}
}
