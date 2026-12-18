package perm_test

import (
	"app/internal/testdb"
	"app/perm"
	"testing"

	"app/dashboard"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func TestCashierCannotReadReports(t *testing.T) {
	dbFile := copyDB(t)
	// Add an active cashier account to the DB copy.
	insertCashier(t, dbFile)
	owner := "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
	if _, err := perm.Require(owner, "reports.view"); err != nil {
		t.Fatalf("owner must pass reports.view: %v", err)
	}
	if _, err := perm.Require("cashier-test", "reports.view"); err == nil {
		t.Fatal("cashier must fail reports.view")
	}
	if _, err := dashboard.GetAs("cashier-test", "today", ""); err == nil {
		t.Fatal("cashier dashboard Go call must fail")
	}
	if _, err := dashboard.GetAs(owner, "today", ""); err != nil {
		t.Fatalf("owner dashboard Go call: %v", err)
	}
	if _, err := perm.Require("cashier-test", "pos.use"); err != nil {
		t.Fatalf("cashier can use POS: %v", err)
	}
	if _, err := perm.Require("cashier-test", "settings.manage"); err == nil {
		t.Fatal("cashier must not manage settings")
	}
}

// FloCafe dashboard.view defaults to owner only (shared/permissions.ts:400).
func TestManagerCannotOpenDashboard(t *testing.T) {
	dbFile := copyDB(t)
	insertStaff(t, dbFile, "manager-test", "manager")
	owner := "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
	if _, err := dashboard.GetAs("manager-test", "today", ""); err == nil {
		t.Fatal("manager dashboard Go call must fail")
	}
	if _, err := dashboard.GetAs(owner, "today", ""); err != nil {
		t.Fatalf("owner dashboard Go call: %v", err)
	}
	if _, err := perm.Require("manager-test", "dashboard.view"); err == nil {
		t.Fatal("manager must fail dashboard.view")
	}
	if _, err := perm.Require("manager-test", "settings.view"); err != nil {
		t.Fatalf("manager settings.view: %v", err)
	}
}
