package main

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"os"
	"time"

	"app/cashsessions"
	"app/catalog"
	"app/dashboard"
	"app/expenses"
	"app/inventory"
	"app/kitchen"
	"app/pos"
	"app/refunds"
	"app/split"
	"app/store"
	"app/tables"
)

type SideOutput struct {
	Tickets map[string]string `json:"tickets"`
	Kots    map[string]string `json:"kots"`
	Reports any               `json:"reports"`
	Missing []string          `json:"missing"`
}

func ensureMVP() *sql.DB {
	db, err := store.Open()
	fail(err)
	fail(inventory.EnsureSchema(db))
	fail(expenses.EnsureSchema(db))
	fail(cashsessions.EnsureSchemaFull(db))
	if !hasTable(db, "product_variants") {
		mustExec(db, `CREATE TABLE product_variants (
			id TEXT PRIMARY KEY, product_id TEXT NOT NULL, name TEXT NOT NULL, sku TEXT, barcode TEXT,
			price REAL NOT NULL, online_price REAL DEFAULT NULL, cost_price REAL DEFAULT NULL,
			track_inventory INTEGER DEFAULT 0, stock_quantity REAL DEFAULT 0,
			low_stock_threshold REAL DEFAULT NULL, inventory_product_id TEXT DEFAULT NULL,
			inventory_deduction_quantity REAL DEFAULT 1, is_active INTEGER DEFAULT 1,
			sort_order INTEGER DEFAULT 0, created_at TEXT DEFAULT CURRENT_TIMESTAMP,
			updated_at TEXT DEFAULT CURRENT_TIMESTAMP, recipe_multiplier REAL NOT NULL DEFAULT 1,
			archived_at TEXT DEFAULT NULL)`)
	}
	return db
}

func seedSide(db *sql.DB) {
	now := time.Now().UTC().Format("2006-01-01 00:00:00")
	mustExec(db, `INSERT OR REPLACE INTO product_variants
		(id, product_id, name, sku, price, track_inventory, stock_quantity, is_active, sort_order, created_at, updated_at)
		VALUES ('var-bc-large', ?, 'Large', 'BC-L', 360, 1, 15, 1, 1, ?, ?)`, prodBC, now, now)
	mustExec(db, `INSERT OR REPLACE INTO addon_groups
		(id, name, description, is_required, min_selection, max_selection, allow_multiple_quantities, is_active, sort_order, created_at, updated_at)
		VALUES ('ag-extras', 'Extras', NULL, 0, 0, 2, 1, 1, 1, ?, ?)`, now, now)
	mustExec(db, `INSERT OR REPLACE INTO addons
		(id, addon_group_id, name, price, is_active, sort_order, created_at, updated_at, track_inventory, stock_quantity)
		VALUES ('ad-cheese', 'ag-extras', 'Extra Cheese', 30, 1, 1, ?, ?, 1, 10)`, now, now)
	mustExec(db, `INSERT OR REPLACE INTO addon_group_product (product_id, addon_group_id) VALUES (?, 'ag-extras')`, prodBC)
	mustExec(db, `UPDATE products SET track_inventory = 1, stock_quantity = 20 WHERE id IN (?, ?)`, prodBC, prodPT)
	mustExec(db, `INSERT OR REPLACE INTO supplies
		(id, name, base_unit, stock_quantity, low_stock_threshold, unit_cost, is_active, created_at, updated_at)
		VALUES ('sup-paneer', 'Paneer', 'g', 1000, 100, 0.5, 1, ?, ?)`, now, now)
	mustExec(db, `INSERT OR REPLACE INTO recipes (id, product_id, yield_quantity, is_active, created_at, updated_at)
		VALUES ('rec-butter-chicken', ?, 1, 1, ?, ?)`, prodBC, now, now)
	mustExec(db, `INSERT OR REPLACE INTO recipe_items (id, recipe_id, supply_id, quantity, unit, created_at)
		VALUES ('reci-paneer', 'rec-butter-chicken', 'sup-paneer', 100, 'g', ?)`, now)
}

