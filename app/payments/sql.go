package payments

import (
	"database/sql"
	"fmt"

	"app/store"
)

// All SQL for the payments package lives in this file.

const usageExpr = `(SELECT COUNT(*) FROM bills b, json_each(CASE
	WHEN json_valid(b.payment_details) AND json_type(b.payment_details) = 'array' THEN b.payment_details
	WHEN json_valid(b.payment_details) THEN json_array(b.payment_details)
	ELSE '[]' END) je
	WHERE CAST(json_extract(je.value, '$.payment_method_id') AS INTEGER) = payment_methods.id)`

func scanMethod(sc interface{ Scan(...any) error }) (Method, error) {
	var m Method
	var active int
	err := sc.Scan(&m.ID, &m.Name, &active, &m.SortOrder)
	m.Active = active != 0
	return m, err
}

func listMethods(db *sql.DB) ([]Method, error) {
	rows, err := db.Query(`SELECT id, name, is_active, sort_order, ` + usageExpr + `
		FROM payment_methods ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Method{}
	for rows.Next() {
		var m Method
		var active int
		if err := rows.Scan(&m.ID, &m.Name, &active, &m.SortOrder, &m.UsageCount); err != nil {
			return nil, err
		}
		m.Active = active != 0
		out = append(out, m)
	}
	return out, rows.Err()
}

func methodByID(db *sql.DB, id int64) (Method, error) {
	m, err := scanMethod(db.QueryRow(`SELECT id, name, is_active, sort_order FROM payment_methods WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return Method{}, fmt.Errorf("Payment method not found")
	}
	if err != nil {
		return Method{}, err
	}
	m.UsageCount, err = usageCount(db, id)
	return m, err
}

func getActiveMethod(db *sql.DB, id int64) (Method, error) {
	m, err := scanMethod(db.QueryRow(`SELECT id, name, is_active, sort_order FROM payment_methods
		WHERE id = ? AND is_active = 1`, id))
	if err == sql.ErrNoRows {
		return Method{}, fmt.Errorf("Unsupported or inactive custom payment method")
	}
	return m, err
}

func methodExists(db *sql.DB, id int64) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM payment_methods WHERE id = ?`, id).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func nameTaken(db *sql.DB, name string, excludeID int64) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM payment_methods WHERE lower(name) = lower(?) AND id != ? LIMIT 1`,
		name, excludeID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func usageCount(db *sql.DB, id int64) (int, error) {
	var n int
	err := db.QueryRow(`SELECT `+usageExpr+` FROM payment_methods WHERE id = ?`, id).Scan(&n)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return n, err
}

func insertMethod(db *sql.DB, name string, active bool) (int64, error) {
	now := store.NowDB()
	res, err := db.Exec(`INSERT INTO payment_methods (name, is_active, sort_order, created_at, updated_at)
		VALUES (?, ?, (SELECT COALESCE(MAX(sort_order), 0) + 10 FROM payment_methods), ?, ?)`,
		name, boolInt(active), now, now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func updateMethod(db *sql.DB, id int64, name string, active bool, sortOrder int) error {
	_, err := db.Exec(`UPDATE payment_methods SET name = ?, is_active = ?, sort_order = ?, updated_at = ?
		WHERE id = ?`, name, boolInt(active), sortOrder, store.NowDB(), id)
	return err
}

func deleteMethod(db *sql.DB, id int64) error {
	_, err := db.Exec(`DELETE FROM payment_methods WHERE id = ?`, id)
	return err
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
