package expenses

import (
	"app/perm"
	"app/store"
)

func GetContextAs(actorID string) (Context, error) {
	if _, err := perm.Require(actorID, "expenses.view"); err != nil {
		return Context{}, err
	}
	return GetContext()
}

func ListCategoriesAs(actorID string, includeInactive bool) (CategoryList, error) {
	if _, err := perm.Require(actorID, "expenses.view"); err != nil {
		return CategoryList{}, err
	}
	return ListCategories(includeInactive)
}

func SaveCategoryAs(actorID string, in CategoryInput) (Category, error) {
	if _, err := perm.Require(actorID, "expenses.manage"); err != nil {
		return Category{}, err
	}
	return SaveCategory(in)
}

func ListExpensesAs(actorID string, f ExpenseFilter) (ExpensePage, error) {
	if _, err := perm.Require(actorID, "expenses.view"); err != nil {
		return ExpensePage{}, err
	}
	return ListExpenses(f)
}

func GetExpenseAs(actorID, id string) (Expense, error) {
	if _, err := perm.Require(actorID, "expenses.view"); err != nil {
		return Expense{}, err
	}
	return GetExpense(id)
}

func SaveExpenseAs(actorID string, in ExpenseInput) (Expense, error) {
	if _, err := perm.Require(actorID, "expenses.manage"); err != nil {
		return Expense{}, err
	}
	return SaveExpense(in)
}

func RecordExpensePaymentAs(actorID string, in PaymentInput) (PaymentResult, error) {
	if _, err := perm.Require(actorID, "expenses.view"); err != nil {
		return PaymentResult{}, err
	}
	if _, err := perm.Require(actorID, "expenses.pay"); err != nil {
		return PaymentResult{}, err
	}
	if in.Method == "cash" {
		if _, err := perm.Require(actorID, "cash.movements.manage"); err != nil {
			return PaymentResult{}, err
		}
	}
	db, err := store.Open()
	if err != nil {
		return PaymentResult{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return PaymentResult{}, err
	}
	return recordExpensePaymentWithActor(db, actorID, in)
}

func VoidExpenseAs(actorID, id, reasonText string) (Expense, error) {
	if _, err := perm.Require(actorID, "expenses.reverse"); err != nil {
		return Expense{}, err
	}
	return VoidExpense(id, reasonText)
}

func SummarizeExpensesAs(actorID string, f ExpenseFilter) (Summary, error) {
	if _, err := perm.Require(actorID, "expenses.view"); err != nil {
		return Summary{}, err
	}
	return SummarizeExpenses(f)
}
