package expenses

import (
	"database/sql"
	"strings"
	"testing"

	"app/cashsessions"
)

const testOwnerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func TestExpensePaymentsLifecycle(t *testing.T) {
	dbFile := copyDB(t)
	ctx, err := GetContext()
	if err != nil {
		t.Fatal(err)
	}
	cat, err := SaveCategory(CategoryInput{Name: "Rent", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	exp, err := SaveExpense(ExpenseInput{CategoryID: cat.ID, Description: "January rent", Amount: "1000.00", IncurredOn: ctx.BusinessDate})
	if err != nil {
		t.Fatal(err)
	}

	bad, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "0", Method: "card"})
	if err == nil || bad.Expense.ID != "" {
		t.Fatal("zero amount accepted")
	}
	if _, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "10", Method: "bitcoin"}); err == nil ||
		err.Error() != "method must be one of: cash, card, bank_transfer, other" {
		t.Fatalf("bad method err = %v", err)
	}
	if _, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "10", Method: "card", Reference: strings.Repeat("x", 201)}); err == nil ||
		err.Error() != "reference must be at most 200 characters" {
		t.Fatalf("long reference err = %v", err)
	}
	if _, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "10", Method: "card", Currency: "USD"}); err == nil ||
		err.Error() != "currency_code must match the expense currency (INR)" {
		t.Fatalf("currency mismatch err = %v", err)
	}

	part, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "400.00", Method: "card", Reference: "CARD-1"})
	if err != nil {
		t.Fatal(err)
	}
	if part.Payment.AmountMinor != 40000 || part.Payment.Method != "card" || part.Payment.Reference != "CARD-1" ||
		part.Payment.BusinessDate != ctx.BusinessDate || part.Payment.ReversalOf != nil || part.Payment.CashMovementID != nil {
		t.Fatalf("payment = %+v", part.Payment)
	}
	if part.Expense.PaidMinor != 40000 || part.Expense.DueMinor == nil || *part.Expense.DueMinor != 60000 || part.Expense.Status != "active" {
		t.Fatalf("part expense = %+v", part.Expense)
	}

	// Payments block void and replace like FloCafe.
	if _, err := VoidExpense(exp.ID, "duplicate"); err == nil ||
		err.Error() != "Expense has recorded payments; reverse them before voiding or replacing" {
		t.Fatalf("void with payments err = %v", err)
	}
	if _, err := SaveExpense(ExpenseInput{ID: exp.ID, CategoryID: cat.ID, Description: "edited", Amount: "10", IncurredOn: ctx.BusinessDate, Reason: "fix"}); err == nil ||
		!strings.Contains(err.Error(), "recorded payments") {
		t.Fatalf("replace with payments err = %v", err)
	}

	if _, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "700.00", Method: "card"}); err == nil ||
		err.Error() != "Payment exceeds the amount due" {
		t.Fatalf("overpay err = %v", err)
	}
	full, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "600.00", Method: "bank_transfer"})
	if err != nil {
		t.Fatal(err)
	}
	if full.Expense.PaidMinor != 100000 || full.Expense.DueMinor == nil || *full.Expense.DueMinor != 0 {
		t.Fatalf("full expense = %+v", full.Expense)
	}
	if _, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "1", Method: "card"}); err == nil ||
		err.Error() != "Payment exceeds the amount due" {
		t.Fatalf("paid expense err = %v", err)
	}
	payments, err := ListExpensePayments(exp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(payments) != 2 {
		t.Fatalf("payments = %+v", payments)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var stored int
	if err := db.QueryRow(`SELECT COUNT(*) FROM expense_payments WHERE expense_id = ? AND reversal_of IS NULL`, exp.ID).Scan(&stored); err != nil || stored != 2 {
		t.Fatalf("stored payments = %d err=%v", stored, err)
	}
}

func TestExpenseCashPaymentNeedsOpenSession(t *testing.T) {
	dbFile := copyDB(t)
	ctx, err := GetContext()
	if err != nil {
		t.Fatal(err)
	}
	cat, err := SaveCategory(CategoryInput{Name: "Supplies", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	exp, err := SaveExpense(ExpenseInput{CategoryID: cat.ID, Description: "Cleaning", Amount: "300.00", IncurredOn: ctx.BusinessDate})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "100", Method: "cash"}); err == nil ||
		err.Error() != "No open cash session: open a shift before moving drawer money for an expense" {
		t.Fatalf("cash without session err = %v", err)
	}
	session, err := cashsessions.Open(testOwnerID, 100000)
	if err != nil {
		t.Fatal(err)
	}
	result, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "120.00", Method: "cash"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Expense.PaidMinor != 12000 || result.Payment.CashMovementID == nil {
		t.Fatalf("cash result = %+v", result)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var movementType, reason string
	var amount, sessionID int64
	if err := db.QueryRow(`SELECT movement_type, amount_cents, reason, COALESCE(cash_session_id, 0) FROM cash_drawer_movements WHERE id = ?`,
		*result.Payment.CashMovementID).Scan(&movementType, &amount, &reason, &sessionID); err != nil {
		t.Fatal(err)
	}
	if movementType != "pay_out" || amount != 12000 || reason != "Expense payment: Cleaning" || sessionID != session.ID {
		t.Fatalf("movement = %s %d %q %d", movementType, amount, reason, sessionID)
	}
	// A closed day refuses new drawer money (cash-drawer-movements.ts:57-58).
	if _, err := db.Exec(`INSERT INTO cash_closures (scope, business_date, period_start, period_end,
		expected_cash_cents, counted_cash_cents, variance_cents, gross_collected_cents, refunded_cents,
		net_collected_cents, bill_count, refund_count, z_number, closed_by)
		VALUES ('day', ?, ?, ?, 0, 0, 0, 0, 0, 0, 0, 0, 999, ?)`, ctx.BusinessDate, ctx.BusinessDate+" 00:00:00", ctx.BusinessDate+" 23:59:59", testOwnerID); err != nil {
		t.Fatal(err)
	}
	if _, err := RecordExpensePayment(PaymentInput{ExpenseID: exp.ID, Amount: "50", Method: "cash"}); err == nil ||
		err.Error() != "This day is already closed" {
		t.Fatalf("closed day err = %v", err)
	}
}
