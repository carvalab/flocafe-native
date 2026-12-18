package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Row struct {
	Key    string
	Fields map[string]any
}

type Snapshot map[string][]Row

var (
	tsRe   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2}`)
	uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	numRe  = regexp.MustCompile(`\d+`)
)

func canon(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		s := strings.TrimSpace(x)
		if tsRe.MatchString(s) {
			return s[:10]
		}
		if uuidRe.MatchString(s) {
			return "<uuid>"
		}
		return x
	case []byte:
		return canon(string(x))
	case float64, int64, int:
		var f float64
		switch n := x.(type) {
		case float64:
			f = n
		case int64:
			f = float64(n)
		case int:
			f = float64(n)
		}
		return strconv.FormatFloat(f, 'f', 4, 64)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(x)
	}
}

func canonJSON(v any) string {
	if v == nil {
		return ""
	}
	s := strings.TrimSpace(fmt.Sprint(v))
	if s == "" || s == "null" {
		return ""
	}
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	var parsed any
	if err := dec.Decode(&parsed); err != nil {
		return s
	}
	norm := normJSON(parsed)
	if arr, ok := norm.([]any); ok && len(arr) == 0 {
		return ""
	}
	if m, ok := norm.(map[string]any); ok && len(m) == 0 {
		return ""
	}
	out, _ := json.Marshal(norm)
	return string(out)
}

var dropJSONKeys = map[string]bool{
	"id": true, "order_id": true, "bill_id": true, "itemID": true, "orderItemId": true,
	"product_id": true, "variant_id": true, "addon_id": true, "cash_session_id": true,
	"shift_id": true, "closure_id": true, "split_group_id": true,
}

func normJSON(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			if dropJSONKeys[k] {
				if val == nil || val == "" {
					continue
				}
				out[k] = "<id>"
				continue
			}
			if k == "timestamp" || strings.HasSuffix(k, "_at") {
				s := fmt.Sprint(val)
				if tsRe.MatchString(s) {
					out[k] = s[:10]
				} else {
					out[k] = val
				}
				continue
			}
			out[k] = normJSON(val)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = normJSON(e)
		}
		return out
	case json.Number:
		if f, err := x.Float64(); err == nil {
			return json.Number(strconv.FormatFloat(f, 'f', 4, 64))
		}
		return x
	case string:
		if uuidRe.MatchString(x) {
			return "<uuid>"
		}
		return x
	default:
		return v
	}
}

func queryRows(db *sql.DB, q string, args ...any) []map[string]any {
	rows, err := db.Query(q, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var out []map[string]any
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			continue
		}
		m := map[string]any{}
		for i, c := range cols {
			switch b := vals[i].(type) {
			case []byte:
				m[c] = string(b)
			default:
				m[c] = b
			}
		}
		out = append(out, m)
	}
	return out
}

func colExprAlias(db *sql.DB, table, col, alias, fallback string) string {
	if hasCol(db, table, col) {
		return alias + "." + col
	}
	return fallback
}

func colExpr(db *sql.DB, table, col, fallback string) string {
	if hasCol(db, table, col) {
		return col
	}
	return fallback
}

func uniqueKeys(rows []Row) []Row {
	seen := map[string]int{}
	for i := range rows {
		k := rows[i].Key
		seen[k]++
		if seen[k] > 1 {
			rows[i].Key = fmt.Sprintf("%s#%d", k, seen[k])
		}
	}
	return rows
}

func openRO(path string) *sql.DB {
	db, err := sql.Open("sqlite3", "file:"+path+"?mode=ro&_pragma=busy_timeout(5000)")
	fail(err)
	return db
}

func loadMaps(db *sql.DB) (users, products, variants, addons, billNum, orderNum, tablesNum map[string]string) {
	users, products, variants, addons, billNum, orderNum, tablesNum = map[string]string{}, map[string]string{}, map[string]string{}, map[string]string{}, map[string]string{}, map[string]string{}, map[string]string{}
	for _, m := range queryRows(db, `SELECT id, name FROM users`) {
		users[canon(m["id"])] = canon(m["name"])
	}
	for _, m := range queryRows(db, `SELECT id, name FROM products`) {
		products[canon(m["id"])] = canon(m["name"])
	}
	for _, m := range queryRows(db, `SELECT id, product_id, name FROM product_variants`) {
		variants[canon(m["id"])] = products[canon(m["product_id"])] + " / " + canon(m["name"])
	}
	for _, m := range queryRows(db, `SELECT id, name FROM addons`) {
		addons[canon(m["id"])] = canon(m["name"])
	}
	for _, m := range queryRows(db, `SELECT id, bill_number FROM bills`) {
		billNum[canon(m["id"])] = canon(m["bill_number"])
	}
	for _, m := range queryRows(db, `SELECT id, order_number FROM orders`) {
		orderNum[canon(m["id"])] = canon(m["order_number"])
	}
	for _, m := range queryRows(db, `SELECT id, number FROM tables`) {
		tablesNum[canon(m["id"])] = canon(m["number"])
	}
	return
}

func snapshot(path string) Snapshot {
	db := openRO(path)
	defer db.Close()
	snap := Snapshot{}
	users, products, _, addons, billNum, orderNum, tableNum := loadMaps(db)

	// orders
	var rows []Row
	for _, m := range queryRows(db, `SELECT o.order_number, o.type, COALESCE(o.table_id,'') AS table_id,
		COALESCE(o.customer_id,'') AS customer_id, COALESCE(c.name,'') AS customer_name,
		COALESCE(o.status,'') AS status, COALESCE(o.guest_count,0) AS guest_count,
		COALESCE(o.subtotal,0) AS subtotal, COALESCE(o.tax_amount,0) AS tax_amount,
		COALESCE(o.tax_breakdown,'') AS tax_breakdown, COALESCE(o.service_charge,0) AS service_charge,
		COALESCE(o.packaging_charge,0) AS packaging_charge, COALESCE(o.delivery_charge,0) AS delivery_charge,
		COALESCE(`+colExpr(db, "orders", "charges_breakdown", "''")+`,'') AS charges_breakdown,
		COALESCE(o.discount_amount,0) AS discount_amount, COALESCE(o.discount_type,'') AS discount_type,
		COALESCE(o.discount_value,0) AS discount_value, COALESCE(o.discount_reason,'') AS discount_reason,
		COALESCE(o.round_off,0) AS round_off, COALESCE(o.total,0) AS total,
		COALESCE(o.cancellation_reason,'') AS cancellation_reason,
		COALESCE(o.created_at,'') AS created_at, COALESCE(o.completed_at,'') AS completed_at,
		COALESCE(o.cancelled_at,'') AS cancelled_at
		FROM orders o LEFT JOIN tables t ON t.id=o.table_id LEFT JOIN customers c ON c.id=o.customer_id
		ORDER BY o.order_number`) {
		key := canon(m["order_number"])
		rows = append(rows, Row{Key: key, Fields: map[string]any{
			"type": canon(m["type"]), "table": tableNum[canon(m["table_id"])], "customer": canon(m["customer_name"]),
			"status": canon(m["status"]), "guest_count": canon(m["guest_count"]),
			"subtotal": canon(m["subtotal"]), "tax_amount": canon(m["tax_amount"]),
			"tax_breakdown": canonJSON(m["tax_breakdown"]), "service_charge": canon(m["service_charge"]),
			"packaging_charge": canon(m["packaging_charge"]), "delivery_charge": canon(m["delivery_charge"]),
			"charges_breakdown": canonJSON(m["charges_breakdown"]),
			"discount_amount":   canon(m["discount_amount"]), "discount_type": canon(m["discount_type"]),
			"discount_value": canon(m["discount_value"]), "discount_reason": canon(m["discount_reason"]),
			"round_off": canon(m["round_off"]), "total": canon(m["total"]),
			"cancellation_reason": canon(m["cancellation_reason"]),
			"created_date":        canon(m["created_at"]), "completed_date": canon(m["completed_at"]),
			"cancelled_date": canon(m["cancelled_at"]),
		}})
	}
	snap["orders"] = rows

	// order_items with addons, in order per order
	rows = nil
	idxByOrder := map[string]int{}
	for _, m := range queryRows(db, `SELECT o.order_number, oi.product_name, COALESCE(oi.product_sku,'') AS product_sku,
		COALESCE(oi.variant_selection,'') AS variant_selection, COALESCE(oi.unit_price,0) AS unit_price,
		COALESCE(oi.quantity,0) AS quantity, COALESCE(oi.subtotal,0) AS subtotal,
		COALESCE(oi.tax_amount,0) AS tax_amount, COALESCE(oi.tax_breakdown,'') AS tax_breakdown,
		COALESCE(oi.tax_type,'') AS tax_type, COALESCE(oi.discount_amount,0) AS discount_amount,
		COALESCE(oi.total,0) AS total, COALESCE(oi.status,'') AS status,
		COALESCE(oi.special_instructions,'') AS special_instructions,
		COALESCE(oi.created_at,'') AS created_at, COALESCE(oi.voided_at,'') AS voided_at,
		COALESCE((SELECT group_concat(x, '|') FROM (SELECT a.addon_name || 'x' || a.quantity || '@' || a.price AS x
			FROM order_item_addons a WHERE a.order_item_id = oi.id ORDER BY a.id)), '') AS addons
		FROM order_items oi JOIN orders o ON o.id=oi.order_id ORDER BY o.order_number, oi.id`) {
		on := canon(m["order_number"])
		idxByOrder[on]++
		key := fmt.Sprintf("%s#%02d", on, idxByOrder[on])
		rows = append(rows, Row{Key: key, Fields: map[string]any{
			"product_name": canon(m["product_name"]), "product_sku": canon(m["product_sku"]),
			"variant_selection": canonJSON(m["variant_selection"]), "unit_price": canon(m["unit_price"]),
			"quantity": canon(m["quantity"]), "subtotal": canon(m["subtotal"]),
			"tax_amount": canon(m["tax_amount"]), "tax_breakdown": canonJSON(m["tax_breakdown"]),
			"tax_type": canon(m["tax_type"]), "discount_amount": canon(m["discount_amount"]),
			"total": canon(m["total"]), "status": canon(m["status"]),
			"special_instructions": canon(m["special_instructions"]),
			"created_date":         canon(m["created_at"]), "voided_date": canon(m["voided_at"]),
			"addons": canon(m["addons"]),
		}})
	}
	snap["order_items"] = rows

	// bills
	rows = nil
	for _, m := range queryRows(db, `SELECT b.bill_number, COALESCE(o.order_number,'') AS order_number,
		COALESCE(c.name,'') AS customer_name, COALESCE(b.subtotal,0) AS subtotal,
		COALESCE(b.tax_amount,0) AS tax_amount, COALESCE(b.tax_breakdown,'') AS tax_breakdown,
		COALESCE(b.discount_amount,0) AS discount_amount, COALESCE(b.discount_type,'') AS discount_type,
		COALESCE(b.discount_value,0) AS discount_value, COALESCE(b.discount_reason,'') AS discount_reason,
		COALESCE(b.delivery_charge,0) AS delivery_charge, COALESCE(b.packaging_charge,0) AS packaging_charge,
		COALESCE(b.service_charge,0) AS service_charge,
		COALESCE(`+colExprAlias(db, "bills", "charges_breakdown", "b", "''")+`,'') AS charges_breakdown,
		COALESCE(b.round_off,0) AS round_off, COALESCE(b.total,0) AS total,
		COALESCE(b.paid_amount,0) AS paid_amount, COALESCE(b.balance,0) AS balance,
		COALESCE(b.payment_status,'') AS payment_status, COALESCE(b.payment_details,'') AS payment_details,
		COALESCE(b.paid_at,'') AS paid_at, COALESCE(b.created_at,'') AS created_at,
		COALESCE(b.split_group_id,'') AS split_group_id, COALESCE(b.split_label,'') AS split_label
		FROM bills b LEFT JOIN orders o ON o.id=b.order_id LEFT JOIN customers c ON c.id=b.customer_id
		ORDER BY b.bill_number`) {
		splitGroup := canon(m["split_group_id"])
		if splitGroup != "" {
			splitGroup = "<split>"
		}
		rows = append(rows, Row{Key: canon(m["bill_number"]), Fields: map[string]any{
			"order": canon(m["order_number"]), "customer": canon(m["customer_name"]),
			"subtotal": canon(m["subtotal"]), "tax_amount": canon(m["tax_amount"]),
			"tax_breakdown": canonJSON(m["tax_breakdown"]), "discount_amount": canon(m["discount_amount"]),
			"discount_type": canon(m["discount_type"]), "discount_value": canon(m["discount_value"]),
			"discount_reason": canon(m["discount_reason"]), "delivery_charge": canon(m["delivery_charge"]),
			"packaging_charge": canon(m["packaging_charge"]), "service_charge": canon(m["service_charge"]),
			"charges_breakdown": canonJSON(m["charges_breakdown"]), "round_off": canon(m["round_off"]),
			"total": canon(m["total"]), "paid_amount": canon(m["paid_amount"]),
			"balance": canon(m["balance"]), "payment_status": canon(m["payment_status"]),
			"payment_details": canonJSON(m["payment_details"]), "paid_date": canon(m["paid_at"]),
			"created_date": canon(m["created_at"]), "split_group": splitGroup,
			"split_label": canon(m["split_label"]),
		}})
	}
	snap["bills"] = rows

	// refunds
	rows = nil
	billCount := map[string]int{}
	for _, m := range queryRows(db, `SELECT r.bill_id, COALESCE(b.bill_number,'') AS bill_number,
		COALESCE(oi.product_name, '') AS item_product, r.amount_cents, r.method,
		COALESCE(r.reason,'') AS reason, COALESCE(r.approved_by,'') AS approved_by,
		COALESCE(r.created_by,'') AS created_by, COALESCE(r.created_at,'') AS created_at
		FROM refunds r LEFT JOIN bills b ON b.id=r.bill_id LEFT JOIN order_items oi ON oi.id=r.order_item_id
		ORDER BY b.bill_number, r.id`) {
		bn := canon(m["bill_number"])
		billCount[bn]++
		rows = append(rows, Row{Key: fmt.Sprintf("%s#%02d", bn, billCount[bn]), Fields: map[string]any{
			"bill": bn, "item_product": canon(m["item_product"]), "amount_cents": canon(m["amount_cents"]),
			"method": canon(m["method"]), "reason": canon(m["reason"]),
			"approved_by": users[canon(m["approved_by"])], "created_by": users[canon(m["created_by"])],
			"created_date": canon(m["created_at"]),
		}})
	}
	snap["refunds"] = rows

	// loyalty_ledger
	rows = nil
	custCount := map[string]int{}
	for _, m := range queryRows(db, `SELECT COALESCE(c.name,'') AS customer_name, COALESCE(b.bill_number,'') AS bill_number,
		l.type, l.amount, COALESCE(l.description,'') AS description, COALESCE(l.expires_at,'') AS expires_at,
		COALESCE(l.created_at,'') AS created_at
		FROM loyalty_ledger l LEFT JOIN customers c ON c.id=l.customer_id LEFT JOIN bills b ON b.id=l.bill_id
		ORDER BY c.name, l.id`) {
		cn := canon(m["customer_name"])
		custCount[cn]++
		rows = append(rows, Row{Key: fmt.Sprintf("%s#%02d", cn, custCount[cn]), Fields: map[string]any{
			"customer": cn, "bill": canon(m["bill_number"]), "type": canon(m["type"]),
			"amount": canon(m["amount"]), "description": canon(m["description"]),
			"expires_date": canon(m["expires_at"]), "created_date": canon(m["created_at"]),
		}})
	}
	snap["loyalty_ledger"] = rows

	// products, variants, addons, supplies stock
	rows = nil
	for _, m := range queryRows(db, `SELECT name, price, track_inventory, stock_quantity,
		low_stock_threshold, is_active, cb_percent FROM products ORDER BY name`) {
		rows = append(rows, Row{Key: canon(m["name"]), Fields: map[string]any{
			"price": canon(m["price"]), "track_inventory": canon(m["track_inventory"]),
			"stock_quantity": canon(m["stock_quantity"]), "low_stock_threshold": canon(m["low_stock_threshold"]),
			"is_active": canon(m["is_active"]), "cb_percent": canon(m["cb_percent"]),
		}})
	}
	snap["product_stock"] = rows

	rows = nil
	for _, m := range queryRows(db, `SELECT p.name AS product_name, v.name, COALESCE(v.sku,'') AS sku, v.price,
		v.track_inventory, v.stock_quantity, v.is_active
		FROM product_variants v JOIN products p ON p.id=v.product_id ORDER BY p.name, v.name`) {
		rows = append(rows, Row{Key: canon(m["product_name"]) + " / " + canon(m["name"]), Fields: map[string]any{
			"price": canon(m["price"]), "sku": canon(m["sku"]),
			"track_inventory": canon(m["track_inventory"]), "stock_quantity": canon(m["stock_quantity"]),
			"is_active": canon(m["is_active"]),
		}})
	}
	snap["variant_stock"] = rows

	rows = nil
	for _, m := range queryRows(db, `SELECT g.name AS group_name, a.name, a.price,
		`+colExpr(db, "addons", "track_inventory", "''")+` AS track_inventory,
		`+colExpr(db, "addons", "stock_quantity", "''")+` AS stock_quantity, a.is_active
		FROM addons a JOIN addon_groups g ON g.id=a.addon_group_id ORDER BY g.name, a.name`) {
		rows = append(rows, Row{Key: canon(m["group_name"]) + " / " + canon(m["name"]), Fields: map[string]any{
			"price": canon(m["price"]), "track_inventory": canon(m["track_inventory"]),
			"stock_quantity": canon(m["stock_quantity"]), "is_active": canon(m["is_active"]),
		}})
	}
	snap["addon_stock"] = rows

	rows = nil
	for _, m := range queryRows(db, `SELECT name, base_unit, stock_quantity, low_stock_threshold, unit_cost, is_active
		FROM supplies ORDER BY name`) {
		rows = append(rows, Row{Key: canon(m["name"]), Fields: map[string]any{
			"base_unit": canon(m["base_unit"]), "stock_quantity": canon(m["stock_quantity"]),
			"low_stock_threshold": canon(m["low_stock_threshold"]), "unit_cost": canon(m["unit_cost"]),
			"is_active": canon(m["is_active"]),
		}})
	}
	snap["supply_stock"] = rows

	// inventory movements
	rows = nil
	invCount := map[string]int{}
	for _, m := range queryRows(db, `SELECT COALESCE(p.name,'') AS product_name, COALESCE(v.name,'') AS variant_name,
		COALESCE(a.name,'') AS addon_name, im.quantity_delta, im.movement_type,
		COALESCE(im.reference_type,'') AS reference_type, COALESCE(im.reference_id,'') AS reference_id,
		COALESCE(im.reason,'') AS reason, im.stock_after, COALESCE(u.name,'') AS actor_name,
		COALESCE(im.created_at,'') AS created_at
		FROM inventory_movements im
		LEFT JOIN products p ON p.id=im.product_id
		LEFT JOIN product_variants v ON v.id=im.variant_id
		LEFT JOIN addons a ON a.id=im.addon_id
		LEFT JOIN users u ON u.id=im.actor_user_id
		ORDER BY im.id`) {
		label := canon(m["product_name"]) + "/" + canon(m["variant_name"]) + "/" + canon(m["addon_name"])
		refID := numRe.ReplaceAllString(canon(m["reference_id"]), "N")
		invCount[label]++
		rows = append(rows, Row{Key: fmt.Sprintf("%s#%02d", label, invCount[label]), Fields: map[string]any{
			"delta": canon(m["quantity_delta"]), "movement_type": canon(m["movement_type"]),
			"reference_type": canon(m["reference_type"]), "reference_id": refID,
			"reason": canon(m["reason"]), "stock_after": canon(m["stock_after"]),
			"actor": canon(m["actor_name"]), "created_date": canon(m["created_at"]),
		}})
	}
	snap["inventory_movements"] = rows

	// supply movements
	rows = nil
	supCount := map[string]int{}
	for _, m := range queryRows(db, `SELECT COALESCE(s.name,'') AS supply_name, sm.quantity_delta, sm.movement_type,
		sm.unit, sm.stock_after, COALESCE(sm.reason,'') AS reason, COALESCE(sm.reference_type,'') AS reference_type,
		COALESCE(sm.reference_id,'') AS reference_id, COALESCE(u.name,'') AS actor_name,
		COALESCE(sm.created_at,'') AS created_at
		FROM supply_movements sm LEFT JOIN supplies s ON s.id=sm.supply_id LEFT JOIN users u ON u.id=sm.actor_user_id
		ORDER BY sm.id`) {
		label := canon(m["supply_name"]) + "/" + canon(m["movement_type"])
		refID := numRe.ReplaceAllString(canon(m["reference_id"]), "N")
		supCount[label]++
		rows = append(rows, Row{Key: fmt.Sprintf("%s#%02d", label, supCount[label]), Fields: map[string]any{
			"delta": canon(m["quantity_delta"]), "unit": canon(m["unit"]),
			"stock_after": canon(m["stock_after"]), "reason": canon(m["reason"]),
			"reference_type": canon(m["reference_type"]), "reference_id": refID,
			"actor": canon(m["actor_name"]), "created_date": canon(m["created_at"]),
		}})
	}
	snap["supply_movements"] = rows

	// cash session
	rows = nil
	sessCount := 0
	for _, m := range queryRows(db, `SELECT COALESCE(ob.name,'') AS opened_by_name, COALESCE(s.opened_at,'') AS opened_at,
		s.opening_float_cents, COALESCE(s.status,'') AS status, COALESCE(s.closed_at,'') AS closed_at,
		COALESCE(cb.name,'') AS closed_by_name
		FROM cash_sessions s LEFT JOIN users ob ON ob.id=s.opened_by LEFT JOIN users cb ON cb.id=s.closed_by
		ORDER BY s.id`) {
		sessCount++
		rows = append(rows, Row{Key: fmt.Sprintf("session#%02d", sessCount), Fields: map[string]any{
			"opened_by": canon(m["opened_by_name"]), "opened_date": canon(m["opened_at"]),
			"opening_float_cents": canon(m["opening_float_cents"]), "status": canon(m["status"]),
			"closed_date": canon(m["closed_at"]), "closed_by": canon(m["closed_by_name"]),
		}})
	}
	snap["cash_sessions"] = rows

	// cash drawer movements
	rows = nil
	movCount := 0
	for _, m := range queryRows(db, `SELECT m.business_date, m.movement_type, m.amount_cents,
		COALESCE(m.reason,'') AS reason, COALESCE(u.name,'') AS created_by_name,
		COALESCE(m.created_at,'') AS created_at, COALESCE(m.voided_at,'') AS voided_at
		FROM cash_drawer_movements m LEFT JOIN users u ON u.id=m.created_by ORDER BY m.id`) {
		movCount++
		rows = append(rows, Row{Key: fmt.Sprintf("movement#%02d", movCount), Fields: map[string]any{
			"business_date": canon(m["business_date"]), "movement_type": canon(m["movement_type"]),
			"amount_cents": canon(m["amount_cents"]), "reason": canon(m["reason"]),
			"created_by": canon(m["created_by_name"]), "created_date": canon(m["created_at"]),
			"voided_date": canon(m["voided_at"]),
		}})
	}
	snap["cash_movements"] = rows

	// cash closures
	rows = nil
	clCount := 0
	for _, m := range queryRows(db, `SELECT c.scope, c.business_date, c.opening_float_cents, c.expected_cash_cents,
		c.counted_cash_cents, c.variance_cents, c.gross_collected_cents, c.refunded_cents,
		c.net_collected_cents, c.bill_count, c.refund_count, c.payment_methods_json,
		c.tax_components_json, c.pay_in_cents, c.pay_out_cents, c.safe_drop_cents,
		c.cash_movements_json, c.staff_sales_json, c.z_number, COALESCE(u.name,'') AS closed_by_name, COALESCE(c.notes,'') AS notes
		FROM cash_closures c LEFT JOIN users u ON u.id=c.closed_by ORDER BY c.id`) {
		clCount++
		rows = append(rows, Row{Key: fmt.Sprintf("closure#%02d", clCount), Fields: map[string]any{
			"scope": canon(m["scope"]), "business_date": canon(m["business_date"]),
			"opening_float_cents": canon(m["opening_float_cents"]),
			"expected_cash_cents": canon(m["expected_cash_cents"]),
			"counted_cash_cents":  canon(m["counted_cash_cents"]), "variance_cents": canon(m["variance_cents"]),
			"gross_collected_cents": canon(m["gross_collected_cents"]), "refunded_cents": canon(m["refunded_cents"]),
			"net_collected_cents": canon(m["net_collected_cents"]), "bill_count": canon(m["bill_count"]),
			"refund_count": canon(m["refund_count"]), "payment_methods": canonJSON(m["payment_methods_json"]),
			"tax_components": canonJSON(m["tax_components_json"]), "pay_in_cents": canon(m["pay_in_cents"]),
			"pay_out_cents": canon(m["pay_out_cents"]), "safe_drop_cents": canon(m["safe_drop_cents"]),
			"cash_movements": canonJSON(m["cash_movements_json"]), "staff_sales": canonJSON(m["staff_sales_json"]), "z_number": canon(m["z_number"]),
			"closed_by": canon(m["closed_by_name"]), "notes": canon(m["notes"]),
		}})
	}
	snap["cash_closures"] = rows

	// expenses and payments
	rows = nil
	expCount := 0
	for _, m := range queryRows(db, `SELECT category_name, description, COALESCE(payee,'') AS payee,
		COALESCE(notes,'') AS notes, amount_minor, currency_code, incurred_on,
		COALESCE(u.name,'') AS created_by_name, COALESCE(e.created_at,'') AS created_at,
		COALESCE(e.voided_at,'') AS voided_at
		FROM expenses e LEFT JOIN users u ON u.id=e.created_by ORDER BY e.created_at, e.id`) {
		expCount++
		rows = append(rows, Row{Key: fmt.Sprintf("expense#%02d", expCount), Fields: map[string]any{
			"category_name": canon(m["category_name"]), "description": canon(m["description"]),
			"payee": canon(m["payee"]), "notes": canon(m["notes"]), "amount_minor": canon(m["amount_minor"]),
			"currency_code": canon(m["currency_code"]), "incurred_on": canon(m["incurred_on"]),
			"created_by": canon(m["created_by_name"]), "created_date": canon(m["created_at"]),
			"voided_date": canon(m["voided_at"]),
		}})
	}
	snap["expenses"] = rows

	rows = nil
	payCount := 0
	for _, m := range queryRows(db, `SELECT COALESCE(e.description,'') AS expense_description, p.amount_minor,
		p.method, p.business_date, COALESCE(p.reference,'') AS reference, COALESCE(p.reason,'') AS reason,
		COALESCE(p.created_at,'') AS created_at
		FROM expense_payments p LEFT JOIN expenses e ON e.id=p.expense_id ORDER BY p.created_at, p.id`) {
		payCount++
		rows = append(rows, Row{Key: fmt.Sprintf("expense_payment#%02d", payCount), Fields: map[string]any{
			"expense": canon(m["expense_description"]), "amount_minor": canon(m["amount_minor"]),
			"method": canon(m["method"]), "business_date": canon(m["business_date"]),
			"reference": canon(m["reference"]), "reason": canon(m["reason"]),
			"created_date": canon(m["created_at"]),
		}})
	}
	snap["expense_payments"] = rows

	// tables
	rows = nil
	for _, m := range queryRows(db, `SELECT number, status, is_active, COALESCE(floor,'') AS floor,
		COALESCE(section,'') AS section FROM tables ORDER BY number`) {
		rows = append(rows, Row{Key: canon(m["number"]), Fields: map[string]any{
			"status": canon(m["status"]), "is_active": canon(m["is_active"]),
			"floor": canon(m["floor"]), "section": canon(m["section"]),
		}})
	}
	snap["tables"] = rows

	// keep addons/products references used above alive
	_ = products
	_ = addons
	_ = billNum
	_ = orderNum
	return snap
}

func valString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.ReplaceAll(s, "|", "\\|")
	}
	return fmt.Sprint(v)
}

type diffLine struct {
	Section, Record, Field, MVP, FloCafe string
}

func compareSection(name string, a, b []Row, lines *[]diffLine) {
	am := map[string]Row{}
	bm := map[string]Row{}
	var order []string
	seen := map[string]bool{}
	for _, r := range a {
		am[r.Key] = r
		if !seen[r.Key] {
			seen[r.Key] = true
			order = append(order, r.Key)
		}
	}
	for _, r := range b {
		bm[r.Key] = r
		if !seen[r.Key] {
			seen[r.Key] = true
			order = append(order, r.Key)
		}
	}
	sort.Strings(order)
	for _, key := range order {
		ra, oka := am[key]
		rb, okb := bm[key]
		if !oka || !okb {
			av, bv := "<row missing>", "<row missing>"
			if oka {
				av = "present"
			}
			if okb {
				bv = "present"
			}
			*lines = append(*lines, diffLine{name, key, "(row)", av, bv})
			continue
		}
		fields := map[string]bool{}
		for f := range ra.Fields {
			fields[f] = true
		}
		for f := range rb.Fields {
			fields[f] = true
		}
		names := make([]string, 0, len(fields))
		for f := range fields {
			names = append(names, f)
		}
		sort.Strings(names)
		for _, f := range names {
			av, bv := canon(ra.Fields[f]), canon(rb.Fields[f])
			if av != bv {
				*lines = append(*lines, diffLine{name, key, f, av, bv})
			}
		}
	}
}

var timeTokenRe = regexp.MustCompile(`\d{1,2}:\d{2}(:\d{2})?(\s?(?:AM|PM|am|pm))?`)

func latin1Encode(s string) []byte {
	out := make([]byte, 0, len(s))
	for _, r := range s {
		if r <= 0xff {
			out = append(out, byte(r))
		} else {
			out = append(out, '?')
		}
	}
	return out
}

func latin1Decode(b []byte) string {
	runes := make([]rune, len(b))
	for i, c := range b {
		runes[i] = rune(c)
	}
	return string(runes)
}

// normalizeTicketBytes masks only wall-clock times so two runs seconds apart
// can compare their receipt and KOT bytes.
func normalizeTicketBytes(data []byte) []byte {
	text := latin1Decode(data)
	text = timeTokenRe.ReplaceAllString(text, "<T>")
	return latin1Encode(text)
}

func bytesLabel(b64 string) (string, []byte) {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return "invalid base64", nil
	}
	norm := normalizeTicketBytes(data)
	sum := sha256.Sum256(norm)
	return fmt.Sprintf("sha=%s len=%d", hex.EncodeToString(sum[:4]), len(norm)), norm
}

func runDiff(mvpJSON, flowJSON, mvpDB, flowDB, today string) int {
	readSide := func(path string) SideOutput {
		raw, err := os.ReadFile(path)
		fail(err)
		var out SideOutput
		fail(json.Unmarshal(raw, &out))
		return out
	}
	mvpSide := readSide(mvpJSON)
	flowSide := readSide(flowJSON)
	mvpSnap := snapshot(mvpDB)
	flowSnap := snapshot(flowDB)

	var lines []diffLine
	sections := make([]string, 0, len(mvpSnap))
	for s := range mvpSnap {
		sections = append(sections, s)
	}
	sort.Strings(sections)
	for _, s := range sections {
		compareSection(s, mvpSnap[s], flowSnap[s], &lines)
	}

	// Receipt and KOT bytes.
	compareBytes := func(section string, a, b map[string]string) {
		keys := map[string]bool{}
		for k := range a {
			keys[k] = true
		}
		for k := range b {
			keys[k] = true
		}
		names := make([]string, 0, len(keys))
		for k := range keys {
			names = append(names, k)
		}
		sort.Strings(names)
		for _, k := range names {
			av, aok := a[k]
			bv, bok := b[k]
			if !aok || !bok {
				lines = append(lines, diffLine{section, k, "(bytes)", map[bool]string{true: "present", false: "missing"}[aok], map[bool]string{true: "present", false: "missing"}[bok]})
				continue
			}
			al, ad := bytesLabel(av)
			bl, bd := bytesLabel(bv)
			if bytes.Equal(ad, bd) {
				continue
			}
			detail := ""
			if ad != nil && bd != nil {
				n := len(ad)
				if len(bd) < n {
					n = len(bd)
				}
				for i := 0; i < n; i++ {
					if ad[i] != bd[i] {
						detail = fmt.Sprintf(" first diff at byte %d", i)
						break
					}
				}
			}
			lines = append(lines, diffLine{section, k, "bytes", al + detail, bl})
		}
	}
	compareBytes("receipts", mvpSide.Tickets, flowSide.Tickets)
	compareBytes("kots", mvpSide.Kots, flowSide.Kots)

	// Dashboard/report numbers for the day.
	var mvpReports, flowReports map[string]any
	if err := json.Unmarshal(mustJSON(mvpSide.Reports), &mvpReports); err != nil {
		fail(err)
	}
	if err := json.Unmarshal(mustJSON(flowSide.Reports), &flowReports); err != nil {
		fail(err)
	}
	for _, k := range []string{"paidOrders", "billCount", "gross", "refunded", "net", "discounts",
		"ordersCount", "ordersTotal", "tax"} {
		av := canonReport(reportReportsGet(mvpReports, k))
		bv := canonReport(reportReportsGet(flowReports, k))
		if av != bv {
			lines = append(lines, diffLine{"reports", today, k, av, bv})
		}
	}
	avPayments := canonPaymentReports(reportReportsGet(mvpReports, "payments"))
	bvPayments := canonPaymentReports(reportReportsGet(flowReports, "payments"))
	if avPayments != bvPayments {
		lines = append(lines, diffLine{"reports", today, "payments", avPayments, bvPayments})
	}
	avTop := canonTopReports(reportReportsGet(mvpReports, "topProducts"))
	bvTop := canonTopReports(reportReportsGet(flowReports, "topProducts"))
	if avTop != bvTop {
		lines = append(lines, diffLine{"reports", today, "topProducts", avTop, bvTop})
	}

	// Steps one side cannot do.
	for _, m := range mvpSide.Missing {
		lines = append(lines, diffLine{"steps", m, "status", "missing in MVP", "done in FloCafe"})
	}
	for _, m := range flowSide.Missing {
		lines = append(lines, diffLine{"steps", m, "status", "done in MVP", "missing in FloCafe"})
	}

	if len(lines) == 0 {
		fmt.Println("No differences: MVP and FloCafe match.")
		return 0
	}
	fmt.Printf("| # | Section | Record | Field | MVP | FloCafe |\n|---:|---|---|---|---|---|\n")
	for i, l := range lines {
		fmt.Printf("| %d | %s | %s | %s | %s | %s |\n", i+1,
			valString(l.Section), valString(l.Record), valString(l.Field), valString(l.MVP), valString(l.FloCafe))
	}
	fmt.Printf("\n%d difference(s)\n", len(lines))
	return 1
}

func mustJSON(v any) []byte {
	raw, err := json.Marshal(v)
	fail(err)
	return raw
}

func reportReportsGet(m map[string]any, k string) any {
	return m[k]
}

func canonReport(v any) string {
	if v == nil {
		return ""
	}
	if f, ok := v.(float64); ok {
		return strconv.FormatFloat(f, 'f', 4, 64)
	}
	return canonJSON(mustJSON(v))
}

func canonPaymentReports(v any) string {
	list, _ := v.([]any)
	items := make([]string, 0, len(list))
	for _, e := range list {
		m, _ := e.(map[string]any)
		items = append(items, fmt.Sprintf("%s=%.4f", canon(m["method"]), toFloat(m["total"])))
	}
	sort.Strings(items)
	return strings.Join(items, ",")
}

func canonTopReports(v any) string {
	list, _ := v.([]any)
	items := make([]string, 0, len(list))
	for _, e := range list {
		m, _ := e.(map[string]any)
		items = append(items, fmt.Sprintf("%s=%.4f@%.4f", canon(m["productID"]), toFloat(m["quantity"]), toFloat(m["revenue"])))
	}
	sort.Strings(items)
	return strings.Join(items, ",")
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case string:
		f, _ := strconv.ParseFloat(x, 64)
		return f
	}
	return 0
}
