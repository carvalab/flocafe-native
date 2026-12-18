package catalog

import (
	"database/sql"
	"fmt"
	"strings"

	"app/store"
)

// All SQL for the catalog package lives in this file.

const categoryCols = `id, name, COALESCE(description, ''), COALESCE(sort_order, 0), COALESCE(is_active, 1)`
const productCols = `id, COALESCE(category_id, ''), name, COALESCE(description, ''), price,
	COALESCE(sku, ''), COALESCE(tax_category_id, ''), COALESCE(tax_behavior, 'country_default'),
	COALESCE(is_active, 1), COALESCE(sort_order, 0)`

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func scanCategory(sc interface{ Scan(...any) error }) (Category, error) {
	var c Category
	var active int
	err := sc.Scan(&c.ID, &c.Name, &c.Description, &c.SortOrder, &active)
	c.Active = active != 0
	return c, err
}

func listCategories(db *sql.DB) ([]Category, error) {
	rows, err := db.Query(`SELECT ` + categoryCols + ` FROM categories
		WHERE deleted_at IS NULL ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func getCategory(db *sql.DB, id string) (Category, error) {
	c, err := scanCategory(db.QueryRow(`SELECT `+categoryCols+` FROM categories WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return Category{}, fmt.Errorf("Category not found")
	}
	return c, err
}

func categoryExists(db *sql.DB, id string) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM categories WHERE id = ? AND deleted_at IS NULL`, id).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func categoryNameTaken(db *sql.DB, name, excludeID string) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM categories WHERE lower(name) = lower(?)
		AND deleted_at IS NULL AND id != ? LIMIT 1`, name, excludeID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func categoryProductCount(db *sql.DB, id string) (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM products WHERE category_id = ? AND deleted_at IS NULL`, id).Scan(&n)
	return n, err
}

func categoryChildCount(db *sql.DB, id string) (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM categories WHERE parent_id = ? AND deleted_at IS NULL`, id).Scan(&n)
	return n, err
}

func insertCategory(db *sql.DB, id, name, description string, sortOrder int, active bool, now string) error {
	_, err := db.Exec(`INSERT INTO categories (id, name, slug, description, parent_id, sort_order,
		is_active, created_at, updated_at) VALUES (?, ?, ?, ?, NULL, ?, ?, ?, ?)`,
		id, name, slugFor(name), nullable(description), sortOrder, boolInt(active), now, now)
	return err
}

func updateCategory(db *sql.DB, id, name, description string, sortOrder int, active bool, now string) error {
	_, err := db.Exec(`UPDATE categories SET name = ?, slug = ?, description = ?, sort_order = ?,
		is_active = ?, updated_at = ? WHERE id = ?`,
		name, slugFor(name), nullable(description), sortOrder, boolInt(active), now, id)
	return err
}

func softDeleteCategoryTx(tx *sql.Tx, id, now string) error {
	_, err := tx.Exec(`UPDATE categories SET deleted_at = ?, updated_at = ? WHERE id = ?`, now, now, id)
	return err
}

func reassignCategoryProducts(tx *sql.Tx, fromID, toID, now string) error {
	_, err := tx.Exec(`UPDATE products SET category_id = ?, updated_at = ?
		WHERE category_id = ? AND deleted_at IS NULL`, toID, now, fromID)
	return err
}

func softDeleteCategoryProducts(tx *sql.Tx, categoryID, now string) error {
	_, err := tx.Exec(`UPDATE products SET deleted_at = ?, updated_at = ?
		WHERE category_id = ? AND deleted_at IS NULL`, now, now, categoryID)
	return err
}

// externalCategoryInventoryLinks counts stock links from active items in other
// categories into products of this category (FloCafe main/routes/categories.ts:
// externalCategoryInventoryLinks). Older DBs (v80) lack the link columns.
func externalCategoryInventoryLinks(db *sql.DB, categoryID string) (int, error) {
	productLinks := `SELECT COUNT(*) FROM products dep
		JOIN products target ON target.id = dep.inventory_product_id
		WHERE target.category_id = ? AND target.deleted_at IS NULL AND dep.deleted_at IS NULL
		AND (dep.category_id IS NULL OR dep.category_id != ?)`
	variantLinks := `SELECT COUNT(*) FROM product_variants v
		JOIN products owner ON owner.id = v.product_id
		JOIN products target ON target.id = v.inventory_product_id
		WHERE target.category_id = ? AND target.deleted_at IS NULL AND v.is_active = 1
		AND owner.deleted_at IS NULL
		AND (owner.category_id IS NULL OR owner.category_id != ?)`
	total := 0
	if productColumns(db)["inventory_product_id"] {
		var p int
		if err := db.QueryRow(productLinks, categoryID, categoryID).Scan(&p); err != nil {
			return 0, err
		}
		total += p
	}
	if variantColumns(db)["inventory_product_id"] {
		var v int
		if err := db.QueryRow(variantLinks, categoryID, categoryID).Scan(&v); err != nil {
			return 0, err
		}
		total += v
	}
	return total, nil
}

