package cashsessions_test

import (
	"database/sql"
	"testing"
	"time"

	"app/cashsessions"
	"app/internal/testdb"
)

// expectedBusinessDate is FloCafe's sessionBusinessDate
// (main/services/cash-day-close-guards.ts:25-34): the session's opened_at in
// the tenant timezone, shifted by business_day_start_time.
func expectedBusinessDate(t *testing.T, dbFile, opened string) string {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var tz, start string
	_ = db.QueryRow(`SELECT value FROM settings WHERE key = 'timezone'`).Scan(&tz)
	_ = db.QueryRow(`SELECT value FROM settings WHERE key = 'business_day_start_time'`).Scan(&start)
	if tz == "" {
		tz = "UTC"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	at, err := time.ParseInLocation("2006-01-02 15:04:05", opened, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	local := at.In(loc)
	if len(start) == 5 && start[2] == ':' {
		if d, err := time.Parse("15:04", start); err == nil {
			local = local.Add(-time.Duration(d.Hour())*time.Hour - time.Duration(d.Minute())*time.Minute)
		}
	}
	return local.Format("2006-01-02")
}

// TestAutoCloseClosureUsesSessionBusinessDate: a stale shift from days ago is
// closed with the business date of its own opened_at, not today's date, so it
// does not land on today's daily report (FloCafe closeSessionTxn
// main/routes/cash-sessions.ts:130).
func TestAutoCloseClosureUsesSessionBusinessDate(t *testing.T) {
	dbFile := testdb.Copy(t)
	stale, err := cashsessions.Open(ownerID, 10000)
	if err != nil {
		t.Fatal(err)
	}
	opened := time.Now().UTC().Add(-8 * 24 * time.Hour).Format("2006-01-02 15:04:05")
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE cash_sessions SET opened_at = ? WHERE id = ?`, opened, stale.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE cash_drawer_movements SET created_at = ? WHERE cash_session_id = ?`, opened, stale.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := cashsessions.Open(ownerID, 0); err != nil {
		t.Fatalf("open after stale session: %v", err)
	}
	var closureID int64
	if err := db.QueryRow(`SELECT closure_id FROM cash_sessions WHERE id = ?`, stale.ID).Scan(&closureID); err != nil {
		t.Fatal(err)
	}
	var businessDate string
	if err := db.QueryRow(`SELECT business_date FROM cash_closures WHERE id = ?`, closureID).Scan(&businessDate); err != nil {
		t.Fatal(err)
	}
	want := expectedBusinessDate(t, dbFile, opened)
	db.Close()
	if businessDate != want {
		t.Fatalf("closure business_date = %q, want %q (session opened %s)", businessDate, want, opened)
	}
	today := expectedBusinessDate(t, dbFile, time.Now().UTC().Format("2006-01-02 15:04:05"))
	if businessDate == today {
		t.Fatalf("closure business_date %q is today's date, want the session's date", businessDate)
	}
}

// TestCloseClosureUsesSessionBusinessDate pins the same rule on the manual
// close path, which shares closeSessionTx.
func TestCloseClosureUsesSessionBusinessDate(t *testing.T) {
	dbFile := testdb.Copy(t)
	session, err := cashsessions.Open(ownerID, 10000)
	if err != nil {
		t.Fatal(err)
	}
	opened := time.Now().UTC().Add(-2 * 24 * time.Hour).Format("2006-01-02 15:04:05")
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE cash_sessions SET opened_at = ? WHERE id = ?`, opened, session.ID); err != nil {
		t.Fatal(err)
	}
	closed, err := cashsessions.Close(ownerID, session.ID, 10000, "counted")
	if err != nil {
		t.Fatal(err)
	}
	var businessDate string
	if err := db.QueryRow(`SELECT business_date FROM cash_closures WHERE id = ?`, closed.ClosureID).Scan(&businessDate); err != nil {
		t.Fatal(err)
	}
	want := expectedBusinessDate(t, dbFile, opened)
	db.Close()
	if businessDate != want {
		t.Fatalf("closure business_date = %q, want %q", businessDate, want)
	}
}
