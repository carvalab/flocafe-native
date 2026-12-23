package inventory

import (
	"database/sql"
	"fmt"
	"strings"
)

// All SQL for the inventory package (supplies, movements, CSV batches, product
// stock movements) lives in this file.
var supplySchema = []string{
	`CREATE TABLE IF NOT EXISTS supplies (id TEXT PRIMARY KEY, name TEXT NOT NULL,
		base_unit TEXT NOT NULL CHECK (base_unit IN ('each', 'g', 'kg', 'ml', 'l')),
		stock_quantity REAL NOT NULL DEFAULT 0, low_stock_threshold REAL, unit_cost REAL DEFAULT NULL,
		is_active INTEGER NOT NULL DEFAULT 1, deleted_at TEXT,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
	`CREATE INDEX IF NOT EXISTS idx_supplies_name ON supplies(name COLLATE NOCASE)`,
	`CREATE INDEX IF NOT EXISTS idx_supplies_deleted ON supplies(deleted_at)`,
	`CREATE TABLE IF NOT EXISTS supply_movements (id INTEGER PRIMARY KEY AUTOINCREMENT,
		supply_id TEXT NOT NULL REFERENCES supplies(id), quantity_delta REAL NOT NULL,
		movement_type TEXT NOT NULL CHECK (movement_type IN ('receive', 'count', 'adjustment', 'waste', 'recipe_depletion', 'recipe_restore', 'consumption')),
		unit TEXT NOT NULL CHECK (unit IN ('each', 'g', 'kg', 'ml', 'l')), stock_after REAL NOT NULL,
		reason TEXT, actor_user_id TEXT NOT NULL REFERENCES users(id), reference_type TEXT, reference_id TEXT,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, unit_cost REAL DEFAULT NULL,
		total_cost REAL DEFAULT NULL, unit_cost_after REAL DEFAULT NULL)`,
	`CREATE INDEX IF NOT EXISTS idx_supply_movements_supply_created ON supply_movements(supply_id, created_at, id)`,
	`CREATE INDEX IF NOT EXISTS idx_supply_movements_reference ON supply_movements(reference_type, reference_id)`,
	`CREATE INDEX IF NOT EXISTS idx_supply_movements_created ON supply_movements(created_at, id)`,
	`CREATE TABLE IF NOT EXISTS recipes (id TEXT PRIMARY KEY, product_id TEXT NOT NULL REFERENCES products(id),
		yield_quantity REAL NOT NULL DEFAULT 1 CHECK (yield_quantity > 0), is_active INTEGER NOT NULL DEFAULT 1,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_recipes_product ON recipes(product_id)`,
	`CREATE TABLE IF NOT EXISTS recipe_items (id TEXT PRIMARY KEY,
		recipe_id TEXT NOT NULL REFERENCES recipes(id) ON DELETE CASCADE, supply_id TEXT NOT NULL REFERENCES supplies(id),
		quantity REAL NOT NULL CHECK (quantity > 0), unit TEXT NOT NULL CHECK (unit IN ('each', 'g', 'kg', 'ml', 'l')),
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP)`,
	`CREATE INDEX IF NOT EXISTS idx_recipe_items_recipe ON recipe_items(recipe_id)`,
	`CREATE TABLE IF NOT EXISTS inventory_csv_batches (id TEXT PRIMARY KEY,
		kind TEXT NOT NULL CHECK (kind IN ('supplies', 'recipes')), created_by TEXT NOT NULL,
		created_at TEXT NOT NULL, undone_at TEXT, payload TEXT NOT NULL)`,
	`CREATE TABLE IF NOT EXISTS inventory_movements (id INTEGER PRIMARY KEY AUTOINCREMENT,
		product_id TEXT DEFAULT NULL REFERENCES products(id),
		quantity_delta REAL NOT NULL CHECK (quantity_delta <> 0),
		movement_type TEXT NOT NULL CHECK (movement_type IN ('sale', 'cancel_restore', 'adjustment')),
		reference_type TEXT, reference_id TEXT, reason TEXT, actor_user_id TEXT NOT NULL REFERENCES users(id),
		stock_after REAL NOT NULL, created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		imported_by_user_id TEXT REFERENCES users(id), import_batch_id TEXT, source_actor_user_id TEXT,
		source_reference_type TEXT, source_reference_id TEXT, source_reason TEXT, source_created_at TEXT,
		variant_id TEXT DEFAULT NULL, addon_id TEXT DEFAULT NULL)`,
	`CREATE INDEX IF NOT EXISTS idx_inventory_movements_product_created ON inventory_movements(product_id, created_at, id)`,
	`CREATE INDEX IF NOT EXISTS idx_inventory_movements_reference ON inventory_movements(reference_type, reference_id)`,
	`CREATE INDEX IF NOT EXISTS idx_inventory_movements_created ON inventory_movements(created_at, id)`,
}

// EnsureSchema adds FloCafe's inventory tables to an older DB (v80 has none).
func EnsureSchema(db *sql.DB) error {
	have, err := tableExists(db, "supplies")
	if err != nil {
		return err
	}
	if !have {
		for _, stmt := range supplySchema {
			if _, err := db.Exec(stmt); err != nil {
				return fmt.Errorf("inventory schema: %w", err)
			}
		}
		return nil
	}
	// supplies exists; add the movement cost columns FloCafe later added.
	cols := columnsOf(db, "supply_movements")
	for _, c := range []struct{ name, def string }{
		{"unit_cost", "REAL DEFAULT NULL"},
		{"total_cost", "REAL DEFAULT NULL"},
		{"unit_cost_after", "REAL DEFAULT NULL"},
	} {
		if !cols[c.name] {
			if _, err := db.Exec("ALTER TABLE supply_movements ADD COLUMN " + c.name + " " + c.def); err != nil {
				return err
			}
		}
	}
	scols := columnsOf(db, "supplies")
	if !scols["unit_cost"] {
		if _, err := db.Exec("ALTER TABLE supplies ADD COLUMN unit_cost REAL DEFAULT NULL"); err != nil {
			return err
		}
	}
	for _, stmt := range supplySchema[7:] {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("inventory schema: %w", err)
		}
	}
	return nil
}
func tableExists(db *sql.DB, name string) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

type queryer interface {
	QueryRow(query string, args ...any) *sql.Row
	Query(query string, args ...any) (*sql.Rows, error)
	Exec(query string, args ...any) (sql.Result, error)
}

func columnsOf(q queryer, table string) map[string]bool {
	rows, err := q.Query("PRAGMA table_info(" + table + ")")
	if err != nil {
		return map[string]bool{}
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return out
		}
		out[name] = true
	}
	return out
}
func defaultActorID(q queryer) (string, error) {
	var id string
	err := q.QueryRow(`SELECT id FROM users ORDER BY CASE WHEN role = 'owner' THEN 0 ELSE 1 END, created_at, id LIMIT 1`).Scan(&id)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("No staff user exists for inventory writes")
	}
	return id, err
}

const supplyCols = `id, name, base_unit, stock_quantity, low_stock_threshold, unit_cost, is_active,
	deleted_at, created_at, updated_at`

func getSupplyRow(db *sql.DB, id string) (Supply, error) {
	s, err := scanSupply(db.QueryRow(`SELECT `+supplyCols+` FROM supplies WHERE id = ? AND deleted_at IS NULL`, id))
	if err == sql.ErrNoRows {
		return Supply{}, fmt.Errorf("Supply not found")
	}
	if err != nil {
		return Supply{}, err
	}
	if s.LowStockThreshold != nil && s.StockQuantity <= *s.LowStockThreshold {
		s.IsLowStock = true
	}
	return s, nil
}
func listSupplyRows(db *sql.DB, f SupplyFilter) ([]Supply, error) {
	conds := []string{"deleted_at IS NULL"}
	args := []any{}
	if !f.IncludeInactive {
		conds = append(conds, "is_active = 1")
	}
	if f.Search != "" {
		conds = append(conds, "name LIKE ?")
		args = append(args, "%"+f.Search+"%")
	}
	if f.LowStockOnly {
		conds = append(conds, "low_stock_threshold IS NOT NULL AND stock_quantity <= low_stock_threshold")
	}
	rows, err := db.Query(`SELECT `+supplyCols+` FROM supplies WHERE `+strings.Join(conds, " AND ")+
		` ORDER BY name COLLATE NOCASE`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Supply{}
	for rows.Next() {
		s, err := scanSupply(rows)
		if err != nil {
			return nil, err
		}
		if s.LowStockThreshold != nil && s.StockQuantity <= *s.LowStockThreshold {
			s.IsLowStock = true
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
func insertSupply(q queryer, id, name, baseUnit string, threshold, unitCost *float64, active bool, now string) error {
	_, err := q.Exec(`INSERT INTO supplies (id, name, base_unit, stock_quantity, low_stock_threshold, unit_cost, is_active, created_at, updated_at)
		VALUES (?, ?, ?, 0, ?, ?, ?, ?, ?)`, id, name, baseUnit, nullFloat(threshold), nullFloat(unitCost), boolInt(active), now, now)
	return err
}
func updateSupplyRow(db *sql.DB, id, name string, threshold, unitCost *float64, active bool, now string) error {
	_, err := db.Exec(`UPDATE supplies SET name = ?, low_stock_threshold = ?, unit_cost = ?, is_active = ?, updated_at = ?
		WHERE id = ? AND deleted_at IS NULL`, name, nullFloat(threshold), nullFloat(unitCost), boolInt(active), now, id)
	return err
}
func softDeleteSupplyRow(db *sql.DB, id, now string) error {
	_, err := db.Exec(`UPDATE supplies SET deleted_at = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`, now, now, id)
	return err
}
func supplyRecipeLinked(db *sql.DB, id string) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM recipe_items WHERE supply_id = ? LIMIT 1`, id).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}
func readRawSupply(q queryer, id string) (stock float64, unitCost sql.NullFloat64, baseUnit string, err error) {
	err = q.QueryRow(`SELECT stock_quantity, unit_cost, base_unit FROM supplies WHERE id = ?`, id).
		Scan(&stock, &unitCost, &baseUnit)
	return
}
func updateSupplyStock(q queryer, id string, stock float64, unitCost *float64, now string) error {
	if unitCost == nil {
		_, err := q.Exec(`UPDATE supplies SET stock_quantity = ?, updated_at = ? WHERE id = ?`, stock, now, id)
		return err
	}
	_, err := q.Exec(`UPDATE supplies SET stock_quantity = ?, unit_cost = ?, updated_at = ? WHERE id = ?`, stock, *unitCost, now, id)
	return err
}
func insertSupplyMovement(q queryer, m Movement, now string) (int64, error) {
	res, err := q.Exec(`INSERT INTO supply_movements (supply_id, quantity_delta, movement_type, unit, stock_after,
		unit_cost, total_cost, unit_cost_after, reason, actor_user_id, reference_type, reference_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.SupplyID, m.QuantityDelta, m.MovementType, m.Unit, m.StockAfter,
		nullFloat(m.UnitCost), nullFloat(m.TotalCost), nullFloat(m.UnitCostAfter),
		nullStr(m.Reason), m.ActorUserID, nullStr(m.ReferenceType), nullStr(m.ReferenceID), now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

const movementSelect = `SELECT
	m.id, m.supply_id, s.name, m.quantity_delta, m.movement_type, m.unit, m.stock_after,
	m.unit_cost, m.total_cost, m.unit_cost_after, m.reason, m.actor_user_id, u.name,
	m.reference_type, m.reference_id, m.created_at
	FROM supply_movements m
	LEFT JOIN supplies s ON s.id = m.supply_id
	LEFT JOIN users u ON u.id = m.actor_user_id`

func getMovementRow(db *sql.DB, id int64) (Movement, error) {
	return scanMovement(db.QueryRow(movementSelect+` WHERE m.id = ?`, id))
}
func listMovementRows(db *sql.DB, f MovementFilter) ([]Movement, error) {
	conds := []string{}
	args := []any{}
	if f.SupplyID != "" {
		conds = append(conds, "m.supply_id = ?")
		args = append(args, f.SupplyID)
	}
	if f.Type != "" {
		conds = append(conds, "m.movement_type = ?")
		args = append(args, f.Type)
	}
	if f.Search != "" {
		term := "%" + strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(f.Search) + "%"
		conds = append(conds, "(s.name LIKE ? ESCAPE '!' OR m.reason LIKE ? ESCAPE '!' OR u.name LIKE ? ESCAPE '!')")
		args = append(args, term, term, term)
	}
	if f.BeforeID > 0 {
		var cursor string
		err := db.QueryRow(`SELECT created_at FROM supply_movements WHERE id = ?`, f.BeforeID).Scan(&cursor)
		if err == nil {
			conds = append(conds, "(m.created_at, m.id) < (?, ?)")
			args = append(args, cursor, f.BeforeID)
		}
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	perPage := f.PerPage
	if perPage <= 0 {
		perPage = 50
	}
	if perPage > 500 {
		perPage = 500
	}
	rows, err := db.Query(movementSelect+where+` ORDER BY m.created_at DESC, m.id DESC LIMIT ?`, append(args, perPage+1)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Movement{}
	for rows.Next() {
		m, err := scanMovement(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
func exportSupplyRows(db *sql.DB) ([]Supply, error) {
	rows, err := db.Query(`SELECT name, base_unit, stock_quantity, low_stock_threshold, is_active
		FROM supplies WHERE deleted_at IS NULL ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Supply{}
	for rows.Next() {
		var s Supply
		var thr sql.NullFloat64
		var active int
		if err := rows.Scan(&s.Name, &s.BaseUnit, &s.StockQuantity, &thr, &active); err != nil {
			return nil, err
		}
		s.Active = active != 0
		if thr.Valid {
			v := thr.Float64
			s.LowStockThreshold = &v
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
func existingSupplyNames(db *sql.DB) (map[string]bool, error) {
	rows, err := db.Query(`SELECT name FROM supplies WHERE deleted_at IS NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out[strings.ToLower(strings.TrimSpace(n))] = true
	}
	return out, rows.Err()
}
func insertCSVBatch(db *sql.DB, id, kind, actor, now, payload string) error {
	_, err := db.Exec(`INSERT INTO inventory_csv_batches (id, kind, created_by, created_at, payload) VALUES (?, ?, ?, ?, ?)`,
		id, kind, actor, now, payload)
	return err
}

// --- Product stock (inventory_movements) used by a POS sale ---

func readProductStock(q queryer, id string) (productStock, error) {
	cols := columnsOf(q, "products")
	linkExpr := "NULL"
	factorExpr := "1"
	if cols["inventory_product_id"] {
		linkExpr = "inventory_product_id"
	}
	if cols["inventory_deduction_quantity"] {
		factorExpr = "inventory_deduction_quantity"
	}
	p := productStock{ID: id}
	err := q.QueryRow(`SELECT id, name, COALESCE(track_inventory, 0), COALESCE(stock_quantity, 0), `+
		linkExpr+`, `+factorExpr+` FROM products WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.Track, &p.Stock, &p.LinkProduct, &p.Factor)
	if err == sql.ErrNoRows {
		return productStock{}, fmt.Errorf("Product not found")
	}
	return p, err
}
