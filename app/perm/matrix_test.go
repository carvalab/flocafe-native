package perm_test

import (
	"app/perm"
	"testing"
)

// FloCafe stores configurable overrides in role_permission_overrides and
// user_permission_overrides (main/db.ts:9650-9672) and resolves them in
// main/services/authorization.ts:145-166.
func TestRoleAndUserPermissionOverrides(t *testing.T) {
	dbFile := copyDB(t)
	insertCashier(t, dbFile)
	insertStaff(t, dbFile, "manager-test", "manager")
	owner := "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

	// Shipped defaults show in the role matrix.
	m, err := perm.GetRoleMatrixAs(owner, "manager")
	if err != nil {
		t.Fatalf("role matrix: %v", err)
	}
	if len(m.Permissions) != len(perm.Definitions) {
		t.Fatalf("matrix has %d rows, want %d", len(m.Permissions), len(perm.Definitions))
	}
	row := func(mm perm.Matrix, id string) perm.PermissionValue {
		for _, p := range mm.Permissions {
			if p.PermissionId == id {
				return p
			}
		}
		t.Fatalf("permission %s missing from matrix", id)
		return perm.PermissionValue{}
	}
	if row(m, "dashboard.view").Allowed || !row(m, "settings.view").Allowed {
		t.Fatalf("manager defaults wrong: %+v", m.Permissions)
	}
	// Only authorization.manage reads and writes the matrix.
	if _, err := perm.GetRoleMatrixAs("manager-test", "manager"); err == nil {
		t.Fatal("manager must not read the role matrix")
	}
	if _, err := perm.SetRoleOverridesAs("manager-test", "manager", nil); err == nil {
		t.Fatal("manager must not write role overrides")
	}

	// Role override: allow manager dashboard.view.
	m, err = perm.SetRoleOverridesAs(owner, "manager", []perm.Override{{PermissionId: "dashboard.view", Effect: "allow"}})
	if err != nil {
		t.Fatalf("set role override: %v", err)
	}
	if !row(m, "dashboard.view").Allowed || len(m.Overrides) != 1 {
		t.Fatalf("role override not applied: %+v", m)
	}
	if _, err := perm.Require("manager-test", "dashboard.view"); err != nil {
		t.Fatalf("manager dashboard.view after override: %v", err)
	}

	// Non-configurable, unknown and bad-effect overrides are refused.
	for _, bad := range []perm.Override{
		{PermissionId: "authorization.manage", Effect: "allow"},
		{PermissionId: "no.such.permission", Effect: "deny"},
		{PermissionId: "pos.use", Effect: "maybe"},
	} {
		if _, err := perm.SetRoleOverridesAs(owner, "manager", []perm.Override{bad}); err == nil {
			t.Fatalf("bad role override %+v accepted", bad)
		}
	}

	// Clear the role override: default returns.
	if _, err := perm.SetRoleOverridesAs(owner, "manager", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := perm.Require("manager-test", "dashboard.view"); err == nil {
		t.Fatal("manager dashboard.view must fail after clearing")
	}

	// User override: deny cashier pos.use, beating the role default.
	u, err := perm.SetUserOverridesAs(owner, "cashier-test", []perm.Override{{PermissionId: "pos.use", Effect: "deny"}})
	if err != nil {
		t.Fatalf("set user override: %v", err)
	}
	if row(u, "pos.use").Allowed || row(u, "pos.use").Source != "user_override" {
		t.Fatalf("user override decision = %+v", row(u, "pos.use"))
	}
	if _, err := perm.Require("cashier-test", "pos.use"); err == nil {
		t.Fatal("cashier pos.use must fail after deny override")
	}
	if _, err := perm.Require("cashier-test", "settings.view"); err != nil {
		t.Fatalf("cashier settings.view must stay allowed: %v", err)
	}
	if _, err := perm.SetUserOverridesAs(owner, "cashier-test", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := perm.Require("cashier-test", "pos.use"); err != nil {
		t.Fatalf("cashier pos.use after clear: %v", err)
	}
}
