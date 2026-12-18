package refunds_test

import (
	"app/internal/testdb"
	"database/sql"
	"strings"
	"testing"

	"app/pos"
	"app/refunds"
)

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func paidOrder(t *testing.T, total float64) (pos.OrderCreated, int64) {
	t.Helper()
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "takeaway", Subtotal: total, PayableTotal: total, Total: total,
		Items: []pos.OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Test Dish", UnitPrice: total, Quantity: 1, Subtotal: total, Total: total}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pos.PayBillAs(ownerID, created.BillID, total); err != nil {
		t.Fatal(err)
	}
	return created, created.BillID
}

func TestPartialRefundUpdatesBillAndWritesAudit(t *testing.T) {
	dbFile := copyDB(t)
	_, billID := paidOrder(t, 100)
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: billID, Amount: 40, Method: "cash", Reason: "cold dish", ApproverID: ownerID, Pin: "1234",
	}); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var status string
	if err := db.QueryRow(`SELECT payment_status FROM bills WHERE id = ?`, billID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "partially_refunded" {
		t.Fatalf("bill status = %q, want partially_refunded", status)
	}
	var cents int64
	if err := db.QueryRow(`SELECT amount_cents FROM refunds WHERE bill_id = ?`, billID).Scan(&cents); err != nil {
		t.Fatal(err)
	}
	if cents != 4000 {
		t.Fatalf("refund cents = %d, want 4000", cents)
	}
	var action string
	if err := db.QueryRow(`SELECT action FROM order_audit_log ORDER BY id DESC LIMIT 1`).Scan(&action); err != nil {
		t.Fatal(err)
	}
	if action != "refund_issued" {
		t.Fatalf("audit action = %q", action)
	}
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: billID, Amount: 80, Method: "cash", ApproverID: ownerID, Pin: "1234",
	}); err == nil {
		t.Fatal("refund above refundable balance must fail")
	}
}

func TestItemRefundRejectsPendingAndRefundsServedItem(t *testing.T) {
	dbFile := copyDB(t)
	created, billID := paidOrder(t, 80)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var itemID int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`, created.OrderID).Scan(&itemID); err != nil {
		t.Fatal(err)
	}
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: billID, OrderItemID: itemID, Method: "cash", ApproverID: ownerID, Pin: "1234",
	}); err == nil {
		t.Fatal("pending item must not be refundable")
	}
	if _, err := db.Exec(`UPDATE order_items SET status = 'served' WHERE id = ?`, itemID); err != nil {
		t.Fatal(err)
	}
	res, err := refunds.Create(ownerID, refunds.Input{
		BillID: billID, OrderItemID: itemID, Method: "cash", Reason: "returned", ApproverID: ownerID, Pin: "1234",
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Refund.AmountCents != 8000 || res.Status != "refunded" {
		t.Fatalf("item refund = %+v", res)
	}
	var itemStatus string
	if err := db.QueryRow(`SELECT status FROM order_items WHERE id = ?`, itemID).Scan(&itemStatus); err != nil {
		t.Fatal(err)
	}
	if itemStatus != "refunded" {
		t.Fatalf("item status = %q", itemStatus)
	}
	var adjStatus string
	var adjTotal float64
	if err := db.QueryRow(`SELECT status, total FROM order_items WHERE order_id = ? AND product_name LIKE 'Refund:%' ORDER BY id DESC LIMIT 1`, created.OrderID).Scan(&adjStatus, &adjTotal); err != nil {
		t.Fatal(err)
	}
	if adjStatus != "void_adjustment" || adjTotal >= 0 {
		t.Fatalf("adjustment row status=%q total=%v", adjStatus, adjTotal)
	}
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: billID, Amount: 1, Method: "cash", ApproverID: ownerID, Pin: "0000",
	}); err == nil {
		t.Fatal("wrong PIN must fail")
	}
}

func TestRefundRequiresApproverAndRateLimitsPin(t *testing.T) {
	refunds.ResetPinRateLimitForTests()
	defer refunds.ResetPinRateLimitForTests()
	copyDB(t)
	_, billID := paidOrder(t, 100)
	// FloCafe main/routes/refunds.ts:208-238: approver_id is required.
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: billID, Amount: 10, Method: "cash", Pin: "1234",
	}); err == nil || !strings.Contains(err.Error(), "approver_id is required") {
		t.Fatalf("missing approver err = %v", err)
	}
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: billID, Amount: 10, Method: "cash", ApproverID: ownerID, ManagerID: "user-demo-manager", Pin: "1234",
	}); err == nil || !strings.Contains(err.Error(), "must identify the same approver") {
		t.Fatalf("conflicting approver err = %v", err)
	}
	// FloCafe main/routes/refunds.ts:307-344: after five wrong PINs the next try is limited.
	for i := 0; i < 5; i++ {
		_, err := refunds.Create(ownerID, refunds.Input{
			BillID: billID, Amount: 10, Method: "cash", ApproverID: ownerID, Pin: "0000",
		})
		if err == nil || !strings.Contains(err.Error(), "Invalid manager PIN") {
			t.Fatalf("wrong PIN %d err = %v", i+1, err)
		}
	}
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: billID, Amount: 10, Method: "cash", ApproverID: ownerID, Pin: "1234",
	}); err == nil || !strings.Contains(err.Error(), "Too many PIN attempts. Try again in 15 minutes.") {
		t.Fatalf("rate limited err = %v", err)
	}
	refunds.ResetPinRateLimitForTests()
	// manager_id is accepted as the same approver field (refunds.ts:208-238).
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: billID, Amount: 10, Method: "cash", ManagerID: ownerID, Pin: "1234",
	}); err != nil {
		t.Fatalf("manager_id alias: %v", err)
	}
}

func TestWalletRefundCreditsBillPoints(t *testing.T) {
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO customers (id, name, is_active, created_at, updated_at)
		VALUES ('cust-refund', 'Refund Tester', 1, '2026-12-18 10:00:00', '2026-12-18 10:00:00')`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "takeaway", CustomerID: "cust-refund",
		Subtotal: 100, PayableTotal: 100, Total: 100,
		Items: []pos.OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Test Dish",
			UnitPrice: 100, Quantity: 1, Subtotal: 100, Total: 100}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pos.PayBillAs(ownerID, created.BillID, 100); err != nil {
		t.Fatal(err)
	}
	if _, err := refunds.Create(ownerID, refunds.Input{
		BillID: created.BillID, Amount: 40, Method: "wallet", ApproverID: ownerID, Pin: "1234",
	}); err != nil {
		t.Fatal(err)
	}
	db, err = sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var typ, desc string
	var amount float64
	if err := db.QueryRow(`SELECT type, amount, description FROM loyalty_ledger WHERE bill_id = ? AND description LIKE 'Refund credit%'`,
		created.BillID).Scan(&typ, &amount, &desc); err != nil {
		t.Fatalf("wallet refund ledger row: %v", err)
	}
	if typ != "credit" || amount != 40 || desc != "Refund credit for bill "+created.BillNumber {
		t.Fatalf("refund ledger = %s %v %q", typ, amount, desc)
	}
}
