package inventory_test

import (
	"app/internal/testdb"
	"database/sql"
	"testing"

	"app/inventory"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func TestBlockedRoleCannotListSupplies(t *testing.T) {
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO users (id, name, email, password, role, is_active, created_at, updated_at)
		VALUES ('chef-test', 'Test Chef', 'chef@test.local', 'x', 'chef', 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := inventory.ListSuppliesAs("chef-test", inventory.SupplyFilter{}); err == nil {
		t.Fatal("chef must be blocked from inventory")
	}
	owner := "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
	if _, err := inventory.ListSuppliesAs(owner, inventory.SupplyFilter{}); err != nil {
		t.Fatalf("owner inventory call: %v", err)
	}
	if _, err := inventory.ExportSuppliesCSVAs("chef-test"); err == nil {
		t.Fatal("chef must be blocked from supplies CSV")
	}
}
