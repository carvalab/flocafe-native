package hub_test

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

func setSetting(t *testing.T, key, value string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, key, value); err != nil {
		t.Fatal(err)
	}
}

func getBody(t *testing.T, c *http.Client, url string) (int, string) {
	t.Helper()
	res, err := c.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	return res.StatusCode, string(b)
}

// A guest reads the public menu page, but only menu data and never a staff
// function.
func TestGuestMenuIsPublicAndStaffFunctionsStayClosed(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-guest-check", "Guest Owner", "owner")
	c := pinnedClient(t, h.Pin())

	status, body := getBody(t, c, srv.URL+"/menu")
	if status != http.StatusOK {
		t.Fatalf("GET /menu without session: status %d body %s", status, body)
	}
	if !strings.Contains(body, "Butter Chicken") && !strings.Contains(body, "Cappuccino") {
		t.Fatalf("menu has no product: %s", body[:min(300, len(body))])
	}
	for _, forbidden := range []string{"Demo Owner", "Guest Owner", "pin_hash", "users", "password", "Bearer"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("menu page leaks staff data %q", forbidden)
		}
	}
	status, card := getBody(t, c, srv.URL+"/menu/card")
	if status != http.StatusOK || !strings.Contains(card, "data:image/png;base64,") || !strings.Contains(card, "Scan for our menu") {
		t.Fatalf("GET /menu/card: status %d body %s", status, card[:min(200, len(card))])
	}
	// Without a session every staff function is refused.
	for _, fn := range [][2]string{
		{"app/store", "listTables"},
		{"app/orders", "listOrders"},
		{"app/settings", "getServerApp"},
		{"app/settings", "saveServerApp"},
		{"app/settings", "revokeServerAppDevice"},
	} {
		if status, body := callFn(t, c, srv.URL, "", fn[0], fn[1]); status != http.StatusUnauthorized {
			t.Fatalf("guest call %s/%s: status %d body %v", fn[0], fn[1], status, body)
		}
	}
}

// With server_app_enabled=false the hub answers 404 like FloCafe's server app
// routes (main/server-app.ts:129) and existing device sessions stop working.
func TestServerAppOffRefusesLoginAndCalls(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-off", "Off User", "owner")
	c := pinnedClient(t, h.Pin())
	tok := mustLogin(t, c, srv.URL, "u-off", "1234", "waiter")
	if status, body := callFn(t, c, srv.URL, tok, "app/store", "listTables"); status != http.StatusOK {
		t.Fatalf("call before off: status %d body %v", status, body)
	}
	setSetting(t, "server_app_enabled", "false")
	if status, body := callFn(t, c, srv.URL, tok, "app/store", "listTables"); status != http.StatusNotFound {
		t.Fatalf("call with server app off: status %d body %v", status, body)
	}
	if status, body := login(t, c, srv.URL, "u-off", "1234", "waiter"); status != http.StatusNotFound {
		t.Fatalf("login with server app off: status %d body %v", status, body)
	}
	// The guest menu does not depend on the server app switch.
	if status, _ := getBody(t, c, srv.URL+"/menu"); status != http.StatusOK {
		t.Fatalf("menu with server app off: status %d", status)
	}
	setSetting(t, "server_app_enabled", "true")
	if status, _ := login(t, c, srv.URL, "u-off", "1234", "waiter"); status != http.StatusOK {
		t.Fatalf("login after on again: status %d", status)
	}
}

func TestPairedDevicesListAndRevoke(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-dev", "Device User", "owner")
	c := pinnedClient(t, h.Pin())
	loginBody := func(device string) string {
		status, body := doJSON(t, c, http.MethodPost, srv.URL+"/api/login", "", map[string]string{
			"user_id": "u-dev", "pin": "1234", "role": "waiter", "device": device,
		})
		if status != http.StatusOK {
			t.Fatalf("login %s: status %d body %v", device, status, body)
		}
		tok, _ := body["token"].(string)
		return tok
	}
	tokA := loginBody("Waiter iPad")
	tokB := loginBody("Waiter Pixel")
	devices := h.Devices()
	if len(devices) != 2 {
		t.Fatalf("devices = %+v, want 2", devices)
	}
	var idA string
	for _, d := range devices {
		if d.Device == "Waiter iPad" {
			idA = d.ID
		}
		if d.ID == "" || d.ID == tokA || d.ID == tokB {
			t.Fatalf("device id %q must be opaque and not the token", d.ID)
		}
	}
	if idA == "" {
		t.Fatalf("Waiter iPad not listed: %+v", devices)
	}
	if !h.RevokeDevice(idA) {
		t.Fatal("RevokeDevice returned false")
	}
	if status, _ := callFn(t, c, srv.URL, tokA, "app/store", "listTables"); status != http.StatusUnauthorized {
		t.Fatalf("revoked device call: status %d, want 401", status)
	}
	if status, _ := callFn(t, c, srv.URL, tokB, "app/store", "listTables"); status != http.StatusOK {
		t.Fatalf("other device call: status %d, want 200", status)
	}
	if len(h.Devices()) != 1 || h.RevokeDevice("missing") {
		t.Fatalf("devices after revoke: %+v", h.Devices())
	}
}

func TestServerAppInfoHasAddressAndQR(t *testing.T) {
	h, _ := startHub(t)
	info := h.ServerAppInfo()
	if !strings.HasPrefix(info.IpUrl, "https://") || !strings.HasPrefix(info.MdnsUrl, "https://flocafe-testhub.local:") {
		t.Fatalf("info urls: %+v", info)
	}
	if len(info.Ips) == 0 || !strings.HasPrefix(info.QrDataUrl, "data:image/png;base64,") {
		t.Fatalf("info ips: %+v", info)
	}
	if !strings.HasPrefix(info.Ips[0].QrDataUrl, "data:image/png;base64,") {
		t.Fatalf("ip qr: %+v", info.Ips[0])
	}
	raw, _ := json.Marshal(info)
	if strings.Contains(string(raw), "Demo Owner") {
		t.Fatalf("server app info leaks staff data")
	}
}
