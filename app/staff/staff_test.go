package staff

import (
	"app/internal/testdb"
	"database/sql"
	"strings"
	"testing"

	"app/auth"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func TestCreateEditDeactivateStaffWithPin(t *testing.T) {
	dbPath := copyDB(t)
	created, err := SaveMember(Input{
		Name: "  Asha Rao  ", Email: "Asha@Example.com", Password: "secret1",
		Role: "cashier", PIN: "2468",
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.Name != "Asha Rao" || created.Email != "asha@example.com" ||
		created.Role != "cashier" || !created.HasPIN || !created.Active {
		t.Fatalf("created = %+v", created)
	}
	// The PIN is stored as a bcrypt hash, never plaintext, and auth.SignIn accepts it.
	db, err := sql.Open("sqlite3", "file:"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	var pinHash, passwordHash string
	if err := db.QueryRow(`SELECT pin_hash, password FROM users WHERE id = ?`, created.ID).Scan(&pinHash, &passwordHash); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if pinHash == "2468" || !strings.HasPrefix(pinHash, "$2") || passwordHash == "secret1" {
		t.Fatalf("hashes not bcrypt: pin=%q password=%q", pinHash, passwordHash)
	}
	if !auth.VerifyPin(pinHash, "2468") {
		t.Fatal("hash does not verify 2468")
	}
	if _, err := auth.SignIn(created.ID, "2468"); err != nil {
		t.Fatalf("auth sign in with new PIN: %v", err)
	}

	// Edit: new name, email, role and PIN.
	updated, err := SaveMember(Input{
		ID: created.ID, Name: "Asha K Rao", Email: "asha.rao@example.com",
		Role: "manager", PIN: "13579",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Asha K Rao" || updated.Email != "asha.rao@example.com" ||
		updated.Role != "manager" || !updated.HasPIN {
		t.Fatalf("updated = %+v", updated)
	}
	if _, err := auth.SignIn(created.ID, "2468"); err == nil {
		t.Fatal("old PIN must stop working")
	}
	if _, err := auth.SignIn(created.ID, "13579"); err != nil {
		t.Fatalf("new PIN must work: %v", err)
	}

	// Deactivate: out of PIN users, cannot sign in.
	if err := SetActive(created.ID, false); err != nil {
		t.Fatal(err)
	}
	users, err := auth.ListPinUsers()
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range users {
		if u.ID == created.ID {
			t.Fatalf("inactive member still listed: %+v", users)
		}
	}
	if _, err := auth.SignIn(created.ID, "13579"); err == nil {
		t.Fatal("inactive member must not sign in")
	}
	if err := SetActive(created.ID, true); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.SignIn(created.ID, "13579"); err != nil {
		t.Fatalf("reactivated member: %v", err)
	}
}

func TestStaffValidation(t *testing.T) {
	copyDB(t)
	cases := []struct {
		name string
		in   Input
		want string
	}{
		{"missing name", Input{Email: "a@b.co", Password: "pass", Role: "cashier"}, "required"},
		{"bad email", Input{Name: "A", Email: "nope", Password: "pass", Role: "cashier"}, "valid email"},
		{"short password", Input{Name: "A", Email: "a@b.co", Password: "abc", Role: "cashier"}, "at least 4"},
		{"bad role", Input{Name: "A", Email: "a@b.co", Password: "pass", Role: "wizard"}, "role must be"},
		{"bad pin length", Input{Name: "A", Email: "a@b.co", Password: "pass", Role: "cashier", PIN: "123"}, "PIN must be"},
		{"bad pin letters", Input{Name: "A", Email: "a@b.co", Password: "pass", Role: "cashier", PIN: "12a4"}, "PIN must be"},
	}
	for _, tc := range cases {
		_, err := SaveMember(tc.in)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: err = %v, want %q", tc.name, err, tc.want)
		}
	}
	m, err := SaveMember(Input{Name: "A", Email: "dup@b.co", Password: "pass", Role: "cashier"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveMember(Input{Name: "B", Email: "DUP@b.co", Password: "pass", Role: "server"}); err == nil {
		t.Fatal("expected duplicate email error")
	}
	// Last active owner cannot be deactivated or demoted.
	if err := SetActive(ownerID, false); err == nil {
		t.Fatal("expected last owner deactivate error")
	}
	if _, err := SaveMember(Input{ID: ownerID, Role: "manager"}); err == nil {
		t.Fatal("expected last owner demote error")
	}
	if _, err := SaveMember(Input{ID: m.ID, Name: "A2"}); err != nil {
		t.Fatalf("update without password/pin: %v", err)
	}
}

// FloCafe staff actions: reset PIN and password, history, delete/archive and
// reactivate (main/routes/staff.ts:489-726, main/services/removal/people.ts:250).
func TestStaffResetHistoryDeleteReactivate(t *testing.T) {
	dbPath := copyDB(t)
	created, err := SaveStaffAs(ownerID, Input{
		Name: "Action Staff", Email: "action@example.com", Password: "secret1", Role: "cashier", PIN: "2468",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ResetStaffPINAs(ownerID, created.ID, "5555"); err != nil {
		t.Fatalf("reset PIN: %v", err)
	}
	if _, err := auth.SignIn(created.ID, "2468"); err == nil {
		t.Fatal("old PIN must stop working")
	}
	if _, err := auth.SignIn(created.ID, "5555"); err != nil {
		t.Fatalf("new PIN must work: %v", err)
	}
	if _, err := ResetStaffPasswordAs(ownerID, created.ID, "newpass1"); err != nil {
		t.Fatalf("reset password: %v", err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	var passwordHash string
	if err := db.QueryRow(`SELECT password FROM users WHERE id = ?`, created.ID).Scan(&passwordHash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(passwordHash, "$2") || passwordHash == "newpass1" {
		t.Fatalf("password hash = %q", passwordHash)
	}
	// A manager cannot reset credentials (staff.credentials.reset is owner-only).
	if _, err := db.Exec(`INSERT INTO users (id, name, email, password, role, is_active, created_at, updated_at)
		VALUES ('manager-staff-test', 'Manager', 'mgr@example.com', 'x', 'manager', 1, datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	if _, err := ResetStaffPINAs("manager-staff-test", created.ID, "9999"); err == nil {
		t.Fatal("manager must not reset a PIN")
	}
	if _, err := SaveStaffAs("manager-staff-test", Input{ID: created.ID, PIN: "9999"}); err == nil {
		t.Fatal("manager must not save a new PIN")
	}
	hist, err := StaffHistoryAs(ownerID, created.ID)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(hist) == 0 {
		t.Fatal("history is empty after create, reset and sign in")
	}
	// A staff member with activity (the sign-in above) is archived, not deleted.
	if err := RemoveStaffAs(ownerID, created.ID); err != nil {
		t.Fatalf("delete staff: %v", err)
	}
	list, err := ListStaffAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	archivedAfterSignIn := false
	for _, m := range list {
		if m.ID == created.ID && !m.Active {
			archivedAfterSignIn = true
		}
	}
	if !archivedAfterSignIn {
		t.Fatal("staff with sign-in history must be archived, not deleted")
	}
	// A staff member with no activity at all is deleted from users.
	never, err := SaveStaffAs(ownerID, Input{
		Name: "Never Signed In", Email: "never@example.com", Password: "secret1", Role: "cashier",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := RemoveStaffAs(ownerID, never.ID); err != nil {
		t.Fatalf("delete never-signed staff: %v", err)
	}
	list, err = ListStaffAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range list {
		if m.ID == never.ID {
			t.Fatal("staff with no activity must be deleted")
		}
	}
	// Own account cannot be deleted.
	if err := RemoveStaffAs(ownerID, ownerID); err == nil {
		t.Fatal("owner must not delete own account")
	}
	// A staff member with orders is archived, then reactivated.
	withOrders, err := SaveStaffAs(ownerID, Input{
		Name: "Orders Staff", Email: "orders.staff@example.com", Password: "secret1", Role: "server",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO orders (order_number, type, user_id, total, created_at, updated_at)
		VALUES ('ST-1', 'dine_in', ?, 100, '2026-12-15 10:00:00', '2026-12-15 10:00:00')`, withOrders.ID); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if err := RemoveStaffAs(ownerID, withOrders.ID); err != nil {
		t.Fatalf("archive staff: %v", err)
	}
	list, err = ListStaffAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	archived := false
	for _, m := range list {
		if m.ID == withOrders.ID && !m.Active {
			archived = true
		}
	}
	if !archived {
		t.Fatal("staff with orders must be archived, not deleted")
	}
	if err := SetStaffActiveAs(ownerID, withOrders.ID, true); err != nil {
		t.Fatalf("reactivate: %v", err)
	}
}
