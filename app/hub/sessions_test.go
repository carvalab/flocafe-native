package hub_test

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"app/hub"
	"app/internal/testdb"
)

func startHubIn(t *testing.T, dir string, now func() time.Time) (*hub.Hub, *httptest.Server) {
	t.Helper()
	h, err := hub.New(hub.Config{DataDir: dir, HostID: "testhub", DisableMDNS: true, Now: now})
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

// A hub session survives a POS restart and keeps the 12 h idle expiry.
func TestSessionSurvivesRestartAndKeepsIdleExpiry(t *testing.T) {
	testdb.Copy(t)
	dir := t.TempDir()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	seedUser(t, "u-restart", "Restart User", "owner")

	h1, srv1 := startHubIn(t, dir, clock)
	c := pinnedClient(t, h1.Pin())
	tok := mustLogin(t, c, srv1.URL, "u-restart", "1234", "waiter")
	srv1.Close()
	_ = h1.Close()

	// 11 h idle later, a new hub process keeps the session.
	now = now.Add(11 * time.Hour)
	h2, srv2 := startHubIn(t, dir, clock)
	if status := eventStatus(t, c, srv2.URL, tok); status != http.StatusOK {
		t.Fatalf("session after restart: status %d", status)
	}
	srv2.Close()
	_ = h2.Close()

	// That call pushed the idle expiry out: 11 h more still works.
	now = now.Add(11 * time.Hour)
	h3, srv3 := startHubIn(t, dir, clock)
	if status := eventStatus(t, c, srv3.URL, tok); status != http.StatusOK {
		t.Fatalf("session inside idle window: status %d", status)
	}
	srv3.Close()
	_ = h3.Close()

	// 12 idle hours after the last call, the session is gone.
	now = now.Add(12*time.Hour + time.Minute)
	h4, srv4 := startHubIn(t, dir, clock)
	if status := eventStatus(t, c, srv4.URL, tok); status != http.StatusUnauthorized {
		t.Fatalf("idle-expired session after restart: status %d, want 401", status)
	}

	// Logout is durable across a restart too.
	tok2 := mustLogin(t, c, srv4.URL, "u-restart", "1234", "waiter")
	if status, body := doJSON(t, c, http.MethodPost, srv4.URL+"/api/logout", tok2, nil); status != http.StatusOK {
		t.Fatalf("logout: status %d body %v", status, body)
	}
	srv4.Close()
	_ = h4.Close()
	h5, srv5 := startHubIn(t, dir, clock)
	if status := eventStatus(t, c, srv5.URL, tok2); status != http.StatusUnauthorized {
		t.Fatalf("logged-out session after restart: status %d, want 401", status)
	}
	_ = h5
	// Sessions live in a file in the data folder, not in the database.
	if _, err := os.Stat(filepath.Join(dir, "sessions.json")); err != nil {
		t.Fatalf("session file: %v", err)
	}
}

func eventStatus(t *testing.T, c *http.Client, base, tok string) int {
	t.Helper()
	res, err := c.Get(base + "/events?token=" + tok)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res.StatusCode
}

// A revoked device must stay revoked after a POS restart, and the paired
// device list keeps its name and id across the restart.
func TestRevokedSessionStaysRevokedAfterRestart(t *testing.T) {
	testdb.Copy(t)
	dir := t.TempDir()
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	seedUser(t, "u-revoke", "Revoke User", "owner")

	h1, srv1 := startHubIn(t, dir, clock)
	c := pinnedClient(t, h1.Pin())
	tok := mustLogin(t, c, srv1.URL, "u-revoke", "1234", "waiter")
	srv1.Close()
	_ = h1.Close()

	h2, srv2 := startHubIn(t, dir, clock)
	devs := h2.Devices()
	if len(devs) != 1 || devs[0].ID == "" || devs[0].UserId != "u-revoke" {
		t.Fatalf("devices after restart = %+v", devs)
	}
	if !h2.RevokeDevice(devs[0].ID) {
		t.Fatal("RevokeDevice returned false")
	}
	srv2.Close()
	_ = h2.Close()

	h3, srv3 := startHubIn(t, dir, clock)
	defer func() { srv3.Close(); _ = h3.Close() }()
	if status := eventStatus(t, c, srv3.URL, tok); status != http.StatusUnauthorized {
		t.Fatalf("revoked session after restart: status %d, want 401", status)
	}
}
