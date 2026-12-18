package staff

import (
	"database/sql"
	"fmt"
)

// All SQL for the staff package lives in this file.

const memberCols = `id, name, COALESCE(email, ''), role,
	(pin_hash IS NOT NULL AND pin_hash != '') AS has_pin,
	COALESCE(is_active, 1), COALESCE(created_at, ''), COALESCE(updated_at, '')`

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func scanMember(sc interface{ Scan(...any) error }) (Member, error) {
	var m Member
	var hasPIN, active int
	err := sc.Scan(&m.ID, &m.Name, &m.Email, &m.Role, &hasPIN, &active, &m.CreatedAt, &m.UpdatedAt)
	m.HasPIN = hasPIN != 0
	m.Active = active != 0
	return m, err
}

func listMembers(db *sql.DB) ([]Member, error) {
	rows, err := db.Query(`SELECT ` + memberCols + ` FROM users ORDER BY role, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func getMember(db *sql.DB, id string) (Member, error) {
	m, err := scanMember(db.QueryRow(`SELECT `+memberCols+` FROM users WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return Member{}, fmt.Errorf("Staff member not found")
	}
	return m, err
}

func emailTaken(db *sql.DB, email, excludeID string) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM users WHERE lower(email) = lower(?) AND id != ? LIMIT 1`, email, excludeID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func activeOwnerCount(db *sql.DB) (int, error) {
	var n int
	err := db.QueryRow(`SELECT COUNT(*) FROM users WHERE role = 'owner' AND is_active = 1`).Scan(&n)
	return n, err
}

func storedPassword(db *sql.DB, id string) (string, error) {
	var p string
	err := db.QueryRow(`SELECT COALESCE(password, '') FROM users WHERE id = ?`, id).Scan(&p)
	return p, err
}

func memberPINHash(db *sql.DB, id string) string {
	var h sql.NullString
	_ = db.QueryRow(`SELECT pin_hash FROM users WHERE id = ?`, id).Scan(&h)
	return h.String
}

func insertMember(db *sql.DB, id, name, email, passwordHash, role string, pinHash any, now string) error {
	_, err := db.Exec(`INSERT INTO users (id, name, email, password, role, pin_hash,
		station_assignments_configured, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, 1, ?, ?)`,
		id, name, email, passwordHash, role, pinHash, now, now)
	return err
}

func updateMember(db *sql.DB, id, name, email, passwordHash, role string, pinHash any, now string) error {
	_, err := db.Exec(`UPDATE users SET name = ?, email = ?, password = ?, role = ?,
		pin_hash = ?, updated_at = ? WHERE id = ?`,
		name, email, passwordHash, role, pinHash, now, id)
	return err
}

func setMemberActive(db *sql.DB, id string, active bool, now string) error {
	_, err := db.Exec(`UPDATE users SET is_active = ?, updated_at = ? WHERE id = ?`,
		boolInt(active), now, id)
	return err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// listApprovers ports FloCafe's GET /staff/approvers projection
// (main/routes/staff.ts:197-226): active owners and managers with a PIN.
func listApprovers(db *sql.DB) ([]Member, error) {
	rows, err := db.Query(`SELECT ` + memberCols + ` FROM users
		WHERE COALESCE(is_active, 1) = 1 AND role IN ('owner', 'manager')
		AND pin_hash IS NOT NULL AND pin_hash != '' ORDER BY name ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func tableExists(db *sql.DB, table string) bool {
	var name string
	return db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name) == nil
}

func countWhere(db *sql.DB, table, query string, args ...any) int {
	if !tableExists(db, table) {
		return 0
	}
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		return 0
	}
	return n
}

func updatePIN(db *sql.DB, id string, pinHash any, now string) error {
	_, err := db.Exec(`UPDATE users SET pin_hash = ?, updated_at = ? WHERE id = ?`, pinHash, now, id)
	return err
}

func updatePassword(db *sql.DB, id, passwordHash, now string) error {
	_, err := db.Exec(`UPDATE users SET password = ?, updated_at = ? WHERE id = ?`, passwordHash, now, id)
	return err
}
