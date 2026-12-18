package hub_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"app/flows"
	"app/hub"
	"app/internal/testdb"
	"app/machine"

	_ "app/catalog"
	_ "app/kitchen"
	_ "app/orders"
	_ "app/pos"
	_ "app/settings"
	_ "app/staff"
	_ "app/store"
)

const (
	pin1234 = "$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC"
	ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
)

func startHub(t *testing.T) (*hub.Hub, *httptest.Server) {
	t.Helper()
	return startHubClock(t, nil)
}

func startHubClock(t *testing.T, now func() time.Time) (*hub.Hub, *httptest.Server) {
	t.Helper()
	testdb.Copy(t)
	h, err := hub.New(hub.Config{DataDir: t.TempDir(), HostID: "testhub", DisableMDNS: true, Now: now})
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
	return h, srv
}

// pinnedClient is one HTTPS client that pins the hub's public key.
func pinnedClient(t *testing.T, pin string) *http.Client {
	t.Helper()
	return &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS12,
			InsecureSkipVerify: true,
			VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
				if len(rawCerts) == 0 {
					return fmt.Errorf("no certificate")
				}
				got, err := hub.SPKIPin(rawCerts[0])
				if err != nil {
					return err
				}
				if got != pin {
					return fmt.Errorf("hub key mismatch")
				}
				return nil
			},
		}},
	}
}

func seedUser(t *testing.T, id, name, role string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	_, err = db.Exec(`INSERT OR REPLACE INTO users (id, name, email, password, role, pin_hash, is_active)
		VALUES (?, ?, ?, 'x', ?, ?, 1)`, id, name, id+"@test.local", role, pin1234)
	if err != nil {
		t.Fatal(err)
	}
}

func doJSON(t *testing.T, c *http.Client, method, url, token string, body any) (int, map[string]any) {
	t.Helper()
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, rd)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := c.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	out := map[string]any{}
	if len(bytes.TrimSpace(data)) > 0 {
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.UseNumber()
		_ = dec.Decode(&out)
	}
	return res.StatusCode, out
}

func login(t *testing.T, c *http.Client, base, userID, pin, role string) (int, map[string]any) {
	t.Helper()
	return doJSON(t, c, http.MethodPost, base+"/api/login", "", map[string]string{
		"user_id": userID, "pin": pin, "role": role,
	})
}

func mustLogin(t *testing.T, c *http.Client, base, userID, pin, role string) string {
	t.Helper()
	status, body := login(t, c, base, userID, pin, role)
	if status != http.StatusOK {
		t.Fatalf("login %s as %s: status %d: %v", userID, role, status, body)
	}
	tok, _ := body["token"].(string)
	if tok == "" {
		t.Fatalf("login returned no token: %v", body)
	}
	return tok
}

func callFn(t *testing.T, c *http.Client, base, token, pkg, name string, args ...any) (int, map[string]any) {
	t.Helper()
	if args == nil {
		args = []any{}
	}
	return doJSON(t, c, http.MethodPost, base+"/api/fn/"+pkg+"/"+name, token, map[string]any{"args": args})
}

func errText(body map[string]any) string {
	s, _ := body["error"].(string)
	return s
}

func TestCallWithoutSessionIsRefused(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-no-session", "No Session", "owner")
	c := pinnedClient(t, h.Pin())

	// Login and info stay public.
	if status, body := login(t, c, srv.URL, "u-no-session", "1234", "waiter"); status != http.StatusOK {
		t.Fatalf("login without session: status %d body %v", status, body)
	}
	if status, _ := doJSON(t, c, http.MethodGet, srv.URL+"/api/info", "", nil); status != http.StatusOK {
		t.Fatalf("info without session: status %d", status)
	}
	// A function call without a session is refused.
	if status, body := callFn(t, c, srv.URL, "", "app/store", "listTables"); status != http.StatusUnauthorized {
		t.Fatalf("call without session: status %d body %v", status, body)
	}
	// A made-up token is refused too.
	if status, _ := callFn(t, c, srv.URL, "not-a-token", "app/store", "listTables"); status != http.StatusUnauthorized {
		t.Fatalf("call with bad token: status %d", status)
	}
	// Events without a session are refused.
	res, err := c.Get(srv.URL + "/events")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Fatalf("events without session: status %d", res.StatusCode)
	}
}

