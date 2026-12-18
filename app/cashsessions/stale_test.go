package cashsessions_test

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"app/cashsessions"
	"app/internal/testdb"
)

func backdateSession(t *testing.T, dbFile string, id int64, days int) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	opened := time.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour).Format("2006-01-02 15:04:05")
	if _, err := db.Exec(`UPDATE cash_sessions SET opened_at = ? WHERE id = ?`, opened, id); err != nil {
		t.Fatal(err)
	}
	// The opening float movement is store activity too, so it ages with the session.
	if _, err := db.Exec(`UPDATE cash_drawer_movements SET created_at = ? WHERE cash_session_id = ?`, opened, id); err != nil {
		t.Fatal(err)
	}
}

func setSetting(t *testing.T, dbFile, key, value string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value); err != nil {
		t.Fatal(err)
	}
}

// TestOpenAutoClosesStaleSession mirrors FloCafe's stale auto-close on open
// (main/routes/cash-sessions.ts:220-264): an open session older than
// stale_session_days with no store activity since is closed with zero counted
// cash and a manager-review note, then the new shift opens.
func TestOpenAutoClosesStaleSession(t *testing.T) {
	dbFile := testdb.Copy(t)
	stale, err := cashsessions.Open(ownerID, 10000)
	if err != nil {
		t.Fatal(err)
	}
	backdateSession(t, dbFile, stale.ID, 10)
	next, err := cashsessions.Open(ownerID, 5000)
	if err != nil {
		t.Fatalf("open after stale session: %v", err)
	}
	if next.ID == stale.ID || next.OpeningFloatCents != 5000 || next.Status != "open" {
		t.Fatalf("new session = %+v", next)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var status, closedBy, closedAt, notes string
	var closureID int64
	if err := db.QueryRow(`SELECT status, COALESCE(closed_at,''), COALESCE(closed_by,''), COALESCE(closure_id,0)
		FROM cash_sessions WHERE id = ?`, stale.ID).Scan(&status, &closedAt, &closedBy, &closureID); err != nil {
		t.Fatal(err)
	}
	if status != "closed" || closedAt == "" || closedBy != ownerID || closureID == 0 {
		t.Fatalf("stale session status=%q closed_at=%q closed_by=%q closure_id=%d", status, closedAt, closedBy, closureID)
	}
	var scope string
	var counted, expected, variance int64
	if err := db.QueryRow(`SELECT scope, counted_cash_cents, expected_cash_cents, variance_cents, COALESCE(notes,'')
		FROM cash_closures WHERE id = ?`, closureID).Scan(&scope, &counted, &expected, &variance, &notes); err != nil {
		t.Fatal(err)
	}
	if scope != "session" || counted != 0 || expected != 10000 || variance != -10000 {
		t.Fatalf("closure scope=%q counted=%d expected=%d variance=%d", scope, counted, expected, variance)
	}
	if notes != "System auto-close: stale session, flagged for manager review" {
		t.Fatalf("closure notes = %q", notes)
	}
	var open int
	if err := db.QueryRow(`SELECT COUNT(*) FROM cash_sessions WHERE status = 'open'`).Scan(&open); err != nil {
		t.Fatal(err)
	}
	if open != 1 {
		t.Fatalf("open sessions = %d, want 1", open)
	}
}

// TestOpenKeepsStaleSessionWithRecentActivity: any store activity since the
// cutoff blocks the auto-close, so the open refuses like FloCafe's 409.
func TestOpenKeepsStaleSessionWithRecentActivity(t *testing.T) {
	dbFile := testdb.Copy(t)
	stale, err := cashsessions.Open(ownerID, 10000)
	if err != nil {
		t.Fatal(err)
	}
	backdateSession(t, dbFile, stale.ID, 10)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO cash_drawer_movements
		(business_date, movement_type, amount_cents, reason, created_by, created_at, cash_session_id)
		VALUES ('2026-12-16', 'pay_in', 100, 'float top-up', ?, ?, NULL)`,
		ownerID, time.Now().UTC().Format("2006-01-02 15:04:05")); err != nil {
		t.Fatal(err)
	}
	_, err = cashsessions.Open(ownerID, 5000)
	if err == nil || err.Error() != "A shift is already open" {
		t.Fatalf("open error = %v, want A shift is already open", err)
	}
	if got := sessionStatus(t, dbFile, stale.ID); got != "open" {
		t.Fatalf("stale session status = %q, want open", got)
	}
}

// TestOpenAutoCloseUsesStaleSessionDaysThreshold: the age rule reads the
// stale_session_days setting (main/routes/cash-sessions.ts:224-228).
func TestOpenAutoCloseUsesStaleSessionDaysThreshold(t *testing.T) {
	dbFile := testdb.Copy(t)
	if _, err := cashsessions.Open(ownerID, 0); err != nil {
		t.Fatal(err)
	}
	var staleID int64
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM cash_sessions WHERE status = 'open'`).Scan(&staleID); err != nil {
		t.Fatal(err)
	}
	db.Close()
	backdateSession(t, dbFile, staleID, 10)
	setSetting(t, dbFile, "stale_session_days", "30")
	if _, err := cashsessions.Open(ownerID, 0); err == nil || !strings.Contains(err.Error(), "A shift is already open") {
		t.Fatalf("open with 30 day threshold error = %v", err)
	}
	backdateSession(t, dbFile, staleID, 40)
	if _, err := cashsessions.Open(ownerID, 0); err != nil {
		t.Fatalf("open with 30 day threshold after 40 days: %v", err)
	}
	if got := sessionStatus(t, dbFile, staleID); got != "closed" {
		t.Fatalf("stale session status = %q, want closed", got)
	}
}
