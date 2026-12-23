package cashsessions_test

import (
	"database/sql"
	"testing"

	"app/cashsessions"
	"app/internal/testdb"
)

// The cases follow main/services/cash-variance.ts:28-52: no flag until the
// owner sets a tolerance, and the tolerance itself is still inside.
func TestCloseFlagsVarianceOutsideTolerance(t *testing.T) {
	for _, c := range []struct {
		tolerance string
		counted   int64
		flag      string
		stored    int64 // -1 = NULL
	}{
		{"", 5000, "", -1},
		{"1.5", 5000, "", -1},
		{"-5", 5000, "", -1},
		{"99999999999999999999", 5000, "", -1},
		{"100", 10100, "", 100},
		{"100", 10101, "over", 100},
		{"100", 9899, "short", 100},
		{" 0 ", 9999, "short", 0},
	} {
		dbFile := testdb.Copy(t)
		setSetting(t, dbFile, "cash_variance_tolerance_cents", c.tolerance)
		s, err := cashsessions.Open(ownerID, 10000)
		if err != nil {
			t.Fatal(err)
		}
		res, err := cashsessions.Close(ownerID, s.ID, c.counted, "")
		if err != nil {
			t.Fatal(err)
		}
		flag, tolerance, system := closureVariance(t, dbFile, res.ClosureID)
		if res.VarianceFlag != c.flag || flag.String != c.flag || flag.Valid != (c.flag != "") ||
			tolerance.Valid != (c.stored >= 0) || (tolerance.Valid && tolerance.Int64 != c.stored) || system != 0 {
			t.Errorf("tolerance %q counted %d: result %q, row flag=%v tolerance=%v system_closed=%d",
				c.tolerance, c.counted, res.VarianceFlag, flag, tolerance, system)
		}
	}
}

// A stale auto-close counts zero cash, so it is marked as a system close and
// never as short (main/routes/cash-sessions.ts:266).
func TestStaleAutoCloseIsMarkedNotFlagged(t *testing.T) {
	dbFile := testdb.Copy(t)
	setSetting(t, dbFile, "cash_variance_tolerance_cents", "0")
	stale, err := cashsessions.Open(ownerID, 10000)
	if err != nil {
		t.Fatal(err)
	}
	backdateSession(t, dbFile, stale.ID, 10)
	if _, err := cashsessions.Open(ownerID, 0); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var id int64
	if err := db.QueryRow(`SELECT closure_id FROM cash_sessions WHERE id = ?`, stale.ID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if flag, tolerance, system := closureVariance(t, dbFile, id); flag.Valid || !tolerance.Valid || system != 1 {
		t.Fatalf("flag=%v tolerance=%v system_closed=%d, want none, 0 and 1", flag, tolerance, system)
	}
}

func closureVariance(t *testing.T, dbFile string, id int64) (flag sql.NullString, tolerance sql.NullInt64, system int) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.QueryRow(`SELECT variance_flag, variance_tolerance_cents, COALESCE(system_closed, 0)
		FROM cash_closures WHERE id = ?`, id).Scan(&flag, &tolerance, &system); err != nil {
		t.Fatal(err)
	}
	return flag, tolerance, system
}
