package pos

import (
	"database/sql"
	"strings"
	"testing"

	"app/cashsessions"
	"app/internal/testdb"
	_ "github.com/ncruces/go-sqlite3/driver"
)

func gapExec(t *testing.T, dbFile, query string, args ...any) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func gapSetSetting(t *testing.T, dbFile, key, value string) {
	t.Helper()
	gapExec(t, dbFile, `INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
}

func gapOwnerID(t *testing.T, dbFile string) string {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var id string
	if err := db.QueryRow(`SELECT id FROM users WHERE role = 'owner' AND is_active = 1 LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func gapCreateOrder(t *testing.T, orderType string, total float64) OrderCreated {
	t.Helper()
	created, err := CreateOrder(CreateOrderInput{
		OrderType:    orderType,
		TableID:      "tbl-1c27b5d3",
		Subtotal:     total,
		Total:        total,
		PayableTotal: total,
		Items: []OrderItemInput{{
			ProductID:        "prod-demo-butter-chicken",
			ProductName:      "Butter Chicken",
			UnitPrice:        total,
			Quantity:         1,
			Subtotal:         total,
			Total:            total,
			TaxBreakdownJSON: "[]",
			TaxType:          "none",
		}},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	return created
}

func gapItemID(t *testing.T, dbFile string, orderID int64) int64 {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var id int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id LIMIT 1`, orderID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestPayRefusesUndeliveredKitchenItems(t *testing.T) {
	dbFile := testdb.Copy(t)
	gapSetSetting(t, dbFile, "require_kitchen_delivered_before_settlement", "true")
	gapSetSetting(t, dbFile, "kds_enabled", "true")
	gapSetSetting(t, dbFile, "service_model", "qsr")
	gapSetSetting(t, dbFile, "billing_type", "postpaid")
	created := gapCreateOrder(t, "dine_in", 100)

	_, err := PayBill(created.BillID, 100)
	if err == nil || err.Error() != "Kitchen items must be delivered before billing" {
		t.Fatalf("pay with undelivered kitchen items err = %v, want kitchen refusal", err)
	}
	bill, err := GetBill(created.BillID)
	if err != nil {
		t.Fatal(err)
	}
	if bill.PaymentStatus != "unpaid" || bill.PaidAmount != 0 {
		t.Fatalf("refused pay changed bill: status=%q paid=%v", bill.PaymentStatus, bill.PaidAmount)
	}
}

func TestPayAllowsDeliveredKitchenItems(t *testing.T) {
	dbFile := testdb.Copy(t)
	gapSetSetting(t, dbFile, "require_kitchen_delivered_before_settlement", "true")
	gapSetSetting(t, dbFile, "kds_enabled", "true")
	gapSetSetting(t, dbFile, "service_model", "qsr")
	gapSetSetting(t, dbFile, "billing_type", "postpaid")
	created := gapCreateOrder(t, "dine_in", 100)
	gapExec(t, dbFile, `UPDATE order_items SET status = 'served' WHERE order_id = ?`, created.OrderID)

	paid, err := PayBill(created.BillID, 100)
	if err != nil {
		t.Fatalf("pay with delivered kitchen items: %v", err)
	}
	if paid.PaymentStatus != "paid" {
		t.Fatalf("payment status = %q, want paid", paid.PaymentStatus)
	}
}

func TestPayCashRefusesWithoutOpenShift(t *testing.T) {
	dbFile := testdb.Copy(t)
	gapSetSetting(t, dbFile, "require_open_shift", "true")
	created := gapCreateOrder(t, "dine_in", 100)

	_, err := PayBill(created.BillID, 100)
	if err == nil || err.Error() != "No open shift: open a shift before taking cash" {
		t.Fatalf("cash pay without open shift err = %v, want shift refusal", err)
	}
	bill, err := GetBill(created.BillID)
	if err != nil {
		t.Fatal(err)
	}
	if bill.PaymentStatus != "unpaid" || bill.PaidAmount != 0 {
		t.Fatalf("refused pay changed bill: status=%q paid=%v", bill.PaymentStatus, bill.PaidAmount)
	}
}

func TestPayCashAllowsWithOpenShift(t *testing.T) {
	dbFile := testdb.Copy(t)
	gapSetSetting(t, dbFile, "require_open_shift", "true")
	if _, err := cashsessions.Open(gapOwnerID(t, dbFile), 0); err != nil {
		t.Fatalf("open shift: %v", err)
	}
	created := gapCreateOrder(t, "dine_in", 100)

	paid, err := PayBill(created.BillID, 100)
	if err != nil {
		t.Fatalf("cash pay with open shift: %v", err)
	}
	if paid.PaymentStatus != "paid" || !strings.Contains(paid.PaymentDetails, `"cash_session_id":`) ||
		strings.Contains(paid.PaymentDetails, `"cash_session_id":0`) {
		t.Fatalf("paid bill = %+v, want a recorded cash session", paid)
	}
}

func TestCardPaymentNeedsNoOpenShift(t *testing.T) {
	dbFile := testdb.Copy(t)
	gapSetSetting(t, dbFile, "require_open_shift", "true")
	created := gapCreateOrder(t, "dine_in", 100)

	paid, err := PayBillWithMethod(created.BillID, "card", 0, 0)
	if err != nil {
		t.Fatalf("card pay without open shift: %v", err)
	}
	if paid.PaymentStatus != "paid" {
		t.Fatalf("payment status = %q, want paid", paid.PaymentStatus)
	}
}

func TestCancelLastPendingItemCancelsPreparingOrderWithoutPin(t *testing.T) {
	dbFile := testdb.Copy(t)
	created := gapCreateOrder(t, "dine_in", 100)
	gapExec(t, dbFile, `UPDATE orders SET status = 'preparing' WHERE id = ?`, created.OrderID)
	itemID := gapItemID(t, dbFile, created.OrderID)

	res, err := RemoveOrderItem(gapOwnerID(t, dbFile), created.OrderID, itemID, "test", "", "")
	if err != nil {
		t.Fatalf("cancel last pending item on preparing order: %v", err)
	}
	if res.Status != "cancelled" {
		t.Fatalf("result status = %q, want cancelled", res.Status)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var orderStatus, reason, itemStatus string
	if err := db.QueryRow(`SELECT COALESCE(status,''), COALESCE(cancellation_reason,'') FROM orders WHERE id = ?`, created.OrderID).
		Scan(&orderStatus, &reason); err != nil {
		t.Fatal(err)
	}
	if orderStatus != "cancelled" || reason != "All items cancelled" {
		t.Fatalf("order = status %q reason %q, want cancelled / All items cancelled", orderStatus, reason)
	}
	if err := db.QueryRow(`SELECT COALESCE(status,'') FROM order_items WHERE id = ?`, itemID).Scan(&itemStatus); err != nil {
		t.Fatal(err)
	}
	if itemStatus != "cancelled" {
		t.Fatalf("item status = %q, want cancelled", itemStatus)
	}
}
