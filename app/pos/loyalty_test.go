package pos

import (
	"database/sql"
	"strings"
	"testing"

	"app/store"
)

const loyaltyCustomer = "cust-loyalty-pos"

func seedLoyalty(t *testing.T) {
	t.Helper()
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO customers (id, name, is_active, created_at, updated_at)
		VALUES (?, 'POS Loyalty', 1, '2026-12-18 10:00:00', '2026-12-18 10:00:00')`, loyaltyCustomer); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE settings SET value = 'true' WHERE key = 'loyalty_enabled'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE settings SET value = '10' WHERE key = 'global_cashback_percent'`); err != nil {
		t.Fatal(err)
	}
	if err := applyGlobalRateForTest(db); err != nil {
		t.Fatal(err)
	}
}

func applyGlobalRateForTest(db *sql.DB) error {
	_, err := db.Exec(`UPDATE products SET cb_percent = NULL WHERE cb_percent = 0 AND deleted_at IS NULL`)
	return err
}

func loyaltyOrder(t *testing.T, subtotal float64) OrderCreated {
	t.Helper()
	created, err := CreateOrder(CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", CustomerID: loyaltyCustomer,
		Subtotal: subtotal, Total: subtotal, PayableTotal: subtotal,
		Items: []OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken",
			UnitPrice: subtotal, Quantity: 1, Subtotal: subtotal, Total: subtotal, TaxBreakdownJSON: "[]", TaxType: "none"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return created
}

func TestPayEarnsCashbackAndWalletRedeems(t *testing.T) {
	copyDB(t)
	seedLoyalty(t)
	// Cash payment on 320 earns 10% = 32 points.
	first := loyaltyOrder(t, 320)
	paid, err := PayBillWithCustomer(first.BillID, "cash", 0, 400, loyaltyCustomer)
	if err != nil {
		t.Fatal(err)
	}
	if paid.LoyaltyPointsEarned != 32 {
		t.Fatalf("earned = %v, want 32", paid.LoyaltyPointsEarned)
	}
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var typ, desc string
	var amount float64
	if err := db.QueryRow(`SELECT type, amount, description FROM loyalty_ledger WHERE bill_id = ?`, first.BillID).
		Scan(&typ, &amount, &desc); err != nil {
		t.Fatal(err)
	}
	if typ != "credit" || amount != 32 || desc != "Cashback on bill "+first.BillNumber {
		t.Fatalf("ledger = %s %v %q", typ, amount, desc)
	}
	// Wallet payment of 20 debits 20 points and earns no cashback (all wallet).
	second := loyaltyOrder(t, 20)
	walletPaid, err := PayBillWithCustomer(second.BillID, "wallet", 0, 0, loyaltyCustomer)
	if err != nil {
		t.Fatal(err)
	}
	if walletPaid.LoyaltyPointsEarned != 0 {
		t.Fatalf("wallet earned = %v, want 0", walletPaid.LoyaltyPointsEarned)
	}
	if !strings.Contains(walletPaid.PaymentDetails, `"method":"wallet"`) {
		t.Fatalf("payment details = %s", walletPaid.PaymentDetails)
	}
	if err := db.QueryRow(`SELECT type, amount, description FROM loyalty_ledger WHERE bill_id = ?`, second.BillID).
		Scan(&typ, &amount, &desc); err != nil {
		t.Fatal(err)
	}
	if typ != "debit" || amount != 20 || desc != "Payment for bill "+second.BillNumber {
		t.Fatalf("wallet ledger = %s %v %q", typ, amount, desc)
	}
	var balance float64
	_ = db.QueryRow(`SELECT COALESCE(SUM(CASE WHEN type = 'credit' THEN amount ELSE -amount END), 0)
		FROM loyalty_ledger WHERE customer_id = ?`, loyaltyCustomer).Scan(&balance)
	if balance != 12 {
		t.Fatalf("balance = %v, want 12", balance)
	}
	// A wallet payment above the balance is refused.
	third := loyaltyOrder(t, 100)
	if _, err := PayBillWithCustomer(third.BillID, "wallet", 0, 0, loyaltyCustomer); err == nil ||
		!strings.Contains(err.Error(), "Insufficient wallet balance") {
		t.Fatalf("overspend err = %v", err)
	}
	// Wallet payment without a customer is refused like FloCafe.
	guest, err := CreateOrder(CreateOrderInput{TableID: "tbl-1c27b5d3", OrderType: "dine_in",
		Subtotal: 10, Total: 10, PayableTotal: 10})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PayBillWithCustomer(guest.BillID, "wallet", 0, 0, ""); err == nil ||
		!strings.Contains(err.Error(), "Wallet payment requires a customer") {
		t.Fatalf("guest wallet err = %v", err)
	}
}

func TestLoyaltyDisabledEarnsNothing(t *testing.T) {
	copyDB(t)
	seedLoyalty(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE settings SET value = 'false' WHERE key = 'loyalty_enabled'`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	created := loyaltyOrder(t, 320)
	paid, err := PayBillWithCustomer(created.BillID, "cash", 0, 400, loyaltyCustomer)
	if err != nil {
		t.Fatal(err)
	}
	if paid.LoyaltyPointsEarned != 0 {
		t.Fatalf("earned = %v, want 0 when loyalty is off", paid.LoyaltyPointsEarned)
	}
}
