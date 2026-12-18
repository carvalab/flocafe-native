package kitchen

import (
	"context"
	"database/sql"
	"encoding/json"
	"math"
	"strconv"
	"strings"

	"app/flows"
	"app/machine"
	"app/store"
	"app/tax"
)

func tableExists(tx *sql.Tx, name string) bool {
	var n string
	return tx.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n) == nil
}

// completeSettledReleasedOrderIfServed mirrors FloCafe main/db.ts:12670-12725:
// an order that is released, has no active kitchen item and at least one
// served item, and whose bills are all paid with no refund, becomes completed.
// A dine-in order with a table is left to the POS. The status move goes
// through the Order flow (event complete_settled).
func completeSettledReleasedOrderIfServed(tx *sql.Tx, sc schema, orderID int64, changedAt string) (bool, error) {
	var status, orderType string
	var release, tableID sql.NullString
	q := `SELECT status, COALESCE(type,''), NULL, table_id FROM orders WHERE id = ?`
	if sc.releaseStatus {
		q = `SELECT status, COALESCE(type,''), release_status, table_id FROM orders WHERE id = ?`
	}
	if err := tx.QueryRow(q, orderID).Scan(&status, &orderType, &release, &tableID); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	if status == "completed" || status == "cancelled" {
		return false, nil
	}
	if release.Valid && release.String != "" && release.String != "released" {
		return false, nil
	}
	if orderType == "dine_in" && tableID.Valid && strings.TrimSpace(tableID.String) != "" {
		return false, nil
	}
	var one int
	if err := tx.QueryRow(`SELECT 1 FROM order_items WHERE order_id = ? AND status IN ('pending','preparing','ready') LIMIT 1`, orderID).Scan(&one); err == nil {
		return false, nil
	} else if err != sql.ErrNoRows {
		return false, err
	}
	if err := tx.QueryRow(`SELECT 1 FROM order_items WHERE order_id = ? AND status = 'served' LIMIT 1`, orderID).Scan(&one); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	settled, err := isOrderSettledAndNonRefunded(tx, orderID)
	if err != nil {
		return false, err
	}
	if !settled {
		return false, nil
	}
	// The checks above are the guard of the complete_settled edge
	// (FloCafe main/db.ts:12701, flows/order.go).
	ctx := flows.OrderCtx{PaymentSettled: true, KitchenDelivered: true}
	if _, _, err := flows.Move(context.Background(), tx, flows.OrderFlow, orderID, ctx, machine.Event{Name: "complete_settled"}); err != nil {
		var refusal *machine.RefusalError
		if ok := asRefusal(err, &refusal); ok {
			return false, nil
		}
		return false, err
	}
	if _, err := tx.Exec(`UPDATE orders SET completed_at = COALESCE(completed_at, ?), updated_at = ? WHERE id = ?`,
		changedAt, changedAt, orderID); err != nil {
		return false, err
	}
	// FloCafe main/db.ts:12710-12712: release the table through the Table flow.
	if tableID.Valid {
		if _, err := flows.ReleaseTableIfUnoccupied(context.Background(), tx, tableID.String, changedAt); err != nil {
			return false, err
		}
	}
	return true, nil
}

func asRefusal(err error, target **machine.RefusalError) bool {
	if e, ok := err.(*machine.RefusalError); ok {
		*target = e
		return true
	}
	return false
}

