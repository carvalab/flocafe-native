package pos_test

import (
	"strings"
	"testing"

	"app/internal/testdb"
	"app/pos"
	"app/store"
)

func ids[T any](rows []T, id func(T) string) string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = id(r)
	}
	return strings.Join(out, ",")
}

// Same fixture and expectations as FloCafe tests/pos-catalog-sort.test.ts.
func TestPosSortMatchesFloCafeOrder(t *testing.T) {
	categories := []store.Category{
		{ID: "c1", Name: "Mains"},
		{ID: "c2", Name: "Beverages"},
		{ID: "c3", Name: "desserts"},
	}
	products := []store.Product{
		{ID: "p1", Name: "Latte", Price: 4.5},
		{ID: "p2", Name: "Espresso", Price: 3},
		{ID: "p3", Name: "Cake", Price: 4.5},
		{ID: "p4", Name: "Item 10", Price: 10},
		{ID: "p5", Name: "Item 2", Price: 10},
	}
	catID := func(c store.Category) string { return c.ID }
	prodID := func(p store.Product) string { return p.ID }
	if got := ids(pos.SortPosCategories(categories, "saved"), catID); got != "c1,c2,c3" {
		t.Errorf("saved categories = %s", got)
	}
	if got := ids(pos.SortPosCategories(categories, "name"), catID); got != "c2,c3,c1" {
		t.Errorf("name categories = %s", got)
	}
	if got := ids(pos.SortPosProducts(products, "saved"), prodID); got != "p1,p2,p3,p4,p5" {
		t.Errorf("saved products = %s", got)
	}
	if got := ids(pos.SortPosProducts(products, "name"), prodID); got != "p3,p2,p5,p4,p1" {
		t.Errorf("name products = %s", got)
	}
	if got := ids(pos.SortPosProducts(products, "price_asc"), prodID); got != "p2,p3,p1,p5,p4" {
		t.Errorf("price_asc products = %s", got)
	}
	if got := ids(pos.SortPosProducts(products, "price_desc"), prodID); got != "p5,p4,p3,p1,p2" {
		t.Errorf("price_desc products = %s", got)
	}
	if got := ids(products, prodID); got != "p1,p2,p3,p4,p5" {
		t.Errorf("input order changed: %s", got)
	}
}

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func saveSort(t *testing.T, category, item string) {
	t.Helper()
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for k, v := range map[string]string{"pos_category_sort": category, "pos_item_sort": item} {
		if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value`, k, v, store.NowDB()); err != nil {
			t.Fatal(err)
		}
	}
}

func TestListPosCatalogFollowsSortSettings(t *testing.T) {
	testdb.Copy(t)
	saveSort(t, "name", "price_asc")
	cats, err := pos.ListPosCategories(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(cats, func(c store.Category) string { return c.ID }); got != "cat-demo-beverages,cat-demo-desserts,cat-demo-main,cat-demo-starters" {
		t.Errorf("categories = %s", got)
	}
	prods, err := pos.ListPosProducts(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	want := "prod-demo-cola,prod-demo-lemon-soda,prod-demo-gulab-jamun,prod-demo-jeera-rice,prod-demo-dal-makhani,prod-demo-paneer-tikka,prod-demo-chicken-wings,prod-demo-butter-chicken"
	if got := ids(prods, func(p store.Product) string { return p.ID }); got != want {
		t.Errorf("products = %s, want %s", got, want)
	}
	saveSort(t, "saved", "price_desc")
	prods, err = pos.ListPosProducts(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if prods[0].ID != "prod-demo-butter-chicken" {
		t.Errorf("price_desc first = %s", prods[0].ID)
	}
}

func TestListPosCatalogNeedsPosUse(t *testing.T) {
	testdb.Copy(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT OR REPLACE INTO users (id, name, email, password, role, is_active, created_at, updated_at)
		VALUES ('u-chef', 'Chef', 'chef@x.local', 'x', 'chef', 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := pos.ListPosProducts("u-chef"); err == nil {
		t.Fatal("chef listed the POS catalog")
	}
}