func productColumns(db *sql.DB) map[string]bool {
	cols, err := store.ColumnSet(db, "products")
	if err != nil {
		return map[string]bool{}
	}
	return cols
}

func slugFor(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}

func listProducts(db *sql.DB) ([]Product, error) {
	rows, err := db.Query(`SELECT ` + productCols + ` FROM products
		WHERE deleted_at IS NULL ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	out := []Product{}
	for rows.Next() {
		p, err := scanProduct(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if err := attachVariants(db, out); err != nil {
		return nil, err
	}
	return out, nil
}

func getProduct(db *sql.DB, id string) (Product, error) {
	p, err := scanProduct(db.QueryRow(`SELECT `+productCols+` FROM products WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return Product{}, fmt.Errorf("Product not found")
	}
	if err != nil {
		return Product{}, err
	}
	list := []Product{p}
	if err := attachVariants(db, list); err != nil {
		return Product{}, err
	}
	return list[0], nil
}

func scanProduct(sc interface{ Scan(...any) error }) (Product, error) {
	var p Product
	var active int
	err := sc.Scan(&p.ID, &p.CategoryID, &p.Name, &p.Description, &p.Price, &p.SKU,
		&p.TaxCategoryID, &p.TaxBehavior, &active, &p.SortOrder)
	p.Active = active != 0
	p.Variants = []Variant{}
	return p, err
}

func productExists(db *sql.DB, id string) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM products WHERE id = ? AND deleted_at IS NULL`, id).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func insertProduct(db *sql.DB, id, categoryID, name, description string, price float64, sku,
	taxCategoryID, taxBehavior string, active bool, sortOrder int, now string) error {
	_, err := db.Exec(`INSERT INTO products (id, category_id, name, description, price, sku,
		sale_unit, allow_fractional_quantity, weight_precision, is_active, sort_order,
		tax_type, tax_rate, tax_category_id, tax_behavior, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 'each', 0, 3, ?, ?, 'none', 0, ?, ?, ?, ?)`,
		id, nullable(categoryID), name, nullable(description), price, nullable(sku),
		boolInt(active), sortOrder, nullable(taxCategoryID), taxBehavior, now, now)
	return err
}

func updateProduct(db *sql.DB, id, categoryID, name, description string, price float64, sku,
	taxCategoryID, taxBehavior string, active bool, sortOrder int, now string) error {
	_, err := db.Exec(`UPDATE products SET category_id = ?, name = ?, description = ?, price = ?,
		sku = ?, is_active = ?, sort_order = ?, tax_type = 'none', tax_rate = 0,
		tax_category_id = ?, tax_behavior = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		nullable(categoryID), name, nullable(description), price, nullable(sku),
		boolInt(active), sortOrder, nullable(taxCategoryID), taxBehavior, now, id)
	return err
}

func softDeleteProduct(db *sql.DB, id, now string) error {
	_, err := db.Exec(`UPDATE products SET deleted_at = ?, updated_at = ? WHERE id = ?`, now, now, id)
	return err
}

func variantColumns(db *sql.DB) map[string]bool {
	cols, err := store.ColumnSet(db, "product_variants")
	if err != nil {
		return map[string]bool{}
	}
	return cols
}

