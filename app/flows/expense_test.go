package flows

import (
	"testing"

	"app/machine"
)

func TestExpenseMachine(t *testing.T) {
	if err := Expense.Validate(); err != nil {
		t.Fatal(err)
	}
	state, _, _, err := Expense.Apply("active", ExpenseCtx{}, machine.Event{Name: "pay", Data: ExpensePayData{AmountMinor: 100, DueMinor: 500}})
	if err != nil || state != "active" {
		t.Fatalf("partial pay = %q, %v", state, err)
	}
	if _, _, _, err := Expense.Apply("active", ExpenseCtx{}, machine.Event{Name: "pay", Data: ExpensePayData{AmountMinor: 600, DueMinor: 500}}); err == nil {
		t.Fatal("overpay accepted")
	} else if err.Error() != "expense_overpaid: Payment exceeds the amount due" {
		t.Fatalf("overpay err = %v", err)
	}
	if _, _, _, err := Expense.Apply("active", ExpenseCtx{HasPayments: true}, machine.Event{Name: "void"}); err == nil {
		t.Fatal("void with payments accepted")
	}
	state, _, _, err = Expense.Apply("active", ExpenseCtx{}, machine.Event{Name: "void"})
	if err != nil || state != "voided" {
		t.Fatalf("void = %q, %v", state, err)
	}
	state, _, _, err = Expense.Apply("active", ExpenseCtx{}, machine.Event{Name: "replace"})
	if err != nil || state != "replaced" {
		t.Fatalf("replace = %q, %v", state, err)
	}
	if _, _, _, err := Expense.Apply("voided", ExpenseCtx{}, machine.Event{Name: "pay", Data: ExpensePayData{AmountMinor: 1, DueMinor: 1}}); err == nil {
		t.Fatal("pay on voided accepted")
	}
}
