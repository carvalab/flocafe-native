// Package catalog manages FloCafe categories, products and their variants.
package catalog

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"math"
	"strings"

	"github.com/shopspring/decimal"

	"app/store"
	"app/tax"
)

type TaxCategory struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type Category struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
	Active      bool   `json:"active"`
}

type CategoryInput struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
	Active      bool   `json:"active"`
}

type Variant struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	SKU       string  `json:"sku"`
	Price     float64 `json:"price"`
	Active    bool    `json:"active"`
	SortOrder int     `json:"sortOrder"`
}

type VariantInput struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	SKU       string  `json:"sku"`
	Price     float64 `json:"price"`
	Active    bool    `json:"active"`
	SortOrder int     `json:"sortOrder"`
}

type Product struct {
	ID            string    `json:"id"`
	CategoryID    string    `json:"categoryID"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Price         float64   `json:"price"`
	SKU           string    `json:"sku"`
	TaxCategoryID string    `json:"taxCategoryID"`
	TaxBehavior   string    `json:"taxBehavior"`
	Active        bool      `json:"active"`
	SortOrder     int       `json:"sortOrder"`
	Variants      []Variant `json:"variants"`
}

type ProductInput struct {
	ID            string         `json:"id"`
	CategoryID    string         `json:"categoryID"`
	Name          string         `json:"name"`
	Description   string         `json:"description"`
	Price         float64        `json:"price"`
	SKU           string         `json:"sku"`
	TaxCategoryID string         `json:"taxCategoryID"`
	TaxBehavior   string         `json:"taxBehavior"`
	Active        bool           `json:"active"`
	SortOrder     int            `json:"sortOrder"`
	Variants      []VariantInput `json:"variants"`
}

type Catalog struct {
	Categories    []Category    `json:"categories"`
	Products      []Product     `json:"products"`
	TaxCategories []TaxCategory `json:"taxCategories"`
}

var validTaxBehaviors = map[string]bool{
	"country_default": true, "inclusive": true, "exclusive": true, "exempt": true,
}

func newID(prefix string) string {
	b := make([]byte, 5)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

func trim(s string) string { return strings.TrimSpace(s) }

func currencyDecimals(db *sql.DB) int {
	m, err := store.ReadSettings(db)
	if err != nil || m["currency"] == "" {
		return 2
	}
	return tax.CurrencyDecimals(m["currency"])
}

func validatePrice(price float64, decimals int) error {
	if math.IsNaN(price) || math.IsInf(price, 0) || price < 0 {
		return fmt.Errorf("price must be a non-negative number")
	}
	d := decimal.NewFromFloat(price)
	if !d.Truncate(int32(decimals)).Equal(d) {
		return fmt.Errorf("price must have at most %d decimal places", decimals)
	}
	return nil
}

// ListCatalog returns every visible and hidden category and product plus the
// active tax pack categories the edit form can assign.
func ListCatalog() (Catalog, error) {
	db, err := store.Open()
	if err != nil {
		return Catalog{}, err
	}
	defer db.Close()
	categories, err := listCategories(db)
	if err != nil {
		return Catalog{}, err
	}
	products, err := listProducts(db)
	if err != nil {
		return Catalog{}, err
	}
	taxCategories, err := listTaxCategories(db)
	if err != nil {
		return Catalog{}, err
	}
	return Catalog{Categories: categories, Products: products, TaxCategories: taxCategories}, nil
}

func listTaxCategories(db *sql.DB) ([]TaxCategory, error) {
	m, err := store.ReadSettings(db)
	if err != nil {
		return nil, err
	}
	pack, err := store.LoadPack(db, m["country"])
	if err != nil {
		return nil, err
	}
	out := []TaxCategory{}
	if pack == nil {
		return out, nil
	}
	for _, c := range pack.Categories {
		out = append(out, TaxCategory{ID: c.ID, Label: c.Label})
	}
	return out, nil
}

// SaveCategory creates a category when ID is empty and updates it otherwise.
func SaveCategory(in CategoryInput) (Category, error) {
	name := trim(in.Name)
	if name == "" {
		return Category{}, fmt.Errorf("Name is required")
	}
	db, err := store.Open()
	if err != nil {
		return Category{}, err
	}
	defer db.Close()
	taken, err := categoryNameTaken(db, name, in.ID)
	if err != nil {
		return Category{}, err
	}
	if taken {
		return Category{}, fmt.Errorf("A category with this name already exists")
	}
	desc := trim(in.Description)
	now := store.NowDB()
	if in.ID == "" {
		id := newID("cat-")
		if err := insertCategory(db, id, name, desc, in.SortOrder, in.Active, now); err != nil {
			return Category{}, err
		}
		return getCategory(db, id)
	}
	found, err := categoryExists(db, in.ID)
	if err != nil {
		return Category{}, err
	}
	if !found {
		return Category{}, fmt.Errorf("Category not found")
	}
	if err := updateCategory(db, in.ID, name, desc, in.SortOrder, in.Active, now); err != nil {
		return Category{}, err
	}
	return getCategory(db, in.ID)
}

// DeleteCategory soft-deletes an empty category, like FloCafe.
func DeleteCategory(id string) error {
	return DeleteCategoryAction(id, "", "")
}

// DeleteCategoryAction mirrors FloCafe main/routes/categories.ts deleteCategory:
// an empty category is soft-deleted, products need action=reassign with
// reassign_to, or action=delete_all; a category with subcategories is always refused.
func DeleteCategoryAction(id, action, reassignTo string) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	found, err := categoryExists(db, id)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("Category not found")
	}
	children, err := categoryChildCount(db, id)
	if err != nil {
		return err
	}
	if children > 0 {
		return fmt.Errorf("Cannot delete a category that has subcategories. Move or delete its subcategories first.")
	}
	count, err := categoryProductCount(db, id)
	if err != nil {
		return err
	}
	if count > 0 && action == "" {
		return fmt.Errorf("Category has active product(s) or child categories. Choose an action.")
	}
	now := store.NowDB()
	switch action {
	case "reassign":
		if reassignTo == "" {
			return fmt.Errorf("reassign_to is required for reassign action")
		}
		if reassignTo == id {
			return fmt.Errorf("Cannot reassign a category to itself")
		}
		target, err := categoryExists(db, reassignTo)
		if err != nil {
			return err
		}
		if !target {
			return fmt.Errorf("Target category not found or deleted")
		}
	case "delete_all":
		links, err := externalCategoryInventoryLinks(db, id)
		if err != nil {
			return err
		}
		if links > 0 {
			return fmt.Errorf("Cannot delete products in this category because other items outside this category take their stock from them. Reassign the products or unlink their inventory first.")
		}
	case "":
		if count > 0 {
			return fmt.Errorf("Category has active product(s) or child categories. Choose an action.")
		}
	default:
		return fmt.Errorf("Invalid action. Must be reassign or delete_all.")
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	switch action {
	case "reassign":
		if err := reassignCategoryProducts(tx, id, reassignTo, now); err != nil {
			return err
		}
	case "delete_all":
		if err := softDeleteCategoryProducts(tx, id, now); err != nil {
			return err
		}
	}
	if err := softDeleteCategoryTx(tx, id, now); err != nil {
		return err
	}
	return tx.Commit()
}

// SaveProduct creates a product when ID is empty and updates it otherwise.
func SaveProduct(in ProductInput) (Product, error) {
	name := trim(in.Name)
	if name == "" {
		return Product{}, fmt.Errorf("Name and price are required")
	}
	behavior := trim(in.TaxBehavior)
	if behavior == "" {
		behavior = "country_default"
	}
	if !validTaxBehaviors[behavior] {
		return Product{}, fmt.Errorf("tax_behavior must be one of: country_default, inclusive, exclusive, exempt")
	}
	db, err := store.Open()
	if err != nil {
		return Product{}, err
	}
	defer db.Close()
	decimals := currencyDecimals(db)
	if err := validatePrice(in.Price, decimals); err != nil {
		return Product{}, err
	}
	categoryID := trim(in.CategoryID)
	if categoryID != "" {
		ok, err := categoryExists(db, categoryID)
		if err != nil {
			return Product{}, err
		}
		if !ok {
			return Product{}, fmt.Errorf("Category not found or inactive")
		}
	}
	taxCategoryID := trim(in.TaxCategoryID)
	if err := validateTaxCategory(db, taxCategoryID); err != nil {
		return Product{}, err
	}
	variants, err := validateVariants(db, in.Variants, decimals)
	if err != nil {
		return Product{}, err
	}
	if len(variants) > 0 {
		if err := ensureVariantTable(db); err != nil {
			return Product{}, err
		}
	}
	now := store.NowDB()
	desc := trim(in.Description)
	sku := trim(in.SKU)
	if in.ID == "" {
		id := newID("prod-")
		if err := insertProduct(db, id, categoryID, name, desc, in.Price, sku, taxCategoryID, behavior, in.Active, in.SortOrder, now); err != nil {
			return Product{}, err
		}
		if err := writeVariants(db, id, variants, now); err != nil {
			return Product{}, err
		}
		return getProduct(db, id)
	}
	found, err := productExists(db, in.ID)
	if err != nil {
		return Product{}, err
	}
	if !found {
		return Product{}, fmt.Errorf("Product not found")
	}
	if err := updateProduct(db, in.ID, categoryID, name, desc, in.Price, sku, taxCategoryID, behavior, in.Active, in.SortOrder, now); err != nil {
		return Product{}, err
	}
	if err := writeVariants(db, in.ID, variants, now); err != nil {
		return Product{}, err
	}
	return getProduct(db, in.ID)
}

func validateVariants(db *sql.DB, in []VariantInput, decimals int) ([]VariantInput, error) {
	if len(in) > 64 {
		return nil, fmt.Errorf("variants must contain at most 64 entries")
	}
	seen := map[string]bool{}
	out := make([]VariantInput, 0, len(in))
	for i, v := range in {
		name := trim(v.Name)
		if name == "" {
			return nil, fmt.Errorf("variants[%d].name is required", i)
		}
		key := strings.ToLower(name)
		if seen[key] {
			return nil, fmt.Errorf("variants[%d].name is duplicated", i)
		}
		seen[key] = true
		if err := validatePrice(v.Price, decimals); err != nil {
			return nil, fmt.Errorf("variants[%d]: %v", i, err)
		}
		v.ID = trim(v.ID)
		v.Name = name
		v.SKU = trim(v.SKU)
		if v.SortOrder == 0 {
			v.SortOrder = i
		}
		out = append(out, v)
	}
	return out, nil
}

func validateTaxCategory(db *sql.DB, id string) error {
	if id == "" {
		return nil
	}
	m, err := store.ReadSettings(db)
	if err != nil {
		return err
	}
	country := m["country"]
	pack, err := store.LoadPack(db, country)
	if err != nil {
		return err
	}
	if pack == nil || len(pack.Categories) == 0 {
		return fmt.Errorf("No configured tax categories are available for country %s", country)
	}
	for _, c := range pack.Categories {
		if c.ID == id {
			return nil
		}
	}
	return fmt.Errorf("Unknown tax_category_id %q for country %s", id, country)
}

// DeleteProduct soft-deletes a product, like FloCafe.
func DeleteProduct(id string) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	found, err := productExists(db, id)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("Product not found")
	}
	return softDeleteProduct(db, id, store.NowDB())
}
