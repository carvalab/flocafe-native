package catalog

import (
	"database/sql"
	"fmt"
	"math"
	"strconv"
	"strings"

	"app/perm"
	"app/store"
)

// Addon is one selectable add-on inside an add-on group.
type Addon struct {
	ID                       string  `json:"id"`
	GroupID                  string  `json:"addonGroupID"`
	Name                     string  `json:"name"`
	Price                    float64 `json:"price"`
	MaxQuantity              *int    `json:"maxQuantity"`
	Active                   bool    `json:"active"`
	SortOrder                int     `json:"sortOrder"`
	TrackInventory           bool    `json:"trackInventory"`
	StockQuantity            float64 `json:"stockQuantity"`
	TaxCategoryID            string  `json:"taxCategoryID"`
	TaxBehavior              string  `json:"taxBehavior"`
	InheritParentTaxCategory bool    `json:"inheritParentTaxCategory"`
}

// AddonGroup is a group of add-ons with FloCafe's selection rules.
type AddonGroup struct {
	ID                      string  `json:"id"`
	Name                    string  `json:"name"`
	Description             string  `json:"description"`
	Required                bool    `json:"required"`
	MinSelection            int     `json:"minSelection"`
	MaxSelection            *int    `json:"maxSelection"`
	AllowMultipleQuantities bool    `json:"allowMultipleQuantities"`
	SortOrder               int     `json:"sortOrder"`
	Active                  bool    `json:"active"`
	Addons                  []Addon `json:"addons"`
}

// ProductOptions is what the POS sheet needs for one product.
type ProductOptions struct {
	ProductID   string       `json:"productID"`
	Variants    []Variant    `json:"variants"`
	AddonGroups []AddonGroup `json:"addonGroups"`
}

// AddonSelection is one add-on chosen on an order line. A nil Quantity is
// FloCafe's missing quantity, which means 1 (main/routes/orders.ts:639).
type AddonSelection struct {
	ID       string `json:"id"`
	Quantity *int   `json:"quantity"`
}

// ResolvedAddon is an add-on ready to price and store.
type ResolvedAddon struct {
	ID                        string  `json:"id"`
	Name                      string  `json:"name"`
	Price                     float64 `json:"price"`
	Quantity                  int     `json:"quantity"`
	InventoryDeductedQuantity float64 `json:"inventoryDeductedQuantity"`
}

// ResolvedVariant is the catalog variant an order line sells.
type ResolvedVariant struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	SKU   string  `json:"sku"`
	Price float64 `json:"price"`
}

// ResolvedSelection is the validated variant and add-ons of one order line.
type ResolvedSelection struct {
	Variant *ResolvedVariant `json:"variant"`
	Addons  []ResolvedAddon  `json:"addons"`
}

func tableExists(db *sql.DB, name string) bool {
	var found string
	return db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&found) == nil
}

func columnSet(db *sql.DB, table string) map[string]bool {
	cols, err := store.ColumnSet(db, table)
	if err != nil {
		return map[string]bool{}
	}
	return cols
}

func listActiveVariants(db *sql.DB, productID string) ([]Variant, error) {
	out := []Variant{}
	if !tableExists(db, "product_variants") {
		return out, nil
	}
	where := "product_id = ? AND is_active = 1"
	if columnSet(db, "product_variants")["archived_at"] {
		where += " AND archived_at IS NULL"
	}
	rows, err := db.Query(`SELECT id, product_id, name, COALESCE(sku, ''), price,
		COALESCE(is_active, 1), COALESCE(sort_order, 0) FROM product_variants
		WHERE `+where+` ORDER BY sort_order, name`, productID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var v Variant
		var pid string
		var active int
		if err := rows.Scan(&v.ID, &pid, &v.Name, &v.SKU, &v.Price, &active, &v.SortOrder); err != nil {
			return nil, err
		}
		v.Active = active != 0
		out = append(out, v)
	}
	return out, rows.Err()
}

