// Command day-diff-write runs one business day through the MVP Go functions
// and writes a side JSON with receipts, KOT bytes and report numbers.
// It also seeds the shared starting configuration and prints the DB diff.
// Used by scripts/day-diff.sh.
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"app/settings"
	"app/store"

	_ "github.com/ncruces/go-sqlite3/driver"
)

const (
	ownerID   = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
	table1ID  = "tbl-1c27b5d3"
	table2ID  = "tbl-2"
	customer1 = "cust-demo-1"
	prodBC    = "prod-demo-butter-chicken" // Butter Chicken, 320, has Large variant and Extra Cheese addon
	prodPT    = "prod-demo-paneer-tikka"   // Paneer Tikka, 250, tax override Reduced
	prodCola  = "prod-demo-cola"           // Cola, 60
	varLarge  = "var-bc-large"
	addonChs  = "ad-cheese"
)

func check(err error, label string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "day-diff-write: %s: %v\n", label, err)
		os.Exit(1)
	}
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "day-diff-write:", err)
		os.Exit(1)
	}
}

func mustExec(db *sql.DB, q string, args ...any) {
	_, err := db.Exec(q, args...)
	fail(err)
}

func hasCol(db *sql.DB, table, col string) bool {
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return false
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk) == nil && name == col {
			return true
		}
	}
	return false
}

func hasTable(db *sql.DB, name string) bool {
	var n int
	return db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?`, name).Scan(&n) == nil && n > 0
}

// seedConfig prepares the copied starting DB once, before it is split into the
// two app copies. Both apps then start from identical configuration and data.
func seedConfig() {
	db, err := store.Open()
	fail(err)
	defer db.Close()
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	// Manual tax pack: Standard 10%, Reduced 5%, product override on Paneer Tikka.
	cfg := settings.TaxConfig{
		Mode:      "manual",
		Inclusive: false,
		Groups: []settings.TaxGroup{
			{ID: "g1", Label: "Standard", Components: []settings.TaxComponent{{Label: "GST", Type: "percent", Value: "10"}}},
			{ID: "g2", Label: "Reduced", Components: []settings.TaxComponent{{Label: "GST", Type: "percent", Value: "5"}}},
		},
		Defaults: settings.TaxDefaults{Product: "g1", Packaging: "g1", Delivery: "g1", ServiceCharge: "g1"},
		Overrides: []settings.TaxOverride{
			{EntityType: "product", EntityID: prodPT, CategoryID: "reduced"},
		},
	}
	_, err = settings.SaveTaxConfig(cfg, ownerID)
	fail(err)

	charge := `[{"id":"service_charge","name":"Service Charge","type":"percentage","value":10,"calculation_basis":"net","order_types":["dine_in"],"is_optional":false,"is_default_active":true,"is_active":true}]`
	kv := map[string]string{
		"taxes_enabled":              "true",
		"loyalty_enabled":            "true",
		"global_cashback_percent":    "10",
		"split_checks_enabled":       "true",
		"discount_max_percentage":    "100",
		"discount_mode":              "both",
		"discount_requires_approval": "false",
		"custom_charges":             charge,
		"country":                    "IN",
		"currency":                   "INR",
		"currency_symbol":            "₹",
		"timezone":                   "Asia/Kolkata",
	}
	for k, v := range kv {
		mustExec(db, `INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, k, v, now)
	}
	mustExec(db, `UPDATE products SET cb_percent = NULL WHERE cb_percent = 0`)
	mustExec(db, `INSERT OR REPLACE INTO printers (id, name, connection_type, ip_address, port, is_default, cash_drawer_pulse_enabled, paper_width, created_at, updated_at)
		VALUES ('printer-day-diff', 'Xprinter XP-V320M', 'network', '', 9100, 1, 0, 'cols-48', ?, ?)`, now, now)
	mustExec(db, `INSERT OR IGNORE INTO payment_methods (id, name, is_active, sort_order, created_at, updated_at)
		VALUES (1, 'UPI', 1, 10, ?, ?)`, now, now)
	mustExec(db, `INSERT OR REPLACE INTO tables (id, number, capacity, status, floor, section, is_active, created_at, updated_at)
		VALUES (?, '2', 4, 'available', '', '', 1, ?, ?)`, table2ID, now, now)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: day-diff-write <seed-config|run <out.json>|diff <mvp.json> <flow.json> <mvp.db> <flow.db> <today>>")
		os.Exit(2)
	}
	switch os.Args[1] {
	case "seed-config":
		seedConfig()
	case "run":
		if len(os.Args) < 3 {
			fail(fmt.Errorf("usage: day-diff-write run <out.json>"))
		}
		runMVP(os.Args[2], os.Getenv("DAY_DIFF_TODAY"))
	case "diff":
		if len(os.Args) < 7 {
			fail(fmt.Errorf("usage: day-diff-write diff <mvp.json> <flow.json> <mvp.db> <flow.db> <today>"))
		}
		code := runDiff(os.Args[2], os.Args[3], os.Args[4], os.Args[5], os.Args[6])
		os.Exit(code)
	default:
		fail(fmt.Errorf("unknown command %q", os.Args[1]))
	}
}

func writeJSON(path string, v any) {
	raw, err := json.MarshalIndent(v, "", "  ")
	fail(err)
	fail(os.WriteFile(path, append(raw, '\n'), 0o644))
}
