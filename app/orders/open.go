package orders

import (
	"database/sql"
	"encoding/json"
	"strings"

	"app/perm"
	"app/store"
)

// OpenOrderItem is one line of an open order as the waiter app shows it.
type OpenOrderItem struct {
	ID                  int64
	ProductID           string
	ProductName         string
	Quantity            int
	UnitPrice           float64
	Status              string
	SpecialInstructions string
	VariantName         string
	Addons              []string
}

// OpenOrder is an open dine-in order with each item's kitchen status.
type OpenOrder struct {
	ID          int64
	OrderNumber string
	Type        string
	Status      string
	TableID     string
	TableName   string
	CreatedAt   string
	Total       float64
	Items       []OpenOrderItem
}

// ListOpenOrders lists the table's (or every table's) open dine-in orders, newest
// first, with each item's status. It ports FloCafe's GET /api/orders for the
// waiter app: status pending,preparing,ready,served, type dine_in, items
// hydrated (main/routes/orders.ts:741-1050, 376-380 in server-standalone/page.tsx).
func ListOpenOrders(actorID string, tableID string) ([]OpenOrder, error) {
	if _, err := perm.Require(actorID, "orders.read"); err != nil {
		return nil, err
	}
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()

	wheres := []string{"o.status IN ('pending', 'preparing', 'ready', 'served')", "o.type = 'dine_in'"}
	args := []any{}
	if tableID != "" {
		wheres = append(wheres, "o.table_id = ?")
		args = append(args, tableID)
	}
	rows, err := db.Query(`SELECT o.id, COALESCE(o.order_number, ''), COALESCE(o.type, ''),
		COALESCE(o.status, ''), COALESCE(o.table_id, ''), COALESCE(t.number, o.table_name, ''),
		COALESCE(o.created_at, ''), COALESCE(o.total, 0)
		FROM orders o LEFT JOIN tables t ON t.id = o.table_id
		WHERE `+strings.Join(wheres, " AND ")+`
		ORDER BY o.created_at DESC, o.id DESC`, args...)
	if err != nil {
		return nil, err
	}
	out := []OpenOrder{}
	for rows.Next() {
		var o OpenOrder
		if err := rows.Scan(&o.ID, &o.OrderNumber, &o.Type, &o.Status, &o.TableID,
			&o.TableName, &o.CreatedAt, &o.Total); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range out {
		items, err := loadOpenItems(db, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Items = items
	}
	return out, nil
}

func loadOpenItems(db *sql.DB, orderID int64) ([]OpenOrderItem, error) {
	itemCols, err := store.ColumnSet(db, "order_items")
	if err != nil {
		return nil, err
	}
	selExpr := "''"
	if itemCols["variant_selection"] {
		selExpr = "COALESCE(variant_selection, '')"
	}
	noteExpr := "''"
	if itemCols["special_instructions"] {
		noteExpr = "COALESCE(special_instructions, '')"
	}
	rows, err := db.Query(`SELECT id, COALESCE(product_id, ''), COALESCE(product_name, ''),
		COALESCE(quantity, 0), COALESCE(unit_price, 0), COALESCE(status, 'pending'),
		`+noteExpr+`, `+selExpr+`
		FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		return nil, err
	}
	items := []OpenOrderItem{}
	for rows.Next() {
		var it OpenOrderItem
		var sel string
		if err := rows.Scan(&it.ID, &it.ProductID, &it.ProductName, &it.Quantity,
			&it.UnitPrice, &it.Status, &it.SpecialInstructions, &sel); err != nil {
			rows.Close()
			return nil, err
		}
		it.VariantName = variantName(sel)
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	hasAddons := false
	if cols, err := store.ColumnSet(db, "order_item_addons"); err == nil && len(cols) > 0 {
		hasAddons = true
	}
	if hasAddons {
		for i := range items {
			arows, err := db.Query(`SELECT COALESCE(addon_name, ''), COALESCE(quantity, 1)
				FROM order_item_addons WHERE order_item_id = ? ORDER BY id`, items[i].ID)
			if err != nil {
				return nil, err
			}
			for arows.Next() {
				var name string
				var qty int
				if err := arows.Scan(&name, &qty); err != nil {
					arows.Close()
					return nil, err
				}
				if name == "" {
					continue
				}
				if qty > 1 {
					name = name + " x" + itoa(qty)
				}
				items[i].Addons = append(items[i].Addons, name)
			}
			if err := arows.Err(); err != nil {
				arows.Close()
				return nil, err
			}
			arows.Close()
		}
	}
	return items, nil
}

func variantName(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return ""
	}
	var v struct {
		Name string `json:"name"`
	}
	if json.Unmarshal([]byte(raw), &v) != nil {
		return ""
	}
	return v.Name
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
