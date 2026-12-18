package pos

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"app/flows"
	"app/inventory"
	"app/machine"
	"app/perm"
	"app/store"
)

// CancelOrder cancels a whole order from the Orders detail, like FloCafe
// PATCH /api/orders/:id/status with status 'cancelled'
// (main/routes/orders.ts:3670,4183): the totals and the user's reason stay.
func CancelOrder(actorID string, orderID int64, reason, approverID, pin string) (orderActionResult, error) {
	if _, err := perm.Require(actorID, "orders.status.update"); err != nil {
		return orderActionResult{}, err
	}
	db, err := store.Open()
	if err != nil {
		return orderActionResult{}, err
	}
	defer db.Close()
	if err := ensureAuditTable(db); err != nil {
		return orderActionResult{}, err
	}
	tx, err := db.Begin()
	if err != nil {
		return orderActionResult{}, err
	}
	defer flows.Rollback(tx)
	order, err := loadOrderForCancel(tx, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	if order.status == "cancelled" {
		return order.cancelResult(false), nil
	}
	ctx, err := orderCancelCtx(tx, orderID, true, false)
	if err != nil {
		return orderActionResult{}, err
	}
	requiresOverride := ctx.InProgress || ctx.CollectedFunds
	approvedBy := ""
	if requiresOverride {
		if strings.TrimSpace(pin) == "" {
			// FloCafe main/routes/orders.ts:4030-4038,4044-4046.
			if ctx.CollectedFunds && !ctx.InProgress {
				return orderActionResult{}, errors.New("Manager PIN required to cancel order with collected payment")
			}
			return orderActionResult{}, errors.New("Manager PIN required to cancel order in progress")
		}
		approvedBy, err = requireManagerPin(approverID, pin, "orders.item.cancel")
		if err != nil {
			return orderActionResult{}, err
		}
	}
	ctx.ManagerPIN = approvedBy != ""
	// FloCafe requires orders.item.cancel only from the PIN approver, not from
	// a cashier cancelling an order with no progress or collected funds.
	ctx.CanCancelItem = true
	now := store.NowDB()
	if !ctx.Unreleased {
		pending, err := pendingCancelItems(tx, orderID)
		if err != nil {
			return orderActionResult{}, err
		}
		for _, it := range pending {
			// FloCafe restores stock for pending items only (main/routes/orders.ts:4111-4145).
			if err := inventory.RestoreItemStock(tx, it.id, it.updatedAt, reason, actorID, now); err != nil {
				return orderActionResult{}, err
			}
		}
	}
	items, err := loadOrderActionItems(tx, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	for _, it := range items {
		if isTerminal(it.Status) {
			continue
		}
		// FloCafe marks every non-terminal item cancelled (main/routes/orders.ts:4178-4180).
		if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, it.ID, flows.ItemCtx{},
			machine.Event{Name: "cancel_all"}); err != nil {
			// A status the item machine does not cancel from stays as it is.
			continue
		}
	}
	if _, _, err := flows.Move(context.Background(), tx, flows.OrderFlow, orderID, ctx,
		machine.Event{Name: "cancel"}); err != nil {
		return orderActionResult{}, flows.ExplainRefusal(err)
	}
	if _, err := tx.Exec(`UPDATE orders SET cancelled_at = ?, cancellation_reason = ?, updated_at = ? WHERE id = ?`,
		now, nullableString(reason), now, orderID); err != nil {
		return orderActionResult{}, err
	}
	if order.tableID != "" {
		// FloCafe main/routes/orders.ts:4184-4186: default free_table is true.
		if _, err := flows.ReleaseTableIfUnoccupied(context.Background(), tx, order.tableID, now); err != nil {
			return orderActionResult{}, err
		}
	}
	details := map[string]any{"from": order.status, "to": "cancelled"}
	if reason != "" {
		details["reason"] = reason
	}
	if approvedBy != "" {
		details["approved_by"] = approvedBy
	}
	if err := writeOrderAudit(tx, orderID, nil, actorID, "status_changed", details); err != nil {
		return orderActionResult{}, err
	}
	if err := flows.Commit(tx); err != nil {
		return orderActionResult{}, err
	}
	// The totals are unchanged; read them back for the response.
	updated, err := loadOrderForCancel(db, orderID)
	if err != nil {
		return orderActionResult{}, err
	}
	res := updated.cancelResult(true)
	res.Status = "cancelled"
	res.ApprovedBy = approvedBy
	return res, nil
}

func nullableString(v string) any {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return v
}

type cancelOrderRow struct {
	id         int64
	status     string
	subtotal   float64
	taxAmount  float64
	discAmount float64
	discType   string
	discValue  float64
	discReason string
	total      float64
	roundOff   float64
	tableID    string
}

func (o cancelOrderRow) cancelResult(changed bool) orderActionResult {
	return orderActionResult{
		OrderID: o.id, Subtotal: o.subtotal, TaxAmount: o.taxAmount, DiscountAmount: o.discAmount,
		DiscountType: o.discType, DiscountValue: o.discValue, DiscountReason: o.discReason,
		Total: o.total, RoundOff: o.roundOff, Status: o.status, Changed: changed,
	}
}

type cancelQueryRower interface {
	QueryRow(string, ...any) *sql.Row
}

func loadOrderForCancel(q cancelQueryRower, orderID int64) (cancelOrderRow, error) {
	var o cancelOrderRow
	err := q.QueryRow(`SELECT id, COALESCE(status,''), COALESCE(subtotal,0), COALESCE(tax_amount,0),
		COALESCE(discount_amount,0), COALESCE(discount_type,''), COALESCE(discount_value,0),
		COALESCE(discount_reason,''), COALESCE(total,0), COALESCE(round_off,0), COALESCE(table_id,'')
		FROM orders WHERE id = ?`, orderID).Scan(&o.id, &o.status, &o.subtotal, &o.taxAmount, &o.discAmount,
		&o.discType, &o.discValue, &o.discReason, &o.total, &o.roundOff, &o.tableID)
	if err == sql.ErrNoRows {
		return o, errors.New("Order not found")
	}
	return o, err
}

type pendingCancelItem struct {
	id        int64
	updatedAt string
}

func pendingCancelItems(tx *sql.Tx, orderID int64) ([]pendingCancelItem, error) {
	rows, err := tx.Query(`SELECT id, COALESCE(updated_at, '') FROM order_items
		WHERE order_id = ? AND status = 'pending' ORDER BY id`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []pendingCancelItem
	for rows.Next() {
		var it pendingCancelItem
		if err := rows.Scan(&it.id, &it.updatedAt); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