func TestActorAlwaysComesFromSession(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-server", "Server", "server")
	seedUser(t, "u-owner", "Owner", "owner")
	c := pinnedClient(t, h.Pin())

	// A server session that puts the owner's id on the wire stays a server.
	serverTok := mustLogin(t, c, srv.URL, "u-server", "1234", "waiter")
	status, body := callFn(t, c, srv.URL, serverTok, "app/perm", "allowed", ownerID, "staff.view")
	if status != http.StatusOK || body["result"] != false {
		t.Fatalf("forged actorID accepted: status %d body %v", status, body)
	}
	// An owner session with a bogus actor id uses the owner from the session.
	ownerTok := mustLogin(t, c, srv.URL, "u-owner", "1234", "waiter")
	status, body = callFn(t, c, srv.URL, ownerTok, "app/perm", "allowed", "bogus-id", "staff.view")
	if status != http.StatusOK || body["result"] != true {
		t.Fatalf("session actor not used: status %d body %v", status, body)
	}
}

func TestRoleAllowLists(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-allow", "Allow", "owner")
	c := pinnedClient(t, h.Pin())
	waiterTok := mustLogin(t, c, srv.URL, "u-allow", "1234", "waiter")
	kitchenTok := mustLogin(t, c, srv.URL, "u-allow", "1234", "kitchen")

	allowedForWaiter := []struct{ pkg, name string }{
		{"app/store", "listTables"},
		{"app/store", "listCategories"},
		{"app/store", "listProducts"},
		{"app/store", "getSettings"},
	}
	for _, f := range allowedForWaiter {
		if status, body := callFn(t, c, srv.URL, waiterTok, f.pkg, f.name); status != http.StatusOK {
			t.Fatalf("waiter %s.%s: status %d body %v", f.pkg, f.name, status, body)
		}
	}
	var productID string
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM products LIMIT 1`).Scan(&productID); err != nil {
		db.Close()
		t.Fatal(err)
	}
	db.Close()
	if status, body := callFn(t, c, srv.URL, waiterTok, "app/catalog", "getProductOptions", "bogus", productID); status != http.StatusOK {
		t.Fatalf("waiter getProductOptions: status %d body %v", status, body)
	}
	for _, f := range []struct{ pkg, name string }{
		{"app/settings", "saveSettings"},
		{"app/staff", "listStaff"},
		{"app/pos", "checkout"},
	} {
		if status, body := callFn(t, c, srv.URL, waiterTok, f.pkg, f.name); status != http.StatusForbidden {
			t.Fatalf("waiter %s.%s: status %d body %v, want 403", f.pkg, f.name, status, body)
		}
	}

	if status, body := callFn(t, c, srv.URL, kitchenTok, "app/orders", "listOrders", "bogus", map[string]any{}); status != http.StatusOK {
		t.Fatalf("kitchen listOrders: status %d body %v", status, body)
	}
	for _, f := range []struct{ pkg, name string }{
		{"app/store", "listTables"},
		{"app/pos", "createOrder"},
		{"app/settings", "saveSettings"},
	} {
		if status, body := callFn(t, c, srv.URL, kitchenTok, f.pkg, f.name); status != http.StatusForbidden {
			t.Fatalf("kitchen %s.%s: status %d body %v, want 403", f.pkg, f.name, status, body)
		}
	}
	// A login may not ask for the POS role over HTTP.
	if status, _ := login(t, c, srv.URL, "u-allow", "1234", "pos"); status != http.StatusBadRequest {
		t.Fatalf("login with pos role: status %d, want 400", status)
	}
}

func TestPinLockoutAcrossTwoClients(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-lock", "Lock", "server")
	seedUser(t, "u-other", "Other", "server")
	clientA := pinnedClient(t, h.Pin())
	clientB := pinnedClient(t, h.Pin())

	for i := 1; i <= 4; i++ {
		status, body := login(t, clientA, srv.URL, "u-lock", "0000", "waiter")
		if status != http.StatusUnauthorized || !strings.Contains(errText(body), "invalid PIN") {
			t.Fatalf("attempt %d: status %d body %v", i, status, body)
		}
	}
	// Fifth wrong PIN locks the user.
	status, body := login(t, clientA, srv.URL, "u-lock", "0000", "waiter")
	if status != http.StatusTooManyRequests || !strings.Contains(errText(body), "Try again in 15 minutes") {
		t.Fatalf("fifth attempt: status %d body %v", status, body)
	}
	// Client B is locked for the same user even with the right PIN.
	status, body = login(t, clientB, srv.URL, "u-lock", "1234", "waiter")
	if status != http.StatusTooManyRequests || !strings.Contains(errText(body), "Try again in 15 minutes") {
		t.Fatalf("client B after lockout: status %d body %v", status, body)
	}
	// Another user stays usable.
	if status, body := login(t, clientB, srv.URL, "u-other", "1234", "waiter"); status != http.StatusOK {
		t.Fatalf("other user: status %d body %v", status, body)
	}
}

func TestInfoAndSSEEvent(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-sse", "SSE", "owner")
	c := pinnedClient(t, h.Pin())

	status, info := doJSON(t, c, http.MethodGet, srv.URL+"/api/info", "", nil)
	if status != http.StatusOK || info["host_id"] != "testhub" {
		t.Fatalf("info: status %d body %v", status, info)
	}
	tok := mustLogin(t, c, srv.URL, "u-sse", "1234", "waiter")

	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	res, err := db.Exec(`INSERT INTO orders (order_number, type, status) VALUES ('T-1', 'dine_in', 'pending')`)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	res, err = db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal, total, status)
		VALUES (?, 'p1', 'Coffee', 5, 1, 5, 5, 'pending')`, orderID)
	if err != nil {
		t.Fatal(err)
	}
	itemID, _ := res.LastInsertId()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	streamClient := pinnedClient(t, h.Pin())
	streamClient.Timeout = 0
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	stream, err := streamClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	if stream.StatusCode != http.StatusOK {
		t.Fatalf("events status %d", stream.StatusCode)
	}
	lines := make(chan string, 8)
	go func() {
		sc := bufio.NewScanner(stream.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	// Wait for the connected comment, then move the item.
	deadline := time.After(4 * time.Second)
	for {
		select {
		case line := <-lines:
			if strings.HasPrefix(line, ": connected") {
				goto connected
			}
		case <-deadline:
			t.Fatal("no SSE connect line")
		}
	}
connected:
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, itemID, flows.ItemCtx{}, machine.Event{Name: "cancel_all"}); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err := flows.Commit(tx); err != nil {
		t.Fatal(err)
	}
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatal("SSE stream closed before event")
			}
			if strings.HasPrefix(line, "data: ") {
				var ev hub.Event
				if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev); err != nil {
					t.Fatal(err)
				}
				if ev.Kind != "item" || ev.OrderID != orderID || ev.Seq < 1 {
					t.Fatalf("event = %+v, want kind item order_id %d", ev, orderID)
				}
				return
			}
		case <-deadline:
			t.Fatal("no SSE event after status change")
		}
	}
}

