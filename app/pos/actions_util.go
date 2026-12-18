package pos

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"app/auth"
	"app/perm"
	"app/store"

	"github.com/shopspring/decimal"
)

func ensureAuditTable(db *sql.DB) error {
	var name string
	if err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'order_audit_log'`).Scan(&name); err == nil {
		return nil
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS order_audit_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		order_id INTEGER NOT NULL,
		order_item_id INTEGER,
		actor_user_id TEXT NOT NULL,
		action TEXT NOT NULL,
		details_json TEXT,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_order_audit_log_order ON order_audit_log(order_id)`)
	return err
}

func writeOrderAudit(tx *sql.Tx, orderID int64, itemID any, actorID, action string, details map[string]any) error {
	var raw any
	if len(details) > 0 {
		b, err := json.Marshal(details)
		if err != nil {
			return err
		}
		raw = string(b)
	}
	_, err := tx.Exec(`INSERT INTO order_audit_log (order_id, order_item_id, actor_user_id, action, details_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, orderID, itemID, actorID, action, raw, store.NowDB())
	return err
}

func requireManagerPin(approverID, pin, permission string) (string, error) {
	db, err := store.Open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	if strings.TrimSpace(approverID) == "" {
		// FloCafe searches all active owner/manager accounts when no approver is named.
		rows, err := db.Query(`SELECT id, pin_hash FROM users WHERE role IN ('owner','manager') AND pin_hash IS NOT NULL AND is_active = 1`)
		if err != nil {
			return "", err
		}
		defer rows.Close()
		for rows.Next() {
			var id, hash string
			if err := rows.Scan(&id, &hash); err != nil {
				return "", err
			}
			if perm.Allowed(id, permission) && auth.VerifyPin(hash, pin) {
				return id, nil
			}
		}
		return "", errors.New("Invalid manager PIN")
	}
	var hash string
	var active int
	err = db.QueryRow(`SELECT pin_hash, is_active FROM users WHERE id = ? AND pin_hash IS NOT NULL AND role IN ('owner','manager')`, approverID).Scan(&hash, &active)
	if err != nil || active != 1 || !perm.Allowed(approverID, permission) || !auth.VerifyPin(hash, pin) {
		return "", errors.New("Invalid manager PIN")
	}
	return approverID, nil
}

func txHasColumn(tx *sql.Tx, table, column string) bool {
	rows, err := tx.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull, pk int
		var dflt any
		if rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk) == nil && name == column {
			return true
		}
	}
	return false
}

func loadOrderActionItems(tx *sql.Tx, orderID int64) ([]orderActionItem, error) {
	kitchenExpr := "0"
	if txHasColumn(tx, "order_items", "requires_kitchen") {
		kitchenExpr = "COALESCE(requires_kitchen, 0)"
	}
	rows, err := tx.Query(`SELECT id, COALESCE(product_id,''), COALESCE(product_name,''), COALESCE(product_sku,''),
		COALESCE(unit_price,0), COALESCE(quantity,0), COALESCE(subtotal,0), COALESCE(tax_amount,0),
		COALESCE(tax_breakdown,''), COALESCE(tax_snapshot,''), COALESCE(tax_type,''),
		COALESCE(discount_amount,0), COALESCE(total,0), COALESCE(status,''), `+kitchenExpr+`
		FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []orderActionItem
	for rows.Next() {
		var it orderActionItem
		var kitchen int
		if err := rows.Scan(&it.ID, &it.ProductID, &it.ProductName, &it.ProductSKU, &it.UnitPrice,
			&it.Quantity, &it.Subtotal, &it.TaxAmount, &it.TaxBreakdown, &it.TaxSnapshot, &it.TaxType,
			&it.DiscountAmount, &it.Total, &it.Status, &kitchen); err != nil {
			return nil, err
		}
		it.RequiresKitchen = kitchen != 0
		out = append(out, it)
	}
	return out, rows.Err()
}

func loadOrderForAction(tx *sql.Tx, orderID int64) (map[string]any, error) {
	row := tx.QueryRow(`SELECT id, COALESCE(type,''), COALESCE(status,''), COALESCE(subtotal,0),
		COALESCE(discount_amount,0), COALESCE(discount_type,''), COALESCE(discount_value,0),
		COALESCE(discount_reason,'') FROM orders WHERE id = ?`, orderID)
	var id int64
	var typ, status, dtype, dreason string
	var subtotal, damt, dval float64
	if err := row.Scan(&id, &typ, &status, &subtotal, &damt, &dtype, &dval, &dreason); err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("Order not found")
		}
		return nil, err
	}
	return map[string]any{
		"id": id, "type": typ, "status": status, "subtotal": subtotal,
		"discount_amount": damt, "discount_type": dtype, "discount_value": dval, "discount_reason": dreason,
	}, nil
}

