package expenses

import "app/internal/fn"

func init() {
	fn.Register("app/expenses", map[string]any{
		"getExpenseContext":     fn.Actor(GetContextAs),
		"listExpenseCategories": fn.Actor(ListCategoriesAs),
		"saveExpenseCategory":   fn.Actor(SaveCategoryAs),
		"listExpenses":          fn.Actor(ListExpensesAs),
		"getExpense":            fn.Actor(GetExpenseAs),
		"saveExpense":           fn.Actor(SaveExpenseAs),
		"recordExpensePayment":  fn.Actor(RecordExpensePaymentAs),
		"voidExpense":           fn.Actor(VoidExpenseAs),
		"summarizeExpenses":     fn.Actor(SummarizeExpensesAs),
	})
}