func linkedGroupIDs(db *sql.DB, productID, categoryID string) ([]string, error) {
	seen := map[string]bool{}
	var ids []string
	if !tableExists(db, "addon_group_product") {
		return ids, nil
	}
	rows, err := db.Query(`SELECT addon_group_id FROM addon_group_product WHERE product_id = ?`, productID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if categoryID == "" || !tableExists(db, "category_addon_groups") {
		return ids, nil
	}
	crows, err := db.Query(`SELECT addon_group_id FROM category_addon_groups WHERE category_id = ?`, categoryID)
	if err != nil {
		return nil, err
	}
	defer crows.Close()
	for crows.Next() {
		var id string
		if err := crows.Scan(&id); err != nil {
			return nil, err
		}
		if id != "" && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	return ids, crows.Err()
}

func listGroupAddons(db *sql.DB, groupID string) ([]Addon, error) {
	q := `SELECT id, addon_group_id, name, price, max_quantity,
		COALESCE(is_active, 1), COALESCE(sort_order, 0), track_inventory, stock_quantity,
		COALESCE(tax_category_id, ''), COALESCE(tax_behavior, 'country_default'),
		COALESCE(inherit_parent_tax_category, 1)
		FROM addons WHERE addon_group_id = ? AND is_active = 1 ORDER BY sort_order, name`
	rows, err := db.Query(q, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Addon{}
	for rows.Next() {
		var a Addon
		var maxQty sql.NullInt64
		var active, track, inherit int
		if err := rows.Scan(&a.ID, &a.GroupID, &a.Name, &a.Price, &maxQty, &active, &a.SortOrder,
			&track, &a.StockQuantity, &a.TaxCategoryID, &a.TaxBehavior, &inherit); err != nil {
			return nil, err
		}
		if maxQty.Valid {
			v := int(maxQty.Int64)
			a.MaxQuantity = &v
		}
		a.Active = active != 0
		a.TrackInventory = track != 0
		a.InheritParentTaxCategory = inherit != 0
		out = append(out, a)
	}
	return out, rows.Err()
}

// productAddonGroups reads the active groups linked to a product or its
// category, in FloCafe's order (main/routes/orders.ts:577-590, addon-groups.ts:299-317).
func productAddonGroups(db *sql.DB, productID, categoryID string) ([]AddonGroup, error) {
	out := []AddonGroup{}
	if !tableExists(db, "addon_groups") || !tableExists(db, "addons") {
		return out, nil
	}
	ids, err := linkedGroupIDs(db, productID, categoryID)
	if err != nil || len(ids) == 0 {
		return out, err
	}
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(ids)), ", ")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := db.Query(`SELECT id, name, COALESCE(description, ''), COALESCE(is_required, 0),
		COALESCE(min_selection, 0), max_selection, COALESCE(allow_multiple_quantities, 0),
		COALESCE(sort_order, 0) FROM addon_groups WHERE is_active = 1 AND id IN (`+marks+`)
		ORDER BY sort_order, name`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var g AddonGroup
		var required, multi int
		var maxSel sql.NullInt64
		if err := rows.Scan(&g.ID, &g.Name, &g.Description, &required, &g.MinSelection,
			&maxSel, &multi, &g.SortOrder); err != nil {
			rows.Close()
			return nil, err
		}
		g.Required = required != 0
		g.AllowMultipleQuantities = multi != 0
		if maxSel.Valid {
			v := int(maxSel.Int64)
			g.MaxSelection = &v
		}
		g.Active = true
		out = append(out, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	for i := range out {
		addons, err := listGroupAddons(db, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Addons = addons
	}
	return out, nil
}

// GetProductOptions reads active variants and active add-on groups of a product.
func GetProductOptions(productID string) (ProductOptions, error) {
	db, err := store.Open()
	if err != nil {
		return ProductOptions{}, err
	}
	defer db.Close()
	return getProductOptionsDB(db, productID)
}

func getProductOptionsDB(db *sql.DB, productID string) (ProductOptions, error) {
	var categoryID sql.NullString
	err := db.QueryRow(`SELECT category_id FROM products WHERE id = ?`, productID).Scan(&categoryID)
	if err == sql.ErrNoRows {
		return ProductOptions{}, fmt.Errorf("Product not found")
	}
	if err != nil {
		return ProductOptions{}, err
	}
	variants, err := listActiveVariants(db, productID)
	if err != nil {
		return ProductOptions{}, err
	}
	groups, err := productAddonGroups(db, productID, categoryID.String)
	if err != nil {
		return ProductOptions{}, err
	}
	return ProductOptions{ProductID: productID, Variants: variants, AddonGroups: groups}, nil
}

// GetProductOptionsAs is the TSX entry point for the POS options sheet.
func GetProductOptionsAs(actorID, productID string) (ProductOptions, error) {
	if _, err := perm.Require(actorID, "catalog.view"); err != nil {
		return ProductOptions{}, err
	}
	return GetProductOptions(productID)
}

// resolveVariant mirrors resolveOrderItemVariant (main/services/product-variants.ts:132-170).
func resolveVariant(db *sql.DB, productID, productName, variantID string) (*ResolvedVariant, error) {
	trimmed := strings.TrimSpace(variantID)
	label := productName
	if label == "" {
		label = productID
	}
	if trimmed == "" {
		if !tableExists(db, "product_variants") {
			return nil, nil
		}
		var one int
		err := db.QueryRow(`SELECT 1 FROM product_variants WHERE product_id = ? AND is_active = 1 LIMIT 1`, productID).Scan(&one)
		if err == sql.ErrNoRows {
			return nil, nil
		}
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("A variant must be selected for %s", label)
	}
	if !tableExists(db, "product_variants") {
		return nil, fmt.Errorf("Variant %s was not found", trimmed)
	}
	var v ResolvedVariant
	var pid string
	var active int
	err := db.QueryRow(`SELECT id, product_id, name, COALESCE(sku, ''), price, COALESCE(is_active, 1)
		FROM product_variants WHERE id = ?`, trimmed).Scan(&v.ID, &pid, &v.Name, &v.SKU, &v.Price, &active)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Variant %s was not found", trimmed)
	}
	if err != nil {
		return nil, err
	}
	if pid != productID {
		return nil, fmt.Errorf(`Variant "%s" is not an option for %s`, v.Name, label)
	}
	if active != 1 {
		return nil, fmt.Errorf(`Variant "%s" is not available`, v.Name)
	}
	return &v, nil
}

// ResolveSelection validates a variant and add-ons for one order line exactly
// as FloCafe does (main/services/product-variants.ts:132-170 and
// main/routes/orders.ts:559-757).
func ResolveSelection(db *sql.DB, productID, variantID string, addons []AddonSelection, itemQuantity float64) (ResolvedSelection, error) {
	var productName string
	var categoryID sql.NullString
	err := db.QueryRow(`SELECT COALESCE(name, ''), category_id FROM products WHERE id = ? AND deleted_at IS NULL`, productID).
		Scan(&productName, &categoryID)
	if err == sql.ErrNoRows {
		return ResolvedSelection{}, fmt.Errorf("Product %s not found", productID)
	}
	if err != nil {
		return ResolvedSelection{}, err
	}
	variant, err := resolveVariant(db, productID, productName, variantID)
	if err != nil {
		return ResolvedSelection{}, err
	}
	linked, err := linkedGroupIDs(db, productID, categoryID.String)
	if err != nil {
		return ResolvedSelection{}, err
	}
	linkedSet := map[string]bool{}
	for _, id := range linked {
		linkedSet[id] = true
	}
	type groupSel struct {
		total    int
		hasMulti bool
	}
	groupSelections := map[string]groupSel{}
	addonQuantities := map[string]int{}
	resolved := []ResolvedAddon{}
	for _, sel := range addons {
		if sel.ID == "" {
			return ResolvedSelection{}, fmt.Errorf("Each add-on must reference a valid catalog add-on ID")
		}
		var a ResolvedAddon
		var groupID sql.NullString
		var active, groupActive, track, maxQty sql.NullInt64
		var stock sql.NullFloat64
		q := `SELECT a.id, a.addon_group_id, a.name, a.price, a.is_active, g.is_active,
			a.max_quantity, a.track_inventory, a.stock_quantity
			FROM addons a LEFT JOIN addon_groups g ON g.id = a.addon_group_id WHERE a.id = ?`
		err := db.QueryRow(q, sel.ID).Scan(&a.ID, &groupID, &a.Name, &a.Price, &active, &groupActive, &maxQty, &track, &stock)
		if err == sql.ErrNoRows {
			return ResolvedSelection{}, fmt.Errorf(`Add-on "%s" was not found`, sel.ID)
		}
		if err != nil {
			return ResolvedSelection{}, err
		}
		if active.Int64 != 1 || (groupID.Valid && groupID.String != "" && groupActive.Int64 != 1) {
			return ResolvedSelection{}, fmt.Errorf(`Add-on "%s" is not available`, a.Name)
		}
		if !groupID.Valid || groupID.String == "" || !linkedSet[groupID.String] {
			return ResolvedSelection{}, fmt.Errorf(`Add-on "%s" is not available for this product`, a.Name)
		}
		qty := 1
		if sel.Quantity != nil {
			qty = *sel.Quantity
		}
		if qty <= 0 {
			return ResolvedSelection{}, fmt.Errorf(`Invalid add-on quantity for "%s": must be a positive integer`, a.Name)
		}
		requested := addonQuantities[a.ID] + qty
		if maxQty.Valid && requested > int(maxQty.Int64) {
			return ResolvedSelection{}, fmt.Errorf(`Add-on "%s" exceeds its maximum quantity (%d)`, a.Name, maxQty.Int64)
		}
		requirement := 0.0
		if !math.IsNaN(itemQuantity) && !math.IsInf(itemQuantity, 0) && itemQuantity > 0 {
			requirement = itemQuantity * float64(qty)
		}
		deducted := 0.0
		if track.Int64 == 1 {
			available := stock.Float64
			if requirement-available > 1e-8 {
				return ResolvedSelection{}, fmt.Errorf(`Add-on "%s" is out of stock (requested %s, available %s)`,
					a.Name, formatNumber(requirement), formatNumber(available))
			}
			deducted = requirement
		}
		resolved = append(resolved, ResolvedAddon{ID: a.ID, Name: a.Name, Price: a.Price, Quantity: qty, InventoryDeductedQuantity: deducted})
		addonQuantities[a.ID] = requested
		cur := groupSelections[groupID.String]
		cur.total += qty
		if requested > 1 {
			cur.hasMulti = true
		}
		groupSelections[groupID.String] = cur
	}
	for _, gid := range linked {
		var name string
		var required, multi, minSel int
		var maxSel sql.NullInt64
		err := db.QueryRow(`SELECT name, COALESCE(is_required, 0), COALESCE(min_selection, 0), max_selection,
			COALESCE(allow_multiple_quantities, 0) FROM addon_groups WHERE id = ? AND is_active = 1`, gid).
			Scan(&name, &required, &minSel, &maxSel, &multi)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return ResolvedSelection{}, err
		}
		sel := groupSelections[gid]
		if multi == 0 && sel.hasMulti {
			return ResolvedSelection{}, fmt.Errorf(`Add-on group "%s" does not allow multiple quantities`, name)
		}
		if maxSel.Valid && sel.total > int(maxSel.Int64) {
			return ResolvedSelection{}, fmt.Errorf(`Total add-on quantity for group "%s" exceeds maximum allowed (%d)`, name, maxSel.Int64)
		}
		requiredMin := minSel
		if required != 0 && requiredMin < 1 {
			requiredMin = 1
		}
		if requiredMin > 0 && sel.total < requiredMin {
			return ResolvedSelection{}, fmt.Errorf(`Selection for group "%s" requires at least %d item(s)`, name, requiredMin)
		}
	}
	if resolved == nil {
		resolved = []ResolvedAddon{}
	}
	return ResolvedSelection{Variant: variant, Addons: resolved}, nil
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}
