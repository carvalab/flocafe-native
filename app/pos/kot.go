package pos

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"app/flows"
	"app/inventory"
	"app/receipt"
	appsettings "app/settings"
	"app/stations"
	"app/store"
)

type KOTResult struct {
	OrderID     int64  `json:"orderID"`
	OrderNumber string `json:"orderNumber"`
	ItemCount   int    `json:"itemCount"`
	Bytes       int    `json:"bytes"`
	Path        string `json:"path"`
	Skipped     bool   `json:"skipped"`
}

func kotFilePath(orderNumber string) string {
	dir := os.Getenv("FLO_TICKET_DIR")
	if dir == "" {
		dir = filepath.Join("testdata", "tickets")
	}
	return filepath.Join(dir, "kot-"+orderNumber+".bin")
}

// PrintKOT prints a kitchen order ticket for the pending items of an order.
// When itemIDs is non-empty, only those items print (FloCafe's add-items path).
func PrintKOT(orderID int64, itemIDs []int64) (KOTResult, error) {
	db, err := store.Open()
	if err != nil {
		return KOTResult{}, err
	}
	defer db.Close()
	return printKOTDB(db, orderID, itemIDs)
}

func printKOTDB(db *sql.DB, orderID int64, itemIDs []int64) (KOTResult, error) {
	settingsMap, err := store.ReadSettings(db)
	if err != nil {
		return KOTResult{}, err
	}
	if settingsMap["kot_printing_enabled"] == "false" {
		return KOTResult{}, fmt.Errorf("KOT printing is disabled for this business")
	}
	if cols, err := store.ColumnSet(db, "orders"); err == nil && cols["release_status"] {
		var release string
		if err := db.QueryRow(`SELECT COALESCE(release_status, '') FROM orders WHERE id = ?`, orderID).Scan(&release); err == nil &&
			release != "" && release != "released" {
			// FloCafe main/routes/printers.ts:1509-1513
			return KOTResult{}, fmt.Errorf("Cannot print KOT for a scheduled order before it is released to the kitchen")
		}
	}
	order := receipt.KotOrder{ShowLargeOrderNumber: boolPtr(settingsMap["bill_show_large_order_number"] != "false")}
	var orderNumber, createdAt, orderType, tableNumber, notes string
	err = db.QueryRow(`SELECT COALESCE(o.order_number, ''), COALESCE(o.created_at, ''), COALESCE(o.type, 'dine_in'),
		COALESCE(t.number, ''), COALESCE(o.special_instructions, '')
		FROM orders o LEFT JOIN tables t ON t.id = o.table_id WHERE o.id = ?`, orderID).
		Scan(&orderNumber, &createdAt, &orderType, &tableNumber, &notes)
	if err == sql.ErrNoRows {
		return KOTResult{}, fmt.Errorf("order not found")
	}
	if err != nil {
		return KOTResult{}, fmt.Errorf("load order: %w", err)
	}
	order.OrderNumber = orderNumber
	order.CreatedAt = createdAt
	order.Type = orderType
	order.Table.Name = tableNumber
	order.OrderNotes = notes

	only := map[int64]bool{}
	for _, id := range itemIDs {
		only[id] = true
	}
	itemCols, err := store.ColumnSet(db, "order_items")
	if err != nil {
		return KOTResult{}, err
	}
	selExpr := "''"
	if itemCols["variant_selection"] {
		selExpr = "COALESCE(variant_selection, '')"
	}
	rows, err := db.Query(`SELECT id, COALESCE(product_id, ''), COALESCE(product_name, ''), COALESCE(quantity, 0),
		COALESCE(status, 'pending'), COALESCE(special_instructions, ''), `+selExpr+`
		FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		return KOTResult{}, err
	}
	type kotRow struct {
		id  int64
		pid string
		it  receipt.KotItem
		sel string
	}
	var kotRows []kotRow
	for rows.Next() {
		var r kotRow
		if err := rows.Scan(&r.id, &r.pid, &r.it.ProductName, &r.it.Quantity, &r.it.Status, &r.it.SpecialInstructions, &r.sel); err != nil {
			rows.Close()
			return KOTResult{}, err
		}
		if len(only) > 0 && !only[r.id] {
			continue
		}
		switch r.it.Status {
		case "served", "ready", "cancelled", "voided", "void_adjustment", "refunded":
			continue
		}
		if strings.TrimSpace(r.sel) != "" && strings.TrimSpace(r.sel) != "null" {
			r.it.VariantSelection = json.RawMessage(r.sel)
		}
		kotRows = append(kotRows, r)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return KOTResult{}, err
	}
	rows.Close()
	hasAddons := false
	if cols, err := store.ColumnSet(db, "order_item_addons"); err == nil && len(cols) > 0 {
		hasAddons = true
	}
	var items []receipt.KotItem
	var productIDs []string
	for _, r := range kotRows {
		if hasAddons {
			arows, err := db.Query(`SELECT COALESCE(addon_name, ''), COALESCE(quantity, 1)
				FROM order_item_addons WHERE order_item_id = ? ORDER BY id`, r.id)
			if err != nil {
				return KOTResult{}, err
			}
			for arows.Next() {
				var a receipt.KotAddon
				if err := arows.Scan(&a.Name, &a.Quantity); err != nil {
					arows.Close()
					return KOTResult{}, err
				}
				r.it.Addons = append(r.it.Addons, a)
			}
			if err := arows.Err(); err != nil {
				arows.Close()
				return KOTResult{}, err
			}
			arows.Close()
		}
		items = append(items, r.it)
		productIDs = append(productIDs, r.pid)
	}
	res := KOTResult{OrderID: orderID, OrderNumber: orderNumber, ItemCount: len(items)}
	if len(items) == 0 {
		res.Skipped = true
		return res, nil
	}
	cfg, err := appsettings.ReadPrinter()
	if err != nil {
		return KOTResult{}, err
	}
	kotLang, err := appsettings.KOTLanguageFor(db)
	if err != nil {
		return KOTResult{}, err
	}
	groups, err := stations.RouteItems(db, productIDs)
	if err != nil {
		return KOTResult{}, err
	}
	timezone := store.FirstNonEmpty(settingsMap["timezone"], "UTC")
	for gi, group := range groups {
		if len(group.Indexes) == 0 {
			continue
		}
		groupItems := make([]receipt.KotItem, 0, len(group.Indexes))
		for _, idx := range group.Indexes {
			groupItems = append(groupItems, items[idx])
		}
		groupPrinter := cfg
		if group.Printer != nil {
			groupPrinter = *group.Printer
		}
		opts := receipt.KotOptions{
			Columns: groupPrinter.Columns, Language: kotLang, Locale: "en-US",
			Timezone: timezone, CutMode: "partial", CodePage: groupPrinter.CodePage,
		}
		_, data := receipt.BuildKOT(order, groupItems, group.StationName, opts)
		path := kotFilePath(orderNumber)
		if len(groups) > 1 {
			path = kotFilePath(orderNumber + "-" + strconv.Itoa(gi+1))
		}
		ints := make([]int, len(data))
		for i, b := range data {
			ints[i] = int(b)
		}
		target := ""
		if group.Printer != nil {
			target = group.Printer.Target
		}
		if target != "" && os.Getenv("FLO_PRINTER") == "" {
			err = PrintTicketTo(target, path, ints)
		} else {
			err = PrintTicket(path, ints)
		}
		if err != nil {
			return KOTResult{}, err
		}
		res.Bytes += len(data)
		res.Path = path
	}
	return res, nil
}

func boolPtr(v bool) *bool { return &v }

// SendToKitchen creates an open order on the first call and appends items on
// later calls, then prints a KOT with only the newly added items.
func SendToKitchen(input QuoteInput, tableID, tableNumber string, openOrderID int64) (KOTResult, error) {
	return sendToKitchenActor("", input, tableID, tableNumber, openOrderID)
}

func sendToKitchenActor(actorID string, input QuoteInput, tableID string, tableNumber string, openOrderID int64) (KOTResult, error) {
	qc, err := loadQuoteContext()
	if err != nil {
		return KOTResult{}, err
	}
	if !store.SettingsFromMap(qc.settings).KOTPrinting {
		return KOTResult{}, fmt.Errorf("KOT printing is disabled for this business")
	}
	if len(input.Items) == 0 {
		return KOTResult{}, fmt.Errorf("add at least one item before sending to the kitchen")
	}
	orderType := input.OrderType
	if orderType == "" {
		orderType = "dine_in"
	}
	if openOrderID == 0 {
		result, err := computeQuote(qc, input)
		if err != nil {
			return KOTResult{}, err
		}
		createInput, err := inputToCreate(qc, input, orderType, tableID, result, actorID)
		if err != nil {
			return KOTResult{}, err
		}
		created, err := createOrder(createInput, false)
		if err != nil {
			return KOTResult{}, err
		}
		res, err := PrintKOT(created.OrderID, nil)
		if err != nil {
			return KOTResult{}, err
		}
		res.OrderID = created.OrderID
		res.OrderNumber = created.OrderNumber
		return res, nil
	}
	if err := appendOrderItems(qc, openOrderID, input, orderType); err != nil {
		return KOTResult{}, err
	}
	newIDs, err := newestItemIDs(openOrderID, len(input.Items))
	if err != nil {
		return KOTResult{}, err
	}
	res, err := PrintKOT(openOrderID, newIDs)
	if err != nil {
		return KOTResult{}, err
	}
	db, err := store.Open()
	if err != nil {
		return KOTResult{}, err
	}
	defer db.Close()
	_ = db.QueryRow("SELECT COALESCE(order_number, '') FROM orders WHERE id = ?", openOrderID).Scan(&res.OrderNumber)
	return res, nil
}

// appendOrderItems adds the new input lines to an open order, recomputes the
// order and unpaid bill totals, and keeps earlier item rows untouched.
func appendOrderItems(qc quoteContext, orderID int64, input QuoteInput, orderType string) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	// FloCafe POST /api/orders/:id/items (main/routes/orders.ts:3199-3286).
	var orderStatus string
	if err := db.QueryRow(`SELECT COALESCE(status, '') FROM orders WHERE id = ?`, orderID).Scan(&orderStatus); err == sql.ErrNoRows {
		return fmt.Errorf("Order not found")
	} else if err != nil {
		return err
	}
	var splitOne int
	if err := db.QueryRow(`SELECT 1 FROM bills WHERE order_id = ? AND split_group_id IS NOT NULL LIMIT 1`, orderID).Scan(&splitOne); err == nil {
		// FloCafe main/routes/orders.ts:3255-3263
		return fmt.Errorf("Items cannot be changed after a check has been split")
	}
	if orderStatus == "completed" || orderStatus == "cancelled" {
		// FloCafe main/routes/orders.ts:3264-3270
		return fmt.Errorf("Cannot add items to a completed or cancelled order")
	}
	var settled string
	if err := db.QueryRow(`SELECT COALESCE(payment_status, '') FROM bills WHERE order_id = ?
		AND payment_status IN ('paid', 'refunded', 'partially_refunded') LIMIT 1`, orderID).Scan(&settled); err == nil {
		// FloCafe main/routes/orders.ts:3271-3286
		if settled == "paid" {
			return fmt.Errorf("Cannot add items to a paid order")
		}
		return fmt.Errorf("Cannot add items to a refunded order")
	}
	itemCols, err := store.ColumnSet(db, "order_items")
	if err != nil {
		return err
	}
	variantExpr := "''"
	if itemCols["variant_id"] {
		variantExpr = "COALESCE(variant_id, '')"
	}
	rows, err := db.Query(`SELECT id, COALESCE(product_id, ''), COALESCE(quantity, 0), COALESCE(discount_amount, 0),
		`+variantExpr+`, COALESCE(variant_selection, '')
		FROM order_items WHERE order_id = ? AND COALESCE(status, 'pending') NOT IN ('cancelled','voided','void_adjustment','refunded')
		ORDER BY id`, orderID)
	if err != nil {
		return err
	}
	type existingItem struct {
		id        int64
		pid       string
		qty       int
		disc      float64
		variantID string
	}
	var existing []existingItem
	for rows.Next() {
		var e existingItem
		var variantSel string
		if err := rows.Scan(&e.id, &e.pid, &e.qty, &e.disc, &e.variantID, &variantSel); err != nil {
			rows.Close()
			return err
		}
		if e.variantID == "" {
			e.variantID = variantIDFromSelection(variantSel)
		}
		existing = append(existing, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	full := QuoteInput{OrderType: orderType}
	for _, e := range existing {
		full.Items = append(full.Items, QuoteItem{
			ProductID: e.pid, Quantity: e.qty, ItemDiscount: e.disc,
			VariantID: e.variantID, Addons: loadOrderItemAddonSelections(db, e.id),
		})
	}
	for _, it := range input.Items {
		full.Items = append(full.Items, it)
	}
	fullResult, err := computeQuote(qc, full)
	if err != nil {
		return err
	}
	newResult, err := computeQuote(qc, input)
	if err != nil {
		return err
	}
	created, err := inputToCreate(qc, input, orderType, "", newResult, "")
	if err != nil {
		return err
	}
	now := store.NowDB()
	orderCols, err := store.ColumnSet(db, "orders")
	if err != nil {
		return err
	}
	billCols, err := store.ColumnSet(db, "bills")
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer flows.Rollback(tx)
	for _, it := range created.Items {
		sale, err := inventory.ResolveSaleForItem(tx, it.ProductID, it.VariantID, float64(it.Quantity))
		if err != nil {
			return err
		}
		itemID, err := insertOrderItemRow(tx, itemCols, orderID, it, sale.ProductID, sale.VariantID, sale.DeductedQuantity, now)
		if err != nil {
			return err
		}
		if err := applyItemStockDeductions(tx, it, itemID, now); err != nil {
			return err
		}
	}
	update := func(table string, cols map[string]bool, where string, whereArg any) error {
		sets := []string{}
		args := []any{}
		add := func(name string, value any) {
			if !cols[name] {
				return
			}
			sets = append(sets, name+" = ?")
			args = append(args, value)
		}
		add("subtotal", fullResult.Subtotal)
		add("tax_amount", fullResult.TaxAmount)
		add("tax_breakdown", mustJSON(fullResult.TaxBreakdowns))
		add("tax_snapshot", fullResult.TaxSnapshot)
		add("discount_amount", fullResult.OrderDiscount)
		add("service_charge", fullResult.ServiceCharge)
		add("packaging_charge", fullResult.PackagingCharge)
		add("round_off", fullResult.RoundOff)
		add("total", fullResult.PayableTotal)
		if table == "bills" {
			add("balance", fullResult.PayableTotal)
		}
		add("updated_at", now)
		if len(sets) == 0 {
			return nil
		}
		args = append(args, whereArg)
		_, err := tx.Exec("UPDATE "+table+" SET "+strings.Join(sets, ", ")+" WHERE "+where, args...)
		return err
	}
	if err := update("orders", orderCols, "id = ?", orderID); err != nil {
		return err
	}
	var billID int64
	if err := tx.QueryRow("SELECT id FROM bills WHERE order_id = ? ORDER BY id LIMIT 1", orderID).Scan(&billID); err == nil {
		if err := update("bills", billCols, "id = ?", billID); err != nil {
			return err
		}
	}
	// FloCafe main/routes/orders.ts:3453, in the add-items transaction.
	if _, err := flows.ReconcileOrderStatusFromItems(context.Background(), tx, orderID, true); err != nil {
		return flows.ExplainRefusal(err)
	}
	return flows.Commit(tx)
}

func newestItemIDs(orderID int64, count int) ([]int64, error) {
	if count <= 0 {
		return nil, nil
	}
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT id FROM order_items WHERE order_id = ? ORDER BY id DESC LIMIT ?", orderID, count)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ids := []int64{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
