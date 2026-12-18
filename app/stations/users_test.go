package stations

import (
	"database/sql"
	"strings"
	"testing"
)

// addUser creates a login row for the station assignment tests.
func addUser(t *testing.T, db *sql.DB, id, name, role string, active int) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO users (id, name, email, password, role, is_active)
		VALUES (?, ?, ?, 'x', ?, ?)`, id, name, id+"@example.com", role, active); err != nil {
		t.Fatal(err)
	}
}

func names(users []StationUser) string {
	out := make([]string, len(users))
	for i, u := range users {
		out[i] = u.Name
	}
	return strings.Join(out, ",")
}

func configured(t *testing.T, db *sql.DB, userID string) int {
	t.Helper()
	var v int
	if err := db.QueryRow(`SELECT station_assignments_configured FROM users WHERE id = ?`, userID).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestSetStationUsersAssignsActiveChefs(t *testing.T) {
	db := openTestDB(t)
	addUser(t, db, "chef-1", "Ana", "chef", 1)
	addUser(t, db, "chef-2", "Beto", "chef", 1)
	station, err := Save(StationInput{Name: "Grill"})
	if err != nil {
		t.Fatal(err)
	}

	users, err := SetStationUsers(station.ID, []string{"chef-1", "chef-2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 2 || names(users) != "Ana,Beto" {
		t.Fatalf("returned users = %q", names(users))
	}
	if users[0].Role != "chef" || users[0].ID != "chef-1" {
		t.Fatalf("user row = %+v", users[0])
	}
	if configured(t, db, "chef-1") != 1 || configured(t, db, "chef-2") != 1 {
		t.Fatal("station_assignments_configured not set for new assignments")
	}
	got, err := Get(station.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Users) != 2 {
		t.Fatalf("station detail users = %q", names(got.Users))
	}
}

func TestSetStationUsersReplacesAllAndMarksPrevious(t *testing.T) {
	db := openTestDB(t)
	addUser(t, db, "chef-1", "Ana", "chef", 1)
	addUser(t, db, "chef-2", "Beto", "chef", 1)
	station, err := Save(StationInput{Name: "Bar"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SetStationUsers(station.ID, []string{"chef-1"}); err != nil {
		t.Fatal(err)
	}
	users, err := SetStationUsers(station.ID, []string{"chef-2"})
	if err != nil {
		t.Fatal(err)
	}
	if names(users) != "Beto" {
		t.Fatalf("after replace users = %q", names(users))
	}
	if configured(t, db, "chef-1") != 1 {
		t.Fatal("previous assignment must keep station_assignments_configured = 1")
	}
	var rows int
	if err := db.QueryRow(`SELECT COUNT(*) FROM station_users WHERE station_id = ?`, station.ID).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Fatalf("station_users rows = %d, want 1", rows)
	}
	users, err = SetStationUsers(station.ID, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if len(users) != 0 {
		t.Fatalf("empty assignment users = %q", names(users))
	}
}

func TestSetStationUsersValidation(t *testing.T) {
	db := openTestDB(t)
	addUser(t, db, "chef-1", "Ana", "chef", 1)
	addUser(t, db, "chef-off", "Old Chef", "chef", 0)
	addUser(t, db, "mgr-1", "Mia", "manager", 1)
	station, err := Save(StationInput{Name: "Grill"})
	if err != nil {
		t.Fatal(err)
	}

	const badList = "user_ids must contain at most 100 valid user IDs"
	tooMany := make([]string, 101)
	for i := range tooMany {
		tooMany[i] = "chef-1"
	}
	cases := []struct {
		name string
		id   string
		ids  []string
		want string
	}{
		{"too many", station.ID, tooMany, badList},
		{"empty id", station.ID, []string{""}, badList},
		{"long id", station.ID, []string{strings.Repeat("a", 129)}, badList},
		{"unknown station", "no-such-station", []string{"chef-1"}, "Kitchen station not found"},
		{"not a chef", station.ID, []string{"mgr-1"}, "Kitchen stations can only be assigned to active chef accounts"},
		{"inactive chef", station.ID, []string{"chef-off"}, "Kitchen stations can only be assigned to active chef accounts"},
		{"missing user", station.ID, []string{"ghost"}, "Kitchen stations can only be assigned to active chef accounts"},
		{"duplicate chef", station.ID, []string{"chef-1", "chef-1"}, "Kitchen stations can only be assigned to active chef accounts"},
		{"one bad in list", station.ID, []string{"chef-1", "mgr-1"}, "Kitchen stations can only be assigned to active chef accounts"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := SetStationUsers(tc.id, tc.ids); err == nil || err.Error() != tc.want {
				t.Fatalf("error = %v, want %q", err, tc.want)
			}
		})
	}
}
