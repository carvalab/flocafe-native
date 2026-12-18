package refunds

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"app/internal/testdb"
	"app/pos"
	"app/store"
)

const (
	policyOwnerID   = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
	policyManagerID = "user-demo-manager"
	// bcrypt hash of PIN 1234, the same row scripts/copy-db.sh writes.
	pinHash1234 = "$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC"
)

func policyDB(t *testing.T) string {
	t.Helper()
	dbFile := testdb.Copy(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE users SET is_active = 1, pin_hash = ? WHERE id = ?`, pinHash1234, policyManagerID); err != nil {
		t.Fatal(err)
	}
	return dbFile
}

func setPolicy(t *testing.T, values map[string]string) {
	t.Helper()
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for k, v := range values {
		if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value`, k, v, store.NowDB()); err != nil {
			t.Fatal(err)
		}
	}
}

func insertPolicyOrder(t *testing.T, created, released, releaseStatus string) (int64, int64) {
	t.Helper()
	createdOrder, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "takeaway", Subtotal: 10, PayableTotal: 10, Total: 10,
		Items: []pos.OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Dish", UnitPrice: 10, Quantity: 1, Subtotal: 10, Total: 10}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pos.PayBillAs(policyOwnerID, createdOrder.BillID, 10); err != nil {
		t.Fatal(err)
	}
	db := mustOpen(t)
	if _, err := db.Exec(`UPDATE orders SET created_at = ?, updated_at = ? WHERE id = ?`, created, created, createdOrder.OrderID); err != nil {
		t.Fatal(err)
	}
	cols, _ := store.ColumnSet(db, "orders")
	if cols["release_status"] {
		if _, err := db.Exec(`UPDATE orders SET release_status = ?, released_at = ? WHERE id = ?`,
			releaseStatus, released, createdOrder.OrderID); err != nil {
			t.Fatal(err)
		}
	}
	return createdOrder.OrderID, createdOrder.BillID
}

// FloCafe main/services/refund.ts:418-460.
func TestCheckLateRefundPortsFloCafeRules(t *testing.T) {
	policyDB(t)
	now := time.Date(2026, 6, 10, 12, 0, 0, 0, time.UTC)
	setPolicy(t, map[string]string{
		"timezone": "UTC", "business_day_start_time": "00:00",
		"refund_manager_enabled": "true", "refund_manager_window": "1h",
	})
	cols := columnSet(t, "orders")

	t.Run("inside the window", func(t *testing.T) {
		_, billID := insertPolicyOrder(t, "2026-06-10 11:30:00", "", "released")
		late, err := checkLateRefund(mustOpen(t), billID, now)
		if err != nil || late {
			t.Fatalf("late=%v err=%v, want false", late, err)
		}
	})
	t.Run("after the window", func(t *testing.T) {
		_, billID := insertPolicyOrder(t, "2026-06-10 10:30:00", "", "released")
		late, err := checkLateRefund(mustOpen(t), billID, now)
		if err != nil || !late {
			t.Fatalf("late=%v err=%v, want true", late, err)
		}
	})
	t.Run("manager disabled is always late", func(t *testing.T) {
		setPolicy(t, map[string]string{"refund_manager_enabled": "false"})
		defer setPolicy(t, map[string]string{"refund_manager_enabled": "true"})
		_, billID := insertPolicyOrder(t, "2026-06-10 11:59:00", "", "released")
		late, err := checkLateRefund(mustOpen(t), billID, now)
		if err != nil || !late {
			t.Fatalf("late=%v err=%v, want true", late, err)
		}
	})
	t.Run("same business day uses the business day start", func(t *testing.T) {
		setPolicy(t, map[string]string{
			"refund_manager_window": "same_business_day", "business_day_start_time": "04:00",
		})
		defer setPolicy(t, map[string]string{"refund_manager_window": "1h", "business_day_start_time": "00:00"})
		// 03:30 is in the business day that started the day before; now 12:00 is past its end.
		_, billID := insertPolicyOrder(t, "2026-06-10 03:30:00", "", "released")
		late, err := checkLateRefund(mustOpen(t), billID, now)
		if err != nil || !late {
			t.Fatalf("late=%v err=%v, want true", late, err)
		}
		_, billID = insertPolicyOrder(t, "2026-06-10 05:00:00", "", "released")
		late, err = checkLateRefund(mustOpen(t), billID, now)
		if err != nil || late {
			t.Fatalf("late=%v err=%v, want false", late, err)
		}
	})
	t.Run("business day end makes a fixed window late", func(t *testing.T) {
		setPolicy(t, map[string]string{
			"refund_manager_window": "4h", "business_day_start_time": "04:00",
		})
		defer setPolicy(t, map[string]string{"refund_manager_window": "1h", "business_day_start_time": "00:00"})
		early := time.Date(2026, 6, 10, 5, 0, 0, 0, time.UTC)
		// Created at 03:30 (within 4h of 05:00) but its business day ended at 04:00.
		_, billID := insertPolicyOrder(t, "2026-06-10 03:30:00", "", "released")
		late, err := checkLateRefund(mustOpen(t), billID, early)
		if err != nil || !late {
			t.Fatalf("late=%v err=%v, want true", late, err)
		}
	})
	t.Run("released_at is the anchor", func(t *testing.T) {
		if !cols["released_at"] {
			t.Skip("v80 schema has no release columns")
		}
		_, billID := insertPolicyOrder(t, "2026-06-10 08:00:00", "2026-06-10 11:45:00", "released")
		late, err := checkLateRefund(mustOpen(t), billID, now)
		if err != nil || late {
			t.Fatalf("late=%v err=%v, want false (released_at anchor)", late, err)
		}
	})
	t.Run("not released is never late", func(t *testing.T) {
		if !cols["release_status"] {
			t.Skip("v80 schema has no release columns")
		}
		_, billID := insertPolicyOrder(t, "2026-06-10 08:00:00", "", "blocked")
		late, err := checkLateRefund(mustOpen(t), billID, now)
		if err != nil || late {
			t.Fatalf("late=%v err=%v, want false (release_status blocked)", late, err)
		}
	})
}

