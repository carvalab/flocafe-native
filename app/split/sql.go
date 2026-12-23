package split

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"

	"app/flows"
	"app/machine"
	"app/store"
)

// All SQL for the split package lives in this file.

type billRow struct {
	bill       SourceBill
	customerID string
	couponCode string
	balance    float64
	paidAmount float64
	createdAt  string
	updatedAt  string
}

type colVal struct {
	name  string
	value any
}

func chargesExpr(cols map[string]bool) string {
	if cols["charges_breakdown"] {
		return "COALESCE(charges_breakdown, '')"
	}
	return "''"
}

func billSelect(cols map[string]bool) string {
	return `SELECT id, COALESCE(bill_number,''), COALESCE(order_id,0), COALESCE(customer_id,''),
		COALESCE(subtotal,0), COALESCE(tax_amount,0), COALESCE(tax_breakdown,''), COALESCE(tax_snapshot,''),
		COALESCE(discount_amount,0), COALESCE(discount_type,''), COALESCE(discount_value,0), COALESCE(discount_reason,''),
		COALESCE(coupon_code,''), COALESCE(delivery_charge,0), COALESCE(packaging_charge,0), COALESCE(service_charge,0), ` + chargesExpr(cols) + `,
		COALESCE(round_off,0), COALESCE(total,0), COALESCE(paid_amount,0), COALESCE(balance,0),
		COALESCE(payment_status,'unpaid'), COALESCE(payment_details,''), COALESCE(split_group_id,''),
		COALESCE(split_label,''), COALESCE(created_at,''), COALESCE(updated_at,'') FROM bills`
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanBill(sc rowScanner) (billRow, error) {
	var b billRow
	err := sc.Scan(&b.bill.ID, &b.bill.BillNumber, &b.bill.OrderID, &b.customerID,
		&b.bill.Subtotal, &b.bill.TaxAmount, &b.bill.TaxBreakdown, &b.bill.TaxSnapshot,
		&b.bill.DiscountAmount, &b.bill.DiscountType, &b.bill.DiscountValue, &b.bill.DiscountReason,
		&b.couponCode,
		&b.bill.DeliveryCharge, &b.bill.PackagingCharge, &b.bill.ServiceCharge, &b.bill.ChargesBreakdown,
		&b.bill.RoundOff, &b.bill.Total, &b.paidAmount, &b.balance,
		&b.bill.PaymentStatus, &b.bill.PaymentDetails, &b.bill.SplitGroupID, &b.bill.SplitLabel,
		&b.createdAt, &b.updatedAt)
	b.bill.PaidAmount = b.paidAmount
	return b, err
}

func loadBillRow(db *sql.DB, id int64) (billRow, map[string]bool, error) {
	cols, err := store.ColumnSet(db, "bills")
	if err != nil {
		return billRow{}, nil, err
	}
	b, err := scanBill(db.QueryRow(billSelect(cols)+` WHERE id = ?`, id))
	return b, cols, err
}

func loadGroupBillRows(db *sql.DB, groupID string, cols map[string]bool) ([]billRow, error) {
	rows, err := db.Query(billSelect(cols)+` WHERE split_group_id = ? ORDER BY id`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []billRow
	for rows.Next() {
		b, err := scanBill(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func countBillsForOrder(db *sql.DB, orderID int64) (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM bills WHERE order_id = ?`, orderID).Scan(&n)
	return n, err
}

func loadSourceAllocations(db *sql.DB, billID int64) ([]PartItem, error) {
	rows, err := db.Query(`SELECT order_item_id, COALESCE(quantity,0) FROM bill_items
		WHERE bill_id = ? ORDER BY order_item_id`, billID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PartItem
	for rows.Next() {
		var p PartItem
		if err := rows.Scan(&p.ItemID, &p.Quantity); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func loadSourceItems(db *sql.DB, orderID int64) ([]SourceItem, error) {
	rows, err := db.Query(`SELECT id, COALESCE(order_id,0), COALESCE(product_id,''), COALESCE(product_name,''),
		COALESCE(quantity,0), COALESCE(unit_price,0), COALESCE(subtotal,0), COALESCE(tax_amount,0),
		COALESCE(tax_breakdown,''), COALESCE(tax_snapshot,''), COALESCE(tax_type,''), COALESCE(total,0),
		COALESCE(status,'pending') FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SourceItem
	for rows.Next() {
		var it SourceItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductID, &it.Name, &it.Quantity, &it.UnitPrice,
			&it.Subtotal, &it.TaxAmount, &it.TaxBreakdown, &it.TaxSnapshot, &it.TaxType, &it.Total, &it.Status); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func orderInfo(db *sql.DB, orderID int64) (orderType, status, tableNumber string, err error) {
	err = db.QueryRow(`SELECT COALESCE(o.type,''), COALESCE(o.status,'pending'), COALESCE(t.number, o.table_name, '')
		FROM orders o LEFT JOIN tables t ON t.id = o.table_id WHERE o.id = ?`, orderID).
		Scan(&orderType, &status, &tableNumber)
	if err == sql.ErrNoRows {
		return "", "", "", fmt.Errorf("Order not found")
	}
	return
}

func loadItemViews(db *sql.DB, orderID int64) ([]ItemView, error) {
	rows, err := db.Query(`SELECT id, COALESCE(product_name,''), COALESCE(quantity,0), COALESCE(unit_price,0),
		COALESCE(subtotal,0), COALESCE(tax_amount,0), COALESCE(total,0), COALESCE(status,'pending')
		FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ItemView{}
	for rows.Next() {
		var it ItemView
		if err := rows.Scan(&it.ID, &it.Name, &it.Quantity, &it.UnitPrice, &it.Subtotal, &it.TaxAmount, &it.Total, &it.Status); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func loadPartItems(db *sql.DB, billID int64) ([]PartItemView, error) {
	rows, err := db.Query(`SELECT COALESCE(oi.product_name,''), COALESCE(bi.quantity,0)
		FROM bill_items bi JOIN order_items oi ON oi.id = bi.order_item_id WHERE bi.bill_id = ? ORDER BY oi.id`, billID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PartItemView{}
	for rows.Next() {
		var p PartItemView
		if err := rows.Scan(&p.Name, &p.Quantity); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func updateSplitSource(tx *sql.Tx, cols map[string]bool, billID int64, groupID, label string, p Part, now string) error {
	q := `UPDATE bills SET split_group_id = ?, split_label = ?, subtotal = ?, tax_amount = ?,
		tax_breakdown = ?, tax_snapshot = ?, discount_amount = ?, delivery_charge = ?, packaging_charge = ?,
		service_charge = ?, round_off = ?, total = ?, balance = ?, updated_at = ?`
	if cols["charges_breakdown"] {
		q += `, charges_breakdown = ?`
	}
	q += ` WHERE id = ?`
	args := []any{groupID, label, p.Subtotal, p.TaxAmount, p.TaxBreakdownJSON, p.TaxSnapshot,
		p.DiscountAmount, p.DeliveryCharge, p.PackagingCharge, p.ServiceCharge, p.RoundOff,
		p.Total, p.Total, now}
	if cols["charges_breakdown"] {
		args = append(args, p.ChargesBreakdown)
	}
	args = append(args, billID)
	_, err := tx.Exec(q, args...)
	return err
}

// nullableText keeps an absent code NULL, as FloCafe writes it.
func nullableText(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func insertBillRow(tx *sql.Tx, includeCharges bool, values []colVal) (int64, error) {
	var names, marks []string
	var args []any
	for _, cv := range values {
		if cv.name == "charges_breakdown" && !includeCharges {
			continue
		}
		names = append(names, cv.name)
		marks = append(marks, "?")
		args = append(args, cv.value)
	}
	q := `INSERT INTO bills (` + strings.Join(names, ", ") + `) VALUES (` + strings.Join(marks, ", ") + `)`
	res, err := tx.Exec(q, args...)
	if err != nil {
		return 0, fmt.Errorf("insert split bill: %w", err)
	}
	return res.LastInsertId()
}

func replaceBillItems(tx *sql.Tx, billID int64, items []PartItem) error {
	if _, err := tx.Exec(`DELETE FROM bill_items WHERE bill_id = ?`, billID); err != nil {
		return err
	}
	for _, it := range items {
		if _, err := tx.Exec(`INSERT INTO bill_items (bill_id, order_item_id, quantity) VALUES (?, ?, ?)`,
			billID, it.ItemID, it.Quantity); err != nil {
			return err
		}
	}
	return nil
}

func updateBillPayment(db *sql.DB, billID int64, state PaymentState, now string) error {
	_, _, _, factor, err := loadCurrency(db)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer flows.Rollback(tx)
	var orderID int64
	var oldPaid, oldBalance float64
	if err := tx.QueryRow(`SELECT order_id, COALESCE(paid_amount,0), COALESCE(balance,0) FROM bills WHERE id = ?`, billID).
		Scan(&orderID, &oldPaid, &oldBalance); err != nil {
		return err
	}
	// FloCafe runs the cash session check only when require_open_shift is on (main/services/shift-session-gate.ts:115).
	cash := false
	if n := len(state.Payments); n > 0 {
		cash = strings.EqualFold(state.Payments[n-1].Method, "cash") && settingValue(tx, "require_open_shift") == "true"
	}
	var refunded int64
	_ = tx.QueryRow(`SELECT COALESCE(SUM(amount_cents),0) FROM refunds WHERE bill_id = ?`, billID).Scan(&refunded)
	billCtx := flows.BillCtx{
		BalanceCents:     int64(math.Round(oldBalance * float64(factor))),
		RefundableCents:  int64(math.Round(oldPaid*float64(factor))) - refunded,
		KitchenDelivered: kitchenDelivered(tx, orderID, billID),
		CashTender:       cash,
		OpenSession:      openSessionExists(tx),
	}
	amountCents := int64(math.Round((state.PaidAmount - oldPaid) * float64(factor)))
	status, _, err := flows.Move(context.Background(), tx, flows.BillFlow, billID, billCtx,
		machine.Event{Name: "pay", Data: flows.AmountData{AmountCents: amountCents}})
	if err != nil {
		return flows.ExplainRefusal(err)
	}
	if _, err := tx.Exec(`UPDATE bills SET paid_amount = ?, balance = ?,
		payment_details = ?, paid_at = CASE WHEN ? = 'paid' THEN ? ELSE paid_at END, updated_at = ? WHERE id = ?`,
		state.PaidAmount, state.Balance, state.PaymentDetails, status, now, now, billID); err != nil {
		return err
	}
	// FloCafe main/routes/bills.ts:3614: a paid bill reconciles its order and
	// releases the table in the same transaction.
	if status == "paid" {
		if err := flows.ReconcileOrderSettlement(context.Background(), tx, orderID, now); err != nil {
			return err
		}
	}
	return flows.Commit(tx)
}

func settingValue(tx *sql.Tx, key string) string {
	var v string
	if tx.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v) != nil {
		return ""
	}
	return v
}

func openSessionExists(tx *sql.Tx) bool {
	var id int64
	return tx.QueryRow(`SELECT id FROM cash_sessions WHERE status = 'open' LIMIT 1`).Scan(&id) == nil
}

// kitchenDelivered mirrors FloCafe checkKitchenDeliveryStatus (main/routes/bills.ts:293).
func kitchenDelivered(tx *sql.Tx, orderID, billID int64) bool {
	if settingValue(tx, "require_kitchen_delivered_before_settlement") != "true" || settingValue(tx, "kds_enabled") == "false" {
		return true
	}
	var orderType string
	if err := tx.QueryRow(`SELECT COALESCE(type,'') FROM orders WHERE id = ?`, orderID).Scan(&orderType); err != nil {
		return false
	}
	if settingValue(tx, "billing_type") == "prepaid" || (settingValue(tx, "service_model") == "hybrid" && orderType != "dine_in") {
		return true
	}
	var releaseStatus string
	if tx.QueryRow(`SELECT COALESCE(release_status,'') FROM orders WHERE id = ?`, orderID).Scan(&releaseStatus) == nil &&
		releaseStatus != "" && releaseStatus != "released" {
		return true
	}
	var hasBillItems int
	_ = tx.QueryRow(`SELECT COUNT(*) FROM bill_items WHERE bill_id = ?`, billID).Scan(&hasBillItems)
	q := `SELECT COUNT(*) FROM order_items WHERE order_id = ? AND status IN ('pending','preparing','ready')`
	args := []any{orderID}
	if hasBillItems > 0 {
		q = `SELECT COUNT(*) FROM bill_items bi JOIN order_items oi ON oi.id = bi.order_item_id
			WHERE bi.bill_id = ? AND bi.quantity > 0 AND oi.order_id = ? AND oi.status IN ('pending','preparing','ready')`
		args = []any{billID, orderID}
	}
	var undelivered int
	if err := tx.QueryRow(q, args...).Scan(&undelivered); err != nil {
		return false
	}
	return undelivered == 0
}

func ticketMeta(db *sql.DB, orderID int64) (orderNumber, createdAt, orderType, tableNumber string, err error) {
	err = db.QueryRow(`SELECT COALESCE(o.order_number,''), COALESCE(o.created_at,''), COALESCE(o.type,'dine_in'),
		COALESCE(t.number, o.table_name, '') FROM orders o LEFT JOIN tables t ON t.id = o.table_id WHERE o.id = ?`, orderID).
		Scan(&orderNumber, &createdAt, &orderType, &tableNumber)
	return
}

func loadTicketAllocItems(db *sql.DB, billID int64) ([]ticketItem, error) {
	rows, err := db.Query(`SELECT COALESCE(oi.product_name,''), COALESCE(bi.quantity,0), COALESCE(oi.unit_price,0),
		COALESCE(oi.total,0), COALESCE(oi.quantity,0), COALESCE(oi.status,'pending')
		FROM bill_items bi JOIN order_items oi ON oi.id = bi.order_item_id WHERE bi.bill_id = ? ORDER BY oi.id`, billID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ticketItem
	for rows.Next() {
		var it ticketItem
		if err := rows.Scan(&it.Name, &it.Quantity, &it.UnitPrice, &it.Total, &it.OriginQty, &it.Status); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

func loadTicketOrderItems(db *sql.DB, orderID int64) ([]ticketItem, error) {
	rows, err := db.Query(`SELECT COALESCE(product_name,''), COALESCE(quantity,0), COALESCE(unit_price,0),
		COALESCE(total,0), COALESCE(quantity,0), COALESCE(status,'pending')
		FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ticketItem
	for rows.Next() {
		var it ticketItem
		if err := rows.Scan(&it.Name, &it.Quantity, &it.UnitPrice, &it.Total, &it.OriginQty, &it.Status); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}
