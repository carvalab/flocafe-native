package dashboard

// All SQL for the dashboard domain is in this file, matching FloCafe's report
// routes on the same tables (schema v80 and v161).

// billsSQL also returns the order-level discount of bills paid in the window,
// the first term of discountsSQL's total.
const billsSQL = `SELECT COUNT(*), COUNT(DISTINCT order_id), COALESCE(SUM(paid_amount), 0),
	COALESCE(SUM(discount_amount), 0)
	FROM bills WHERE paid_at >= ? AND paid_at < ?`

const refundsSQL = `SELECT COALESCE(SUM(CAST(amount_cents AS REAL) / ?), 0)
	FROM refunds WHERE created_at >= ? AND created_at < ?`

const taxSQL = `SELECT COALESCE(SUM(b.tax_amount), 0)
	FROM bills b JOIN orders o ON o.id = b.order_id
	WHERE b.created_at >= ? AND b.created_at < ? AND o.status != 'cancelled'`

// discountsSQL matches the item-discount term of FloCafe's daily-sales export
// discount_total: item discounts, split across bill_items. The order-level
// discount of paid bills comes from billsSQL.
const discountsSQL = `SELECT COALESCE(SUM(CASE WHEN b.split_group_id IS NULL OR b.split_group_id = ''
	THEN COALESCE(oi.discount_amount, 0)
	ELSE COALESCE(oi.discount_amount, 0) * bi.quantity / NULLIF(oi.quantity, 0) END), 0)
	FROM bills b
	JOIN order_items oi ON oi.order_id = b.order_id
	LEFT JOIN bill_items bi ON bi.bill_id = b.id AND bi.order_item_id = oi.id
	WHERE b.paid_at >= ? AND b.paid_at < ?
		AND (oi.status IS NULL OR oi.status NOT IN ('cancelled', 'voided', 'void_adjustment'))
		AND (b.split_group_id IS NULL OR b.split_group_id = '' OR bi.bill_id IS NOT NULL)`

// paymentsSQL is FloCafe's paymentMethodBreakdown with the financial-summary
// options: paidOnly=1, excludeCancelledOrders=0, keyByPaidAt=0,
// attributeRefundsToBillDate=1. Those options are fixed here: paid bills in the
// paid_at window, refunds on the bill paid_at date, no cancelled-order filter.
// The fixed `b.paid_at >= ? AND b.paid_at < ?` bounds let SQLite use
// idx_bills_paid_at (FloCafe's `(paid_at IS NULL OR ...) AND (? = 0 OR ...)`
// scans every bill). je.type avoids a second parse of each line.
const paymentsSQL = `WITH payment_lines AS (
	SELECT b.paid_at, b.created_at, je.value AS line
	FROM bills b
	JOIN json_each(CASE
		WHEN json_valid(b.payment_details)
			THEN CASE WHEN json_type(b.payment_details) = 'array'
				THEN b.payment_details ELSE json_array(b.payment_details) END
		ELSE '[]'
	END) je
	WHERE b.payment_details IS NOT NULL
		AND b.created_at < ?1
		AND b.paid_at >= ?2
		AND b.paid_at < ?3
		AND je.type = 'object'
), normalized AS (
	SELECT
		COALESCE(NULLIF(json_extract(line, '$.method'), ''), 'unknown') AS method,
		CAST(json_extract(line, '$.payment_method_id') AS INTEGER) AS payment_method_id,
		json_extract(line, '$.amount') AS amount,
		COALESCE(datetime(NULLIF(paid_at, '')), datetime(NULLIF(created_at, ''))) AS payment_time
	FROM payment_lines
	UNION ALL
	SELECT r.method, NULL, -(CAST(r.amount_cents AS REAL) / ?4),
		datetime(b.paid_at)
	FROM refunds r
	JOIN bills b ON b.id = r.bill_id
)
SELECT COALESCE(pm.name, normalized.method) AS method, COUNT(*) AS count,
	COALESCE(SUM(CASE WHEN typeof(amount) IN ('integer', 'real') THEN amount ELSE 0 END), 0) AS total
FROM normalized LEFT JOIN payment_methods pm ON pm.id = normalized.payment_method_id
WHERE payment_time >= datetime(?5) AND payment_time < datetime(?6)
GROUP BY COALESCE(pm.name, normalized.method)
ORDER BY total DESC`

// topProductsSQL matches FloCafe's GET /reports/topProducts default sort.
const topProductsSQL = `SELECT oi.product_id, oi.product_name, SUM(oi.quantity) AS total_quantity,
	SUM(oi.subtotal) AS total_revenue
FROM orders o
JOIN order_items oi ON oi.order_id = o.id
WHERE o.created_at >= ? AND o.created_at < ? AND o.status != 'cancelled'
	AND COALESCE(oi.status, 'active') NOT IN ('cancelled', 'voided', 'void_adjustment', 'refunded')
GROUP BY oi.product_id
ORDER BY total_quantity DESC
LIMIT 5`

// hourlySQL also gives the window's order count and total; Get sums them from
// these rows instead of running a separate orders query.
const hourlySQL = `SELECT created_at, COALESCE(total, 0) FROM orders
	WHERE created_at >= ? AND created_at < ? AND status != 'cancelled'`
