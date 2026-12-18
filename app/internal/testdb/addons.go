package testdb

import (
	"database/sql"

	_ "github.com/ncruces/go-sqlite3/driver"
)

// SeedAddonFixture adds one product with variants and add-on groups to the
// scratch DB the TSX tests (go tool nsgo test) run on. The copied FloCafe demo
// DB has no add-ons, so the POS sheet test needs this fixed product.
func SeedAddonFixture(dbFile string) error {
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS product_variants (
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
		inventory_product_id TEXT DEFAULT NULL,
		inventory_deduction_quantity REAL DEFAULT 1,
		recipe_multiplier REAL NOT NULL DEFAULT 1,
		is_active INTEGER DEFAULT 1,
		sort_order INTEGER DEFAULT 0,
		archived_at TEXT DEFAULT NULL,
		created_at TEXT DEFAULT CURRENT_TIMESTAMP,
		updated_at TEXT DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		return err
	}
	now := "2026-01-01 00:00:00"
	if _, err := db.Exec(`INSERT OR IGNORE INTO categories (id, name, slug, sort_order, is_active, created_at, updated_at)
		VALUES ('cat-demo-main', 'Main Course', 'main-course', 1, 1, ?, ?)`, now, now); err != nil {
		return err
	}
	if _, err := db.Exec(`INSERT OR IGNORE INTO products (id, category_id, name, price, sku, sale_unit,
		allow_fractional_quantity, weight_precision, is_active, sort_order, tax_type, tax_rate,
		tax_behavior, created_at, updated_at)
		VALUES ('prod-demo-cappuccino', 'cat-demo-main', 'Cappuccino', 180, 'CAP', 'each', 0, 3, 1, 99,
		'none', 0, 'country_default', ?, ?)`, now, now); err != nil {
		return err
	}
	for _, v := range []struct {
		id, name, sku string
		price         float64
		sort          int
	}{
		{"var-demo-cappuccino-small", "Small", "CAP-S", 150, 1},
		{"var-demo-cappuccino-large", "Large", "CAP-L", 220, 2},
	} {
		if _, err := db.Exec(`INSERT OR IGNORE INTO product_variants (id, product_id, name, sku, price,
			is_active, sort_order, created_at, updated_at)
			VALUES (?, 'prod-demo-cappuccino', ?, ?, ?, 1, ?, ?, ?)`,
			v.id, v.name, v.sku, v.price, v.sort, now, now); err != nil {
			return err
		}
	}
	for _, g := range []struct {
		id, name           string
		required, min, max int
		allowMulti, sort   int
	}{
		{"ag-demo-milk", "Milk", 1, 1, 1, 0, 1},
		{"ag-demo-extras", "Extras", 0, 0, 2, 1, 2},
	} {
		if _, err := db.Exec(`INSERT OR IGNORE INTO addon_groups (id, name, description, is_required,
			min_selection, max_selection, allow_multiple_quantities, is_active, sort_order, created_at, updated_at)
			VALUES (?, ?, NULL, ?, ?, ?, ?, 1, ?, ?, ?)`,
			g.id, g.name, g.required, g.min, g.max, g.allowMulti, g.sort, now, now); err != nil {
			return err
		}
	}
	cols, err := columnSet(db, "addons")
	if err != nil {
		return err
	}
	for _, a := range []struct {
		id, groupID, name string
		price             float64
		sort              int
	}{
		{"addon-demo-oat", "ag-demo-milk", "Oat milk", 30, 1},
		{"addon-demo-almond", "ag-demo-milk", "Almond milk", 35, 2},
		{"addon-demo-shot", "ag-demo-extras", "Extra shot", 40, 1},
		{"addon-demo-whip", "ag-demo-extras", "Whipped cream", 25, 2},
		{"addon-demo-vanilla", "ag-demo-extras", "Vanilla syrup", 15, 3},
	} {
		names := []string{"id", "addon_group_id", "name", "price", "is_active", "sort_order", "created_at", "updated_at"}
		vals := []any{a.id, a.groupID, a.name, a.price, 1, a.sort, now, now}
		if cols["max_quantity"] {
			names = append(names, "max_quantity")
			vals = append(vals, nil)
		}
		if cols["track_inventory"] {
			names = append(names, "track_inventory", "stock_quantity")
			vals = append(vals, 0, 0)
		}
		marks := ""
		for i := range names {
			if i > 0 {
				marks += ", "
			}
			marks += "?"
		}
		if _, err := db.Exec(`INSERT OR IGNORE INTO addons (`+join(names)+`) VALUES (`+marks+`)`, vals...); err != nil {
			return err
		}
	}
	for _, gid := range []string{"ag-demo-milk", "ag-demo-extras"} {
		if _, err := db.Exec(`INSERT OR IGNORE INTO addon_group_product (product_id, addon_group_id)
			VALUES ('prod-demo-cappuccino', ?)`, gid); err != nil {
			return err
		}
	}
	return nil
}

func columnSet(db *sql.DB, table string) (map[string]bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols[name] = true
	}
	return cols, rows.Err()
}

func join(items []string) string {
	out := ""
	for i, s := range items {
		if i > 0 {
			out += ", "
		}
		out += s
	}
	return out
}
