// Command inventory-expenses-write exercises the MVP inventory and expenses
// packages on a DB copy and writes the values they saved. Used by
// scripts/inventory-expenses-roundtrip.sh.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"

	"app/expenses"
	"app/inventory"
	"app/pos"
	"app/store"
)

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	return v
}

func fp(v float64) *float64 { return &v }

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: inventory-expenses-write <out.json>")
		os.Exit(2)
	}
	out := map[string]any{}

	// Supplies: create, edit, movements, archive (delete).
	sup := must(inventory.SaveSupply(inventory.SupplyInput{
		Name: "Roundtrip Starts", BaseUnit: "kg", OpeningStock: 5,
		LowStockThreshold: fp(1), UnitCost: fp(2), Active: true,
	}))
	sup = must(inventory.SaveSupply(inventory.SupplyInput{
		ID: sup.ID, Name: "Roundtrip Espresso Beans", BaseUnit: "kg",
		LowStockThreshold: fp(0.5), UnitCost: fp(2.5), Active: true,
	}))
	must(inventory.RecordMovement(inventory.MovementInput{
		SupplyID: sup.ID, Type: "receive", Quantity: 500, Unit: "g", UnitCost: fp(4),
	}))
	waste := must(inventory.RecordMovement(inventory.MovementInput{
		SupplyID: sup.ID, Type: "waste", Quantity: 200, Unit: "g", Reason: "spilled",
	}))
	out["wasteMovement"] = waste
	temp := must(inventory.SaveSupply(inventory.SupplyInput{Name: "Roundtrip Temp Supply", BaseUnit: "each", Active: true}))
	if err := inventory.DeleteSupply(temp.ID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out["deletedSupplyID"] = temp.ID

	csvText := "name,base_unit,opening_stock,low_stock_threshold,is_active\nRoundtrip Oat Milk,l,8,2,yes\nRoundtrip Espresso Beans,l,1,0,yes\nBad Row,oz,1,0,yes\n"
	plan := must(inventory.ImportSupplies(csvText, true, ""))
	done := must(inventory.ImportSupplies(csvText, false, plan.ReviewToken))
	out["csvImport"] = done
	csvOut := must(inventory.ExportSuppliesCSV())
	out["csvExport"] = csvOut

	supplies := must(inventory.ListSupplies(inventory.SupplyFilter{IncludeInactive: true}))
	var finalSup inventory.Supply
	for _, s := range supplies {
		if s.ID == sup.ID {
			finalSup = s
		}
	}
	out["supply"] = finalSup
	out["supplyMovements"] = must(inventory.ListMovements(inventory.MovementFilter{SupplyID: sup.ID, PerPage: 10})).Movements

	// Sale: a tracked product sold through app/pos moves stock and writes a movement.
	db, err := store.Open()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if _, err := db.Exec(`UPDATE products SET track_inventory = 1, stock_quantity = 100 WHERE id = 'prod-demo-butter-chicken'`); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	db.Close()
	created := must(pos.CreateOrder(pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 640, Total: 640, PayableTotal: 640,
		Items: []pos.OrderItemInput{{
			ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken", UnitPrice: 320,
			Quantity: 2, Subtotal: 640, Total: 640, TaxBreakdownJSON: "[]", TaxType: "none",
		}},
	}))
	db, _ = store.Open()
	defer db.Close()
	var itemID int64
	if err := db.QueryRow(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id DESC LIMIT 1`, created.OrderID).Scan(&itemID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var stockAfter, delta float64
	var kind, refType, refID string
	if err := db.QueryRow(`SELECT stock_quantity FROM products WHERE id = 'prod-demo-butter-chicken'`).Scan(&stockAfter); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := db.QueryRow(`SELECT quantity_delta, movement_type, reference_type, reference_id FROM inventory_movements
		WHERE product_id = 'prod-demo-butter-chicken' ORDER BY id DESC LIMIT 1`).Scan(&delta, &kind, &refType, &refID); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out["sale"] = map[string]any{
		"orderID": created.OrderID, "itemID": itemID, "productID": "prod-demo-butter-chicken",
		"stockAfter": stockAfter, "quantityDelta": delta, "movementType": kind,
		"referenceType": refType, "referenceID": refID,
	}

	// Expenses: categories, create, replace (edit), void (delete), summary.
	ctx := must(expenses.GetContext())
	day := ctx.BusinessDate
	cat := must(expenses.SaveCategory(expenses.CategoryInput{Name: "Roundtrip Rent", Active: true}))
	inactive := must(expenses.SaveCategory(expenses.CategoryInput{Name: "Roundtrip Old Cat", Active: true}))
	inactive, err = expenses.SaveCategory(expenses.CategoryInput{ID: inactive.ID, Name: inactive.Name, Active: false})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	orig := must(expenses.SaveExpense(expenses.ExpenseInput{
		CategoryID: cat.ID, Description: "Roundtrip January rent", Amount: "1250.50",
		IncurredOn: day, Payee: "Landlord", Notes: "paid by bank",
	}))
	repl := must(expenses.SaveExpense(expenses.ExpenseInput{
		ID: orig.ID, CategoryID: cat.ID, Description: "Roundtrip January rent corrected",
		Amount: "1300.00", IncurredOn: day, Payee: "Landlord", Notes: "paid by bank", Reason: "typo",
	}))
	payment := must(expenses.RecordExpensePayment(expenses.PaymentInput{
		ExpenseID: repl.ID, Amount: "500.00", Method: "card", Reference: "CARD-REF-1",
	}))
	paidRepl := must(expenses.GetExpense(repl.ID))
	water := must(expenses.SaveExpense(expenses.ExpenseInput{
		CategoryID: cat.ID, Description: "Roundtrip Water", Amount: "50", IncurredOn: day,
	}))
	voided := must(expenses.VoidExpense(water.ID, "duplicate"))
	summary := must(expenses.SummarizeExpenses(expenses.ExpenseFilter{From: day, To: day}))
	list := must(expenses.ListExpenses(expenses.ExpenseFilter{From: day, To: day, Status: "all", Limit: 100}))
	out["category"] = cat
	out["inactiveCategory"] = inactive
	out["expenseOriginal"] = orig
	out["expenseReplacement"] = repl
	out["expensePaid"] = paidRepl
	out["expensePayment"] = payment.Payment
	out["expenseVoided"] = voided
	out["summary"] = summary
	out["expenseList"] = list.Expenses
	out["range"] = map[string]string{"from": day, "to": day}

	raw, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[1], append(raw, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	_ = sql.ErrNoRows
}
