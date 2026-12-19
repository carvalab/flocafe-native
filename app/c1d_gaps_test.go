package main

// Audit gaps fixed in slice C1-d (docs/ux/audit.md): G12 page title on
// Expenses and Inventory. The G6/G7 input-label and control-label fixes
// leave the known list in app/a11y_gate_test.go.

import (
	"strings"
	"testing"
)

func c1dPageTitle(t *testing.T, name string) {
	t.Helper()
	views := c1bViews(t, name, true)
	headers := 0
	named := false
	for _, v := range views {
		if v.Role != "header" {
			continue
		}
		headers++
		if strings.TrimSpace(v.Text) == name || strings.TrimSpace(v.Label) == name {
			named = true
		}
	}
	if headers != 1 || !named {
		t.Errorf("%s page title: got %d header(s), named %s=%v", name, headers, name, named)
	}
}

func TestExpensesPageTitle(t *testing.T) {
	c1dPageTitle(t, "Expenses")
}

func TestInventoryPageTitle(t *testing.T) {
	c1dPageTitle(t, "Inventory")
}
