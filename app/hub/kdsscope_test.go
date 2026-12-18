package hub_test

import (
	"database/sql"
	"net/http"
	"os"
	"testing"
)

func pinUserIDs(t *testing.T, c *http.Client, url string) map[string]bool {
	t.Helper()
	status, body := doJSON(t, c, http.MethodGet, url, "", nil)
	if status != http.StatusOK {
		t.Fatalf("GET %s: status %d body %v", url, status, body)
	}
	users, _ := body["users"].([]any)
	out := map[string]bool{}
	for _, raw := range users {
		u, _ := raw.(map[string]any)
		id, _ := u["id"].(string)
		out[id] = true
	}
	return out
}

// FloCafe GET /api/auth/pin-users?scope=kds (main/routes/auth.ts:434-478)
// keeps only staff with kitchen.use and a usable kitchen station assignment.
func TestPinUsersKdsScopeMatchesFloCafe(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-kds-chef", "Kds Chef", "chef")
	seedUser(t, "u-kds-cashier", "Kds Cashier", "cashier")
	seedUser(t, "u-kds-manager", "Kds Manager", "manager")
	c := pinnedClient(t, h.Pin())

	all := pinUserIDs(t, c, srv.URL+"/api/pin-users")
	if !all["u-kds-chef"] || !all["u-kds-cashier"] || !all["u-kds-manager"] {
		t.Fatalf("unscoped picker = %v", all)
	}
	kds := pinUserIDs(t, c, srv.URL+"/api/pin-users?scope=kds")
	if !kds["u-kds-chef"] || !kds["u-kds-manager"] {
		t.Fatalf("kds picker missing kitchen staff: %v", kds)
	}
	if kds["u-kds-cashier"] {
		t.Fatalf("kds picker includes a cashier: %v", kds)
	}

	// kds_enabled=false lists nobody (main/routes/auth.ts:437, main/db.ts:2632).
	setSetting(t, "kds_enabled", "false")
	if got := pinUserIDs(t, c, srv.URL+"/api/pin-users?scope=kds"); len(got) != 0 {
		t.Fatalf("kds disabled picker = %v, want empty", got)
	}
	setSetting(t, "kds_enabled", "true")

	// Configured assignments with no active station hide the user
	// (main/routes/auth.ts:462-463, main/db.ts:6283-6299).
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE users SET station_assignments_configured = 1 WHERE id = 'u-kds-chef'`); err != nil {
		t.Fatal(err)
	}
	kds = pinUserIDs(t, c, srv.URL+"/api/pin-users?scope=kds")
	if kds["u-kds-chef"] {
		t.Fatalf("chef with no station stayed in the kds picker: %v", kds)
	}
	if _, err := db.Exec(`INSERT INTO kitchen_stations (id, name, is_active) VALUES ('st-kds-1', 'Grill', 1),
		('st-kds-off', 'Old', 0)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO station_users (user_id, station_id) VALUES ('u-kds-chef', 'st-kds-off')`); err != nil {
		t.Fatal(err)
	}
	kds = pinUserIDs(t, c, srv.URL+"/api/pin-users?scope=kds")
	if kds["u-kds-chef"] {
		t.Fatalf("chef with only an inactive station stayed in the kds picker: %v", kds)
	}
	if _, err := db.Exec(`INSERT INTO station_users (user_id, station_id) VALUES ('u-kds-chef', 'st-kds-1')`); err != nil {
		t.Fatal(err)
	}
	kds = pinUserIDs(t, c, srv.URL+"/api/pin-users?scope=kds")
	if !kds["u-kds-chef"] {
		t.Fatalf("chef with an active station missing from the kds picker: %v", kds)
	}
}
