package pos

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"

	"app/flows"
	"app/inventory"
	"app/machine"
	"app/money"
	"app/perm"
	"app/store"
	"app/tax"
)

func ApplyItemDiscount(actorID string, orderID, itemID int64, discountType string, discountValue float64, approverID, pin string) (orderActionResult, error) {
	if _, err := perm.Require(actorID, "orders.discount.apply"); err != nil {
		return orderActionResult{}, err
	}
	db, err := store.Open()
	if err != nil {
		return orderActionResult{}, err
	}
	defer db.Close()
	qc, err := loadQuoteContext()
	if err != nil {
		return orderActionResult{}, err
	}
	m := qc.settings
	decimals := tax.CurrencyDecimals(qc.tenant.Currency)
	if err := discountErrors(m, discountType, discountValue, decimals, false); err != nil {
		return orderActionResult{}, err
	}
	approvedBy := ""
	if strings.EqualFold(m["discount_requires_approval"], "true") {
		if strings.TrimSpace(pin) == "" {
			return orderActionResult{}, errors.New("Manager PIN required for discounts")
		}
		approvedBy, err = requireManagerPin(approverID, pin, "orders.discount.apply")
		if err != nil {
			return orderActionResult{}, err
		}
	}
	if err := ensureAuditTable(db); err != nil {
		return orderActionResult{}, err
	}
	tx, err := db.Begin()
	if err != nil {
		return orderActionResult{}, err
	}
	defer flows.Rollback(tx)
	order, err := loadOrderForAction(tx, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	status := fmt.Sprint(order["status"])
	if status == "completed" || status == "cancelled" {
		return orderActionResult{}, errors.New("Cannot apply discount to a completed or cancelled order")
	}
	if split, err := hasSplitBill(tx, orderID); err != nil {
		return orderActionResult{}, err
	} else if split {
		return orderActionResult{}, errors.New("Discounts cannot be changed after a check has been split")
	}
	if settled, err := hasSettledBill(tx, orderID, true); err != nil {
		return orderActionResult{}, err
	} else if settled != "" {
		if settled == "paid" {
			return orderActionResult{}, errors.New("Cannot apply discount to a paid bill")
		}
		return orderActionResult{}, errors.New("Cannot apply discount to a refunded bill")
	}
	items, err := loadOrderActionItems(tx, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	var item *orderActionItem
	for i := range items {
		if items[i].ID == itemID {
			item = &items[i]
			break
		}
	}
	if item == nil {
		return orderActionResult{}, errors.New("Item not found")
	}
	if isTerminal(item.Status) {
		return orderActionResult{}, errors.New("Cannot apply discount to a cancelled, voided, or refunded item")
	}
	base := item.UnitPrice * float64(item.Quantity)
	if txHasColumn(tx, "order_item_addons", "price") {
		rows, err := tx.Query(`SELECT COALESCE(price,0) * COALESCE(quantity,1) FROM order_item_addons WHERE order_item_id = ?`, itemID)
		if err == nil {
			for rows.Next() {
				var v float64
				if rows.Scan(&v) == nil {
					base += v * float64(item.Quantity)
				}
			}
			rows.Close()
		}
	}
	var discountAmount float64
	if discountType == "percentage" {
		discountAmount = base * discountValue / 100
	} else {
		discountAmount = math.Min(discountValue, base)
	}
	discountAmount = roundMoney(discountAmount, decimals)
	newSubtotal := math.Max(0, roundMoney(base-discountAmount, decimals))
	product := qc.products[item.ProductID]
	single, err := money.ComputeOrder(money.Input{
		Tenant: qc.tenant, Pack: qc.pack, OrderType: fmt.Sprint(order["type"]),
		Items: []money.ItemInput{{
			ProductID: item.ProductID, Name: item.ProductName, UnitPrice: item.UnitPrice,
			Quantity: item.Quantity, ItemDiscount: discountAmount,
			TaxBehavior: product.TaxBehavior, TaxCategoryID: product.TaxCategoryID,
			MerchantCategoryID: qc.productOverrides[item.ProductID],
			Addons:             loadMoneyAddons(tx, itemID),
		}},
		ChargeDefinitions: qc.charges, ChargeTaxCategories: qc.chargeCategories,
	})
	if err != nil {
		return orderActionResult{}, err
	}
	itemTax, itemTotal := 0.0, newSubtotal
	itemTaxType := item.TaxType
	if len(single.Items) > 0 {
		r := single.Items[0]
		itemTax, itemTotal, itemTaxType = r.TaxAmount, r.Total, r.TaxType
	}
	now := store.NowDB()
	if _, err := tx.Exec(`UPDATE order_items SET discount_amount = ?, subtotal = ?, tax_amount = ?,
		tax_breakdown = ?, tax_snapshot = ?, tax_type = ?, total = ?, updated_at = ? WHERE id = ?`,
		discountAmount, newSubtotal, itemTax, mustJSON(single.Items[0].TaxBreakdown), single.Items[0].TaxSnapshot,
		itemTaxType, itemTotal, now, itemID); err != nil {
		return orderActionResult{}, err
	}
	res, err := recomputeOrder(tx, qc, orderID, fmt.Sprint(order["type"]),
		fmt.Sprint(order["discount_type"]), toFloat(order["discount_value"]), fmt.Sprint(order["discount_reason"]), false, false, actorID)
	if err != nil {
		return orderActionResult{}, err
	}
	details := map[string]any{"discount_type": discountType, "discount_value": discountValue}
	if approvedBy != "" {
		details["approved_by"] = approvedBy
	}
	if err := writeOrderAudit(tx, orderID, itemID, actorID, "item_discount_applied", details); err != nil {
		return orderActionResult{}, err
	}
	if err := flows.Commit(tx); err != nil {
		return orderActionResult{}, err
	}
	res.ApprovedBy = approvedBy
	return res, nil
}

func RemoveOrderItem(actorID string, orderID, itemID int64, reason, approverID, pin string) (orderActionResult, error) {
	actor, err := perm.Lookup(actorID)
	if err != nil {
		return orderActionResult{}, err
	}
	db, err := store.Open()
	if err != nil {
		return orderActionResult{}, err
	}
	defer db.Close()
	qc, err := loadQuoteContext()
	if err != nil {
		return orderActionResult{}, err
	}
	if err := ensureAuditTable(db); err != nil {
		return orderActionResult{}, err
	}
	tx, err := db.Begin()
	if err != nil {
		return orderActionResult{}, err
	}
	defer flows.Rollback(tx)
	order, err := loadOrderForAction(tx, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	items, err := loadOrderActionItems(tx, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	var item *orderActionItem
	for i := range items {
		if items[i].ID == itemID {
			item = &items[i]
			break
		}
	}
	if item == nil {
		return orderActionResult{}, errors.New("Item not found in this order")
	}
	if isTerminal(item.Status) {
		terminalPerm := "orders.item.void"
		if item.Status == "cancelled" {
			terminalPerm = "orders.item.cancel"
		}
		if !perm.Allowed(actorID, terminalPerm) {
			return orderActionResult{}, errors.New("Only owner or manager can cancel this item")
		}
		res, err := recomputeOrder(tx, qc, orderID, fmt.Sprint(order["type"]),
			fmt.Sprint(order["discount_type"]), toFloat(order["discount_value"]), fmt.Sprint(order["discount_reason"]),
			perm.Allowed(actorID, "orders.item.cancel"), false, actorID)
		if err != nil {
			return orderActionResult{}, err
		}
		res.Changed = false
		res.Status = fmt.Sprint(order["status"])
		if err := flows.Commit(tx); err != nil {
			return orderActionResult{}, err
		}
		return res, nil
	}
	if status := fmt.Sprint(order["status"]); status == "completed" || status == "cancelled" {
		return orderActionResult{}, errors.New("Cannot cancel items on completed or cancelled orders")
	}
	if err := ensureOrderUnpaidForItemChange(tx, orderID); err != nil {
		return orderActionResult{}, err
	}
	isVoid := item.Status == "preparing" || item.Status == "ready" || item.Status == "served"
	if isVoid && item.Status == "served" && !item.RequiresKitchen && perm.Allowed(actorID, "orders.item.cancel") {
		isVoid = false
	}
	required := "orders.item.cancel"
	if isVoid {
		required = "orders.item.void"
	}
	if _, err := perm.Require(actorID, required); err != nil {
		return orderActionResult{}, errors.New("Only owner or manager can cancel this item")
	}
	approvedBy := ""
	if isVoid {
		if strings.TrimSpace(pin) == "" {
			return orderActionResult{}, errors.New("Manager PIN required to void an item already in progress")
		}
		approvedBy, err = requireManagerPin(approverID, pin, "orders.item.void")
		if err != nil {
			return orderActionResult{}, err
		}
	}
	now := store.NowDB()
	action := "item_cancelled"
	itemCtx := flows.ItemCtx{
		RequiresKitchen: item.RequiresKitchen,
		CanCancel:       !isVoid,
		CanVoid:         isVoid,
		ManagerPIN:      approvedBy != "",
		OrderTerminal:   false,
		OrderPaid:       false,
	}
	if isVoid {
		action = "item_voided"
		// FloCafe copies variant_selection and modifier_selection onto the void
		// adjustment row (main/routes/orders.ts:6597-6612).
		var variantSel, modifierSel string
		if txHasColumn(tx, "order_items", "variant_selection") {
			_ = tx.QueryRow(`SELECT COALESCE(variant_selection,'') FROM order_items WHERE id = ?`, itemID).Scan(&variantSel)
		}
		if txHasColumn(tx, "order_items", "modifier_selection") {
			_ = tx.QueryRow(`SELECT COALESCE(modifier_selection,'') FROM order_items WHERE id = ?`, itemID).Scan(&modifierSel)
		}
		ares, err := tx.Exec(`INSERT INTO order_items (
			order_id, product_id, product_name, product_sku, unit_price, quantity,
			subtotal, tax_amount, tax_breakdown, tax_snapshot, tax_type, discount_amount, total,
			variant_selection, modifier_selection, requires_kitchen, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)`,
			orderID, item.ProductID, "Void: "+item.ProductName, item.ProductSKU,
			neg(item.UnitPrice), item.Quantity, neg(item.Subtotal), neg(item.TaxAmount),
			invertTaxBreakdown(item.TaxBreakdown), invertTaxSnapshot(item.TaxSnapshot), item.TaxType,
			neg(item.DiscountAmount), neg(item.Total), nullableString(variantSel), nullableString(modifierSel), now, now)
		if err != nil {
			return orderActionResult{}, err
		}
		adjID, err := ares.LastInsertId()
		if err != nil {
			return orderActionResult{}, err
		}
		if err := flows.Init(context.Background(), tx, flows.ItemFlow, adjID); err != nil {
			return orderActionResult{}, err
		}
		// Item adjust has no effects.
		if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, adjID, itemCtx,
			machine.Event{Name: "adjust"}); err != nil {
			return orderActionResult{}, flows.ExplainRefusal(err)
		}
		if _, err := tx.Exec(`UPDATE order_items SET voided_at = ?, updated_at = ? WHERE id = ?`,
			now, now, itemID); err != nil {
			return orderActionResult{}, err
		}
		// Item void has no effects and restores no stock
		// (main/routes/orders.ts:6619-6637).
		if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, itemID, itemCtx,
			machine.Event{Name: "void"}); err != nil {
			return orderActionResult{}, flows.ExplainRefusal(err)
		}
	} else {
		// FloCafe names the restore row with the item's updated_at before the
		// cancel (main/routes/orders.ts:1449-1455, 1424).
		var previousUpdatedAt string
		if err := tx.QueryRow(`SELECT COALESCE(updated_at, '') FROM order_items WHERE id = ?`, itemID).Scan(&previousUpdatedAt); err != nil {
			return orderActionResult{}, err
		}
		if _, err := tx.Exec(`UPDATE order_items SET updated_at = ? WHERE id = ?`, now, itemID); err != nil {
			return orderActionResult{}, err
		}
		// Item cancel has no effects.
		if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, itemID, itemCtx,
			machine.Event{Name: "cancel"}); err != nil {
			return orderActionResult{}, flows.ExplainRefusal(err)
		}
		if err := inventory.RestoreItemStock(tx, itemID, previousUpdatedAt, reason, actorID, now); err != nil {
			return orderActionResult{}, err
		}
	}
	res, err := recomputeOrder(tx, qc, orderID, fmt.Sprint(order["type"]),
		fmt.Sprint(order["discount_type"]), toFloat(order["discount_value"]), fmt.Sprint(order["discount_reason"]),
		true, approvedBy != "", actorID)
	if err != nil {
		return orderActionResult{}, err
	}
	details := map[string]any{}
	if reason != "" {
		details["reason"] = reason
	}
	if approvedBy != "" {
		details["approved_by"] = approvedBy
	}
	if err := writeOrderAudit(tx, orderID, itemID, actorID, action, details); err != nil {
		return orderActionResult{}, err
	}
	// FloCafe main/routes/orders.ts:6758-6760: a cancelled order skips reconcile
	// and cancels itself in recomputeOrder.
	if res.Status != "cancelled" {
		reconciled, err := flows.ReconcileOrderStatusFromItems(context.Background(), tx, orderID, true)
		if err != nil {
			return orderActionResult{}, flows.ExplainRefusal(err)
		}
		res.Status = reconciled
	}
	if err := flows.Commit(tx); err != nil {
		return orderActionResult{}, err
	}
	res.ApprovedBy = approvedBy
	_ = actor
	return res, nil
}
