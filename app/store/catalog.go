package store

import "database/sql"

type Table struct {
	ID       string
	Number   string
	Capacity int
	Status   string
	Floor    string
	Section  string
}

type Category struct {
	ID        string
	Name      string
	SortOrder int
}

type Product struct {
	ID            string
	CategoryID    string
	Name          string
	Description   string
	Price         float64
	SKU           string
	TaxType       string
	TaxRate       float64
	TaxCategoryID string
	TaxBehavior   string
}

func ListTables() ([]Table, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, number, COALESCE(capacity, 4), COALESCE(status, 'available'),
		COALESCE(floor, ''), COALESCE(section, '') FROM tables WHERE is_active = 1 ORDER BY number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Table{}
	for rows.Next() {
		var t Table
		if err := rows.Scan(&t.ID, &t.Number, &t.Capacity, &t.Status, &t.Floor, &t.Section); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func ListCategories() ([]Category, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, name, COALESCE(sort_order, 0) FROM categories
		WHERE is_active = 1 AND deleted_at IS NULL ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func QueryProducts(db *sql.DB) ([]Product, error) {
	rows, err := db.Query(`SELECT id, COALESCE(category_id, ''), name, COALESCE(description, ''), price,
		COALESCE(sku, ''), COALESCE(tax_type, 'none'), COALESCE(tax_rate, 0),
		COALESCE(tax_category_id, ''), COALESCE(tax_behavior, 'country_default') FROM products
		WHERE is_active = 1 AND deleted_at IS NULL ORDER BY sort_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Product{}
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.CategoryID, &p.Name, &p.Description, &p.Price, &p.SKU,
			&p.TaxType, &p.TaxRate, &p.TaxCategoryID, &p.TaxBehavior); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func ListProducts() ([]Product, error) {
	db, err := Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return QueryProducts(db)
}
