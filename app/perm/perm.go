// Package perm checks FloCafe's role permissions against the signed-in user in
// the database, the same way FloCafe's requirePermission middleware resolves
// the current user (shared/permissions.ts, main/services/authorization.ts at
// 78635ea7). The UI role map is only a mirror; every write re-checks here.
package perm

import (
	"database/sql"
	"errors"
	"fmt"

	"app/store"
)

type Actor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

var (
	owner        = []string{"owner"}
	ownerManager = []string{"owner", "manager"}
	ownerMgrCash = []string{"owner", "manager", "cashier"}
	sales        = []string{"owner", "manager", "cashier", "server"}
	allStaff     = []string{"owner", "manager", "cashier", "server", "chef"}
)

// permissionRoles mirrors the defaultRoles in FloCafe shared/permissions.ts.
var permissionRoles = func() map[string][]string {
	m := make(map[string][]string, len(Definitions))
	for _, d := range Definitions {
		m[d.ID] = d.DefaultRoles
	}
	return m
}()

// Lookup returns the active user row for an actor ID.
func Lookup(actorID string) (Actor, error) {
	if actorID == "" {
		return Actor{}, errors.New("Authentication required")
	}
	db, err := store.Open()
	if err != nil {
		return Actor{}, err
	}
	defer db.Close()
	var a Actor
	var active int
	err = db.QueryRow(`SELECT id, name, role, is_active FROM users WHERE id = ?`, actorID).
		Scan(&a.ID, &a.Name, &a.Role, &active)
	if err == sql.ErrNoRows {
		return Actor{}, errors.New("Authentication required")
	}
	if err != nil {
		return Actor{}, err
	}
	if active != 1 {
		return Actor{}, errors.New("Authentication required")
	}
	return a, nil
}

func hasRole(role string, roles []string) bool {
	for _, r := range roles {
		if r == role {
			return true
		}
	}
	return false
}

func tableExists(db *sql.DB, table string) bool {
	var name string
	return db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, table).Scan(&name) == nil
}

// overrideEffect reads FloCafe's sparse role/user permission override tables
// when the schema has them; older DBs have none and use the shipped defaults.
func overrideEffect(db *sql.DB, table, keyColumn, key, permission string) string {
	if !tableExists(db, table) {
		return ""
	}
	var effect string
	row := db.QueryRow(fmt.Sprintf(`SELECT effect FROM %s WHERE %s = ? AND permission_id = ?`, table, keyColumn), key, permission)
	if row.Scan(&effect) != nil {
		return ""
	}
	return effect
}

// Allowed reports whether the actor's current DB role may use a permission.
func Allowed(actorID, permission string) bool {
	roles, ok := permissionRoles[permission]
	if !ok {
		return false
	}
	a, err := Lookup(actorID)
	if err != nil {
		return false
	}
	return allowedFor(a, permission, roles)
}

func allowedFor(a Actor, permission string, roles []string) bool {
	// FloCafe protectedDecision: these two stay owner-only.
	if permission == "authorization.manage" || permission == "staff.privileged.manage" {
		return a.Role == "owner"
	}
	allowed := hasRole(a.Role, roles)
	def, ok := definitionByID[permission]
	if !ok || !def.Configurable {
		return allowed && ok
	}
	db, err := store.Open()
	if err != nil {
		return allowed
	}
	defer db.Close()
	// FloCafe resolveEffectivePermissions: a user override wins over the role
	// decision, then a role override over the shipped default
	// (main/services/authorization.ts:145-166).
	if effect := overrideEffect(db, "user_permission_overrides", "user_id", a.ID, permission); effect != "" {
		return effect == "allow"
	}
	if effect := overrideEffect(db, "role_permission_overrides", "role", a.Role, permission); effect != "" {
		return effect == "allow"
	}
	return allowed
}

// Require returns the actor when the current DB role may use permission.
func Require(actorID, permission string) (Actor, error) {
	roles, ok := permissionRoles[permission]
	if !ok {
		return Actor{}, fmt.Errorf("unknown permission %s", permission)
	}
	a, err := Lookup(actorID)
	if err != nil {
		return Actor{}, err
	}
	if !allowedFor(a, permission, roles) {
		return Actor{}, errors.New("Insufficient permissions")
	}
	return a, nil
}
