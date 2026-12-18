package inventory

import (
	"database/sql"
	"fmt"
	"math"
	"strconv"
)

// SaleDeduction is the stock pool one sold order line consumes, like FloCafe's
// InventoryDeduction (main/services/inventory.ts:97-127).
type SaleDeduction struct {
	ProductID        string
	VariantID        string
	DeductedQuantity float64
}

func tableExistsQ(q queryer, name string) bool {
	var one int
	return q.QueryRow(`SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&one) == nil
}

// ResolveSaleForItem resolves the pool a sold item consumes: a variant decides
// first (recipe link, then its own stock pool), otherwise the product rules
// apply (main/services/inventory.ts:97-149).
func ResolveSaleForItem(tx *sql.Tx, productID, variantID string, quantity float64) (SaleDeduction, error) {
	if variantID != "" && tableExistsQ(tx, "product_variants") {
		cols := columnsOf(tx, "product_variants")
		linkExpr, factorExpr, trackExpr := "NULL", "1", "0"
		if cols["inventory_product_id"] {
			linkExpr = "inventory_product_id"
		}
		if cols["inventory_deduction_quantity"] {
			factorExpr = "inventory_deduction_quantity"
		}
		if cols["track_inventory"] {
			trackExpr = "track_inventory"
		}
		var link sql.NullString
		var factor sql.NullFloat64
		var track int
		err := tx.QueryRow(`SELECT `+linkExpr+`, `+factorExpr+`, COALESCE(`+trackExpr+`, 0)
			FROM product_variants WHERE id = ? AND product_id = ?`, variantID, productID).Scan(&link, &factor, &track)
		if err != nil && err != sql.ErrNoRows {
			return SaleDeduction{}, err
		}
		if err == nil {
			if link.Valid && link.String != "" {
				f := 1.0
				if factor.Valid {
					f = factor.Float64
				}
				if f <= 0 || math.IsNaN(f) || math.IsInf(f, 0) {
					return SaleDeduction{}, nil
				}
				deducted := roundQty(quantity * f)
				if deducted <= 0 {
					return SaleDeduction{}, nil
				}
				return SaleDeduction{ProductID: link.String, DeductedQuantity: deducted}, nil
			}
			if track == 1 {
				if quantity <= 0 || math.IsNaN(quantity) || math.IsInf(quantity, 0) {
					return SaleDeduction{}, nil
				}
				deducted := roundQty(quantity)
				if deducted <= 0 {
					return SaleDeduction{}, nil
				}
				return SaleDeduction{ProductID: productID, VariantID: variantID, DeductedQuantity: deducted}, nil
			}
		}
	}
	target, deducted, err := resolveProductSale(tx, productID, quantity)
	if err != nil {
		return SaleDeduction{}, err
	}
	return SaleDeduction{ProductID: target, DeductedQuantity: deducted}, nil
}

func resolveProductSale(tx *sql.Tx, productID string, quantity float64) (string, float64, error) {
	product, err := readProductStock(tx, productID)
	if err != nil {
		return "", 0, err
	}
	if product.LinkProduct.Valid && product.LinkProduct.String != "" {
		factor := 1.0
		if product.Factor.Valid {
			factor = product.Factor.Float64
		}
		if factor <= 0 || math.IsNaN(factor) || math.IsInf(factor, 0) {
			return "", 0, nil
		}
		deducted := roundQty(quantity * factor)
		if deducted <= 0 {
			return "", 0, nil
		}
		return product.LinkProduct.String, deducted, nil
	}
	if product.Track == 1 {
		deducted := roundQty(quantity)
		if deducted <= 0 {
			return "", 0, nil
		}
		return product.ID, deducted, nil
	}
	return "", 0, nil
}

// ApplySaleDeductionForItem moves the pool one sold order line consumed and
// writes its sale ledger row (main/routes/orders.ts:1309-1325).
func ApplySaleDeductionForItem(tx *sql.Tx, d SaleDeduction, itemID int64, now string) error {
	if d.DeductedQuantity <= 0 || d.ProductID == "" {
		return nil
	}
	actor, err := defaultActorID(tx)
	if err != nil {
		return err
	}
	return adjustPoolDelta(tx, d.ProductID, d.VariantID, "", -d.DeductedQuantity,
		"sale", "order_item", strconv.FormatInt(itemID, 10), "", actor, now)
}

// ApplyAddonSaleDeduction moves one tracked add-on pool for a sold item
// (main/routes/orders.ts:499-542, 1329-1337).
func ApplyAddonSaleDeduction(tx *sql.Tx, addonID, addonName string, quantity float64, itemID int64, now string) error {
	if quantity <= 0 || addonID == "" {
		return nil
	}
	if !columnsOf(tx, "addons")["track_inventory"] {
		return nil
	}
	actor, err := defaultActorID(tx)
	if err != nil {
		return err
	}
	err = adjustPoolDelta(tx, "", "", addonID, -quantity, "sale", "order_item",
		strconv.FormatInt(itemID, 10), "", actor, now)
	if err == nil {
		return nil
	}
	// Another line may have exhausted the pool after this line passed its
	// pre-check; name the add-on as FloCafe does (main/routes/orders.ts:530-539).
	var available float64
	if qerr := tx.QueryRow(`SELECT COALESCE(stock_quantity, 0) FROM addons WHERE id = ?`, addonID).Scan(&available); qerr != nil {
		return err
	}
	return fmt.Errorf(`Add-on "%s" is out of stock (requested %s, available %s)`,
		addonName, formatQty(quantity), formatQty(available))
}

// RestoreItemStock returns the stock an order item's snapshot consumed on
// cancel: the product/variant pool and every add-on pool recorded on
// order_item_addons (main/routes/orders.ts:1431-1456) and the recipe snapshot
// (main/routes/orders.ts:1450-1456). Void restores nothing
// (main/routes/orders.ts:6623-6640) and a refund restores add-on pools only
// (main/services/refund.ts:712-735).
func RestoreItemStock(tx *sql.Tx, itemID int64, timestamp, reason, actorID, now string) error {
	itemCols := columnsOf(tx, "order_items")
	deductedExpr := "0"
	if itemCols["inventory_deducted_quantity"] {
		deductedExpr = "COALESCE(inventory_deducted_quantity, 0)"
	}
	productExpr := "product_id"
	if itemCols["inventory_product_id"] {
		productExpr = "COALESCE(NULLIF(inventory_product_id, ''), product_id)"
	}
	variantExpr := "''"
	if itemCols["inventory_variant_id"] {
		variantExpr = "COALESCE(inventory_variant_id, '')"
	}
	var productID, variantID string
	var deducted float64
	err := tx.QueryRow(`SELECT `+productExpr+`, `+variantExpr+`, `+deductedExpr+`
		FROM order_items WHERE id = ?`, itemID).Scan(&productID, &variantID, &deducted)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	if reason == "" {
		reason = "Item cancelled"
	}
	if actorID == "" {
		actorID, err = defaultActorID(tx)
		if err != nil {
			return err
		}
	}
	refID := fmt.Sprintf("%d:%s", itemID, timestamp)
	if deducted > 0 && productID != "" {
		if err := adjustPoolDelta(tx, productID, variantID, "", deducted,
			"cancel_restore", "order_item", refID, reason, actorID, now); err != nil {
			return err
		}
	}
	if err := restoreAddonPools(tx, itemID, refID, reason, actorID, now); err != nil {
		return err
	}
	return RestoreRecipeStock(tx, itemID, timestamp, actorID, now)
}

// RestoreAddonStock returns only the add-on pools an order item consumed, as
// a refund does (main/services/refund.ts:712-735).
func RestoreAddonStock(tx *sql.Tx, itemID int64, timestamp, reason, actorID, now string) error {
	if reason == "" {
		reason = "Item refunded"
	}
	if actorID == "" {
		var err error
		if actorID, err = defaultActorID(tx); err != nil {
			return err
		}
	}
	return restoreAddonPools(tx, itemID, fmt.Sprintf("%d:%s", itemID, timestamp), reason, actorID, now)
}

func restoreAddonPools(tx *sql.Tx, itemID int64, refID, reason, actorID, now string) error {
	addonCols := columnsOf(tx, "order_item_addons")
	if !addonCols["inventory_deducted_quantity"] {
		return nil
	}
	rows, err := tx.Query(`SELECT COALESCE(addon_id, ''), COALESCE(addon_name, ''),
		COALESCE(inventory_deducted_quantity, 0) FROM order_item_addons
		WHERE order_item_id = ? AND inventory_deducted_quantity > 0 ORDER BY id`, itemID)
	if err != nil {
		return err
	}
	type addonRow struct {
		id, name string
		qty      float64
	}
	var addons []addonRow
	for rows.Next() {
		var a addonRow
		if err := rows.Scan(&a.id, &a.name, &a.qty); err != nil {
			rows.Close()
			return err
		}
		addons = append(addons, a)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, a := range addons {
		if a.qty <= 0 || a.id == "" {
			continue
		}
		var exists int
		if tx.QueryRow(`SELECT 1 FROM addons WHERE id = ?`, a.id).Scan(&exists) != nil {
			continue
		}
		if err := adjustPoolDelta(tx, "", "", a.id, a.qty,
			"cancel_restore", "order_item", refID, reason, actorID, now); err != nil {
			return err
		}
	}
	return nil
}

// adjustPoolDelta is the single stock-pool writer, mirroring FloCafe's
// adjustProductStock (main/services/inventory.ts:248-380): it moves one
// product, variant or add-on pool and appends its inventory_movements row.
func adjustPoolDelta(tx *sql.Tx, productID, variantID, addonID string, delta float64,
	movementType, refType, refID, reason, actorID, now string) error {
	var stockTable, stockKey, itemName, label string
	var idArgs []any
	var movementProduct any
	var movementVariant any
	var movementAddon any
	switch {
	case addonID != "":
		stockTable, stockKey, label = "addons", "id = ?", "Add-on"
		idArgs = []any{addonID}
		movementAddon = addonID
	case variantID != "":
		stockTable, stockKey, label = "product_variants", "id = ? AND product_id = ?", "Variant"
		idArgs = []any{variantID, productID}
		movementProduct = productID
		movementVariant = variantID
	default:
		stockTable, stockKey, label = "products", "id = ?", "Product"
		idArgs = []any{productID}
		movementProduct = productID
	}
	var stock float64
	var name string
	var err error
	if variantID != "" {
		var productName sql.NullString
		err = tx.QueryRow(`SELECT v.stock_quantity, v.name, p.name FROM product_variants v
			LEFT JOIN products p ON p.id = v.product_id
			WHERE v.id = ? AND v.product_id = ?`, variantID, productID).Scan(&stock, &name, &productName)
		if err == nil {
			if productName.Valid && productName.String != "" {
				itemName = fmt.Sprintf("%q (%s)", productName.String, name)
			} else {
				itemName = fmt.Sprintf(`variant %q`, name)
			}
		}
	} else {
		err = tx.QueryRow(`SELECT stock_quantity, name FROM `+stockTable+` WHERE `+stockKey, idArgs...).Scan(&stock, &name)
		if err == nil {
			if addonID != "" {
				itemName = fmt.Sprintf(`add-on %q`, name)
			} else {
				itemName = fmt.Sprintf("%q", name)
			}
		}
	}
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("%s not found", label)
		}
		return err
	}
	after := roundQty(stock + delta)
	if after == stock {
		return fmt.Errorf("quantity_delta is too small to change stock")
	}
	if after < -1e-8 {
		return fmt.Errorf("Insufficient stock for %s", itemName)
	}
	if after < 0 {
		after = 0
	}
	q := `UPDATE ` + stockTable + ` SET stock_quantity = ?, updated_at = ? WHERE ` + stockKey
	args := []any{after, now}
	args = append(args, idArgs...)
	if _, err := tx.Exec(q, args...); err != nil {
		return err
	}
	effective := roundQty(after - stock)
	if effective == 0 {
		return nil
	}
	_, err = tx.Exec(`INSERT INTO inventory_movements (product_id, variant_id, addon_id,
		quantity_delta, movement_type, reference_type, reference_id, reason, actor_user_id,
		stock_after, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		movementProduct, movementVariant, movementAddon, effective, movementType,
		nullStr(refType), nullStr(refID), nullStr(reason), actorID, after, now)
	return err
}

func formatQty(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}