func columnSet(t *testing.T, table string) map[string]bool {
	t.Helper()
	cols, err := store.ColumnSet(mustOpen(t), table)
	if err != nil {
		t.Fatal(err)
	}
	return cols
}

func mustOpen(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func paidPolicyBill(t *testing.T) int64 {
	t.Helper()
	created, err := pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "takeaway", Subtotal: 20, PayableTotal: 20, Total: 20,
		Items: []pos.OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Dish", UnitPrice: 20, Quantity: 1, Subtotal: 20, Total: 20}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pos.PayBillAs(policyOwnerID, created.BillID, 20); err != nil {
		t.Fatal(err)
	}
	return created.BillID
}

func setOrderCreated(t *testing.T, billID int64, created string) {
	t.Helper()
	db := mustOpen(t)
	if _, err := db.Exec(`UPDATE orders SET created_at = ?, updated_at = ? WHERE id = (SELECT order_id FROM bills WHERE id = ?)`,
		created, created, billID); err != nil {
		t.Fatal(err)
	}
	cols, _ := store.ColumnSet(db, "orders")
	if cols["released_at"] {
		if _, err := db.Exec(`UPDATE orders SET released_at = '' WHERE id = (SELECT order_id FROM bills WHERE id = ?)`, billID); err != nil {
			t.Fatal(err)
		}
	}
}

// FloCafe main/services/refund.ts:419-460 and 597-657: manager PIN inside the
// window, owner PIN only outside it or when manager approval is off.
func TestRefundPolicyManagerAndOwnerApproval(t *testing.T) {
	policyDB(t)
	setPolicy(t, map[string]string{
		"timezone": "UTC", "business_day_start_time": "00:00",
		"refund_manager_enabled": "true", "refund_manager_window": "1h",
	})

	t.Run("manager approves inside the window", func(t *testing.T) {
		billID := paidPolicyBill(t)
		if _, err := Create(policyOwnerID, Input{BillID: billID, Amount: 10, Method: "cash",
			ApproverID: policyManagerID, Pin: "1234"}); err != nil {
			t.Fatalf("manager inside window: %v", err)
		}
	})
	t.Run("manager refused after the window, owner allowed", func(t *testing.T) {
		billID := paidPolicyBill(t)
		setOrderCreated(t, billID, time.Now().UTC().Add(-2*time.Hour).Format("2006-01-02 15:04:05"))
		_, err := Create(policyOwnerID, Input{BillID: billID, Amount: 10, Method: "cash",
			ApproverID: policyManagerID, Pin: "1234"})
		if err == nil || !strings.Contains(err.Error(), "Invalid owner PIN") {
			t.Fatalf("manager after window err = %v, want Invalid owner PIN", err)
		}
		if _, err := Create(policyOwnerID, Input{BillID: billID, Amount: 10, Method: "cash",
			ApproverID: policyOwnerID, Pin: "1234"}); err != nil {
			t.Fatalf("owner after window: %v", err)
		}
	})
	t.Run("manager disabled asks for the owner PIN", func(t *testing.T) {
		setPolicy(t, map[string]string{"refund_manager_enabled": "false"})
		defer setPolicy(t, map[string]string{"refund_manager_enabled": "true"})
		billID := paidPolicyBill(t)
		_, err := Create(policyOwnerID, Input{BillID: billID, Amount: 10, Method: "cash",
			ApproverID: policyManagerID, Pin: "1234"})
		if err == nil || !strings.Contains(err.Error(), "Invalid owner PIN") {
			t.Fatalf("manager with policy off err = %v, want Invalid owner PIN", err)
		}
		_, err = Create(policyOwnerID, Input{BillID: billID, Amount: 10, Method: "cash",
			ApproverID: policyManagerID, Pin: ""})
		if err == nil || !strings.Contains(err.Error(), "Owner PIN required") {
			t.Fatalf("empty PIN err = %v, want Owner PIN required", err)
		}
		if _, err := Create(policyOwnerID, Input{BillID: billID, Amount: 10, Method: "cash",
			ApproverID: policyOwnerID, Pin: "1234"}); err != nil {
			t.Fatalf("owner with policy off: %v", err)
		}
	})
}
