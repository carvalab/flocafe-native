package perm

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"

	"app/store"
)

// Override is one row of FloCafe's sparse override tables (main/db.ts:9650).
type Override struct {
	PermissionId string `json:"permissionId"`
	Effect       string `json:"effect"`
}

type PermissionValue struct {
	PermissionId   string `json:"permissionId"`
	Area           string `json:"area"`
	DefaultAllowed bool   `json:"default_allowed"`
	Allowed        bool   `json:"allowed"`
	Configurable   bool   `json:"configurable"`
	Source         string `json:"source"`
}

type Matrix struct {
	Role        string            `json:"role,omitempty"`
	UserId      string            `json:"userId,omitempty"`
	Overrides   []Override        `json:"overrides"`
	Permissions []PermissionValue `json:"permissions"`
}

var roleKeys = []string{"owner", "manager", "cashier", "server", "chef"}

func validRole(role string) bool {
	for _, r := range roleKeys {
		if r == role {
			return true
		}
	}
	return false
}

// ensureOverrideTables applies FloCafe migration 93's DDL on an older DB (v80)
// so the override rows have a home in FloCafe's own tables.
func ensureOverrideTables(db *sql.DB) error {
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS role_permission_overrides (
			role TEXT NOT NULL,
			permission_id TEXT NOT NULL,
			effect TEXT NOT NULL CHECK (effect IN ('allow', 'deny')),
			updated_by TEXT NOT NULL REFERENCES users(id),
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (role, permission_id)
		);
		CREATE INDEX IF NOT EXISTS idx_role_permission_overrides_role ON role_permission_overrides(role);
		CREATE TABLE IF NOT EXISTS user_permission_overrides (
			user_id TEXT NOT NULL REFERENCES users(id),
			permission_id TEXT NOT NULL,
			effect TEXT NOT NULL CHECK (effect IN ('allow', 'deny')),
			updated_by TEXT NOT NULL REFERENCES users(id),
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
			PRIMARY KEY (user_id, permission_id)
		);
		CREATE INDEX IF NOT EXISTS idx_user_permission_overrides_user ON user_permission_overrides(user_id);
		CREATE TABLE IF NOT EXISTS authorization_audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_id TEXT NOT NULL,
			actor_user_id TEXT NOT NULL REFERENCES users(id),
			target_type TEXT NOT NULL CHECK (target_type IN ('role', 'user')),
			target_id TEXT NOT NULL,
			permission_id TEXT NOT NULL,
			previous_effect TEXT CHECK (previous_effect IS NULL OR previous_effect IN ('allow', 'deny')),
			next_effect TEXT CHECK (next_effect IS NULL OR next_effect IN ('allow', 'deny')),
			details_json TEXT,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		CREATE INDEX IF NOT EXISTS idx_authorization_audit_created ON authorization_audit_log(created_at, id);
		CREATE INDEX IF NOT EXISTS idx_authorization_audit_target ON authorization_audit_log(target_type, target_id, id);
	`); err != nil {
		return err
	}
	return nil
}

func readOverrides(db *sql.DB, table, keyColumn, key string) (map[string]string, error) {
	out := map[string]string{}
	if !tableExists(db, table) {
		return out, nil
	}
	rows, err := db.Query(fmt.Sprintf(`SELECT permission_id, effect FROM %s WHERE %s = ? ORDER BY permission_id`, table, keyColumn), key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, effect string
		if err := rows.Scan(&id, &effect); err != nil {
			return nil, err
		}
		if _, ok := definitionByID[id]; ok {
			out[id] = effect
		}
	}
	return out, rows.Err()
}

func decision(role, permission string, roleOverrides, userOverrides map[string]string) (bool, string) {
	def := definitionByID[permission]
	if permission == "authorization.manage" || permission == "staff.privileged.manage" {
		return role == "owner", "protected_rule"
	}
	if effect, ok := userOverrides[permission]; ok && effect != "" {
		return effect == "allow", "user_override"
	}
	if def.Configurable {
		if effect, ok := roleOverrides[permission]; ok && effect != "" {
			return effect == "allow", "role_override"
		}
	}
	return hasRole(role, def.DefaultRoles), "shipped_default"
}

func buildMatrix(role string, roleOverrides, userOverrides map[string]string) Matrix {
	m := Matrix{Overrides: []Override{}, Permissions: make([]PermissionValue, 0, len(Definitions))}
	for _, d := range Definitions {
		allowed, source := decision(role, d.ID, roleOverrides, userOverrides)
		m.Permissions = append(m.Permissions, PermissionValue{
			PermissionId: d.ID, Area: d.Area, DefaultAllowed: hasRole(role, d.DefaultRoles),
			Allowed: allowed, Configurable: d.Configurable, Source: source,
		})
	}
	return m
}

func overrideList(overrides map[string]string) []Override {
	out := []Override{}
	for _, d := range Definitions {
		if d.Configurable {
			if effect, ok := overrides[d.ID]; ok && effect != "" {
				out = append(out, Override{PermissionId: d.ID, Effect: effect})
			}
		}
	}
	return out
}

func validateOverrides(in []Override) (map[string]string, error) {
	out := map[string]string{}
	for _, o := range in {
		def, ok := definitionByID[o.PermissionId]
		if !ok || !def.Configurable || (o.Effect != "allow" && o.Effect != "deny") {
			return nil, errors.New("Invalid permission overrides")
		}
		if _, dup := out[o.PermissionId]; dup {
			return nil, errors.New("Invalid permission overrides")
		}
		out[o.PermissionId] = o.Effect
	}
	return out, nil
}

func newBatchID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func writeOverrides(db *sql.DB, actorID, targetType, targetID, table, keyColumn string, next map[string]string) error {
	if _, ok := definitionByID["authorization.manage"]; !ok {
		return errors.New("permission catalog missing")
	}
	// FloCafe reads the current rows before replacing them for the audit diff
	// (main/routes/authorization.ts:282-294, 346-357).
	previous, err := readOverrides(db, table, keyColumn, targetID)
	if err != nil {
		return err
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := store.NowDB()
	batch := newBatchID()
	for _, d := range Definitions {
		// Delete only what this app knows: a FloCafe row such as coupons.redeem stays.
		if _, err := tx.Exec(fmt.Sprintf(`DELETE FROM %s WHERE %s = ? AND permission_id = ?`, table, keyColumn), targetID, d.ID); err != nil {
			return err
		}
		effect, ok := next[d.ID]
		if !ok {
			continue
		}
		if _, err := tx.Exec(fmt.Sprintf(`INSERT INTO %s (%s, permission_id, effect, updated_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`, table, keyColumn), targetID, d.ID, effect, actorID, now, now); err != nil {
			return err
		}
		if previous[d.ID] != effect {
			var prev any
			if p := previous[d.ID]; p != "" {
				prev = p
			}
			if _, err := tx.Exec(`INSERT INTO authorization_audit_log
				(batch_id, actor_user_id, target_type, target_id, permission_id, previous_effect, next_effect, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, batch, actorID, targetType, targetID, d.ID, prev, effect, now); err != nil {
				return err
			}
		}
	}
	for id, effect := range previous {
		_, still := next[id]
		if !still {
			if _, err := tx.Exec(`INSERT INTO authorization_audit_log
				(batch_id, actor_user_id, target_type, target_id, permission_id, previous_effect, next_effect, created_at)
				VALUES (?, ?, ?, ?, ?, ?, NULL, ?)`, batch, actorID, targetType, targetID, id, effect, now); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func roleMatrix(db *sql.DB, role string) (Matrix, error) {
	ro, err := readOverrides(db, "role_permission_overrides", "role", role)
	if err != nil {
		return Matrix{}, err
	}
	m := buildMatrix(role, ro, nil)
	m.Role = role
	m.Overrides = overrideList(ro)
	return m, nil
}

func userMatrix(db *sql.DB, userID string) (Matrix, error) {
	var role string
	err := db.QueryRow(`SELECT role FROM users WHERE id = ?`, userID).Scan(&role)
	if err == sql.ErrNoRows || (err == nil && !validRole(role)) {
		return Matrix{}, errors.New("Staff member not found")
	}
	if err != nil {
		return Matrix{}, err
	}
	ro, err := readOverrides(db, "role_permission_overrides", "role", role)
	if err != nil {
		return Matrix{}, err
	}
	uo, err := readOverrides(db, "user_permission_overrides", "user_id", userID)
	if err != nil {
		return Matrix{}, err
	}
	m := buildMatrix(role, ro, uo)
	m.UserId = userID
	m.Overrides = overrideList(uo)
	return m, nil
}

func GetRoleMatrixAs(actorID, role string) (Matrix, error) {
	if _, err := Require(actorID, "authorization.manage"); err != nil {
		return Matrix{}, err
	}
	if !validRole(role) {
		return Matrix{}, errors.New("Invalid role")
	}
	db, err := store.Open()
	if err != nil {
		return Matrix{}, err
	}
	defer db.Close()
	return roleMatrix(db, role)
}

func SetRoleOverridesAs(actorID, role string, overrides []Override) (Matrix, error) {
	if _, err := Require(actorID, "authorization.manage"); err != nil {
		return Matrix{}, err
	}
	if !validRole(role) {
		return Matrix{}, errors.New("Invalid role")
	}
	next, err := validateOverrides(overrides)
	if err != nil {
		return Matrix{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Matrix{}, err
	}
	defer db.Close()
	if err := ensureOverrideTables(db); err != nil {
		return Matrix{}, err
	}
	if err := writeOverrides(db, actorID, "role", role, "role_permission_overrides", "role", next); err != nil {
		return Matrix{}, err
	}
	return roleMatrix(db, role)
}

func GetUserMatrixAs(actorID, userID string) (Matrix, error) {
	if _, err := Require(actorID, "authorization.manage"); err != nil {
		return Matrix{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Matrix{}, err
	}
	defer db.Close()
	return userMatrix(db, userID)
}

func SetUserOverridesAs(actorID, userID string, overrides []Override) (Matrix, error) {
	if _, err := Require(actorID, "authorization.manage"); err != nil {
		return Matrix{}, err
	}
	next, err := validateOverrides(overrides)
	if err != nil {
		return Matrix{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Matrix{}, err
	}
	defer db.Close()
	if _, err := userMatrix(db, userID); err != nil {
		return Matrix{}, err
	}
	if err := ensureOverrideTables(db); err != nil {
		return Matrix{}, err
	}
	if err := writeOverrides(db, actorID, "user", userID, "user_permission_overrides", "user_id", next); err != nil {
		return Matrix{}, err
	}
	return userMatrix(db, userID)
}
