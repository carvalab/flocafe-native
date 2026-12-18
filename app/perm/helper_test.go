package perm_test

import (
	"database/sql"
	"testing"

	_ "github.com/ncruces/go-sqlite3/driver"
)

func insertCashier(t *testing.T, dbFile string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO users (id, name, email, password, role, is_active, created_at, updated_at)
		VALUES ('cashier-test', 'Test Cashier', 'cashier-test@example.com', 'x', 'cashier', 1, datetime('now'), datetime('now'))`)
	if err != nil {
		t.Fatal(err)
	}
}

func insertStaff(t *testing.T, dbFile, id, role string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO users (id, name, email, password, role, is_active, created_at, updated_at)
		VALUES (?, ?, ?, 'x', ?, 1, datetime('now'), datetime('now'))`, id, "Test "+role, id+"@example.com", role)
	if err != nil {
		t.Fatal(err)
	}
}
