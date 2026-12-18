package testdb

import (
	"database/sql"

	_ "github.com/ncruces/go-sqlite3/driver"
)

// pinHash1234 is the bcrypt hash that scripts/copy-db.sh writes for PIN 1234.
const pinHash1234 = "$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC"

// SeedServerUser adds an active server user with PIN 1234 to the scratch DB
// the TSX tests run on. A server role lacks kitchen.status.update by default
// (FloCafe shared/permissions.ts:378), so the waiter screen test needs one.
func SeedServerUser(dbFile string) error {
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`INSERT OR REPLACE INTO users
		(id, name, email, password, role, pin_hash, is_active, created_at, updated_at)
		VALUES ('user-demo-server', 'Demo Server', 'server@demo.local', 'x', 'server', ?, 1,
			datetime('now'), datetime('now'))`, pinHash1234)
	return err
}
