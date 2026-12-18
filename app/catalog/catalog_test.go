package catalog

import (
	"app/internal/testdb"
	"strings"
	"testing"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func TestCategoryProductLifecycle(t *testing.T) {
	copyDB(t)

	// v80 has no product_variants table; saving a variant must create it.
	cat, err := SaveCategory(CategoryInput{Name: "  Test Cat  ", Description: "house", Active: true, SortOrder: 5})
	if err != nil {
		t.Fatal(err)
	}
	if cat.ID == "" || cat.Name != "Test Cat" || !cat.Active || cat.SortOrder != 5 {
		t.Fatalf("category = %+v", cat)
	}
	if _, err := SaveCategory(CategoryInput{Name: "test cat", Active: true}); err == nil {
		t.Fatal("expected duplicate category error")
	}
	if _, err := SaveCategory(CategoryInput{Name: "   ", Active: true}); err == nil {
		t.Fatal("expected category name error")
	}

	if _, err := SaveProduct(ProductInput{Name: "Bad Price", Price: 12.345, CategoryID: cat.ID, Active: true}); err == nil {
		t.Fatal("expected price decimals error")
	}
	if _, err := SaveProduct(ProductInput{Name: "Negative", Price: -1, CategoryID: cat.ID, Active: true}); err == nil {
		t.Fatal("expected negative price error")
	}
	if _, err := SaveProduct(ProductInput{Name: "Bad Tax", Price: 10, CategoryID: cat.ID, TaxCategoryID: "nope", Active: true}); err == nil {
		t.Fatal("expected unknown tax category error")
	}
	if _, err := SaveProduct(ProductInput{Name: "  ", Price: 10, CategoryID: cat.ID, Active: true}); err == nil {
		t.Fatal("expected product name error")
	}

	prod, err := SaveProduct(ProductInput{
		Name: "Test Dish", Description: "tasty", Price: 123.45, SKU: "SKU-1",
		CategoryID: cat.ID, TaxCategoryID: "standard", TaxBehavior: "inclusive", Active: true,
		Variants: []VariantInput{{Name: "Large", SKU: "SKU-1-L", Price: 150.5, Active: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if prod.ID == "" || prod.Price != 123.45 || prod.TaxCategoryID != "standard" ||
		prod.TaxBehavior != "inclusive" || prod.SKU != "SKU-1" || !prod.Active || len(prod.Variants) != 1 {
		t.Fatalf("product = %+v", prod)
	}
	variantID := prod.Variants[0].ID
	if variantID == "" || prod.Variants[0].Name != "Large" || prod.Variants[0].Price != 150.5 {
		t.Fatalf("variant = %+v", prod.Variants[0])
	}
	// FloCafe allows two products with one name (main/routes/products.ts has no name check).
	dup, err := SaveProduct(ProductInput{Name: "test dish", Price: 10, CategoryID: cat.ID, Active: true})
	if err != nil {
		t.Fatalf("duplicate product name must save like FloCafe: %v", err)
	}
	if err := DeleteProduct(dup.ID); err != nil {
		t.Fatal(err)
	}

	// Edit: new price, hidden, variant edited and one added.
	prod, err = SaveProduct(ProductInput{
		ID: prod.ID, Name: "Test Dish", Description: "tasty", Price: 149.5, SKU: "SKU-2",
		CategoryID: cat.ID, TaxCategoryID: "standard", TaxBehavior: "exclusive", Active: false,
		Variants: []VariantInput{
			{ID: variantID, Name: "Large", Price: 155, Active: true},
			{Name: "Small", Price: 90, Active: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if prod.Price != 149.5 || prod.Active || len(prod.Variants) != 2 || prod.Variants[0].Price != 155 {
		t.Fatalf("updated product = %+v", prod)
	}

	view, err := ListCatalog()
	if err != nil {
		t.Fatal(err)
	}
	foundCat, foundProd := false, false
	for _, c := range view.Categories {
		if c.ID == cat.ID {
			foundCat = true
			if !c.Active {
				t.Error("updated category should be listed active")
			}
		}
	}
	for _, p := range view.Products {
		if p.ID == prod.ID {
			foundProd = true
			if p.Active || len(p.Variants) != 2 {
				t.Errorf("listed product = %+v", p)
			}
		}
	}
	if !foundCat || !foundProd {
		t.Fatalf("catalog missing saved rows: cat=%v prod=%v", foundCat, foundProd)
	}
	hasStandard := false
	for _, tc := range view.TaxCategories {
		if tc.ID == "standard" {
			hasStandard = true
		}
	}
	if !hasStandard {
		t.Fatalf("tax categories = %+v", view.TaxCategories)
	}

	// Rename and hide the category.
	cat, err = SaveCategory(CategoryInput{ID: cat.ID, Name: "Test Cat 2", Active: false, SortOrder: 5})
	if err != nil {
		t.Fatal(err)
	}
	if cat.Name != "Test Cat 2" || cat.Active {
		t.Fatalf("updated category = %+v", cat)
	}

	if err := DeleteCategory(cat.ID); err == nil || !strings.Contains(err.Error(), "Choose an action") {
		t.Fatalf("delete category with products error = %v", err)
	}
	if err := DeleteProduct(prod.ID); err != nil {
		t.Fatal(err)
	}
	view, err = ListCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range view.Products {
		if p.ID == prod.ID {
			t.Fatal("deleted product still listed")
		}
	}
	if err := DeleteCategory(cat.ID); err != nil {
		t.Fatal(err)
	}
	view, err = ListCatalog()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range view.Categories {
		if c.ID == cat.ID {
			t.Fatal("deleted category still listed")
		}
	}
}