func TestSessionIdleExpiryAndLogout(t *testing.T) {
	clock := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	h, srv := startHubClock(t, func() time.Time { return clock })
	seedUser(t, "u-expire", "Expire", "owner")
	c := pinnedClient(t, h.Pin())

	tok := mustLogin(t, c, srv.URL, "u-expire", "1234", "kitchen")
	if status, body := callFn(t, c, srv.URL, tok, "app/orders", "listOrders", "", map[string]any{}); status != http.StatusOK {
		t.Fatalf("call inside the idle window: status %d body %v", status, body)
	}
	// A call 11 h later pushes the expiry out by another 12 h.
	clock = clock.Add(11 * time.Hour)
	if status, body := callFn(t, c, srv.URL, tok, "app/orders", "listOrders", "", map[string]any{}); status != http.StatusOK {
		t.Fatalf("call after 11 h: status %d body %v", status, body)
	}
	// 12 idle hours after that last call, the session is gone.
	clock = clock.Add(12*time.Hour + time.Second)
	if status, body := callFn(t, c, srv.URL, tok, "app/orders", "listOrders", "", map[string]any{}); status != http.StatusUnauthorized {
		t.Fatalf("call after 12 idle hours: status %d body %v, want 401", status, body)
	}

	// Logout drops a live session at once.
	tok2 := mustLogin(t, c, srv.URL, "u-expire", "1234", "kitchen")
	if status, _ := callFn(t, c, srv.URL, tok2, "app/orders", "listOrders", "", map[string]any{}); status != http.StatusOK {
		t.Fatalf("call before logout: status %d", status)
	}
	if status, body := doJSON(t, c, http.MethodPost, srv.URL+"/api/logout", tok2, nil); status != http.StatusOK {
		t.Fatalf("logout: status %d body %v", status, body)
	}
	if status, _ := callFn(t, c, srv.URL, tok2, "app/orders", "listOrders", "", map[string]any{}); status != http.StatusUnauthorized {
		t.Fatalf("call after logout: status %d, want 401", status)
	}
}

