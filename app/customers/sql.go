package customers

import (
	"database/sql"
	"fmt"
	"strings"
	"unicode"

	"app/store"
)

// All SQL for the customers package lives in this file.

const customerCols = `id, name, COALESCE(email, ''), COALESCE(phone, ''), COALESCE(country_code, ''),
	COALESCE(address, ''), COALESCE(notes, ''), COALESCE(is_active, 1),
	COALESCE(created_at, ''), COALESCE(updated_at, '')`

func listQuery(db *sql.DB, search string, limit int) (string, []any) {
	raw := strings.TrimSpace(search)
	digits := stripDigits(raw)
	isPhoneLike := digits != "" && !strings.ContainsFunc(raw, unicode.IsLetter)
	where := "c.is_active = 1"
	args := []any{}
	if raw != "" {
		like := "%" + raw + "%"
		if isPhoneLike {
			if e164, _, ok := parsePhone(raw, tenantCountry(db)); ok {
				e164Digits := stripDigits(e164)
				if e164Digits != digits {
					where += " AND (c.name LIKE ? OR REPLACE(COALESCE(c.phone_digits, ''), '/', '') LIKE ? OR REPLACE(COALESCE(c.phone_digits, ''), '/', '') LIKE ? OR c.email LIKE ?)"
					args = append(args, like, "%"+digits+"%", "%"+e164Digits+"%", like)
				} else {
					where += " AND (c.name LIKE ? OR REPLACE(COALESCE(c.phone_digits, ''), '/', '') LIKE ? OR c.email LIKE ?)"
					args = append(args, like, "%"+digits+"%", like)
				}
			} else {
				where += " AND (c.name LIKE ? OR REPLACE(COALESCE(c.phone_digits, ''), '/', '') LIKE ? OR c.email LIKE ?)"
				args = append(args, like, "%"+digits+"%", like)
			}
		} else {
			where += " AND (c.name LIKE ? OR c.email LIKE ?)"
			args = append(args, like, like)
		}
	}
	q := `WITH matched AS (
		SELECT c.id AS id, c.name AS name, COALESCE(c.email, '') AS email,
			COALESCE(c.phone, '') AS phone, COALESCE(c.country_code, '') AS country_code,
			COALESCE(c.address, '') AS address, COALESCE(c.notes, '') AS notes,
			COALESCE(c.is_active, 1) AS is_active, COALESCE(c.created_at, '') AS created_at,
			COALESCE(c.updated_at, '') AS updated_at
		FROM customers c WHERE ` + where + `
		ORDER BY c.name COLLATE NOCASE LIMIT ?
	),
	order_stats AS (
		SELECT o.customer_id, COUNT(*) AS visits_count, COALESCE(SUM(o.total), 0) AS total_spent,
			MAX(o.created_at) AS last_visit_at
		FROM orders o WHERE o.customer_id IN (SELECT id FROM matched) GROUP BY o.customer_id
	),
	ledger AS (
		SELECT customer_id, SUM(CASE WHEN type = 'credit' THEN amount ELSE -amount END) AS balance
		FROM loyalty_ledger WHERE customer_id IN (SELECT id FROM matched) GROUP BY customer_id
	)
	SELECT m.id, m.name, m.email, m.phone, m.country_code, m.address, m.notes,
		m.is_active, m.created_at, m.updated_at,
		COALESCE(os.visits_count, 0), COALESCE(os.total_spent, 0),
		MAX(0, COALESCE(l.balance, 0)), COALESCE(os.last_visit_at, '')
	FROM matched m
	LEFT JOIN order_stats os ON os.customer_id = m.id
	LEFT JOIN ledger l ON l.customer_id = m.id
	ORDER BY m.name COLLATE NOCASE`
	args = append(args, limit)
	return q, args
}

