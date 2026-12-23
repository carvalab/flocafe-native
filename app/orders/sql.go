package orders

import "strings"

// All SQL for the orders domain is in this file. orders.table_name is the name a
// deleted table left on its orders (FloCafe main/services/order-table-name.ts).

const listSelect = `SELECT o.id, COALESCE(o.order_number, ''), COALESCE(o.type, ''), COALESCE(o.status, ''),
	COALESCE(o.table_id, ''), COALESCE(t.number, o.table_name, ''), COALESCE(o.created_at, ''),
	COALESCE(o.total, 0), COALESCE(o.subtotal, 0), COALESCE(o.tax_amount, 0), COALESCE(o.discount_amount, 0),
	COALESCE(b.id, 0), COALESCE(b.bill_number, ''), COALESCE(b.payment_status, ''), COALESCE(b.paid_amount, 0)
	FROM orders o
	LEFT JOIN tables t ON t.id = o.table_id
	LEFT JOIN bills b ON b.id = (SELECT id FROM bills WHERE order_id = o.id ORDER BY CASE WHEN COALESCE(payment_status, '') != 'paid' THEN 0 ELSE 1 END, id LIMIT 1)`

// listQuery builds FloCafe's orders list query: newest first by (created_at, id),
// keyset cursor, UTC day bounds for start_date/end_date as FloCafe's route does.
func listQuery(f Filter, startUTC, endUTC string, cursorAt string, cursorID int64) (string, []any) {
	wheres := []string{}
	args := []any{}
	if startUTC != "" {
		wheres = append(wheres, "o.created_at >= ?")
		args = append(args, startUTC)
	}
	if endUTC != "" {
		wheres = append(wheres, "o.created_at < ?")
		args = append(args, endUTC)
	}
	if f.Status != "" {
		wheres = append(wheres, "o.status = ?")
		args = append(args, f.Status)
	}
	if f.TableID != "" {
		wheres = append(wheres, "o.table_id = ?")
		args = append(args, f.TableID)
	}
	if cursorAt != "" {
		wheres = append(wheres, "(o.created_at < ? OR (o.created_at = ? AND o.id < ?))")
		args = append(args, cursorAt, cursorAt, cursorID)
	}
	q := listSelect
	if len(wheres) > 0 {
		q += " WHERE " + strings.Join(wheres, " AND ")
	}
	q += " ORDER BY o.created_at DESC, o.id DESC LIMIT ?"
	args = append(args, pageLimit(f.Limit)+1)
	return q, args
}

const detailOrderSQL = `SELECT o.id, COALESCE(o.order_number, ''), COALESCE(o.type, ''), COALESCE(o.status, ''),
	COALESCE(o.table_id, ''), COALESCE(t.number, o.table_name, ''), COALESCE(o.created_at, ''),
	COALESCE(o.total, 0), COALESCE(o.subtotal, 0), COALESCE(o.tax_amount, 0), COALESCE(o.discount_amount, 0),
	COALESCE(b.id, 0), COALESCE(b.bill_number, ''), COALESCE(b.payment_status, ''), COALESCE(b.paid_amount, 0)
	FROM orders o
	LEFT JOIN tables t ON t.id = o.table_id
	LEFT JOIN bills b ON b.id = (SELECT id FROM bills WHERE order_id = o.id ORDER BY CASE WHEN COALESCE(payment_status, '') != 'paid' THEN 0 ELSE 1 END, id LIMIT 1)
	WHERE o.id = ?`

const detailItemsSQL = `SELECT id, COALESCE(product_id, ''), COALESCE(product_name, ''), COALESCE(quantity, 0),
	COALESCE(unit_price, 0), COALESCE(subtotal, 0), COALESCE(tax_amount, 0), COALESCE(discount_amount, 0),
	COALESCE(total, 0), COALESCE(status, '') FROM order_items WHERE order_id = ? ORDER BY id`

const detailBillSQL = `SELECT COALESCE(bill_number, ''), COALESCE(subtotal, 0), COALESCE(tax_amount, 0),
	COALESCE(discount_amount, 0), COALESCE(discount_type, ''), COALESCE(discount_value, 0),
	COALESCE(discount_reason, ''), COALESCE(service_charge, 0), COALESCE(total, 0), COALESCE(paid_amount, 0),
	COALESCE(balance, 0), COALESCE(payment_status, ''), COALESCE(payment_details, ''), COALESCE(paid_at, '')
	FROM bills WHERE id = ?`

const detailRefundsSQL = `SELECT id, COALESCE(amount_cents, 0), COALESCE(method, ''), COALESCE(reason, ''),
	COALESCE(approved_by, ''), COALESCE(created_at, '') FROM refunds WHERE bill_id = ? ORDER BY created_at DESC, id DESC`
