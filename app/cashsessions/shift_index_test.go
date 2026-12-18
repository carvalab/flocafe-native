package cashsessions_test

import (
	"database/sql"
	"strings"
	"testing"

	"app/cashsessions"
	"app/internal/testdb"
)

// FloCafe v161 allows one open shift per staff when one_shift_per_staff is on.
// The MVP's old global cash_sessions_one_open index blocked the second staff.
func TestOneShiftPerStaffAllowsTwoOpenSessions(t *testing.T) {
	dbFile := testdb.Copy(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at)
		VALUES ('one_shift_per_staff', 'true', datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = 'true'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE users SET is_active = 1 WHERE id = 'user-demo-manager'`); err != nil {
		t.Fatal(err)
	}

	first, err := cashsessions.Open(ownerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	second, err := cashsessions.Open("user-demo-manager", 0)
	if err != nil {
		t.Fatalf("second staff open with one_shift_per_staff: %v", err)
	}
	if first.ID == second.ID || second.OpenedBy != "user-demo-manager" {
		t.Fatalf("sessions = first %+v, second %+v", first, second)
	}
	if _, err := cashsessions.Open(ownerID, 0); err == nil || !strings.Contains(err.Error(), "already have an open shift") {
		t.Fatalf("same staff second open err = %v", err)
	}
}
