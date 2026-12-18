package flows

import "app/machine"

// ExpenseCtx holds the facts FloCafe's expense status guards read.
type ExpenseCtx struct {
	HasPayments bool // net paid is not zero
}

// ExpensePayData is the event data for a payment move.
type ExpensePayData struct {
	AmountMinor int64 // payment amount in minor units
	DueMinor    int64 // remaining balance before the payment
}

func guardExpenseNoPayments(c ExpenseCtx, _ machine.Event) error {
	if c.HasPayments {
		return machine.Reason{Code: "expense_has_payments", Message: "Expense has recorded payments; reverse them before voiding or replacing" /* FloCafe main/services/expenses.ts:980-983 */}
	}
	return nil
}

func guardExpensePay(c ExpenseCtx, e machine.Event) error {
	d, ok := e.Data.(ExpensePayData)
	if !ok || d.AmountMinor <= 0 {
		return machine.Reason{Code: "amount_invalid", Message: "Amount must be a positive integer number of minor units" /* FloCafe main/services/expenses.ts:224-228 */}
	}
	if d.AmountMinor > d.DueMinor {
		return machine.Reason{Code: "expense_overpaid", Message: "Payment exceeds the amount due" /* FloCafe main/services/expenses.ts:1277-1278 */}
	}
	return nil
}

// Expense is the expense status machine that FloCafe derives in its projection
// (main/services/expenses.ts:493-497): active -> voided/replaced, and payments
// keep it active. FloCafe has no status column, so the stored status is derived
// from voided_at and replaces_expense_id; the machine owns the allowed moves.
var Expense = machine.Def[ExpenseCtx]{
	ID:      "expense",
	Initial: "active",
	States:  []string{"active", "voided", "replaced"},
	T: []machine.T[ExpenseCtx]{
		// recordExpensePayment: main/services/expenses.ts:1271 requires an active expense.
		{Event: "pay", From: []string{"active"}, To: "active", Guard: guardExpensePay},
		// voidExpense: main/services/expenses.ts:1108-1115.
		{Event: "void", From: []string{"active"}, To: "voided", Guard: guardExpenseNoPayments},
		// replaceExpense: main/services/expenses.ts:1131-1150.
		{Event: "replace", From: []string{"active"}, To: "replaced", Guard: guardExpenseNoPayments},
	},
}