func hasSettledBill(tx *sql.Tx, orderID int64, forDiscount bool) (string, error) {
	var status string
	err := tx.QueryRow(`SELECT COALESCE(payment_status,'unpaid') FROM bills WHERE order_id = ? AND payment_status IN ('paid','refunded','partially_refunded') LIMIT 1`, orderID).Scan(&status)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return status, nil
}

func hasSplitBill(tx *sql.Tx, orderID int64) (bool, error) {
	var one int
	err := tx.QueryRow(`SELECT 1 FROM bills WHERE order_id = ? AND split_group_id IS NOT NULL LIMIT 1`, orderID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func ensureOrderUnpaidForItemChange(tx *sql.Tx, orderID int64) error {
	var paid int
	err := tx.QueryRow(`SELECT 1 FROM bills WHERE order_id = ?
		AND NOT (COALESCE(payment_status,'') = 'paid' AND COALESCE(paid_amount,0) = 0)
		AND (COALESCE(payment_status,'unpaid') <> 'unpaid'
			OR COALESCE(paid_amount,0) > 0
			OR (payment_details IS NOT NULL AND TRIM(payment_details) NOT IN ('', '[]', '{}', 'null')))
		LIMIT 1`, orderID).Scan(&paid)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	return errors.New("Cannot cancel items on a paid or partially paid order")
}

// recomputeOrder recalculates the order from its active items with FloCafe's
// money engine and syncs the unpaid bill.

func loadOrderStatus(tx *sql.Tx, orderID int64) (string, error) {
	var st string
	err := tx.QueryRow(`SELECT COALESCE(status,'') FROM orders WHERE id = ?`, orderID).Scan(&st)
	return st, err
}

func roundMoney(v float64, decimals int) float64 {
	p := math.Pow(10, float64(decimals))
	return math.Round(v*p) / p
}

func parseFloatSetting(v string, fallback float64) float64 {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return fallback
	}
	return f
}

func invertTaxBreakdown(raw string) string {
	if raw == "" {
		return ""
	}
	var arr []map[string]any
	if json.Unmarshal([]byte(raw), &arr) != nil {
		return "[]"
	}
	for _, c := range arr {
		if v, ok := c["amount"]; ok {
			switch x := v.(type) {
			case float64:
				c["amount"] = neg(x)
			case json.Number:
				if f, err := x.Float64(); err == nil {
					c["amount"] = neg(f)
				}
			}
		}
	}
	b, _ := json.Marshal(arr)
	return string(b)
}

func invertTaxSnapshot(raw string) string {
	if raw == "" || raw == "null" {
		return "null"
	}
	var snap map[string]any
	if json.Unmarshal([]byte(raw), &snap) != nil {
		return "null"
	}
	neg := func(v any) any {
		switch x := v.(type) {
		case string:
			if d, err := taxDecimalNeg(x); err == nil {
				return d
			}
		case float64:
			return -x
		}
		return v
	}
	lines, _ := snap["lines"].([]any)
	for _, l := range lines {
		line, ok := l.(map[string]any)
		if !ok {
			continue
		}
		line["lineId"] = fmt.Sprint(line["lineId"]) + ":void-adjustment"
		line["grossAmount"] = neg(line["grossAmount"])
		line["taxableBase"] = neg(line["taxableBase"])
		line["taxAmount"] = neg(line["taxAmount"])
		if comps, ok := line["components"].([]any); ok {
			for _, c := range comps {
				comp, ok := c.(map[string]any)
				if !ok {
					continue
				}
				comp["amount"] = neg(comp["amount"])
				comp["roundingRemainder"] = neg(comp["roundingRemainder"])
			}
		}
	}
	b, _ := json.Marshal(snap)
	return string(b)
}

func neg(v float64) float64 {
	if v == 0 {
		return 0
	}
	return -v
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int64:
		return float64(x)
	case int:
		return float64(x)
	}
	return 0
}

// RemoveOrderItem cancels a pending item or voids an in-progress item with a
// manager PIN, like PATCH /api/orders/:orderId/items/:itemId/cancel in FloCafe.

func taxDecimalNeg(raw string) (string, error) {
	d, err := decimal.NewFromString(raw)
	if err != nil {
		return "", err
	}
	return d.Neg().String(), nil
}
