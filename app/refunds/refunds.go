package refunds

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"strings"
	"time"

	"app/flows"
	"app/inventory"
	"app/machine"
	"app/perm"
	"app/store"
	"app/tax"
)

type Input struct {
	BillID      int64   `json:"billId"`
	OrderItemID int64   `json:"orderItemId"`
	Amount      float64 `json:"amount"`
	Method      string  `json:"method"`
	Reason      string  `json:"reason"`
	ApproverID  string  `json:"approverId"`
	ManagerID   string  `json:"managerId"`
	Pin         string  `json:"pin"`
}

type Refund struct {
	ID            int64   `json:"id"`
	BillID        int64   `json:"billId"`
	OrderItemID   any     `json:"orderItemId"`
	AmountCents   int64   `json:"amountCents"`
	Amount        float64 `json:"amount"`
	Method        string  `json:"method"`
	Reason        string  `json:"reason"`
	ApprovedBy    string  `json:"approvedBy"`
	CreatedBy     string  `json:"createdBy"`
	CreatedAt     string  `json:"createdAt"`
	CashSessionID any     `json:"cashSessionId"`
}

type Result struct {
	Refund     Refund  `json:"refund"`
	BillID     int64   `json:"billId"`
	BillTotal  float64 `json:"billTotal"`
	PaidAmount float64 `json:"paidAmount"`
	Status     string  `json:"paymentStatus"`
}

