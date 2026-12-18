// Package staff manages FloCafe users: create, edit, PIN reset and deactivate.
package staff

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"app/store"
)

type Member struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	HasPIN    bool   `json:"hasPIN"`
	Active    bool   `json:"active"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type Input struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	PIN      string `json:"pin"`
}

var (
	validRoles = map[string]bool{
		"owner": true, "manager": true, "cashier": true, "server": true, "chef": true,
	}
	emailRE = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	pinRE   = regexp.MustCompile(`^\d{4,6}$`)
)

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func trim(s string) string { return strings.TrimSpace(s) }

func validEmail(email string) bool {
	return email != "" && len(email) <= 254 && emailRE.MatchString(email)
}

func hashSecret(secret string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(secret), 10)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ListMembers returns all staff in FloCafe's staff route order (role, name).
func ListMembers() ([]Member, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return listMembers(db)
}

// SaveMember creates a member when ID is empty and updates the given fields
// otherwise. An empty Password or PIN on update leaves the stored value.
func SaveMember(in Input) (Member, error) {
	name := trim(in.Name)
	email := strings.ToLower(trim(in.Email))
	role := trim(in.Role)
	pin := trim(in.PIN)
	db, err := store.Open()
	if err != nil {
		return Member{}, err
	}
	defer db.Close()
	now := store.NowDB()

	if in.ID == "" {
		if name == "" || email == "" || in.Password == "" || role == "" {
			return Member{}, fmt.Errorf("name, email, password, and role are required")
		}
		if !validEmail(email) {
			return Member{}, fmt.Errorf("Enter a valid email address")
		}
		if len(in.Password) < 4 {
			return Member{}, fmt.Errorf("Password must be at least 4 characters long.")
		}
		if !validRoles[role] {
			return Member{}, fmt.Errorf("role must be one of: owner, manager, cashier, server, chef")
		}
		if pin != "" && !pinRE.MatchString(pin) {
			return Member{}, fmt.Errorf("PIN must be between 4 and 6 numeric digits")
		}
		taken, err := emailTaken(db, email, "")
		if err != nil {
			return Member{}, err
		}
		if taken {
			return Member{}, fmt.Errorf("Email already in use")
		}
		passwordHash, err := hashSecret(in.Password)
		if err != nil {
			return Member{}, err
		}
		var pinHash any
		if pin != "" {
			h, err := hashSecret(pin)
			if err != nil {
				return Member{}, err
			}
			pinHash = h
		}
		id := newUUID()
		if err := insertMember(db, id, name, email, passwordHash, role, pinHash, now); err != nil {
			return Member{}, err
		}
		return getMember(db, id)
	}

	member, err := getMember(db, in.ID)
	if err != nil {
		return Member{}, err
	}
	if name == "" {
		name = member.Name
	}
	if email == "" {
		email = member.Email
	} else {
		if !validEmail(email) {
			return Member{}, fmt.Errorf("Enter a valid email address")
		}
		taken, err := emailTaken(db, email, in.ID)
		if err != nil {
			return Member{}, err
		}
		if taken {
			return Member{}, fmt.Errorf("Email already in use")
		}
	}
	newRole := member.Role
	if role != "" && role != member.Role {
		if !validRoles[role] {
			return Member{}, fmt.Errorf("role must be one of: owner, manager, cashier, server, chef")
		}
		if member.Active && member.Role == "owner" {
			n, err := activeOwnerCount(db)
			if err != nil {
				return Member{}, err
			}
			if n <= 1 {
				return Member{}, fmt.Errorf("Cannot change the role of the last active owner. Create or promote another active owner first.")
			}
		}
		newRole = role
	}
	if in.Password != "" && len(in.Password) < 4 {
		return Member{}, fmt.Errorf("Password must be at least 4 characters long.")
	}
	if pin != "" && !pinRE.MatchString(pin) {
		return Member{}, fmt.Errorf("PIN must be between 4 and 6 numeric digits")
	}
	passwordHash, err := storedPassword(db, in.ID)
	if err != nil {
		return Member{}, err
	}
	if in.Password != "" {
		passwordHash, err = hashSecret(in.Password)
		if err != nil {
			return Member{}, err
		}
	}
	pinHash := nullableString(memberPINHash(db, in.ID))
	if pin != "" {
		h, err := hashSecret(pin)
		if err != nil {
			return Member{}, err
		}
		pinHash = h
	}
	if err := updateMember(db, in.ID, name, email, passwordHash, newRole, pinHash, now); err != nil {
		return Member{}, err
	}
	return getMember(db, in.ID)
}

// SetActive deactivates or reactivates a member. The last active owner stays active.
func SetActive(id string, active bool) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	member, err := getMember(db, id)
	if err != nil {
		return err
	}
	if member.Active == active {
		if active {
			return fmt.Errorf("Already active")
		}
		return fmt.Errorf("Already deactivated")
	}
	if !active && member.Role == "owner" {
		n, err := activeOwnerCount(db)
		if err != nil {
			return err
		}
		if n <= 1 {
			return fmt.Errorf("Cannot deactivate the last owner account")
		}
	}
	return setMemberActive(db, id, active, store.NowDB())
}

// ListApprovers returns active owners and managers with a PIN for approval pickers.
func ListApprovers() ([]Member, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return listApprovers(db)
}

// ResetPIN sets a new 4-6 digit PIN, or clears it when pin is empty
// (FloCafe main/routes/staff.ts:480-505, reset PIN modal clears with pin: null).
func ResetPIN(id, pin string) (Member, error) {
	pin = trim(pin)
	if pin != "" && !pinRE.MatchString(pin) {
		return Member{}, fmt.Errorf("PIN must be between 4 and 6 numeric digits")
	}
	db, err := store.Open()
	if err != nil {
		return Member{}, err
	}
	defer db.Close()
	if _, err := getMember(db, id); err != nil {
		return Member{}, err
	}
	var pinHash any
	if pin != "" {
		h, err := hashSecret(pin)
		if err != nil {
			return Member{}, err
		}
		pinHash = h
	}
	if err := updatePIN(db, id, pinHash, store.NowDB()); err != nil {
		return Member{}, err
	}
	return getMember(db, id)
}

// ResetPassword sets a new password hash (FloCafe main/routes/staff.ts:490-505).
func ResetPassword(id, password string) (Member, error) {
	if len(password) < 4 {
		return Member{}, fmt.Errorf("Password must be at least 4 characters long.")
	}
	db, err := store.Open()
	if err != nil {
		return Member{}, err
	}
	defer db.Close()
	if _, err := getMember(db, id); err != nil {
		return Member{}, err
	}
	hash, err := hashSecret(password)
	if err != nil {
		return Member{}, err
	}
	if err := updatePassword(db, id, hash, store.NowDB()); err != nil {
		return Member{}, err
	}
	return getMember(db, id)
}

// RemoveMember follows FloCafe's staff removal (main/services/removal/people.ts:250-360):
// a staff member with no authored records is deleted; one with history is
// archived (is_active = 0). Self, the last active owner and an open shift block it.
func RemoveMember(id string) (bool, error) {
	db, err := store.Open()
	if err != nil {
		return false, err
	}
	defer db.Close()
	member, err := getMember(db, id)
	if err != nil {
		return false, err
	}
	if member.Active && member.Role == "owner" {
		n, err := activeOwnerCount(db)
		if err != nil {
			return false, err
		}
		if n <= 1 {
			return false, errors.New("Cannot deactivate the last owner account")
		}
	}
	if countWhere(db, "cash_sessions",
		`SELECT COUNT(*) FROM cash_sessions WHERE opened_by = ? AND status = 'open'`, id) > 0 {
		return false, errors.New("This staff member has an open cash shift")
	}
	activity := 0
	for _, q := range []struct{ table, query string }{
		{"orders", `SELECT COUNT(*) FROM orders WHERE user_id = ?`},
		{"order_items", `SELECT COUNT(*) FROM order_items WHERE price_overridden_by = ?`},
		{"print_logs", `SELECT COUNT(*) FROM print_logs WHERE user_id = ?`},
		{"refunds", `SELECT COUNT(*) FROM refunds WHERE created_by = ? OR approved_by = ?`},
		{"cash_sessions", `SELECT COUNT(*) FROM cash_sessions WHERE opened_by = ? OR closed_by = ?`},
		{"expenses", `SELECT COUNT(*) FROM expenses WHERE created_by = ? OR voided_by = ?`},
		{"auth_audit_log", `SELECT COUNT(*) FROM auth_audit_log WHERE user_id = ?`},
	} {
		if !tableExists(db, q.table) {
			continue
		}
		var n int
		if strings.Contains(q.query, "OR") {
			_ = db.QueryRow(q.query, id, id).Scan(&n)
		} else {
			_ = db.QueryRow(q.query, id).Scan(&n)
		}
		activity += n
	}
	now := store.NowDB()
	if activity > 0 {
		if err := setMemberActive(db, id, false, now); err != nil {
			return false, err
		}
		return true, nil
	}
	hasStations := tableExists(db, "station_users")
	hasOverrides := tableExists(db, "user_permission_overrides")
	tx, err := db.Begin()
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback() }()
	if hasStations {
		if _, err := tx.Exec(`DELETE FROM station_users WHERE user_id = ?`, id); err != nil {
			return false, err
		}
	}
	if hasOverrides {
		if _, err := tx.Exec(`DELETE FROM user_permission_overrides WHERE user_id = ?`, id); err != nil {
			return false, err
		}
	}
	if _, err := tx.Exec(`DELETE FROM users WHERE id = ?`, id); err != nil {
		return false, err
	}
	return false, tx.Commit()
}

type HistoryEntry struct {
	At      string `json:"at"`
	Action  string `json:"action"`
	Details string `json:"details"`
	Actor   string `json:"actor"`
}

// StaffHistory reads FloCafe's audit_log staff rows; on schema v80, which has
// no audit_log, it falls back to the PIN login rows in auth_audit_log.
func StaffHistory(id string) ([]HistoryEntry, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	out := []HistoryEntry{}
	if tableExists(db, "audit_log") {
		rows, err := db.Query(`SELECT COALESCE(occurred_at, ''), action,
			COALESCE(details_json, ''), COALESCE(actor_name, '')
			FROM audit_log WHERE entity_type = 'staff' AND entity_id = ? ORDER BY id DESC LIMIT 50`, id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var e HistoryEntry
			if err := rows.Scan(&e.At, &e.Action, &e.Details, &e.Actor); err != nil {
				return nil, err
			}
			out = append(out, e)
		}
		return out, rows.Err()
	}
	if tableExists(db, "auth_audit_log") {
		rows, err := db.Query(`SELECT COALESCE(created_at, ''), event_type || ' ' || outcome,
			COALESCE(details_json, ''), COALESCE(ip_address, '')
			FROM auth_audit_log WHERE user_id = ? ORDER BY id DESC LIMIT 50`, id)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var e HistoryEntry
			if err := rows.Scan(&e.At, &e.Action, &e.Details, &e.Actor); err != nil {
				return nil, err
			}
			out = append(out, e)
		}
		return out, rows.Err()
	}
	return out, nil
}

// recordStaffAudit writes FloCafe's audit_log row when this schema has the
// table (v161); v80 keeps no audit_log, so it writes nothing.
func recordStaffAudit(actorID, action string, member Member, details map[string]any) {
	db, err := store.Open()
	if err != nil {
		return
	}
	defer db.Close()
	if !tableExists(db, "audit_log") {
		return
	}
	var actorName, actorRole sql.NullString
	_ = db.QueryRow(`SELECT name, role FROM users WHERE id = ?`, actorID).Scan(&actorName, &actorRole)
	var detailsRaw any
	if len(details) > 0 {
		if b, err := json.Marshal(details); err == nil {
			detailsRaw = string(b)
		}
	}
	search := strings.ToLower(strings.Join([]string{action, member.Name, member.ID, actorName.String, actorRole.String}, " "))
	if len(search) > 2000 {
		search = search[:2000]
	}
	_, _ = db.Exec(`INSERT INTO audit_log (
		occurred_at, actor_type, actor_id, actor_name, actor_role, category, action,
		entity_type, entity_id, entity_name, severity, outcome, source, terminal,
		amount, order_ref, correlation_id, changes_json, details_json, search_text)
		VALUES (?, 'staff', ?, ?, ?, 'staff', ?, 'staff', ?, ?, 'info', 'success', 'pos', NULL,
		NULL, NULL, NULL, NULL, ?, ?)`,
		store.NowDB(), actorID, nullText(actorName), nullText(actorRole), action,
		member.ID, member.Name, detailsRaw, search)
}

func nullText(v sql.NullString) any {
	if !v.Valid {
		return nil
	}
	return v.String
}

func memberRole(id string) (string, error) {
	db, err := store.Open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	m, err := getMember(db, id)
	if err != nil {
		return "", err
	}
	return m.Role, nil
}