// isOrderSettledAndNonRefunded mirrors FloCafe main/db.ts:12564-12645: every
// bill is paid, has no refund, and covers the order total in minor units.
func isOrderSettledAndNonRefunded(tx *sql.Tx, orderID int64) (bool, error) {
	var orderTotal, orderRoundOff sql.NullFloat64
	if err := tx.QueryRow(`SELECT total, round_off FROM orders WHERE id = ?`, orderID).Scan(&orderTotal, &orderRoundOff); err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	rows, err := tx.Query(`SELECT COALESCE(b.total,0), COALESCE(b.round_off,0), COALESCE(b.paid_amount,0),
		b.balance, COALESCE(b.payment_status,''), b.payment_details,
		COALESCE((SELECT SUM(r.amount_cents) FROM refunds r WHERE r.bill_id = b.id), 0)
		FROM bills b WHERE b.order_id = ?`, orderID)
	if err != nil {
		return false, err
	}
	type billRow struct {
		total, roundOff, paid, refundedCents float64
		balance                              sql.NullFloat64
		paymentStatus                        string
		paymentDetails                       sql.NullString
	}
	bills := []billRow{}
	for rows.Next() {
		var b billRow
		if err := rows.Scan(&b.total, &b.roundOff, &b.paid, &b.balance, &b.paymentStatus, &b.paymentDetails, &b.refundedCents); err != nil {
			rows.Close()
			return false, err
		}
		bills = append(bills, b)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return false, err
	}
	rows.Close()
	if len(bills) == 0 {
		return false, nil
	}
	for _, b := range bills {
		if b.paymentStatus != "paid" {
			return false, nil
		}
		if math.Round(b.refundedCents) > 0 {
			return false, nil
		}
	}
	var currency string
	_ = tx.QueryRow(`SELECT value FROM settings WHERE key = 'currency'`).Scan(&currency)
	factor := math.Pow(10, float64(tax.CurrencyDecimals(store.FirstNonEmpty(currency, "USD"))))

	billedCoverageMinor := 0.0
	for _, b := range bills {
		totalMinor := math.Max(0, math.Round(b.total*factor))
		roundOffMinor := math.Round(b.roundOff * factor)
		unroundedTotalMinor := math.Max(0, totalMinor-roundOffMinor)
		paidMinor := math.Max(0, math.Round(b.paid*factor))
		fallbackBalance := math.Max(0, b.total-b.paid)
		balance := fallbackBalance
		if b.balance.Valid {
			balance = b.balance.Float64
		}
		storedBalanceMinor := math.Max(0, math.Round(balance*factor))
		detailsPaidMinor := 0.0
		if b.paymentDetails.Valid && strings.TrimSpace(b.paymentDetails.String) != "" {
			var parts []struct {
				Amount float64 `json:"amount"`
			}
			if json.Unmarshal([]byte(b.paymentDetails.String), &parts) == nil {
				for _, p := range parts {
					detailsPaidMinor += math.Max(0, math.Round(p.Amount*factor))
				}
			}
		}
		recordedPaidMinor := math.Max(paidMinor, detailsPaidMinor)
		if storedBalanceMinor > 0 || recordedPaidMinor < totalMinor {
			return false, nil
		}
		billedCoverageMinor += math.Max(totalMinor, unroundedTotalMinor)
	}
	orderTotalMinor := math.Max(0, math.Round(orderTotal.Float64*factor))
	orderRoundOffMinor := math.Round(orderRoundOff.Float64 * factor)
	target := math.Min(orderTotalMinor, math.Max(0, orderTotalMinor-orderRoundOffMinor))
	return billedCoverageMinor >= target, nil
}

// recordItemStatusChange writes FloCafe's audit_log row for a kitchen item
// status move (main/services/orders.ts:502-528; action definition
// shared/audit.ts:75; row shape main/services/audit-log.ts:80-131;
// changes_json from main/lib/audit-redaction.ts diffForAudit).
// It writes only when this DB has FloCafe's audit_log table (schema v161).
// Schema v80 has no audit_log, and the MVP adds no table.
func recordItemStatusChange(tx *sql.Tx, orderID, itemID int64, productName, from, to, actorID string) error {
	if !tableExists(tx, "audit_log") {
		return nil
	}
	var actorName, actorRole sql.NullString
	_ = tx.QueryRow(`SELECT name, role FROM users WHERE id = ?`, actorID).Scan(&actorName, &actorRole)
	changes, _ := json.Marshal(map[string]any{"status": map[string]string{"from": from, "to": to}})
	details, _ := json.Marshal(map[string]any{"order_id": orderID})
	search := strings.ToLower(strings.Join([]string{
		"order_item.status_changed", productName, int64String(itemID),
		actorName.String, actorRole.String, "status", string(details),
	}, " "))
	if len(search) > 2000 {
		search = search[:2000]
	}
	_, err := tx.Exec(`INSERT INTO audit_log (
		occurred_at, actor_type, actor_id, actor_name, actor_role, category, action,
		entity_type, entity_id, entity_name, severity, outcome, source, terminal,
		amount, order_ref, correlation_id, changes_json, details_json, search_text)
		VALUES (?, 'staff', ?, ?, ?, 'orders', 'order_item.status_changed', 'order_item', ?, ?, 'info', 'success', 'kds', NULL,
		NULL, ?, NULL, ?, ?, ?)`,
		store.NowDB(), actorID, nullText(actorName), nullText(actorRole), int64String(itemID), productName,
		int64String(orderID), string(changes), string(details), search)
	return err
}

func nullText(v sql.NullString) any {
	if !v.Valid {
		return nil
	}
	return v.String
}

func int64String(n int64) string {
	return strconv.FormatInt(n, 10)
}
