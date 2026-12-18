package expenses

import (
	"app/internal/testdb"
	"database/sql"
	"strings"
	"testing"
	"time"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func today() string { return time.Now().UTC().Format("2006-01-02") }

func TestExpenseLifecycleAndSummary(t *testing.T) {
	copyDB(t)
	cat, err := SaveCategory(CategoryInput{Name: "  Rent  ", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if cat.ID == "" || cat.Name != "Rent" || !cat.Active || cat.NameKey != "rent" {
		t.Fatalf("category = %+v", cat)
	}
	if _, err := SaveCategory(CategoryInput{Name: "rent", Active: true}); err == nil {
		t.Fatal("expected duplicate category error")
	}
	if _, err := SaveCategory(CategoryInput{Name: "  ", Active: true}); err == nil {
		t.Fatal("expected category name error")
	}
	cat2, err := SaveCategory(CategoryInput{Name: "Supplies", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveCategory(CategoryInput{ID: cat2.ID, Name: "Supplies", Active: false}); err != nil {
		t.Fatal(err)
	}

	// validation at the Go boundary
	day := today()
	if _, err := SaveExpense(ExpenseInput{CategoryID: cat.ID, Description: "Rent", Amount: "100", IncurredOn: "2026-02-30"}); err == nil {
		t.Fatal("expected invalid date error")
	}
	if _, err := SaveExpense(ExpenseInput{CategoryID: cat.ID, Description: "Rent", Amount: "0", IncurredOn: day}); err == nil {
		t.Fatal("expected positive amount error")
	}
	if _, err := SaveExpense(ExpenseInput{CategoryID: cat.ID, Description: " ", Amount: "100", IncurredOn: day}); err == nil {
		t.Fatal("expected description error")
	}
	if _, err := SaveExpense(ExpenseInput{CategoryID: cat2.ID, Description: "Rent", Amount: "100", IncurredOn: day}); err == nil {
		t.Fatal("expected inactive category error")
	}
	if _, err := SaveExpense(ExpenseInput{CategoryID: cat.ID, Description: "Rent", Amount: "100", IncurredOn: "2099-01-01"}); err == nil {
		t.Fatal("expected future date error")
	}

	created, err := SaveExpense(ExpenseInput{CategoryID: cat.ID, Description: "  January rent  ", Amount: "1250.50", IncurredOn: day, Payee: "Landlord", Notes: "paid by bank"})
	if err != nil {
		t.Fatal(err)
	}
	if created.AmountMinor != 125050 || created.Status != "active" || created.PaidMinor != 0 || created.DueMinor == nil || *created.DueMinor != 125050 {
		t.Fatalf("created = %+v", created)
	}
	if created.Description != "January rent" || created.CategoryName != "Rent" || created.CurrencyCode != "INR" {
		t.Fatalf("created fields = %+v", created)
	}

	// edit = replace: old becomes replaced, new linked to it
	repl, err := SaveExpense(ExpenseInput{ID: created.ID, CategoryID: cat.ID, Description: "January rent fixed", Amount: "1300", IncurredOn: day, Reason: "typo"})
	if err != nil {
		t.Fatal(err)
	}
	if repl.ID == created.ID || repl.ReplacesExpenseID == nil || *repl.ReplacesExpenseID != created.ID || repl.AmountMinor != 130000 {
		t.Fatalf("replacement = %+v", repl)
	}
	if _, err := SaveExpense(ExpenseInput{ID: created.ID, CategoryID: cat.ID, Description: "Again", Amount: "10", IncurredOn: day}); err == nil {
		t.Fatal("expected reason required and/or already replaced error")
	}

	second, err := SaveExpense(ExpenseInput{CategoryID: cat.ID, Description: "Water", Amount: "50", IncurredOn: day})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VoidExpense(second.ID, ""); err == nil {
		t.Fatal("expected void reason error")
	}
	voided, err := VoidExpense(second.ID, "duplicate")
	if err != nil {
		t.Fatal(err)
	}
	if voided.Status != "voided" || voided.VoidedAt == nil || voided.VoidReason == nil || *voided.VoidReason != "duplicate" {
		t.Fatalf("voided = %+v", voided)
	}

	list, err := ListExpenses(ExpenseFilter{From: day, To: day, Status: "all"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Expenses) != 3 {
		t.Fatalf("list all = %+v", list.Expenses)
	}
	byID := map[string]Expense{}
	for _, e := range list.Expenses {
		byID[e.ID] = e
	}
	if byID[created.ID].Status != "replaced" || byID[second.ID].Status != "voided" || byID[repl.ID].Status != "active" {
		t.Fatalf("statuses = %+v", byID)
	}
	active, _ := ListExpenses(ExpenseFilter{From: day, To: day, Status: "active"})
	if len(active.Expenses) != 1 || active.Expenses[0].ID != repl.ID {
		t.Fatalf("active = %+v", active.Expenses)
	}
	otherDay, _ := ListExpenses(ExpenseFilter{From: "2020-01-01", To: "2020-01-02", Status: "all"})
	if len(otherDay.Expenses) != 0 {
		t.Fatalf("out of range = %+v", otherDay.Expenses)
	}

	sum, err := SummarizeExpenses(ExpenseFilter{From: day, To: day})
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.Totals) != 1 || sum.Totals[0].Count != 1 || sum.Totals[0].Incurred != 130000 ||
		sum.Totals[0].NetPaid != 0 || sum.Totals[0].Due != 130000 {
		t.Fatalf("summary = %+v", sum)
	}
	if len(sum.Groups) != 1 || sum.Groups[0].CategoryName != "Rent" {
		t.Fatalf("groups = %+v", sum.Groups)
	}

	// Page 1 of 1 -> cursor
	p1, _ := ListExpenses(ExpenseFilter{From: day, To: day, Status: "all", Limit: 1})
	if len(p1.Expenses) != 1 || p1.NextCursor == "" {
		t.Fatalf("page1 = %+v", p1)
	}
	p2, _ := ListExpenses(ExpenseFilter{From: day, To: day, Status: "all", Limit: 1, Cursor: p1.NextCursor})
	if len(p2.Expenses) != 1 || p2.Expenses[0].ID == p1.Expenses[0].ID {
		t.Fatalf("page2 = %+v", p2)
	}
}

func TestExpenseReadsFloCafeLedgerPayments(t *testing.T) {
	dbFile := copyDB(t)
	cat, err := SaveCategory(CategoryInput{Name: "Rent", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	exp, err := SaveExpense(ExpenseInput{CategoryID: cat.ID, Description: "Rent", Amount: "100", IncurredOn: today()})
	if err != nil {
		t.Fatal(err)
	}
	db, _ := sql.Open("sqlite3", "file:"+dbFile)
	defer db.Close()
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	if _, err := db.Exec(`INSERT INTO expense_payments (id, expense_id, amount_minor, method, business_date, created_by, created_at)
		VALUES ('pay1', ?, 4000, 'cash', ?, 'f6b9ae83-0e5e-49aa-acf9-d867be72185f', ?)`, exp.ID, today(), now); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO expense_payments (id, expense_id, amount_minor, method, business_date, reversal_of, reason, created_by, created_at)
		VALUES ('pay2', ?, 1000, 'cash', ?, 'pay1', 'wrong', 'f6b9ae83-0e5e-49aa-acf9-d867be72185f', ?)`, exp.ID, today(), now); err != nil {
		t.Fatal(err)
	}
	got, err := GetExpense(exp.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PaidMinor != 3000 || got.DueMinor == nil || *got.DueMinor != 7000 {
		t.Fatalf("paid projection = %+v", got)
	}
	if _, err := VoidExpense(exp.ID, "no"); err == nil || !strings.Contains(err.Error(), "payment") {
		t.Fatalf("expected payments guard, got %v", err)
	}
}
