package store

import (
	"app/internal/testdb"
	"strings"
	"testing"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func TestReadTablesAndMenu(t *testing.T) {
	copyDB(t)
	tables, err := ListTables()
	if err != nil {
		t.Fatal(err)
	}
	if len(tables) != 1 || tables[0].Number != "1" || tables[0].Capacity != 4 {
		t.Fatalf("tables = %+v", tables)
	}
	cats, err := ListCategories()
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 4 || cats[0].Name != "Starters" {
		t.Fatalf("categories = %+v", cats)
	}
	products, err := ListProducts()
	if err != nil {
		t.Fatal(err)
	}
	if len(products) != 8 {
		t.Fatalf("products = %d", len(products))
	}
	found := false
	for _, p := range products {
		if p.ID == "prod-demo-butter-chicken" && p.Price == 320 {
			found = true
		}
	}
	if !found {
		t.Fatalf("missing butter chicken: %+v", products)
	}
	s, err := GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if want := testdb.SchemaVersion(); s.SchemaVersion != want {
		t.Fatalf("schema version = %d, want %d", s.SchemaVersion, want)
	}
	if s.BusinessName != "Demo Cafe" || s.Currency != "INR" || s.TaxesEnabled {
		t.Fatalf("settings = %+v", s)
	}
	if !strings.Contains(s.TaxPackJSON, `"local-generic"`) {
		t.Fatalf("tax pack missing: %q", s.TaxPackJSON)
	}
}
