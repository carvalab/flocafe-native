package auth

import (
	"app/internal/testdb"
	"database/sql"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// flocafePin1234 comes from app/scripts/pin-hash-from-flocafe.ts 1234 (bcryptjs, 10 rounds).
const flocafePin1234 = "$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC"

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func copyDB(t *testing.T) string {
	t.Helper()
	dst := testdb.Copy(t)
	db, err := sql.Open("sqlite3", "file:"+dst)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE users SET pin_hash = ? WHERE id = ?`, flocafePin1234, ownerID); err != nil {
		t.Fatal(err)
	}
	// Inactive users with a hash stay out of the staff list.
	if _, err := db.Exec(`UPDATE users SET pin_hash = ? WHERE id = 'user-demo-manager'`, flocafePin1234); err != nil {
		t.Fatal(err)
	}
	return dst
}

func TestSignInWithFloCafePinHash(t *testing.T) {
	copyDB(t)
	users, err := ListPinUsers()
	if err != nil {
		t.Fatal(err)
	}
	foundOwner := false
	for _, u := range users {
		if u.ID == "user-demo-manager" {
			t.Fatalf("inactive user listed: %+v", users)
		}
		if u.ID == ownerID {
			foundOwner = true
			if u.Name != "Demo Owner" || u.Role != "owner" {
				t.Fatalf("owner = %+v", u)
			}
		}
	}
	if !foundOwner {
		t.Fatalf("owner missing from pin users = %+v", users)
	}
	user, err := SignIn(ownerID, "1234")
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != ownerID || user.Name != "Demo Owner" || user.Role != "owner" {
		t.Fatalf("signed in = %+v", user)
	}
}

func TestSignInRejectsWrongPinAndUnknownUser(t *testing.T) {
	copyDB(t)
	if _, err := SignIn(ownerID, "0000"); err == nil {
		t.Fatal("expected wrong PIN error")
	}
	if _, err := SignIn(ownerID, ""); err == nil {
		t.Fatal("expected empty PIN error")
	}
	if _, err := SignIn("no-such-user", "1234"); err == nil {
		t.Fatal("expected unknown user error")
	}
	if _, err := SignIn("user-demo-manager", "1234"); err == nil {
		t.Fatal("expected inactive user error")
	}
}

func TestVerifyPinChecksFormat(t *testing.T) {
	if !VerifyPin(flocafePin1234, "1234") {
		t.Fatal("FloCafe hash should verify 1234")
	}
	if VerifyPin(flocafePin1234, "1235") {
		t.Fatal("wrong PIN should fail")
	}
	if VerifyPin("", "1234") || VerifyPin("not-a-hash", "1234") {
		t.Fatal("bad hash should fail")
	}
}

func auditRows(t *testing.T, dbPath string) []struct {
	UserID  sql.NullString
	Event   string
	Outcome string
	IP      sql.NullString
	Details sql.NullString
} {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(`SELECT user_id, event_type, outcome, ip_address, details_json
		FROM auth_audit_log ORDER BY id`)
	if err != nil {
		t.Fatalf("auth_audit_log missing or unreadable: %v", err)
	}
	defer rows.Close()
	var out []struct {
		UserID  sql.NullString
		Event   string
		Outcome string
		IP      sql.NullString
		Details sql.NullString
	}
	for rows.Next() {
		var r struct {
			UserID  sql.NullString
			Event   string
			Outcome string
			IP      sql.NullString
			Details sql.NullString
		}
		if err := rows.Scan(&r.UserID, &r.Event, &r.Outcome, &r.IP, &r.Details); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func detailsEqual(raw, want string) bool {
	var a, b any
	if json.Unmarshal([]byte(raw), &a) != nil || json.Unmarshal([]byte(want), &b) != nil {
		return false
	}
	ab, _ := json.Marshal(a)
	bb, _ := json.Marshal(b)
	return string(ab) == string(bb)
}

func TestSignInWritesAuditRowsLikeFloCafe(t *testing.T) {
	dbPath := copyDB(t)
	resetLoginState()
	if _, err := SignIn(ownerID, "1234"); err != nil {
		t.Fatal(err)
	}
	if _, err := SignIn(ownerID, "0000"); err == nil {
		t.Fatal("expected wrong PIN error")
	}
	rows := auditRows(t, dbPath)
	if len(rows) != 2 {
		t.Fatalf("audit rows = %d, want 2: %+v", len(rows), rows)
	}
	if rows[0].UserID.String != ownerID || rows[0].Event != "pin_login" || rows[0].Outcome != "success" {
		t.Fatalf("success row = %+v", rows[0])
	}
	if rows[0].IP.String == "" || !detailsEqual(rows[0].Details.String, `{"role":"owner"}`) {
		t.Fatalf("success details = %q ip=%q", rows[0].Details.String, rows[0].IP.String)
	}
	if rows[1].Outcome != "failure" || !detailsEqual(rows[1].Details.String, `{"reason":"invalid_pin","attempts_remaining":4}`) {
		t.Fatalf("failure row = %+v details=%q", rows[1], rows[1].Details.String)
	}
}

func TestSignInLockoutAfterFiveFailures(t *testing.T) {
	dbPath := copyDB(t)
	resetLoginState()
	fakeNow := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	nowFunc = func() time.Time { return fakeNow }
	defer func() { nowFunc = time.Now }()

	for i := 1; i <= 4; i++ {
		_, err := SignIn(ownerID, "0000")
		if err == nil || !strings.Contains(err.Error(), "invalid PIN") {
			t.Fatalf("attempt %d err = %v", i, err)
		}
	}
	// Fifth wrong PIN locks the user for 15 minutes.
	_, err := SignIn(ownerID, "0000")
	if err == nil || !strings.Contains(err.Error(), "Try again in 15 minutes") {
		t.Fatalf("fifth attempt err = %v", err)
	}
	// While locked, even the right PIN is refused and audited as rate_limited.
	_, err = SignIn(ownerID, "1234")
	if err == nil || !strings.Contains(err.Error(), "Try again in 15 minutes") {
		t.Fatalf("locked attempt err = %v", err)
	}
	rows := auditRows(t, dbPath)
	if len(rows) != 6 {
		t.Fatalf("audit rows = %d, want 6", len(rows))
	}
	for i, want := range []string{"4", "3", "2", "1", "0"} {
		if rows[i].Outcome != "failure" || !strings.Contains(rows[i].Details.String, `"attempts_remaining":`+want) {
			t.Fatalf("row %d = %+v", i, rows[i])
		}
	}
	if rows[5].Outcome != "rate_limited" || !detailsEqual(rows[5].Details.String, `{"wait_minutes":15}`) {
		t.Fatalf("rate limited row = %+v details=%q", rows[5], rows[5].Details.String)
	}

	// After the lockout window, the right PIN signs in and clears the counter.
	fakeNow = fakeNow.Add(16 * time.Minute)
	if _, err := SignIn(ownerID, "1234"); err != nil {
		t.Fatalf("after lockout: %v", err)
	}
	rows = auditRows(t, dbPath)
	if rows[len(rows)-1].Outcome != "success" {
		t.Fatalf("last row = %+v", rows[len(rows)-1])
	}
}

func TestSignInFailureReasons(t *testing.T) {
	dbPath := copyDB(t)
	resetLoginState()
	nowFunc = time.Now
	if _, err := SignIn("no-such-user", "1234"); err == nil {
		t.Fatal("expected unknown user error")
	}
	if _, err := SignIn("user-demo-manager", "1234"); err == nil {
		t.Fatal("expected inactive user error")
	}
	rows := auditRows(t, dbPath)
	if !strings.Contains(rows[0].Details.String, `"reason":"user_not_found"`) {
		t.Fatalf("unknown user row = %+v", rows[0])
	}
	if !strings.Contains(rows[1].Details.String, `"reason":"user_inactive"`) {
		t.Fatalf("inactive user row = %+v", rows[1])
	}
}
