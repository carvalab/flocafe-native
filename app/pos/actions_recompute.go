package pos

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"app/flows"
	"app/machine"
	"app/money"
	"app/perm"
	"app/store"
	"app/tax"
)

func recomputeOrder(tx *sql.Tx, qc quoteContext, orderID int64, orderType string, discountType string, discountValue float64, discountReason string, canCancelItem, managerPIN bool, actorID string) (orderActionResult, error) {
	items, err := loadOrderActionItems(tx, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	var active []orderActionItem
	var inputs []money.ItemInput
	for _, it := range items {
		if isTerminal(it.Status) {
			continue
		}
		active = append(active, it)
		p := qc.products[it.ProductID]
		inputs = append(inputs, money.ItemInput{
			ProductID: it.ProductID, Name: it.ProductName, UnitPrice: it.UnitPrice,
			Quantity: it.Quantity, ItemDiscount: it.DiscountAmount,
			TaxBehavior: p.TaxBehavior, TaxCategoryID: p.TaxCategoryID,
			MerchantCategoryID: qc.productOverrides[it.ProductID],
			Addons:             loadMoneyAddons(tx, it.ID),
		})
	}
	var disc *money.DiscountInput
	if discountType != "" && discountValue > 0 {
		disc = &money.DiscountInput{Type: discountType, Value: discountValue}
	}
	// A coupon follows its own terms, not the stored type and value
	// (main/services/order-discount.ts resolveOrderLevelDiscountAmount).
	code, err := orderCouponCode(tx, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	if code != "" {
		amount, kept, err := keepOrderCoupon(tx, orderID, active, tax.CurrencyDecimals(qc.tenant.Currency), actorID, store.NowDB())
		if err != nil {
			return orderActionResult{}, err
		}
		disc = &money.DiscountInput{Type: "amount", Value: amount}
		if !kept {
			disc, discountType, discountValue, discountReason = nil, "", 0, ""
		}
	}
	result, err := money.ComputeOrder(money.Input{
		Tenant: qc.tenant, Pack: qc.pack, Items: inputs, OrderType: orderType, OrderDiscount: disc,
		ChargeDefinitions: qc.charges, ChargeTaxCategories: qc.chargeCategories,
	})
	if err != nil {
		return orderActionResult{}, err
	}
	now := store.NowDB()
	orderCancelled := len(active) == 0
	_ = active
	dtype := any(nil)
	dvalue := any(nil)
	if discountValue > 0 {
		dtype = discountType
		dvalue = discountValue
	}
	dreason := any(nil)
	if discountValue > 0 && discountReason != "" {
		dreason = discountReason
	}
	if orderCancelled {
		_, err = tx.Exec(`UPDATE orders SET subtotal = ?, discount_amount = ?, tax_amount = ?, tax_breakdown = ?,
			tax_snapshot = ?, total = ?, service_charge = ?, packaging_charge = ?, charges_breakdown = ?,
			round_off = ?, cancelled_at = ?, cancellation_reason = 'All items cancelled',
			updated_at = ? WHERE id = ?`,
			result.Subtotal, result.OrderDiscount, result.TaxAmount, mustJSON(result.TaxBreakdowns),
			result.TaxSnapshot, result.Total, result.ServiceCharge, result.PackagingCharge, result.ChargesBreakdown,
			result.RoundOff, now, now, orderID)
	} else {
		_, err = tx.Exec(`UPDATE orders SET subtotal = ?, discount_amount = ?, discount_type = ?, discount_value = ?,
			discount_reason = ?, tax_amount = ?, tax_breakdown = ?, tax_snapshot = ?, total = ?, service_charge = ?,
			packaging_charge = ?, charges_breakdown = ?, round_off = ?, updated_at = ? WHERE id = ?`,
			result.Subtotal, result.OrderDiscount, dtype, dvalue, dreason, result.TaxAmount,
			mustJSON(result.TaxBreakdowns), result.TaxSnapshot, result.Total, result.ServiceCharge,
			result.PackagingCharge, result.ChargesBreakdown, result.RoundOff, now, orderID)
	}
	if err != nil {
		return orderActionResult{}, err
	}
	if orderCancelled {
		current, err := loadOrderStatus(tx, orderID)
		if err != nil {
			return orderActionResult{}, err
		}
		if current != "cancelled" {
			octx, err := orderCancelCtx(tx, orderID, canCancelItem, managerPIN)
			if err != nil {
				return orderActionResult{}, err
			}
			// FloCafe cancels the order when its last active item is cancelled,
			// with no status cancel guard or manager PIN (main/routes/orders.ts:6692).
			if _, _, err := flows.Move(context.Background(), tx, flows.OrderFlow, orderID, octx,
				machine.Event{Name: "cancel_empty"}); err != nil {
				return orderActionResult{}, flows.ExplainRefusal(err)
			}
		}
		// FloCafe main/routes/orders.ts:6709-6711: the cancelled order frees its table.
		var tableID sql.NullString
		if err := tx.QueryRow(`SELECT table_id FROM orders WHERE id = ?`, orderID).Scan(&tableID); err == nil && tableID.Valid {
			if _, err := flows.ReleaseTableIfUnoccupied(context.Background(), tx, tableID.String, now); err != nil {
				return orderActionResult{}, err
			}
		}
	}
	var billID int64
	var billPaid float64
	err = tx.QueryRow(`SELECT id, COALESCE(paid_amount,0) FROM bills WHERE order_id = ? AND COALESCE(payment_status,'unpaid') <> 'paid' ORDER BY id LIMIT 1`, orderID).Scan(&billID, &billPaid)
	if err != nil && err != sql.ErrNoRows {
		return orderActionResult{}, err
	}
	billTotal := result.PayableTotal
	billBalance := math.Max(0, billTotal-billPaid)
	if err == nil && billID > 0 {
		if billPaid > 0 && billTotal < billPaid {
			return orderActionResult{}, errors.New("Discount cannot reduce bill total below collected payments")
		}
		_, err = tx.Exec(`UPDATE bills SET subtotal = ?, discount_amount = ?, discount_type = ?, discount_value = ?,
			discount_reason = ?, tax_amount = ?, tax_breakdown = ?, tax_snapshot = ?, total = ?, balance = ?, service_charge = ?,
			packaging_charge = ?, charges_breakdown = ?, round_off = ?, updated_at = ? WHERE id = ?`,
			result.Subtotal, result.OrderDiscount, dtype, dvalue, dreason, result.TaxAmount,
			mustJSON(result.TaxBreakdowns), result.TaxSnapshot, billTotal, billBalance, result.ServiceCharge,
			result.PackagingCharge, result.ChargesBreakdown, result.RoundOff, now, billID)
		if err != nil {
			return orderActionResult{}, err
		}
	}
	status := "pending"
	if orderCancelled {
		status = "cancelled"
	} else if s0, _ := loadOrderStatus(tx, orderID); s0 != "" {
		status = s0
	}
	out := orderActionResult{OrderID: orderID, Subtotal: result.Subtotal, TaxAmount: result.TaxAmount,
		DiscountAmount: result.OrderDiscount, DiscountType: discountType, DiscountValue: discountValue,
		DiscountReason: discountReason, Total: result.Total, RoundOff: result.RoundOff, Status: status,
		BillID: billID, BillTotal: billTotal, BillBalance: billBalance, BillStatus: "unpaid", Changed: true}
	if discountValue <= 0 {
		out.DiscountType = ""
		out.DiscountValue = 0
	}
	return out, nil
}

func discountErrors(m map[string]string, discountType string, value float64, decimals int, allowZero bool) error {
	if !allowZero && value <= 0 {
		return errors.New("discount_value must be a positive number")
	}
	if value < 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return errors.New("discount_value must be a non-negative number")
	}
	if value == 0 {
		return nil
	}
	if discountType != "percentage" && discountType != "amount" {
		return errors.New(`discount_type must be "percentage" or "amount"`)
	}
	mode := store.FirstNonEmpty(m["discount_mode"], "percentage")
	if mode == "none" {
		return errors.New("Discounts are disabled")
	}
	if mode == "flat" && discountType == "percentage" {
		return errors.New("Percentage discounts are disabled")
	}
	if mode == "percentage" && discountType == "amount" {
		return errors.New("Flat amount discounts are disabled")
	}
	if discountType == "percentage" {
		maxPct := parseFloatSetting(m["discount_max_percentage"], 25)
		if maxPct > 0 && value > maxPct {
			return fmt.Errorf("discount_value exceeds maximum percentage of %s", strconv.FormatFloat(maxPct, 'f', -1, 64))
		}
	} else {
		maxAmt := parseFloatSetting(m["discount_max_amount"], 0)
		if maxAmt > 0 && value > maxAmt {
			return fmt.Errorf("discount_value exceeds maximum amount of %s", strconv.FormatFloat(maxAmt, 'f', -1, 64))
		}
	}
	_ = decimals
	return nil
}

// ApplyOrderDiscount sets an order-level percentage or flat discount, like
// PATCH /api/orders/:id/discount in FloCafe.
func ApplyOrderDiscount(actorID string, orderID int64, discountType string, discountValue float64, reason, approverID, pin string, replaceCoupon bool) (orderActionResult, error) {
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
	if err := discountErrors(m, discountType, discountValue, decimals, true); err != nil {
		return orderActionResult{}, err
	}
	approvedBy := ""
	if discountValue > 0 && strings.EqualFold(m["discount_requires_approval"], "true") {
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
	// The audit row keeps the type the cashier chose, also when the value is zero.
	requestedType := discountType
	if discountValue <= 0 {
		discountType = ""
		reason = ""
	}
	// Never both (clearCouponForManualDiscount): a manual discount replaces a coupon
	// only after the cashier confirms it; zero takes it off.
	code, err := orderCouponCode(tx, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	if code != "" {
		released := "removed"
		if discountValue > 0 {
			if !replaceCoupon {
				return orderActionResult{}, errCouponOnOrder
			}
			released = "replaced"
		}
		if err := releaseCoupon(tx, orderID, released, actorID, store.NowDB()); err != nil {
			return orderActionResult{}, err
		}
	}
	res, err := recomputeOrder(tx, qc, orderID, fmt.Sprint(order["type"]), discountType, discountValue, reason, false, false, actorID)
	if err != nil {
		return orderActionResult{}, err
	}
	details := map[string]any{"discount_type": requestedType, "discount_value": discountValue}
	if approvedBy != "" {
		details["approved_by"] = approvedBy
	}
	if err := writeOrderAudit(tx, orderID, nil, actorID, "order_discount_applied", details); err != nil {
		return orderActionResult{}, err
	}
	if err := flows.Commit(tx); err != nil {
		return orderActionResult{}, err
	}
	res.ApprovedBy = approvedBy
	return res, nil
}

// ApplyItemDiscount discounts one item on an open order, like
// PATCH /api/orders/:id/items/:itemId/discount in FloCafe.

func orderCancelCtx(tx *sql.Tx, orderID int64, canCancelItem, managerPIN bool) (flows.OrderCtx, error) {
	ctx := flows.OrderCtx{CanCancelItem: canCancelItem, ManagerPIN: managerPIN}
	var sf string
	if err := tx.QueryRow(`SELECT COALESCE(scheduled_for,'') FROM orders WHERE id = ?`, orderID).Scan(&sf); err != nil && err != sql.ErrNoRows {
		return ctx, err
	}
	if strings.TrimSpace(sf) != "" {
		ctx.Scheduled = true
	}
	var rel string
	if err := tx.QueryRow(`SELECT COALESCE(release_status,'') FROM orders WHERE id = ?`, orderID).Scan(&rel); err != nil && err != sql.ErrNoRows {
		return ctx, err
	}
	if rel != "" && rel != "released" {
		ctx.Scheduled = true
		ctx.Unreleased = true
	}
	var collected int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM bills WHERE order_id = ? AND (COALESCE(paid_amount,0) > 0 OR COALESCE(payment_status,'unpaid') <> 'unpaid')`, orderID).Scan(&collected); err != nil {
		return ctx, err
	}
	ctx.CollectedFunds = collected > 0
	var status string
	if err := tx.QueryRow(`SELECT COALESCE(status,'') FROM orders WHERE id = ?`, orderID).Scan(&status); err != nil && err != sql.ErrNoRows {
		return ctx, err
	}
	if status != "" && status != "pending" {
		ctx.InProgress = true
	}
	if !ctx.InProgress {
		var inProgress int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM order_items WHERE order_id = ? AND status IN ('preparing','ready','served','completed')`, orderID).Scan(&inProgress); err != nil {
			return ctx, err
		}
		ctx.InProgress = inProgress > 0
	}
	return ctx, nil
}
