package pos

import (
	"database/sql"
	"encoding/json"
	"fmt"

	"app/store"
)

// allowedMenuCategories returns the categories this person may sell, with all
// their subcategories, or nil for the whole menu. Owners and managers have no
// limit; a person's own setting beats the role's (main/services/menu-access.ts:92-101).
// Only who sells is limited: orders stay visible to everyone.
func allowedMenuCategories(db *sql.DB, userID string) (map[string]bool, error) {
	var role string
	err := db.QueryRow(`SELECT role FROM users WHERE id = ?`, userID).Scan(&role)
	if err == sql.ErrNoRows || role == "owner" || role == "manager" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var mode, stored string
	err = db.QueryRow(`SELECT mode, category_ids FROM user_menu_access WHERE user_id = ?`, userID).Scan(&mode, &stored)
	if err == sql.ErrNoRows {
		err = db.QueryRow(`SELECT mode, category_ids FROM role_menu_access WHERE role = ?`, role).Scan(&mode, &stored)
	}
	if err == sql.ErrNoRows || (err == nil && mode != "selected") {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	var ids []any
	if json.Unmarshal([]byte(stored), &ids) != nil {
		return allowed, nil // an unreadable list sells nothing, like FloCafe
	}
	rows, err := db.Query(`WITH RECURSIVE allowed(id) AS (
			SELECT id FROM categories WHERE deleted_at IS NULL AND id IN (SELECT value FROM json_each(?))
			UNION
			SELECT c.id FROM categories c JOIN allowed a ON c.parent_id = a.id WHERE c.deleted_at IS NULL
		) SELECT id FROM allowed`, stored)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		allowed[id] = true
	}
	return allowed, rows.Err()
}

// checkMenuAccess refuses the first item outside the seller's categories
// (assertMayAddToOrder, main/services/menu-access.ts:104-121).
func checkMenuAccess(db *sql.DB, userID string, productIDs []string) error {
	allowed, err := allowedMenuCategories(db, userID)
	if err != nil || allowed == nil {
		return err
	}
	for _, id := range productIDs {
		var name, category string
		err := db.QueryRow(`SELECT COALESCE(name, ''), COALESCE(category_id, '') FROM products WHERE id = ?`, id).
			Scan(&name, &category)
		if err != nil && err != sql.ErrNoRows {
			return err
		}
		if !allowed[category] {
			return fmt.Errorf("%q is not in the menu categories you can sell.", store.FirstNonEmpty(name, id))
		}
	}
	return nil
}
