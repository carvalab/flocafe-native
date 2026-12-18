package pos

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"app/catalog"
	"app/flows"
	"app/inventory"
	"app/money"
	"app/receipt"
	"app/store"
)

// OrderItemAddon is one stored add-on row of an order item. FloCafe keeps these
// in order_item_addons (main/db.ts:12800).
type OrderItemAddon struct {
	ID                        string  `json:"id"`
	Name                      string  `json:"name"`
	Price                     float64 `json:"price"`
	Quantity                  int     `json:"quantity"`
	InventoryDeductedQuantity float64 `json:"inventoryDeductedQuantity"`
}

type variantSnapshot struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	SKU   *string `json:"sku"`
}

// variantSnapshotJSON mirrors variantSelectionSnapshot (main/routes/orders.ts:459).
func variantSnapshotJSON(v *catalog.ResolvedVariant) string {
	if v == nil {
		return ""
	}
	var sku *string
	if v.SKU != "" {
		s := v.SKU
		sku = &s
	}
	b, _ := json.Marshal(variantSnapshot{ID: v.ID, Name: v.Name, Price: v.Price, SKU: sku})
	return string(b)
}

func insertOrderItemAddons(tx *sql.Tx, itemID int64, addons []OrderItemAddon, now string) error {
	if len(addons) == 0 {
		return nil
	}
	if !txHasColumn(tx, "order_item_addons", "price") {
		return nil
	}
	hasDeducted := txHasColumn(tx, "order_item_addons", "inventory_deducted_quantity")
	for _, a := range addons {
		if a.Name == "" {
			continue
		}
		qty := a.Quantity
		if qty < 1 {
			qty = 1
		}
		names := []string{"order_item_id", "addon_id", "addon_name", "price", "quantity"}
		vals := []any{itemID, nullString(a.ID), a.Name, a.Price, qty}
		if hasDeducted {
			names = append(names, "inventory_deducted_quantity")
			vals = append(vals, a.InventoryDeductedQuantity)
		}
		names = append(names, "created_at")
		vals = append(vals, now)
		q := `INSERT INTO order_item_addons (` + strings.Join(names, ", ") + `) VALUES (` +
			strings.TrimSuffix(strings.Repeat("?, ", len(names)), ", ") + `)`
		if _, err := tx.Exec(q, vals...); err != nil {
			return fmt.Errorf("insert order item addon: %w", err)
		}
	}
	return nil
}

// insertOrderItemRow writes one FloCafe order_items row with its variant
// columns and order_item_addons rows, then starts the item flow.
func insertOrderItemRow(tx *sql.Tx, itemCols map[string]bool, orderID int64, it OrderItemInput, inventoryTarget string, inventoryVariantID string, inventoryDeducted float64, now string) (int64, error) {
	cols := []string{"order_id", "product_id", "product_name", "product_sku", "unit_price", "quantity"}
	vals := []any{orderID, it.ProductID, it.ProductName, it.ProductSKU, it.UnitPrice, it.Quantity}
	if itemCols["variant_id"] && it.VariantID != "" {
		cols = append(cols, "variant_id")
		vals = append(vals, it.VariantID)
	}
	if itemCols["variant_selection"] && it.VariantSelectionJSON != "" {
		cols = append(cols, "variant_selection")
		vals = append(vals, it.VariantSelectionJSON)
	}
	if itemCols["inventory_deducted_quantity"] {
		cols = append(cols, "inventory_deducted_quantity")
		vals = append(vals, inventoryDeducted)
	}
	if itemCols["inventory_product_id"] {
		cols = append(cols, "inventory_product_id")
		vals = append(vals, sql.NullString{String: inventoryTarget, Valid: inventoryTarget != ""})
	}
	if itemCols["inventory_variant_id"] {
		cols = append(cols, "inventory_variant_id")
		vals = append(vals, sql.NullString{String: inventoryVariantID, Valid: inventoryVariantID != ""})
	}
	cols = append(cols, "subtotal", "tax_amount", "tax_breakdown", "tax_snapshot", "tax_type",
		"discount_amount", "total")
	vals = append(vals, it.Subtotal, it.TaxAmount, it.TaxBreakdownJSON, it.TaxSnapshotJSON, it.TaxType,
		it.DiscountAmount, it.Total)
	if itemCols["special_instructions"] {
		special := sql.NullString{String: it.SpecialInstructions, Valid: it.SpecialInstructions != ""}
		cols = append(cols, "special_instructions")
		vals = append(vals, special)
	}
	cols = append(cols, "created_at", "updated_at")
	vals = append(vals, now, now)
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")
	res, err := tx.Exec("INSERT INTO order_items ("+strings.Join(cols, ", ")+") VALUES ("+marks+")", vals...)
	if err != nil {
		return 0, fmt.Errorf("insert order item: %w", err)
	}
	itemID, _ := res.LastInsertId()
	if err := flows.Init(context.Background(), tx, flows.ItemFlow, itemID); err != nil {
		return 0, fmt.Errorf("init order item: %w", err)
	}
	if err := insertOrderItemAddons(tx, itemID, it.Addons, now); err != nil {
		return 0, err
	}
	return itemID, nil
}

