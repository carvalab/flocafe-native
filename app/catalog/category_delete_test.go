package catalog

import (
	"database/sql"
	"strings"
	"testing"
)

// FloCafe's category delete rules (main/routes/categories.ts deleteCategory):
// refusals with its messages, reassign products, and delete_all soft-deletes them.
func TestDeleteCategoryActions(t *testing.T) {
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	target, err := SaveCategory(CategoryInput{Name: "Keep Cats", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	source, err := SaveCategory(CategoryInput{Name: "Drop Cats", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	prod, err := SaveProduct(ProductInput{Name: "Drop Dish", Price: 10, CategoryID: source.ID, Active: true})
	if err != nil {
		t.Fatal(err)
	}

	if err := DeleteCategory(source.ID); err == nil || err.Error() != "Category has active product(s) or child categories. Choose an action." {
		t.Fatalf("no action error = %v", err)
	}
	if err := DeleteCategoryAction(source.ID, "bogus", ""); err == nil || err.Error() != "Invalid action. Must be reassign or delete_all." {
		t.Fatalf("bogus action error = %v", err)
	}
	if err := DeleteCategoryAction(source.ID, "reassign", ""); err == nil || err.Error() != "reassign_to is required for reassign action" {
		t.Fatalf("missing reassign target error = %v", err)
	}
	if err := DeleteCategoryAction(source.ID, "reassign", source.ID); err == nil || err.Error() != "Cannot reassign a category to itself" {
		t.Fatalf("self reassign error = %v", err)
	}
	if err := DeleteCategoryAction(source.ID, "reassign", "cat-missing"); err == nil || err.Error() != "Target category not found or deleted" {
		t.Fatalf("unknown target error = %v", err)
	}
	if err := DeleteCategoryAction(source.ID, "reassign", target.ID); err != nil {
		t.Fatalf("reassign error = %v", err)
	}
	var categoryID string
	if err := db.QueryRow(`SELECT COALESCE(category_id, '') FROM products WHERE id = ?`, prod.ID).Scan(&categoryID); err != nil {
		t.Fatal(err)
	}
	if categoryID != target.ID {
		t.Fatalf("product category = %q, want %q", categoryID, target.ID)
	}
	var deletedAt sql.NullString
	if err := db.QueryRow(`SELECT deleted_at FROM categories WHERE id = ?`, source.ID).Scan(&deletedAt); err != nil {
		t.Fatal(err)
	}
	if !deletedAt.Valid {
		t.Fatal("reassigned category was not soft-deleted")
	}

	// delete_all soft-deletes the category and its products.
	bulk, err := SaveCategory(CategoryInput{Name: "Bulk Cats", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	bulkProd, err := SaveProduct(ProductInput{Name: "Bulk Dish", Price: 5, CategoryID: bulk.ID, Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteCategoryAction(bulk.ID, "delete_all", ""); err != nil {
		t.Fatalf("delete_all error = %v", err)
	}
	var prodDeleted sql.NullString
	if err := db.QueryRow(`SELECT deleted_at FROM products WHERE id = ?`, bulkProd.ID).Scan(&prodDeleted); err != nil {
		t.Fatal(err)
	}
	if !prodDeleted.Valid {
		t.Fatal("delete_all did not soft-delete the product")
	}

	// A category with subcategories is always refused, whatever the action.
	parent, err := SaveCategory(CategoryInput{Name: "Parent Cats", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO categories (id, name, slug, parent_id, is_active, created_at, updated_at)
		VALUES ('cat-child-test', 'Child Cats', 'child-cats', ?, 1, '2026-01-01 00:00:00', '2026-01-01 00:00:00')`, parent.ID); err != nil {
		t.Fatal(err)
	}
	if err := DeleteCategoryAction(parent.ID, "delete_all", ""); err == nil ||
		!strings.Contains(err.Error(), "Cannot delete a category that has subcategories") {
		t.Fatalf("child category error = %v", err)
	}

	// External stock links block delete_all but allow reassign (v161 columns only).
	if productColumns(db)["inventory_product_id"] {
		linked, err := SaveCategory(CategoryInput{Name: "Linked Cats", Active: true})
		if err != nil {
			t.Fatal(err)
		}
		stockTarget, err := SaveProduct(ProductInput{Name: "Stock Target", Price: 3, CategoryID: linked.ID, Active: true})
		if err != nil {
			t.Fatal(err)
		}
		dep, err := SaveProduct(ProductInput{Name: "Stock Dependent", Price: 4, CategoryID: target.ID, Active: true})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE products SET inventory_product_id = ? WHERE id = ?`, stockTarget.ID, dep.ID); err != nil {
			t.Fatal(err)
		}
		if err := DeleteCategoryAction(linked.ID, "delete_all", ""); err == nil ||
			!strings.Contains(err.Error(), "take their stock from them") {
			t.Fatalf("external link error = %v", err)
		}
		if err := DeleteCategoryAction(linked.ID, "reassign", target.ID); err != nil {
			t.Fatalf("reassign with external link error = %v", err)
		}
	}
}