// An SSE event arrives only after its transaction commits; a rolled-back
// write sends nothing.
func TestSSEOnlyAfterCommit(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-commit", "Commit", "owner")
	c := pinnedClient(t, h.Pin())
	tok := mustLogin(t, c, srv.URL, "u-commit", "1234", "kitchen")

	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	res, err := db.Exec(`INSERT INTO orders (order_number, type, status) VALUES ('T-2', 'dine_in', 'pending')`)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	res, err = db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal, total, status)
		VALUES (?, 'p1', 'Coffee', 5, 1, 5, 5, 'pending')`, orderID)
	if err != nil {
		t.Fatal(err)
	}
	itemID, _ := res.LastInsertId()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	streamClient := pinnedClient(t, h.Pin())
	streamClient.Timeout = 0
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/events", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	stream, err := streamClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	lines := make(chan string, 16)
	go func() {
		sc := bufio.NewScanner(stream.Body)
		for sc.Scan() {
			lines <- sc.Text()
		}
		close(lines)
	}()
	waitConnected := time.After(4 * time.Second)
	for {
		select {
		case line := <-lines:
			if strings.HasPrefix(line, ": connected") {
				goto connected
			}
		case <-waitConnected:
			t.Fatal("no SSE connect line")
		}
	}
connected:
	// A rolled-back write publishes nothing.
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, itemID, flows.ItemCtx{}, machine.Event{Name: "cancel_all"}); err != nil {
		_ = flows.Rollback(tx)
		t.Fatal(err)
	}
	if err := flows.Rollback(tx); err != nil {
		t.Fatal(err)
	}
	select {
	case line := <-lines:
		if strings.HasPrefix(line, "data: ") {
			t.Fatalf("event before commit: %s", line)
		}
	case <-time.After(600 * time.Millisecond):
	}
	// The committed write publishes one event.
	tx, err = db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, itemID, flows.ItemCtx{}, machine.Event{Name: "cancel_all"}); err != nil {
		_ = flows.Rollback(tx)
		t.Fatal(err)
	}
	if err := flows.Commit(tx); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(4 * time.Second)
	for {
		select {
		case line, ok := <-lines:
			if !ok {
				t.Fatal("SSE stream closed before event")
			}
			if strings.HasPrefix(line, "data: ") {
				var ev hub.Event
				if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev); err != nil {
					t.Fatal(err)
				}
				if ev.Kind != "item" || ev.OrderID != orderID {
					t.Fatalf("event = %+v, want kind item order_id %d", ev, orderID)
				}
				return
			}
		case <-deadline:
			t.Fatal("no SSE event after commit")
		}
	}
}

// The PIN picker is public: no session, and only the id and name come back.
func TestPinUsersPublicPicker(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-picker", "Picker Person", "chef")
	c := pinnedClient(t, h.Pin())
	status, body := doJSON(t, c, http.MethodGet, srv.URL+"/api/pin-users", "", nil)
	if status != http.StatusOK {
		t.Fatalf("pin-users without session: status %d body %v", status, body)
	}
	users, _ := body["users"].([]any)
	found := false
	for _, raw := range users {
		u, _ := raw.(map[string]any)
		if u["name"] == "Picker Person" {
			found = true
			if u["id"] != "u-picker" {
				t.Fatalf("picker entry = %v", u)
			}
			if len(u) != 2 {
				t.Fatalf("picker entry has more than id and name: %v", u)
			}
		}
	}
	if !found {
		t.Fatalf("seeded user missing from pin-users: %v", users)
	}
}

// A client that opens /events?after=N after missing an event reads the latest
// sequence at once, so the kitchen board never misses the last change when it
// closes and reopens its stream.
func TestEventsReplaysWhenBehindAfterSeq(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-sse-replay", "SSE Replay", "owner")
	c := pinnedClient(t, h.Pin())
	tok := mustLogin(t, c, srv.URL, "u-sse-replay", "1234", "waiter")
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	res, err := db.Exec(`INSERT INTO orders (order_number, type, status) VALUES ('T-REPLAY', 'dine_in', 'pending')`)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	res, err = db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, unit_price, quantity, subtotal, total, status)
		VALUES (?, 'p1', 'Coffee', 5, 1, 5, 5, 'pending')`, orderID)
	if err != nil {
		t.Fatal(err)
	}
	itemID, _ := res.LastInsertId()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := flows.Move(context.Background(), tx, flows.ItemFlow, itemID, flows.ItemCtx{}, machine.Event{Name: "cancel_all"}); err != nil {
		tx.Rollback()
		t.Fatal(err)
	}
	if err := flows.Commit(tx); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	streamClient := pinnedClient(t, h.Pin())
	streamClient.Timeout = 0
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/events?after=0", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	stream, err := streamClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Body.Close()
	sc := bufio.NewScanner(stream.Body)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var ev hub.Event
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev); err != nil {
			t.Fatal(err)
		}
		if ev.Seq < 1 {
			t.Fatalf("event = %+v, want seq >= 1", ev)
		}
		return
	}
	t.Fatal("no replay event for after=0")
}

