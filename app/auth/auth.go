// Package auth checks staff PINs against FloCafe's bcrypt hashes, with the
// same lockout and auth_audit_log rows as FloCafe's PIN login.
package auth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"

	"app/store"

	"golang.org/x/crypto/bcrypt"
)

// FloCafe main/middleware/security.ts: 5 failed attempts lock for 15 minutes.
const (
	maxFailedAttempts = 5
	lockoutMinutes    = 15
	localIP           = "127.0.0.1"
)

type User struct {
	ID   string
	Name string
	Role string
}

type attempt struct {
	count       int
	lockedUntil time.Time
}

var (
	mu        sync.Mutex
	attempts  = map[string]attempt{}
	nowFunc   = time.Now
	auditOnce = map[string]bool{}
)

func resetLoginState() {
	mu.Lock()
	defer mu.Unlock()
	attempts = map[string]attempt{}
	auditOnce = map[string]bool{}
}

// VerifyPin checks a PIN against a FloCafe users.pin_hash (bcrypt, $2a$ or $2b$).
func VerifyPin(storedHash, pin string) bool {
	if storedHash == "" || pin == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(pin)) == nil
}

// ListPinUsers returns active staff with a PIN, in FloCafe's role order.
func ListPinUsers() ([]User, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, name, role FROM users
		WHERE is_active = 1 AND pin_hash IS NOT NULL
		ORDER BY CASE role
			WHEN 'owner' THEN 1 WHEN 'manager' THEN 2 WHEN 'cashier' THEN 3
			WHEN 'server' THEN 4 WHEN 'chef' THEN 5 ELSE 6 END,
			name COLLATE NOCASE ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Role); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func validPINFormat(pin string) bool {
	if len(pin) < 4 || len(pin) > 6 {
		return false
	}
	for i := 0; i < len(pin); i++ {
		if pin[i] < '0' || pin[i] > '9' {
			return false
		}
	}
	return true
}

// ensureAuditTable applies FloCafe migration 119's DDL on an older DB (v80).
func ensureAuditTable(db *sql.DB) error {
	var name string
	if err := db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'auth_audit_log'`).Scan(&name); err == nil {
		return nil
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS auth_audit_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id TEXT,
		event_type TEXT NOT NULL,
		outcome TEXT NOT NULL CHECK (outcome IN ('success', 'failure', 'rate_limited')),
		ip_address TEXT,
		details_json TEXT,
		created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
	)`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_auth_audit_log_user_created
		ON auth_audit_log(user_id, created_at, id)`)
	return err
}

func recordAudit(db *sql.DB, userID, outcome string, details map[string]any) error {
	if err := ensureAuditTable(db); err != nil {
		return err
	}
	var raw any
	if len(details) > 0 {
		b, err := json.Marshal(details)
		if err != nil {
			return err
		}
		raw = string(b)
	}
	_, err := db.Exec(`INSERT INTO auth_audit_log (user_id, event_type, outcome, ip_address, details_json, created_at)
		VALUES (?, 'pin_login', ?, ?, ?, ?)`, userID, outcome, localIP, raw, store.NowDB())
	return err
}

type lockResult struct {
	locked    bool
	waitMins  int
	remaining int
}

func checkLocked(userID string) lockResult {
	mu.Lock()
	defer mu.Unlock()
	rec, ok := attempts[userID]
	if !ok {
		return lockResult{}
	}
	now := nowFunc()
	if !rec.lockedUntil.IsZero() && rec.lockedUntil.After(now) {
		return lockResult{locked: true, waitMins: int(math.Ceil(rec.lockedUntil.Sub(now).Minutes()))}
	}
	if !rec.lockedUntil.IsZero() {
		delete(attempts, userID)
	}
	return lockResult{}
}

func recordFailure(userID string) int {
	mu.Lock()
	defer mu.Unlock()
	rec := attempts[userID]
	rec.count++
	if rec.count >= maxFailedAttempts {
		rec.lockedUntil = nowFunc().Add(lockoutMinutes * time.Minute)
	}
	attempts[userID] = rec
	remaining := maxFailedAttempts - rec.count
	if remaining < 0 {
		remaining = 0
	}
	return remaining
}

func clearFailures(userID string) {
	mu.Lock()
	defer mu.Unlock()
	delete(attempts, userID)
}

func lockedMessage(minutes int) error {
	if minutes < 1 {
		minutes = 1
	}
	return fmt.Errorf("Too many failed attempts. Try again in %d minutes.", minutes)
}

// SignIn verifies the PIN for one active user and returns that user. Failed
// attempts, lockouts and successes write FloCafe's auth_audit_log rows.
func SignIn(userID, pin string) (User, error) {
	if userID == "" || pin == "" {
		return User{}, errors.New("invalid PIN")
	}
	if lock := checkLocked(userID); lock.locked {
		db, err := store.Open()
		if err == nil {
			_ = recordAudit(db, userID, "rate_limited", map[string]any{"wait_minutes": lock.waitMins})
			db.Close()
		}
		return User{}, lockedMessage(lock.waitMins)
	}
	db, err := store.Open()
	if err != nil {
		return User{}, err
	}
	defer db.Close()

	var u User
	var active int
	var hash sql.NullString
	err = db.QueryRow(`SELECT id, name, role, is_active, pin_hash FROM users WHERE id = ?`, userID).
		Scan(&u.ID, &u.Name, &u.Role, &active, &hash)
	reason := ""
	matched := false
	switch {
	case err == sql.ErrNoRows:
		reason = "user_not_found"
	case err != nil:
		return User{}, err
	case !validPINFormat(pin):
		reason = "invalid_pin_format"
	case active != 1:
		reason = "user_inactive"
	case !hash.Valid || hash.String == "":
		reason = "pin_not_set"
	case !VerifyPin(hash.String, pin):
		reason = "invalid_pin"
	default:
		matched = true
	}
	if !matched {
		remaining := recordFailure(userID)
		_ = recordAudit(db, userID, "failure", map[string]any{
			"reason": reason, "attempts_remaining": remaining,
		})
		if remaining == 0 {
			return User{}, lockedMessage(lockoutMinutes)
		}
		if remaining < 4 {
			return User{}, fmt.Errorf("invalid PIN. %d attempt(s) remaining before lockout.", remaining)
		}
		return User{}, errors.New("invalid PIN")
	}
	clearFailures(userID)
	_ = recordAudit(db, userID, "success", map[string]any{"role": u.Role})
	return u, nil
}