func billTotal(db *sql.DB, billID int64) float64 {
	var total float64
	fail(db.QueryRow(`SELECT COALESCE(total,0) FROM bills WHERE id = ?`, billID).Scan(&total))
	return total
}

func itemIDs(db *sql.DB, orderID int64) []int64 {
	rows, err := db.Query(`SELECT id FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	fail(err)
	defer rows.Close()
	var ids []int64
	for rows.Next() {
		var id int64
		fail(rows.Scan(&id))
		ids = append(ids, id)
	}
	fail(rows.Err())
	return ids
}

func readBase64(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		fail(err)
	}
	return base64.StdEncoding.EncodeToString(data)
}

func runMVP(outPath, today string) {
	if today == "" {
		loc, err := time.LoadLocation("Asia/Kolkata")
		if err != nil {
			loc = time.UTC
		}
		today = time.Now().In(loc).Format("2006-01-02")
	}
	db := ensureMVP()
	seedSide(db)
	out := SideOutput{Tickets: map[string]string{}, Kots: map[string]string{}}

	// Step 1: open cash session (float 1000), dine-in order with variant and add-on,
	// send to kitchen, move items preparing/ready/served, pay cash with change.
	sess, err := cashsessions.Open(ownerID, 100000)
	check(err, "open session")
	qty1 := 1
	kot, err := pos.SendToKitchenAs(ownerID, pos.QuoteInput{
		Items: []pos.QuoteItem{
			{ProductID: prodBC, Quantity: 1, VariantID: varLarge, Addons: []catalog.AddonSelection{{ID: addonChs, Quantity: &qty1}}},
			{ProductID: prodPT, Quantity: 2},
		},
		OrderType: "dine_in",
	}, table1ID, "1", 0)
	check(err, "step1 send to kitchen")
	out.Kots[kot.OrderNumber] = readBase64(kot.Path)
	for _, id := range itemIDs(db, kot.OrderID) {
		for _, st := range []string{"preparing", "ready", "served"} {
			_, err := kitchen.UpdateItemStatusAs(ownerID, id, st, "")
			check(err, fmt.Sprintf("step1 item %d -> %s", id, st))
		}
	}
	bill1, err := pos.GenerateBill(ownerID, kot.OrderID)
	check(err, "step1 generate bill")
	total1 := billTotal(db, bill1.BillID)
	_, err = pos.PayBillAs(ownerID, bill1.BillID, total1+100)
	check(err, "step1 pay")

	// Step 2a: takeaway with item discount and order discount %, paid by card.
	started2a, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items:     []pos.QuoteItem{{ProductID: prodBC, Quantity: 2, VariantID: varLarge}, {ProductID: prodCola, Quantity: 1}},
		OrderType: "takeaway",
	}, "", "")
	check(err, "step2a start")
	ids2a := itemIDs(db, started2a.OrderID)
	_, err = pos.ApplyItemDiscount(ownerID, started2a.OrderID, ids2a[0], "amount", 50, "", "")
	check(err, "step2a item discount")
	_, err = pos.ApplyOrderDiscount(ownerID, started2a.OrderID, "percentage", 10, "day diff", "", "", false)
	check(err, "step2a order discount")
	bill2a, err := pos.GenerateBill(ownerID, started2a.OrderID)
	check(err, "step2a generate bill")
	_, err = pos.PayBillWithMethodAs(ownerID, bill2a.BillID, "card", 0, billTotal(db, bill2a.BillID))
	check(err, "step2a pay")

	// Step 2b: dine-in order with a tax-override product and the service charge,
	// paid with the custom UPI payment method.
	started2b, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items:     []pos.QuoteItem{{ProductID: prodPT, Quantity: 2}},
		OrderType: "dine_in",
	}, table2ID, "2")
	check(err, "step2b start")
	bill2b, err := pos.GenerateBill(ownerID, started2b.OrderID)
	check(err, "step2b generate bill")
	_, err = pos.PayBillWithMethodAs(ownerID, bill2b.BillID, "custom", 1, billTotal(db, bill2b.BillID))
	check(err, "step2b pay")

	// Step 3: loyalty earn on customer order, then redeem points with walletpayment.
	started3a, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items:      []pos.QuoteItem{{ProductID: prodBC, Quantity: 3, VariantID: varLarge}},
		OrderType:  "takeaway",
		CustomerID: customer1,
	}, "", "")
	check(err, "step3a start")
	bill3a, err := pos.GenerateBill(ownerID, started3a.OrderID)
	check(err, "step3a generate bill")
	pay3a, err := pos.PayBillWithCustomerAs(ownerID, bill3a.BillID, "cash", 0, billTotal(db, bill3a.BillID), customer1)
	check(err, "step3a pay")
	_ = pay3a
	started3b, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items:      []pos.QuoteItem{{ProductID: prodCola, Quantity: 1}},
		OrderType:  "takeaway",
		CustomerID: customer1,
	}, "", "")
	check(err, "step3b start")
	bill3b, err := pos.GenerateBill(ownerID, started3b.OrderID)
	check(err, "step3b generate bill")
	_, err = pos.PayBillWithCustomerAs(ownerID, bill3b.BillID, "wallet", 0, 0, customer1)
	check(err, "step3b wallet pay")

	// Step 4a: split check into 2 parts, pay one cash and one card.
	started4a, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items:     []pos.QuoteItem{{ProductID: prodBC, Quantity: 1, VariantID: varLarge}, {ProductID: prodCola, Quantity: 1}},
		OrderType: "dine_in",
	}, table1ID, "1")
	check(err, "step4a start")
	ids4a := itemIDs(db, started4a.OrderID)
	bill4a, err := pos.GenerateBill(ownerID, started4a.OrderID)
	check(err, "step4a generate bill")
	view, err := split.SplitCheckAs(ownerID, bill4a.BillID, []split.CheckInput{
		{Label: "Guest 1", Items: []split.CheckItem{{ItemID: ids4a[0], Quantity: 1}}},
		{Label: "Guest 2", Items: []split.CheckItem{{ItemID: ids4a[1], Quantity: 1}}},
	})
	check(err, "step4a split")
	if len(view.Parts) != 2 {
		fail(fmt.Errorf("step4a split returned %d parts", len(view.Parts)))
	}
	_, err = split.PayPartWithMethodAs(ownerID, view.Parts[0].BillID, "cash", 0, view.Parts[0].Total)
	check(err, "step4a part0 cash")
	_, err = split.PayPartWithMethodAs(ownerID, view.Parts[1].BillID, "card", 0, view.Parts[1].Total)
	check(err, "step4a part1 card")

	// Step 4b: hold an order on table 2, resume it, pay it.
	heldItems := `[{"id":"line-1","product":{"id":"` + prodBC + `","name":"Butter Chicken"},"quantity":1,"addons":[],"special_instructions":""}]`
	heldID, err := tables.SaveHeldOrder(ownerID, tables.HeldInput{TableID: table2ID, Items: heldItems, GuestCount: 1})
	check(err, "step4b hold")
	started4b, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items:     []pos.QuoteItem{{ProductID: prodBC, Quantity: 1, VariantID: varLarge}},
		OrderType: "dine_in",
	}, table2ID, "2")
	check(err, "step4b resume order")
	deleted, err := tables.DeleteHeldOrder(ownerID, table2ID, heldID)
	check(err, "step4b delete held")
	if !deleted {
		fail(fmt.Errorf("step4b held order %s was not deleted", heldID))
	}
	bill4b, err := pos.GenerateBill(ownerID, started4b.OrderID)
	check(err, "step4b generate bill")
	_, err = pos.PayBillAs(ownerID, bill4b.BillID, billTotal(db, bill4b.BillID))
	check(err, "step4b pay")

	// Step 5a: open dine-in order on table 1, start one item, void it with PIN.
	kot5, err := pos.SendToKitchenAs(ownerID, pos.QuoteInput{
		Items:     []pos.QuoteItem{{ProductID: prodBC, Quantity: 1, VariantID: varLarge}, {ProductID: prodCola, Quantity: 1}},
		OrderType: "dine_in",
	}, table1ID, "1", 0)
	check(err, "step5a send to kitchen")
	out.Kots[kot5.OrderNumber] = readBase64(kot5.Path)
	ids5a := itemIDs(db, kot5.OrderID)
	_, err = kitchen.UpdateItemStatusAs(ownerID, ids5a[0], "preparing", "")
	check(err, "step5a preparing")
	_, err = pos.RemoveOrderItem(ownerID, kot5.OrderID, ids5a[0], "void test", ownerID, "1234")
	check(err, "step5a void item")

	// Step 5b: cancel another order.
	started5b, err := pos.StartOrderAs(ownerID, pos.QuoteInput{
		Items:     []pos.QuoteItem{{ProductID: prodCola, Quantity: 1}},
		OrderType: "takeaway",
	}, "", "")
	check(err, "step5b start")
	_, err = pos.CancelOrder(ownerID, started5b.OrderID, "customer changed mind", "", "")
	check(err, "step5b cancel order")

	// Step 5c: partial cash refund with approver PIN, then a wallet refund.
	_, err = refunds.Create(ownerID, refunds.Input{
		BillID: bill2a.BillID, Amount: 20, Method: "cash", Reason: "partial cash",
		ApproverID: ownerID, Pin: "1234",
	})
	check(err, "step5c cash refund")
	_, err = refunds.Create(ownerID, refunds.Input{
		BillID: bill3a.BillID, Amount: 10, Method: "wallet", Reason: "goodwill",
		ApproverID: ownerID, Pin: "1234",
	})
	check(err, "step5c wallet refund")

	// Step 6a: a cash expense from the drawer.
	cat, err := expenses.SaveCategoryAs(ownerID, expenses.CategoryInput{Name: "Supplies", Active: true})
	check(err, "step6a category")
	exp, err := expenses.SaveExpenseAs(ownerID, expenses.ExpenseInput{
		CategoryID: cat.ID, Description: "Napkins", Amount: "50", Currency: "INR",
		IncurredOn: today, Payee: "Vendor",
	})
	check(err, "step6a expense")
	_, err = expenses.RecordExpensePaymentAs(ownerID, expenses.PaymentInput{
		ExpenseID: exp.ID, Amount: "50", Method: "cash", Reference: "petty", Currency: "INR",
	})
	check(err, "step6a expense pay")
	// Step 6b: a manual pay-out drawer movement.
	_, err = cashsessions.RecordMovement(ownerID, today, "pay_out", 2500, "Milk delivery", 0)
	check(err, "step6b cash movement")

	// Step 6c: close the session with counted cash that gives a variance.
	_, err = cashsessions.Close(ownerID, sess.ID, 150000, "day close")
	check(err, "step6c close")

	// Receipt bytes for every bill that had money collected.
	rows, err := db.Query(`SELECT id, bill_number FROM bills WHERE paid_amount > 0 ORDER BY id`)
	fail(err)
	type billRef struct {
		id     int64
		number string
	}
	var bills []billRef
	for rows.Next() {
		var b billRef
		fail(rows.Scan(&b.id, &b.number))
		bills = append(bills, b)
	}
	fail(rows.Err())
	rows.Close()
	for _, b := range bills {
		number, data, err := pos.TicketBytes(b.id)
		if err != nil {
			out.Missing = append(out.Missing, fmt.Sprintf("receipt build for %s: %v", b.number, err))
			continue
		}
		out.Tickets[number] = base64.StdEncoding.EncodeToString(data)
	}

	stats, err := dashboard.Get(today, today)
	fail(err)
	out.Reports = stats
	writeJSON(outPath, out)
}
