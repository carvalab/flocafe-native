package cashsessions

import (
	"database/sql"

	"app/store"
)

// EnsureSchema applies FloCafe's cash_sessions, cash_closures and
// cash_drawer_movements DDL (migrations 81, 84, 90, 91) on older DB copies.
func EnsureSchema(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS cash_closures (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			scope TEXT NOT NULL DEFAULT 'day' CHECK (scope IN ('day', 'session')),
			business_date TEXT NOT NULL,
			period_start TEXT NOT NULL,
			period_end TEXT NOT NULL,
			opening_float_cents INTEGER NOT NULL DEFAULT 0,
			expected_cash_cents INTEGER NOT NULL,
			counted_cash_cents INTEGER NOT NULL,
			variance_cents INTEGER NOT NULL,
			gross_collected_cents INTEGER NOT NULL DEFAULT 0,
			refunded_cents INTEGER NOT NULL DEFAULT 0,
			net_collected_cents INTEGER NOT NULL DEFAULT 0,
			bill_count INTEGER NOT NULL DEFAULT 0,
			refund_count INTEGER NOT NULL DEFAULT 0,
			payment_methods_json TEXT NOT NULL DEFAULT '[]',
			staff_sales_json TEXT NOT NULL DEFAULT '[]',
			tax_components_json TEXT NOT NULL DEFAULT '[]',
			pay_in_cents INTEGER NOT NULL DEFAULT 0,
			pay_out_cents INTEGER NOT NULL DEFAULT 0,
			safe_drop_cents INTEGER NOT NULL DEFAULT 0,
			cash_movements_json TEXT NOT NULL DEFAULT '[]',
			z_number INTEGER UNIQUE NOT NULL,
			closed_by TEXT NOT NULL,
			notes TEXT,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			extras_json TEXT NOT NULL DEFAULT '{}'
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS cash_closures_one_day ON cash_closures(business_date) WHERE scope = 'day'`,
		`CREATE TABLE IF NOT EXISTS cash_sessions (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			opened_by TEXT NOT NULL,
			opened_by_name TEXT NOT NULL DEFAULT '',
			opened_at TEXT NOT NULL,
			opening_float_cents INTEGER NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'open',
			closed_at TEXT,
			closed_by TEXT,
			closure_id INTEGER
		)`,
		// v161 has one open shift per staff (cash_sessions_one_open_per_user), not one global shift.
		`DROP INDEX IF EXISTS cash_sessions_one_open`,
		`CREATE UNIQUE INDEX IF NOT EXISTS cash_sessions_one_open_per_user ON cash_sessions(opened_by) WHERE status = 'open'`,
		`CREATE TABLE IF NOT EXISTS cash_drawer_movements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			business_date TEXT NOT NULL,
			movement_type TEXT NOT NULL,
			amount_cents INTEGER NOT NULL DEFAULT 0,
			reason TEXT,
			created_by TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			voided_at TEXT,
			voided_by TEXT,
			void_reason TEXT,
			cash_session_id INTEGER
		)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS cash_drawer_one_opening_float
			ON cash_drawer_movements(business_date) WHERE movement_type = 'opening_float' AND voided_at IS NULL`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return err
		}
	}
	return nil
}

func hasColumn(db *sql.DB, table, column string) bool {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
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

func addColumnIfMissing(db *sql.DB, table, column, definition string) error {
	if hasColumn(db, table, column) {
		return nil
	}
	_, err := db.Exec("ALTER TABLE " + table + " ADD COLUMN " + column + " " + definition)
	return err
}

// EnsureSchemaFull also adds the session ownership columns of FloCafe
// migration 91, add_cash_session_ownership (main/db.ts:9611), on older DBs.
func EnsureSchemaFull(db *sql.DB) error {
	if err := EnsureSchema(db); err != nil {
		return err
	}
	if err := addColumnIfMissing(db, "cash_drawer_movements", "cash_session_id", "INTEGER"); err != nil {
		return err
	}
	if _, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_cash_drawer_movements_session
		ON cash_drawer_movements(cash_session_id)`); err != nil {
		return err
	}
	// ExpectedCash and sessionFinancials read refunds.cash_session_id, so an
	// un-migrated copy fails on Close unless the column exists here too.
	var name string
	if db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'refunds'`).Scan(&name) != nil {
		return nil
	}
	if err := addColumnIfMissing(db, "refunds", "cash_session_id", "INTEGER"); err != nil {
		return err
	}
	_, err := db.Exec(`CREATE INDEX IF NOT EXISTS idx_refunds_session ON refunds(cash_session_id)`)
	return err
}

func tenantTimezone(m map[string]string) string {
	if tz := m["timezone"]; tz != "" {
		return tz
	}
	return "UTC"
}

func settingValue(m map[string]string, key, fallback string) string {
	if v, ok := m[key]; ok && v != "" {
		return v
	}
	return fallback
}

var _ = store.NowDB