func Create(actorID string, in Input) (Result, error) {
	if _, err := perm.Require(actorID, "refunds.initiate"); err != nil {
		return Result{}, err
	}
	if len(in.Reason) > 500 {
		return Result{}, errors.New("reason is too long")
	}
	in.Method = strings.TrimSpace(in.Method)
	if in.Method == "" || len(in.Method) > 60 {
		return Result{}, errors.New("Refund method is required")
	}
	// FloCafe main/routes/refunds.ts:208-238 requires the approver id.
	approverID := strings.TrimSpace(in.ApproverID)
	managerID := strings.TrimSpace(in.ManagerID)
	if approverID == "" && managerID == "" {
		return Result{}, errors.New("approver_id is required")
	}
	if approverID != "" && managerID != "" && approverID != managerID {
		return Result{}, errors.New("approver_id and manager_id must identify the same approver")
	}
	if approverID == "" {
		approverID = managerID
	}
	db, err := store.Open()
	if err != nil {
		return Result{}, err
	}
	defer db.Close()
	if err := ensureRefundSchema(db); err != nil {
		return Result{}, err
	}
	settings, _ := store.ReadSettings(db)
	currency := store.FirstNonEmpty(settings["currency"], "USD")
	decimals := tax.CurrencyDecimals(currency)
	factor := math.Pow(10, float64(decimals))

	var billTotal, paidAmount float64
	var billOrderID int64
	var billCustomer sql.NullString
	var splitGroup sql.NullString
	var paymentStatus, billNumber string
	err = db.QueryRow(`SELECT order_id, COALESCE(customer_id,''), COALESCE(split_group_id,''), COALESCE(total,0), COALESCE(paid_amount,0), COALESCE(payment_status,'unpaid'), COALESCE(bill_number,'')
		FROM bills WHERE id = ?`, in.BillID).Scan(&billOrderID, &billCustomer, &splitGroup, &billTotal, &paidAmount, &paymentStatus, &billNumber)
	if err == sql.ErrNoRows {
		return Result{}, errors.New("Bill not found")
	}
	if err != nil {
		return Result{}, err
	}
	lateRefund, err := checkLateRefund(db, in.BillID, time.Now())
	if err != nil {
		return Result{}, err
	}
	if strings.EqualFold(in.Method, "wallet") {
		// FloCafe main/services/refund.ts:536-548 checks loyalty_enabled only.
		loyalty := readSetting(db, "loyalty_enabled", "false")
		if loyalty != "true" && loyalty != "1" {
			return Result{}, errors.New("Store credit is not enabled")
		}
		if !billCustomer.Valid || billCustomer.String == "" {
			return Result{}, errors.New("Customer association is required for a store-credit refund")
		}
	}
	requireOpenShift := readSetting(db, "require_open_shift", "false") == "true"
	isCash := isCashMethod(db, in.Method)
	if isCash && requireOpenShift {
		if openSessionID(db, actorID) == 0 {
			return Result{}, errors.New("No open shift: open a shift before taking cash")
		}
	}
	paidCents := int64(math.Round(paidAmount * factor))
	var refundedCents int64
	if err := db.QueryRow(`SELECT COALESCE(SUM(amount_cents),0) FROM refunds WHERE bill_id = ?`, in.BillID).Scan(&refundedCents); err != nil {
		return Result{}, err
	}
	refundable := paidCents - refundedCents
	if refundable <= 0 {
		return Result{}, errors.New("Bill has nothing left to refund")
	}
	var amountCents int64
	var itemID any
	itemIDInt := int64(0)
	if in.OrderItemID > 0 {
		itemID = in.OrderItemID
		itemIDInt = in.OrderItemID
		var itemOrderID int64
		var status string
		err := db.QueryRow(`SELECT order_id, COALESCE(status,'') FROM order_items WHERE id = ?`, in.OrderItemID).Scan(&itemOrderID, &status)
		if err == sql.ErrNoRows {
			return Result{}, errors.New("Order item not found")
		}
		if err != nil {
			return Result{}, err
		}
		if itemOrderID != billOrderID {
			return Result{}, errors.New("Item does not belong to this bill's order")
		}
		if splitGroup.Valid && splitGroup.String != "" {
			var qty int
			if err := db.QueryRow(`SELECT quantity FROM bill_items WHERE bill_id = ? AND order_item_id = ?`, in.BillID, in.OrderItemID).Scan(&qty); err != nil {
				return Result{}, errors.New("Item is not allocated to this split bill")
			}
		}
		if !itemStatusEligible(status) {
			return Result{}, errors.New("Item is not eligible for refund")
		}
		alloc, err := itemRefundAllocation(db, in.BillID, billOrderID, splitGroup.String != "", in.OrderItemID, billTotal, factor)
		if err != nil {
			return Result{}, err
		}
		if in.Amount > 0 && int64(math.Round(in.Amount*factor)) != alloc {
			return Result{}, errors.New("Refund amount does not match the item's refundable total")
		}
		amountCents = alloc
	} else {
		amountCents = int64(math.Round(in.Amount * factor))
		if in.Amount <= 0 || amountCents <= 0 {
			return Result{}, errors.New("Refund amount is required")
		}
	}
	if amountCents > refundable {
		return Result{}, errors.New("Refund amount exceeds the refundable balance")
	}
	if strings.TrimSpace(in.Pin) == "" {
		if lateRefund {
			return Result{}, errors.New("Owner PIN required to process a refund on a completed order")
		}
		return Result{}, errors.New("Manager PIN required to process a refund")
	}
	// FloCafe main/routes/refunds.ts:292-344 rate-limits failed refund PINs per
	// caller and key (main/middleware/security.ts:280-301). The MVP has one local
	// caller per signed-in user, so the key is the actor instead of the client IP.
	rateLimitKey := "pin:" + actorID + ":refund"
	if isPinRateLimited(rateLimitKey) {
		return Result{}, errors.New("Too many PIN attempts. Try again in 15 minutes.")
	}
	approver, err := verifyApprover(db, approverID, in.Pin, lateRefund)
	if err != nil {
		if err.Error() == "Invalid owner PIN" || err.Error() == "Invalid manager PIN" {
			recordPinFailure(rateLimitKey)
		}
		return Result{}, err
	}
	clearPinRateLimit(rateLimitKey)
	now := store.NowDB()
	cashSession := openSessionID(db, actorID)
	ctx := context.Background()
	// FloCafe runs the cash session check only when require_open_shift is on (main/services/shift-session-gate.ts:115).
	itemCtx := flows.ItemCtx{
		CanRefund: true, LateRefund: lateRefund, OwnerPIN: true,
		CashRefund: isCash && requireOpenShift, OpenSession: cashSession != 0,
	}
	tx, err := db.Begin()
	if err != nil {
		return Result{}, err
	}
	defer flows.Rollback(tx)
	if itemIDInt > 0 {
		res, err := tx.Exec(`INSERT INTO order_items (
			order_id, product_id, product_name, product_sku, unit_price, quantity, subtotal,
			tax_amount, tax_breakdown, tax_snapshot, tax_type, discount_amount, total, requires_kitchen, created_at, updated_at
		) SELECT order_id, product_id, 'Refund: ' || product_name, product_sku, -unit_price, quantity, -subtotal,
			-tax_amount, tax_breakdown, tax_snapshot, tax_type, -discount_amount, -total, 0, ?, ?
			FROM order_items WHERE id = ?`, now, now, itemIDInt)
		if err != nil {
			return Result{}, err
		}
		adjID, err := res.LastInsertId()
		if err != nil {
			return Result{}, err
		}
		if err := flows.Init(ctx, tx, flows.ItemFlow, adjID); err != nil {
			return Result{}, err
		}
		if _, _, err := flows.Move(ctx, tx, flows.ItemFlow, adjID, itemCtx, machine.Event{Name: "adjust"}); err != nil {
			return Result{}, flows.ExplainRefusal(err)
		}
		if _, _, err := flows.Move(ctx, tx, flows.ItemFlow, itemIDInt, itemCtx, machine.Event{Name: "refund"}); err != nil {
			return Result{}, flows.ExplainRefusal(err)
		}
		if _, err := tx.Exec(`UPDATE order_items SET voided_at = ?, updated_at = ? WHERE id = ?`,
			now, now, itemIDInt); err != nil {
			return Result{}, err
		}
		stockReason := in.Reason
		if strings.TrimSpace(stockReason) == "" {
			stockReason = "Item refunded"
		}
		// A refund restores add-on pools only (main/services/refund.ts:712-735).
		if err := inventory.RestoreAddonStock(tx, itemIDInt, now, stockReason, actorID, now); err != nil {
			return Result{}, err
		}
	}
	res, err := tx.Exec(`INSERT INTO refunds (bill_id, order_item_id, amount_cents, method, reason, shift_id, approved_by, created_by, created_at, cash_session_id)
		VALUES (?, ?, ?, ?, ?, NULL, ?, ?, ?, ?)`,
		in.BillID, itemID, amountCents, in.Method, nullString(in.Reason), approver, actorID, now, cashSession)
	if err != nil {
		return Result{}, err
	}
	refundID, _ := res.LastInsertId()
	billCtx := flows.BillCtx{
		RefundableCents:  refundable,
		KitchenDelivered: true, // FloCafe's refund path does not check kitchen delivery (main/services/refund.ts:476-552)
		CashTender:       isCash && requireOpenShift,
		OpenSession:      cashSession != 0,
		LateRefund:       lateRefund,
		OwnerPIN:         true,
	}
	newStatus, _, err := flows.Move(ctx, tx, flows.BillFlow, in.BillID, billCtx,
		machine.Event{Name: "refund", Data: flows.AmountData{AmountCents: amountCents}})
	if err != nil {
		return Result{}, flows.ExplainRefusal(err)
	}
	if _, err := tx.Exec(`UPDATE bills SET updated_at = ? WHERE id = ?`, now, in.BillID); err != nil {
		return Result{}, err
	}
	if strings.EqualFold(in.Method, "wallet") && billCustomer.Valid {
		if _, err := tx.Exec(`INSERT INTO loyalty_ledger (customer_id, bill_id, type, amount, description, created_at, updated_at)
			VALUES (?, ?, 'credit', ?, ?, ?, ?)`, billCustomer.String, in.BillID, float64(amountCents)/factor,
			"Refund credit for bill "+billNumber, now, now); err != nil {
			return Result{}, err
		}
	}
	details := map[string]any{"refundId": refundID, "billId": in.BillID, "amountCents": amountCents,
		"method": in.Method, "lateRefund": lateRefund, "approvedBy": approver, "reason": in.Reason}
	_ = writeAudit(tx, billOrderID, in.OrderItemID, actorID, "refund_issued", details)
	if itemIDInt > 0 {
		// FloCafe main/services/refund.ts:804-806, in the refund transaction.
		if _, err := flows.ReconcileOrderStatusFromItems(ctx, tx, billOrderID, true); err != nil {
			return Result{}, flows.ExplainRefusal(err)
		}
	}
	if err := flows.Commit(tx); err != nil {
		return Result{}, err
	}
	var orderItem any
	if itemIDInt > 0 {
		orderItem = itemIDInt
	}
	refund := Refund{ID: refundID, BillID: in.BillID, OrderItemID: orderItem, AmountCents: amountCents,
		Amount: float64(amountCents) / factor, Method: in.Method, Reason: in.Reason, ApprovedBy: approver,
		CreatedBy: actorID, CreatedAt: now, CashSessionID: cashSession}
	return Result{Refund: refund, BillID: in.BillID, BillTotal: billTotal, PaidAmount: paidAmount, Status: newStatus}, nil
}