func attachVariants(db *sql.DB, products []Product) error {
	if len(products) == 0 || len(variantColumns(db)) == 0 {
		return nil
	}
	where := "is_active = 1"
	if variantColumns(db)["archived_at"] {
		where += " AND archived_at IS NULL"
	}
	rows, err := db.Query(`SELECT id, product_id, name, COALESCE(sku, ''), price,
		COALESCE(is_active, 1), COALESCE(sort_order, 0) FROM product_variants
		WHERE ` + where + ` ORDER BY product_id, sort_order, name`)
	if err != nil {
		return err
	}
	defer rows.Close()
	byProduct := map[string][]Variant{}
	for rows.Next() {
		var v Variant
		var productID string
		var active int
		if err := rows.Scan(&v.ID, &productID, &v.Name, &v.SKU, &v.Price, &active, &v.SortOrder); err != nil {
			return err
		}
		v.Active = active != 0
		byProduct[productID] = append(byProduct[productID], v)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range products {
		if list, ok := byProduct[products[i].ID]; ok {
			products[i].Variants = list
		}
	}
	return nil
}

// ensureVariantTable adds FloCafe's product_variants table to an older DB (v80 has none).
func ensureVariantTable(db *sql.DB) error {
	if len(variantColumns(db)) > 0 {
		return nil
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS product_variants (
		id TEXT PRIMARY KEY,
		product_id TEXT NOT NULL,
		name TEXT NOT NULL,
		sku TEXT,
		barcode TEXT,
		price REAL NOT NULL,
		online_price REAL DEFAULT NULL,
		cost_price REAL DEFAULT NULL,
		track_inventory INTEGER DEFAULT 0,
		stock_quantity REAL DEFAULT 0,
		low_stock_threshold REAL DEFAULT NULL,
		inventory_product_id TEXT DEFAULT NULL REFERENCES products(id),
		inventory_deduction_quantity REAL DEFAULT 1,
		recipe_multiplier REAL NOT NULL DEFAULT 1 CHECK (recipe_multiplier > 0),
		is_active INTEGER DEFAULT 1,
		sort_order INTEGER DEFAULT 0,
		archived_at TEXT DEFAULT NULL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (product_id) REFERENCES products(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_product_variants_product ON product_variants(product_id);
	CREATE INDEX IF NOT EXISTS idx_product_variants_barcode ON product_variants(barcode);`)
	return err
}

func writeVariants(db *sql.DB, productID string, variants []VariantInput, now string) error {
	cols := variantColumns(db)
	if len(cols) == 0 {
		if len(variants) == 0 {
			return nil
		}
		if err := ensureVariantTable(db); err != nil {
			return err
		}
		cols = variantColumns(db)
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	retained := make([]string, 0, len(variants))
	for i, v := range variants {
		id := v.ID
		if id != "" {
			ok, err := variantBelongs(tx, id, productID)
			if err != nil {
				return err
			}
			if !ok {
				return fmt.Errorf("variants[%d].id does not belong to this product", i)
			}
			q := `UPDATE product_variants SET name = ?, sku = ?, price = ?, is_active = ?, sort_order = ?,
				updated_at = ?`
			args := []any{v.Name, nullable(v.SKU), v.Price, boolInt(v.Active), v.SortOrder, now}
			if cols["archived_at"] {
				q += `, archived_at = NULL`
			}
			q += ` WHERE id = ? AND product_id = ?`
			args = append(args, id, productID)
			if _, err := tx.Exec(q, args...); err != nil {
				return err
			}
		} else {
			id = newID("var-")
			if _, err := tx.Exec(`INSERT INTO product_variants (id, product_id, name, sku, price,
				is_active, sort_order, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				id, productID, v.Name, nullable(v.SKU), v.Price, boolInt(v.Active), v.SortOrder, now, now); err != nil {
				return err
			}
		}
		retained = append(retained, id)
	}
	if len(retained) == 0 {
		if _, err := tx.Exec(`UPDATE product_variants SET is_active = 0, updated_at = ?
			WHERE product_id = ? AND is_active = 1`, now, productID); err != nil {
			return err
		}
	} else {
		marks := strings.TrimSuffix(strings.Repeat("?, ", len(retained)), ", ")
		args := []any{now, productID}
		for _, id := range retained {
			args = append(args, id)
		}
		if _, err := tx.Exec(`UPDATE product_variants SET is_active = 0, updated_at = ?
			WHERE product_id = ? AND is_active = 1 AND id NOT IN (`+marks+`)`, args...); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func variantBelongs(tx *sql.Tx, id, productID string) (bool, error) {
	var one int
	err := tx.QueryRow(`SELECT 1 FROM product_variants WHERE id = ? AND product_id = ?`, id, productID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
