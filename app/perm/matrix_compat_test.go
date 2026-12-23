package perm_test

import (
	"database/sql"
	"testing"

	"app/perm"
)

// FloCafe v169 has permissions this app does not act on (coupons.redeem,
// coupons.manage, shared/permissions.ts). Saving the matrix must not delete them.
func TestSavingOverridesKeepsFloCafePermissionsUnknownHere(t *testing.T) {
	dbFile := copyDB(t)
	insertStaff(t, dbFile, "manager-test", "manager")
	owner := "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
	if _, err := perm.SetRoleOverridesAs(owner, "manager", nil); err != nil {
		t.Fatalf("create tables: %v", err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{
		`INSERT INTO role_permission_overrides (role, permission_id, effect, updated_by) VALUES ('manager', 'coupons.manage', 'deny', ?)`,
		`INSERT INTO user_permission_overrides (user_id, permission_id, effect, updated_by) VALUES ('manager-test', 'coupons.redeem', 'deny', ?)`,
	} {
		if _, err := db.Exec(q, owner); err != nil {
			t.Fatal(err)
		}
	}

	// price_override is configurable in FloCafe v169.
	next := []perm.Override{{PermissionId: "orders.item.price_override", Effect: "allow"}}
	m, err := perm.SetRoleOverridesAs(owner, "manager", next)
	if err != nil {
		t.Fatalf("save role overrides: %v", err)
	}
	if len(m.Overrides) != 1 {
		t.Fatalf("overrides: %+v", m.Overrides)
	}
	if _, err := perm.SetUserOverridesAs(owner, "manager-test", nil); err != nil {
		t.Fatalf("save user overrides: %v", err)
	}
	for _, table := range []string{"role_permission_overrides", "user_permission_overrides"} {
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM ` + table + ` WHERE permission_id LIKE 'coupons.%' AND effect = 'deny'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Errorf("%s: coupon override rows = %d, want 1", table, n)
		}
	}
}
