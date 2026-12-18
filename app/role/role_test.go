package role_test

import (
	"context"
	"crypto/tls"
	"database/sql"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"app/hub"
	"app/internal/fn"
	"app/internal/testdb"
	"app/role"

	_ "app/store"
)

const pin1234 = "$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC"

func startHub(t *testing.T) *httptest.Server {
	t.Helper()
	h, err := hub.New(hub.Config{DataDir: t.TempDir(), HostID: "rolehub", DisableMDNS: true})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(h.Handler())
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{h.Cert()}}
	srv.StartTLS()
	t.Cleanup(func() {
		srv.Close()
		_ = h.Close()
	})
	return srv
}

func seedUser(t *testing.T, id, name, userRole string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT OR REPLACE INTO users (id, name, email, password, role, pin_hash, is_active)
		VALUES (?, ?, ?, 'x', ?, ?, 1)`, id, name, id+"@test.local", userRole, pin1234); err != nil {
		t.Fatal(err)
	}
}

func addrOf(srv *httptest.Server) string {
	return strings.TrimPrefix(srv.URL, "https://")
}

func TestTOFUPinRefusesChangedKey(t *testing.T) {
	testdb.Copy(t)
	srvA := startHub(t)
	deviceDir := t.TempDir()
	t.Setenv("FLO_DATA_DIR", deviceDir)
	t.Setenv("FLO_NO_MDNS", "1")
	ctx := context.Background()

	c, err := role.Connect(ctx, role.Config{
		DataDir: deviceDir, Address: addrOf(srvA), Role: role.Waiter, Discover: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.Pin == "" || c.Source != "manual" {
		t.Fatalf("first connect: pin=%q source=%q", c.Pin, c.Source)
	}
	// A second hub made in another data folder has a different key.
	srvB := startHub(t)
	_, err = role.Connect(ctx, role.Config{
		DataDir: deviceDir, Address: addrOf(srvB), Role: role.Waiter, Discover: false,
	})
	if err == nil || !strings.Contains(err.Error(), "hub key changed") {
		t.Fatalf("second hub with a different key: err = %v, want hub key changed", err)
	}
}

func TestWaiterProxyListsTablesFromHub(t *testing.T) {
	testdb.Copy(t)
	srv := startHub(t)
	seedUser(t, "u-waiter", "Waiter", "owner")
	deviceDir := t.TempDir()
	t.Setenv("FLO_DATA_DIR", deviceDir)
	t.Setenv("FLO_NO_MDNS", "1")

	if err := role.SelectRole(role.Waiter); err != nil {
		t.Fatal(err)
	}
	if err := role.SetHubAddress(addrOf(srv)); err != nil {
		t.Fatal(err)
	}
	user, err := role.SignIn("u-waiter", "1234")
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != "u-waiter" {
		t.Fatalf("signed in as %+v", user)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	res, err := fn.Call(ctx, "app/store", "listTables")
	if err != nil {
		t.Fatalf("proxy listTables: %v", err)
	}
	tables, ok := res.([]any)
	if !ok || len(tables) == 0 {
		t.Fatalf("tables from hub = %#v", res)
	}
	// The function call must not be served from a local DB in waiter role.
	if err := role.SetHubAddress("127.0.0.1:1"); err != nil {
		t.Fatal(err)
	}
	if _, err := fn.Call(ctx, "app/store", "listTables"); err == nil {
		t.Fatal("proxy call succeeded with no hub (local fallback?)")
	}
}

// The Kitchen device picker asks the hub for kitchen staff only
// (FloCafe GET /api/auth/pin-users?scope=kds, main/routes/auth.ts:434).
func TestKitchenPickerAsksScopeKds(t *testing.T) {
	testdb.Copy(t)
	srv := startHub(t)
	seedUser(t, "u-kit-chef", "Kitchen Chef", "chef")
	seedUser(t, "u-kit-cashier", "Kitchen Cashier", "cashier")
	deviceDir := t.TempDir()
	t.Setenv("FLO_DATA_DIR", deviceDir)
	t.Setenv("FLO_NO_MDNS", "1")

	if err := role.SelectRole(role.Kitchen); err != nil {
		t.Fatal(err)
	}
	if err := role.SetHubAddress(addrOf(srv)); err != nil {
		t.Fatal(err)
	}
	users, err := role.PinUsers()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, u := range users {
		got[u.ID] = true
	}
	if !got["u-kit-chef"] || got["u-kit-cashier"] {
		t.Fatalf("kitchen picker users = %v", got)
	}
}