// The hub refuses the roles FloCafe refuses on each device surface:
// waiter/server app needs server-app.use (main/server-app.ts:347,482), kitchen
// needs kitchen.use (main/kds-server.ts:195,510), with FloCafe's 403 text.
func TestLoginRefusesWrongDeviceRoles(t *testing.T) {
	h, srv := startHub(t)
	seedUser(t, "u-role-chef", "Role Chef", "chef")
	seedUser(t, "u-role-cashier", "Role Cashier", "cashier")
	seedUser(t, "u-role-server", "Role Server", "server")
	seedUser(t, "u-role-owner", "Role Owner", "owner")
	c := pinnedClient(t, h.Pin())
	cases := []struct {
		user, role string
		status     int
		text       string
	}{
		{"u-role-chef", "waiter", http.StatusForbidden, "Access denied. Only server, manager, or owner accounts allowed."},
		{"u-role-cashier", "waiter", http.StatusForbidden, "Access denied. Only server, manager, or owner accounts allowed."},
		{"u-role-server", "waiter", http.StatusOK, ""},
		{"u-role-owner", "waiter", http.StatusOK, ""},
		{"u-role-cashier", "kitchen", http.StatusForbidden, "Access denied. Only kitchen staff allowed."},
		{"u-role-server", "kitchen", http.StatusForbidden, "Access denied. Only kitchen staff allowed."},
		{"u-role-chef", "kitchen", http.StatusOK, ""},
		{"u-role-owner", "kitchen", http.StatusOK, ""},
	}
	for _, tc := range cases {
		status, body := login(t, c, srv.URL, tc.user, "1234", tc.role)
		if status != tc.status {
			t.Fatalf("%s as %s: status %d body %v, want %d", tc.user, tc.role, status, body, tc.status)
		}
		if tc.text != "" && errText(body) != tc.text {
			t.Fatalf("%s as %s: error %q, want %q", tc.user, tc.role, errText(body), tc.text)
		}
	}
	// A wrong PIN still answers 401 before the role check.
	if status, _ := login(t, c, srv.URL, "u-role-chef", "9999", "waiter"); status != http.StatusUnauthorized {
		t.Fatalf("wrong PIN for wrong role: status %d, want 401", status)
	}
}