func getCustomer(db *sql.DB, id string) (Customer, error) {
	var c Customer
	var active int
	err := db.QueryRow(`SELECT `+customerCols+` FROM customers WHERE id = ?`, id).Scan(
		&c.ID, &c.Name, &c.Email, &c.Phone, &c.CountryCode, &c.Address, &c.Notes,
		&active, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return Customer{}, fmt.Errorf("Customer not found")
	}
	if err != nil {
		return Customer{}, err
	}
	c.Active = active != 0
	if err := db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(total), 0), COALESCE(MAX(created_at), '')
		FROM orders WHERE customer_id = ?`, id).Scan(&c.Visits, &c.TotalSpent, &c.LastVisitAt); err != nil {
		return Customer{}, err
	}
	_ = db.QueryRow(`SELECT MAX(0, COALESCE(SUM(CASE WHEN type = 'credit' THEN amount ELSE -amount END), 0))
		FROM loyalty_ledger WHERE customer_id = ?`, id).Scan(&c.WalletBalance)
	return c, nil
}

func recentOrders(db *sql.DB, id string) ([]Order, error) {
	rows, err := db.Query(`SELECT id, COALESCE(order_number, ''), COALESCE(type, ''),
		COALESCE(status, ''), COALESCE(total, 0), COALESCE(created_at, '')
		FROM orders WHERE customer_id = ? ORDER BY created_at DESC LIMIT 10`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Order{}
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.OrderNumber, &o.Type, &o.Status, &o.Total, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

func loyaltyHistory(db *sql.DB, id string) ([]LoyaltyEntry, error) {
	rows, err := db.Query(`SELECT COALESCE(type, ''), COALESCE(amount, 0),
		COALESCE(description, ''), COALESCE(created_at, '')
		FROM loyalty_ledger WHERE customer_id = ? ORDER BY created_at DESC LIMIT 50`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LoyaltyEntry{}
	for rows.Next() {
		var e LoyaltyEntry
		if err := rows.Scan(&e.Type, &e.Amount, &e.Description, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func findByPhone(db *sql.DB, e164, originalDigits string) (string, bool, bool, error) {
	var id string
	var active int
	err := db.QueryRow(`SELECT id, COALESCE(is_active, 1) FROM customers
		WHERE phone_digits IN (?, ?)
		ORDER BY COALESCE(is_active, 1) DESC, created_at ASC, id ASC LIMIT 1`,
		stripDigits(e164), originalDigits).Scan(&id, &active)
	if err == sql.ErrNoRows {
		return "", false, false, nil
	}
	if err != nil {
		return "", false, false, err
	}
	return id, active != 0, true, nil
}

func isAnonymized(db *sql.DB, id string) (bool, error) {
	cols, err := store.ColumnSet(db, "customers")
	if err != nil {
		return false, err
	}
	if !cols["anonymized_at"] {
		return false, nil
	}
	var one int
	err = db.QueryRow(`SELECT 1 FROM customers WHERE id = ? AND anonymized_at IS NOT NULL`, id).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func insertCustomer(db *sql.DB, id, name string, email, phone, countryCode, address, notes any, now string) error {
	_, err := db.Exec(`INSERT INTO customers (id, phone, name, email, country_code, address, notes, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, phone, name, email, countryCode, address, notes, now, now)
	return err
}

func reactivateCustomer(db *sql.DB, id, name string, email, phone, countryCode, address, notes any, now string) error {
	_, err := db.Exec(`UPDATE customers SET phone = ?, name = ?, email = ?, country_code = ?,
		address = ?, notes = ?, is_active = 1, updated_at = ? WHERE id = ?`,
		phone, name, email, countryCode, address, notes, now, id)
	return err
}

func updateCustomer(db *sql.DB, id, name string, email, phone, countryCode, address, notes any, now string) error {
	_, err := db.Exec(`UPDATE customers SET phone = ?, name = ?, email = ?, country_code = ?,
		address = ?, notes = ?, updated_at = ? WHERE id = ?`,
		phone, name, email, countryCode, address, notes, now, id)
	return err
}