func nullString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func loadMoneyAddons(tx *sql.Tx, itemID int64) []money.ItemAddon {
	if !txHasColumn(tx, "order_item_addons", "price") {
		return nil
	}
	rows, err := tx.Query(`SELECT COALESCE(price,0), COALESCE(quantity,1) FROM order_item_addons
		WHERE order_item_id = ? ORDER BY id`, itemID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []money.ItemAddon
	for rows.Next() {
		var a money.ItemAddon
		if rows.Scan(&a.Price, &a.Quantity) == nil {
			out = append(out, a)
		}
	}
	return out
}

func loadOrderItemAddonSelections(db *sql.DB, itemID int64) []catalog.AddonSelection {
	cols, err := store.ColumnSet(db, "order_item_addons")
	if err != nil || len(cols) == 0 {
		return nil
	}
	rows, err := db.Query(`SELECT COALESCE(addon_id, ''), COALESCE(quantity, 1) FROM order_item_addons
		WHERE order_item_id = ? ORDER BY id`, itemID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []catalog.AddonSelection
	for rows.Next() {
		var id string
		var qty int
		if rows.Scan(&id, &qty) == nil && id != "" {
			q := qty
			out = append(out, catalog.AddonSelection{ID: id, Quantity: &q})
		}
	}
	return out
}

func variantIDFromSelection(raw string) string {
	if raw == "" {
		return ""
	}
	var v struct {
		ID string `json:"id"`
	}
	if json.Unmarshal([]byte(raw), &v) != nil {
		return ""
	}
	return v.ID
}

// loadReceiptItems reads the FloCafe order_items rows with their variant
// snapshot and order_item_addons rows for the bill receipt.
func loadReceiptItems(db *sql.DB, orderID int64) ([]receipt.Item, error) {
	itemCols, err := store.ColumnSet(db, "order_items")
	if err != nil {
		return nil, err
	}
	selExpr := "''"
	if itemCols["variant_selection"] {
		selExpr = "COALESCE(variant_selection, '')"
	}
	rows, err := db.Query(`SELECT id, COALESCE(product_name, ''), COALESCE(quantity, 0), COALESCE(unit_price, 0),
		COALESCE(total, 0), COALESCE(status, 'pending'), `+selExpr+`
		FROM order_items WHERE order_id = ? ORDER BY id`, orderID)
	if err != nil {
		return nil, err
	}
	type rowItem struct {
		id  int64
		it  receipt.Item
		sel string
	}
	var rowsOut []rowItem
	for rows.Next() {
		var r rowItem
		if err := rows.Scan(&r.id, &r.it.ProductName, &r.it.Quantity, &r.it.UnitPrice, &r.it.Total, &r.it.Status, &r.sel); err != nil {
			rows.Close()
			return nil, err
		}
		if strings.TrimSpace(r.sel) != "" && strings.TrimSpace(r.sel) != "null" {
			r.it.VariantSelection = json.RawMessage(r.sel)
		}
		rowsOut = append(rowsOut, r)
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
	var out []receipt.Item
	for _, r := range rowsOut {
		if hasAddons {
			arows, err := db.Query(`SELECT COALESCE(addon_name, ''), COALESCE(price, 0), COALESCE(quantity, 1)
				FROM order_item_addons WHERE order_item_id = ? ORDER BY id`, r.id)
			if err != nil {
				return nil, err
			}
			for arows.Next() {
				var a receipt.Addon
				if err := arows.Scan(&a.Name, &a.Price, &a.Quantity); err != nil {
					arows.Close()
					return nil, err
				}
				r.it.Addons = append(r.it.Addons, a)
			}
			if err := arows.Err(); err != nil {
				arows.Close()
				return nil, err
			}
			arows.Close()
		}
		out = append(out, r.it)
	}
	return out, nil
}

// applyItemStockDeductions moves the variant/product pool, each tracked add-on
// pool and each recipe supply pool for one newly inserted order item
// (main/routes/orders.ts:1309-1343).
func applyItemStockDeductions(tx *sql.Tx, it OrderItemInput, itemID int64, now string) error {
	sale, err := inventory.ResolveSaleForItem(tx, it.ProductID, it.VariantID, float64(it.Quantity))
	if err != nil {
		return err
	}
	if sale.DeductedQuantity > 0 && sale.ProductID != "" {
		if err := inventory.ApplySaleDeductionForItem(tx, sale, itemID, now); err != nil {
			return err
		}
	}
	for _, a := range it.Addons {
		if a.InventoryDeductedQuantity > 0 && a.ID != "" {
			if err := inventory.ApplyAddonSaleDeduction(tx, a.ID, a.Name, a.InventoryDeductedQuantity, itemID, now); err != nil {
				return err
			}
		}
	}
	return inventory.ApplyRecipeSaleDeduction(tx, it.ProductID, it.VariantID, float64(it.Quantity), itemID, now)
}
