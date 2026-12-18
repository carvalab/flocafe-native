// Command inventory-expenses-read reads FloCafe-created rows through the MVP
// packages (the reverse direction of the round-trip) or writes the MVP expense
// summary for the 1-year DB totals check.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/expenses"
	"app/inventory"
)

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return v
}

func near(a, b float64) bool {
	d := a - b
	return d < 1e-4 && d > -1e-4
}

func main() {
	if len(os.Args) == 5 && os.Args[1] == "summary" {
		out := os.Args[2]
		from, to := os.Args[3], os.Args[4]
		sum := must(expenses.SummarizeExpenses(expenses.ExpenseFilter{From: from, To: to}))
		raw, _ := json.MarshalIndent(map[string]any{"from": from, "to": to, "summary": sum}, "", "  ")
		if err := os.WriteFile(out, append(raw, '\n'), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: inventory-expenses-read <flocafe.json> | summary <out.json> <from> <to>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var flo struct {
		Supply struct {
			ID            string  `json:"id"`
			Name          string  `json:"name"`
			BaseUnit      string  `json:"base_unit"`
			StockQuantity float64 `json:"stock_quantity"`
		} `json:"supply"`
		Category struct {
			ID     string `json:"id"`
			Name   string `json:"name"`
			Active bool   `json:"active"`
		} `json:"category"`
		Expense struct {
			ID          string `json:"id"`
			AmountMinor int64  `json:"amount_minor"`
			PaidMinor   int64  `json:"paid_minor"`
			DueMinor    int64  `json:"due_minor"`
			Status      string `json:"status"`
			Description string `json:"description"`
			Payee       string `json:"payee"`
			Notes       string `json:"notes"`
			IncurredOn  string `json:"incurred_on"`
		} `json:"expense"`
		ExpensePayment struct {
			ID          string `json:"id"`
			AmountMinor int64  `json:"amount_minor"`
			Method      string `json:"method"`
			Reference   string `json:"reference"`
		} `json:"expensePayment"`
		Summary struct {
			Totals []struct {
				CurrencyCode string `json:"currency_code"`
				ExpenseCount int64  `json:"expense_count"`
				Incurred     int64  `json:"incurred_minor"`
				NetPaid      int64  `json:"net_paid_minor"`
				Due          int64  `json:"due_minor"`
			} `json:"totals"`
		} `json:"summary"`
		Range struct {
			From string `json:"from"`
			To   string `json:"to"`
		} `json:"range"`
	}
	if err := json.Unmarshal(raw, &flo); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	failures := []string{}
	check := func(label string, ok bool, got any) {
		if ok {
			fmt.Printf("  ok %s\n", label)
			return
		}
		failures = append(failures, fmt.Sprintf("%s: MVP read %v", label, got))
	}
	supplies := must(inventory.ListSupplies(inventory.SupplyFilter{IncludeInactive: true}))
	var gotSup *inventory.Supply
	for i := range supplies {
		if supplies[i].ID == flo.Supply.ID {
			gotSup = &supplies[i]
		}
	}
	check("FloCafe supply listed", gotSup != nil, nil)
	if gotSup != nil {
		check("FloCafe supply name", gotSup.Name == flo.Supply.Name, gotSup.Name)
		check("FloCafe supply stock", near(gotSup.StockQuantity, flo.Supply.StockQuantity), gotSup.StockQuantity)
		check("FloCafe supply unit", gotSup.BaseUnit == flo.Supply.BaseUnit, gotSup.BaseUnit)
	}
	mvPage := must(inventory.ListMovements(inventory.MovementFilter{SupplyID: flo.Supply.ID, PerPage: 10}))
	check("FloCafe supply opening movement", len(mvPage.Movements) == 1 && near(mvPage.Movements[0].QuantityDelta, 3), mvPage.Movements)
	cats := must(expenses.ListCategories(true))
	foundCat := false
	for _, c := range cats.Categories {
		if c.ID == flo.Category.ID && c.Name == flo.Category.Name {
			foundCat = true
		}
	}
	check("FloCafe category listed", foundCat, cats.Categories)
	list := must(expenses.ListExpenses(expenses.ExpenseFilter{From: flo.Range.From, To: flo.Range.To, Status: "all", Limit: 100}))
	var gotExp *expenses.Expense
	for i := range list.Expenses {
		if list.Expenses[i].ID == flo.Expense.ID {
			gotExp = &list.Expenses[i]
		}
	}
	check("FloCafe expense listed", gotExp != nil, list.Expenses)
	if gotExp != nil {
		check("FloCafe expense amount", gotExp.AmountMinor == flo.Expense.AmountMinor, gotExp.AmountMinor)
		check("FloCafe expense description", gotExp.Description == flo.Expense.Description, gotExp.Description)
		check("FloCafe expense payee", gotExp.Payee == flo.Expense.Payee, gotExp.Payee)
		check("FloCafe expense notes", gotExp.Notes == flo.Expense.Notes, gotExp.Notes)
		check("FloCafe expense incurred_on", gotExp.IncurredOn == flo.Expense.IncurredOn, gotExp.IncurredOn)
		check("FloCafe expense status", gotExp.Status == flo.Expense.Status, gotExp.Status)
		check("FloCafe expense paid", gotExp.PaidMinor == flo.Expense.PaidMinor, gotExp.PaidMinor)
		check("FloCafe expense due", gotExp.DueMinor != nil && *gotExp.DueMinor == flo.Expense.DueMinor, gotExp.DueMinor)
		pays := must(expenses.ListExpensePayments(flo.Expense.ID))
		foundPay := false
		for _, p := range pays {
			if p.ID == flo.ExpensePayment.ID && p.AmountMinor == flo.ExpensePayment.AmountMinor &&
				p.Method == flo.ExpensePayment.Method && p.Reference == flo.ExpensePayment.Reference {
				foundPay = true
			}
		}
		check("FloCafe expense payment listed", foundPay, pays)
	}
	mvpSum := must(expenses.SummarizeExpenses(expenses.ExpenseFilter{From: flo.Range.From, To: flo.Range.To}))
	if len(flo.Summary.Totals) != len(mvpSum.Totals) {
		failures = append(failures, fmt.Sprintf("summary totals count: FloCafe %d, MVP %d", len(flo.Summary.Totals), len(mvpSum.Totals)))
	} else {
		for i, ft := range flo.Summary.Totals {
			mt := mvpSum.Totals[i]
			check("FloCafe summary total "+ft.CurrencyCode,
				ft.ExpenseCount == mt.Count && ft.Incurred == mt.Incurred && ft.NetPaid == mt.NetPaid && ft.Due == mt.Due,
				mt)
		}
	}
	if len(failures) > 0 {
		fmt.Fprintln(os.Stderr, "MVP inventory/expenses reader FAILED:")
		for _, f := range failures {
			fmt.Fprintln(os.Stderr, "  - "+f)
		}
		os.Exit(1)
	}
	fmt.Println("MVP inventory/expenses reader passed")
}
