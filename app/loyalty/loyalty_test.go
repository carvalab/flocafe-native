package loyalty

import (
	"database/sql"
	"math"
	"testing"
	"time"

	"app/internal/testdb"
	"app/store"
)

func openCopy(t *testing.T) *sql.DB {
	t.Helper()
	testdb.Copy(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func mustExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatal(err)
	}
}

// seedBill builds an order with product rates and one unpaid bill.
func seedBill(t *testing.T, db *sql.DB) (int64, int64) {
	t.Helper()
	mustExec(t, db, `INSERT INTO customers (id, name, is_active, created_at, updated_at)
		VALUES ('cust-loy', 'Loyalty Tester', 1, '2026-12-18 10:00:00', '2026-12-18 10:00:00')`)
	mustExec(t, db, `UPDATE products SET cb_percent = 10 WHERE id = 'prod-demo-paneer-tikka'`)
	mustExec(t, db, `UPDATE products SET cb_percent = NULL WHERE id = 'prod-demo-chicken-wings'`)
	res, err := db.Exec(`INSERT INTO orders (order_number, type, customer_id, subtotal, discount_amount, total, created_at, updated_at)
		VALUES ('ORD-LOY-1', 'dine_in', 'cust-loy', 150, 30, 120, '2026-12-18 10:00:00', '2026-12-18 10:00:00')`)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	mustExec(t, db, `INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal, status, total)
		VALUES (?, 'prod-demo-paneer-tikka', 'Paneer Tikka', 100, 1, 100, 'pending', 80),
		       (?, 'prod-demo-chicken-wings', 'Chicken Wings', 50, 1, 50, 'pending', 40)`, orderID, orderID)
	bres, err := db.Exec(`INSERT INTO bills (bill_number, order_id, customer_id, subtotal, total, paid_amount, balance, payment_status, payment_details, created_at, updated_at)
		VALUES ('INV-LOY-1', ?, 'cust-loy', 120, 120, 0, 120, 'unpaid', '', '2026-12-18 10:00:00', '2026-12-18 10:00:00')`, orderID)
	if err != nil {
		t.Fatal(err)
	}
	billID, _ := bres.LastInsertId()
	return billID, orderID
}

func TestCashbackMatchesFloCafeRules(t *testing.T) {
	db := openCopy(t)
	billID, _ := seedBill(t, db)
	mustExec(t, db, `UPDATE settings SET value = 'true' WHERE key = 'loyalty_enabled'`)
	mustExec(t, db, `UPDATE settings SET value = '5' WHERE key = 'global_cashback_percent'`)
	got, err := CalculateCashback(db, billID, "cust-loy")
	if err != nil {
		t.Fatal(err)
	}
	// Paneer: (100 - 30*100/150) * 10% = 8; Wings: (50 - 10) * 5% = 2.
	if got != 10 {
		t.Fatalf("cashback = %v, want 10", got)
	}
	// Loyalty off earns nothing.
	mustExec(t, db, `UPDATE settings SET value = 'false' WHERE key = 'loyalty_enabled'`)
	if got, _ := CalculateCashback(db, billID, "cust-loy"); got != 0 {
		t.Fatalf("disabled cashback = %v, want 0", got)
	}
	// No customer earns nothing.
	mustExec(t, db, `UPDATE settings SET value = 'true' WHERE key = 'loyalty_enabled'`)
	if got, _ := CalculateCashback(db, billID, ""); got != 0 {
		t.Fatalf("guest cashback = %v, want 0", got)
	}
}

func TestCashbackExcludesVoidedAndCancelledItems(t *testing.T) {
	db := openCopy(t)
	billID, orderID := seedBill(t, db)
	mustExec(t, db, `UPDATE settings SET value = 'true' WHERE key = 'loyalty_enabled'`)
	mustExec(t, db, `UPDATE settings SET value = '5' WHERE key = 'global_cashback_percent'`)
	mustExec(t, db, `INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal, status, total)
		VALUES (?, 'prod-demo-paneer-tikka', 'Voided', 1000, 1, 1000, 'voided', 1000),
		       (?, 'prod-demo-paneer-tikka', 'Cancelled', 1000, 1, 1000, 'cancelled', 1000),
		       (?, 'prod-demo-paneer-tikka', 'Refunded', 1000, 1, 1000, 'refunded', 1000)`, orderID, orderID, orderID)
	got, err := CalculateCashback(db, billID, "cust-loy")
	if err != nil {
		t.Fatal(err)
	}
	if got != 10 {
		t.Fatalf("cashback = %v, want 10 (voided, cancelled and refunded items earn nothing)", got)
	}
}

