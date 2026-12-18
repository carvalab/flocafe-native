package flows

import (
	"context"
	"database/sql"
	"strings"

	"app/machine"
	"app/store"
)

// ReconcileOrderStatusFromItems ports FloCafe's
// reconcileActiveOrderStatusFromItems (main/services/orders.ts:361-498): the
// parent order status follows its kitchen items. It runs in the caller's
// transaction, through the Order machine (reconcile_preparing,
// reconcile_ready, reconcile_served; FloCafe main/services/orders.ts:388-482),
// and sets the KDS timestamps FloCafe writes with the status
// (main/services/orders.ts:446-477). It returns the order status after the call.
func ReconcileOrderStatusFromItems(ctx context.Context, tx *sql.Tx, orderID int64, parentReleased bool) (string, error) {
	var status, typ string
	if err := tx.QueryRow(`SELECT COALESCE(status, ''), COALESCE(type, 'dine_in') FROM orders WHERE id = ?`, orderID).
		Scan(&status, &typ); err != nil {
		return "", err
	}
	// FloCafe main/services/orders.ts:347-354, 383
	switch typ {
	case "dine_in", "takeaway", "delivery", "online", "drive_through":
	default:
		return status, nil
	}
	switch status {
	case "pending", "preparing", "ready", "served":
	default:
		return status, nil
	}
	// FloCafe main/db.ts:2633-2635 isKdsEnabled
	var kds string
	_ = tx.QueryRow(`SELECT COALESCE(value, '') FROM settings WHERE key = 'kds_enabled'`).Scan(&kds)
	if kds == "false" {
		return status, nil
	}
	derived, err := deriveOrderStatusFromItems(tx, orderID)
	if err != nil {
		return "", err
	}
	if derived == "" {
		return status, nil
	}
	event := ""
	switch derived {
	case "served":
		if status != "served" {
			event = "reconcile_served"
		}
	case "ready":
		if status != "ready" {
			event = "reconcile_ready"
		}
	case "preparing":
		if status != "preparing" {
			event = "reconcile_preparing"
		}
	case "pending":
		// FloCafe main/services/orders.ts:470-476: a pending derived status on
		// a ready or served order goes back to preparing.
		if status == "ready" || status == "served" {
			event = "reconcile_preparing"
		}
	}
	if event == "" {
		return status, nil
	}
	if _, _, err := Move(ctx, tx, OrderFlow, orderID,
		OrderCtx{Unreleased: !parentReleased},
		machine.Event{Name: event}); err != nil {
		return "", ExplainRefusal(err)
	}
	if err := updateOrderKdsTimestamps(tx, orderID, derived, store.NowDB()); err != nil {
		return "", err
	}
	return derived, nil
}

// updateOrderKdsTimestamps ports the timestamp writes of FloCafe's reconcile
// (main/services/orders.ts:449-477): served sets served_at once, ready sets
// ready_at and clears served_at, preparing sets cooking_started_at once and
// clears ready_at and served_at. It writes only columns this DB has.
func updateOrderKdsTimestamps(tx *sql.Tx, orderID int64, derived, nowStr string) error {
	cols, err := tableColumns(tx, "orders")
	if err != nil {
		return err
	}
	var sets []string
	var args []any
	switch derived {
	case "served":
		if cols["served_at"] {
			sets = append(sets, "served_at = COALESCE(served_at, ?)")
			args = append(args, nowStr)
		}
	case "ready":
		if cols["ready_at"] {
			sets = append(sets, "ready_at = ?")
			args = append(args, nowStr)
		}
		if cols["served_at"] {
			sets = append(sets, "served_at = NULL")
		}
	case "preparing", "pending":
		if cols["cooking_started_at"] {
			sets = append(sets, "cooking_started_at = COALESCE(cooking_started_at, ?)")
			args = append(args, nowStr)
		}
		if cols["ready_at"] {
			sets = append(sets, "ready_at = NULL")
		}
		if cols["served_at"] {
			sets = append(sets, "served_at = NULL")
		}
	}
	if cols["updated_at"] {
		sets = append(sets, "updated_at = ?")
		args = append(args, nowStr)
	}
	if len(sets) == 0 {
		return nil
	}
	args = append(args, orderID)
	_, err = tx.Exec(`UPDATE orders SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	return err
}

// deriveOrderStatusFromItems ports FloCafe shared/order-item-status.ts:45-83.
func deriveOrderStatusFromItems(tx *sql.Tx, orderID int64) (string, error) {
	kitchenExpr := "1"
	if cols, err := tableColumns(tx, "order_items"); err == nil && cols["requires_kitchen"] {
		kitchenExpr = "COALESCE(requires_kitchen, 1)"
	}
	rows, err := tx.Query(`SELECT COALESCE(status, ''), COALESCE(quantity, 0), `+kitchenExpr+`
		FROM order_items WHERE order_id = ?`, orderID)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	live, allDelivered, allReadyOrDelivered, anyReady, anyStarted := 0, 0, 0, 0, 0
	for rows.Next() {
		var st string
		var qty, kitchen int
		if err := rows.Scan(&st, &qty, &kitchen); err != nil {
			return "", err
		}
		if kitchen == 0 || qty <= 0 {
			continue
		}
		switch st {
		case "cancelled", "voided", "void_adjustment", "refunded":
			continue
		}
		live++
		if st == "served" || st == "completed" {
			allDelivered++
		}
		if st == "ready" {
			anyReady++
		}
		if st == "ready" || st == "served" || st == "completed" {
			allReadyOrDelivered++
		}
		if st == "preparing" || st == "ready" || st == "served" || st == "completed" {
			anyStarted++
		}
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if live == 0 {
		return "", nil
	}
	if allDelivered == live {
		return "served", nil
	}
	if allReadyOrDelivered == live && anyReady > 0 {
		return "ready", nil
	}
	if anyStarted > 0 {
		return "preparing", nil
	}
	return "pending", nil
}

func tableColumns(tx *sql.Tx, table string) (map[string]bool, error) {
	rows, err := tx.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt any
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil {
			out[name] = true
		}
	}
	return out, rows.Err()
}