func TestCashbackBirthdayMultiplier(t *testing.T) {
	db := openCopy(t)
	billID, _ := seedBill(t, db)
	mustExec(t, db, `UPDATE settings SET value = 'true' WHERE key = 'loyalty_enabled'`)
	mustExec(t, db, `UPDATE settings SET value = '5' WHERE key = 'global_cashback_percent'`)
	mustExec(t, db, `INSERT INTO settings (key, value) VALUES ('birthday_perk', '{"multiplier":2}')
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`)
	mustExec(t, db, `UPDATE settings SET value = 'UTC' WHERE key = 'timezone'`)
	today := time.Now().UTC().Format("--01-02")
	mustExec(t, db, `UPDATE customers SET birthday = ? WHERE id = 'cust-loy'`, today)
	got, err := CalculateCashback(db, billID, "cust-loy")
	if err != nil {
		t.Fatal(err)
	}
	if got != 20 {
		t.Fatalf("birthday cashback = %v, want 20", got)
	}
	// Multipliers outside 1..5 are ignored.
	mustExec(t, db, `UPDATE settings SET value = '{"multiplier":9}' WHERE key = 'birthday_perk'`)
	if got, _ := CalculateCashback(db, billID, "cust-loy"); got != 10 {
		t.Fatalf("clamped cashback = %v, want 10", got)
	}
}

func TestEarnAndRedeemWallet(t *testing.T) {
	db := openCopy(t)
	billID, _ := seedBill(t, db)
	mustExec(t, db, `UPDATE settings SET value = 'true' WHERE key = 'loyalty_enabled'`)
	mustExec(t, db, `UPDATE settings SET value = '5' WHERE key = 'global_cashback_percent'`)
	mustExec(t, db, `INSERT INTO loyalty_ledger (customer_id, type, amount, description, created_at, updated_at)
		VALUES ('cust-loy', 'credit', 100, 'Opening', '2026-12-18 09:00:00', '2026-12-18 09:00:00')`)
	if b := Balance(db, "cust-loy"); b != 100 {
		t.Fatalf("balance = %v", b)
	}
	// Wallet redemption of 60 leaves 40.
	points, err := RedeemWallet(db, "cust-loy", billID, "INV-LOY-1", 6000, 100, "2026-12-18 10:05:00")
	if err != nil || points != 60 {
		t.Fatalf("redeem = %v, %v", points, err)
	}
	if b := Balance(db, "cust-loy"); b != 40 {
		t.Fatalf("balance after redeem = %v", b)
	}
	if _, err := RedeemWallet(db, "cust-loy", billID, "INV-LOY-1", 5000, 100, "2026-12-18 10:05:00"); err == nil {
		t.Fatal("redeem over balance accepted")
	}
	// Cashback reduced by the wallet share: 10 * (1 - 60/120) = 5.
	mustExec(t, db, `UPDATE bills SET payment_details = '[{"method":"wallet","amount":60}]' WHERE id = ?`, billID)
	earned, err := EarnOnPaid(db, billID, "cust-loy", 100, "2026-12-18 10:06:00")
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(earned-5) > 1e-9 {
		t.Fatalf("earned = %v, want 5", earned)
	}
	// A second call never credits twice.
	if again, _ := EarnOnPaid(db, billID, "cust-loy", 100, "2026-12-18 10:06:00"); again != 0 {
		t.Fatalf("second credit = %v, want 0", again)
	}
	// Full wallet payment earns nothing: 10 * (1 - 1) = 0.
	db2 := openCopy(t)
	bill2, _ := seedBill(t, db2)
	mustExec(t, db2, `UPDATE settings SET value = 'true' WHERE key = 'loyalty_enabled'`)
	mustExec(t, db2, `UPDATE settings SET value = '5' WHERE key = 'global_cashback_percent'`)
	mustExec(t, db2, `UPDATE bills SET payment_details = '[{"method":"wallet","amount":120}]' WHERE id = ?`, bill2)
	if earned, _ := EarnOnPaid(db2, bill2, "cust-loy", 100, "2026-12-18 10:06:00"); earned != 0 {
		t.Fatalf("full wallet earned = %v, want 0", earned)
	}
}

func TestBillPointsAndExpiredCredits(t *testing.T) {
	db := openCopy(t)
	billID, _ := seedBill(t, db)
	mustExec(t, db, `UPDATE settings SET value = 'true' WHERE key = 'loyalty_enabled'`)
	mustExec(t, db, `INSERT INTO loyalty_ledger (customer_id, bill_id, type, amount, description, created_at, updated_at)
		VALUES ('cust-loy', ?, 'credit', 12, 'Cashback on bill INV-LOY-1', '2026-12-18 10:00:00', '2026-12-18 10:00:00'),
		       ('cust-loy', ?, 'debit', 2, 'Payment for bill INV-LOY-1', '2026-12-18 10:01:00', '2026-12-18 10:01:00'),
		       ('cust-loy', NULL, 'credit', 50, 'Expired', '2020-01-01 00:00:00', '2020-01-01 00:00:00')`, billID, billID)
	mustExec(t, db, `UPDATE loyalty_ledger SET expires_at = '2020-01-02 00:00:00' WHERE description = 'Expired'`)
	earned, redeemed, balance, err := BillPoints(db, billID)
	if err != nil {
		t.Fatal(err)
	}
	if earned != 12 || redeemed != 2 || balance == nil || *balance != 60 {
		t.Fatalf("bill points = %v %v %v", earned, redeemed, balance)
	}
	if got := SpendableBalance(db, "cust-loy"); got != 10 {
		t.Fatalf("spendable = %v, want 10 (expired credit excluded)", got)
	}
}
