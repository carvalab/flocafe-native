package role_test

import (
	"context"
	"crypto/tls"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"app/hub"
	"app/internal/fn"
	"app/internal/testdb"
	"app/role"

	_ "app/store"
)

// A paired device that signs in through app/role appears in the hub's device
// list, and revoking it ends its session: its next call is refused.
func TestRevokeEndsDeviceSession(t *testing.T) {
	testdb.Copy(t)
	h, err := hub.New(hub.Config{DataDir: t.TempDir(), HostID: "revokehub", DisableMDNS: true})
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
	if _, err := role.SignIn("u-waiter", "1234"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := fn.Call(ctx, "app/store", "listTables"); err != nil {
		t.Fatalf("call before revoke: %v", err)
	}
	devices := h.Devices()
	if len(devices) != 1 {
		t.Fatalf("devices = %+v, want 1", devices)
	}
	if devices[0].UserId != "u-waiter" || devices[0].Role != "waiter" || !strings.HasPrefix(devices[0].Device, "Waiter on ") {
		t.Fatalf("device entry = %+v", devices[0])
	}
	if !h.RevokeDevice(devices[0].ID) {
		t.Fatal("RevokeDevice returned false")
	}
	if len(h.Devices()) != 0 {
		t.Fatalf("devices after revoke = %+v", h.Devices())
	}
	if _, err := fn.Call(ctx, "app/store", "listTables"); err == nil {
		t.Fatal("revoked device call succeeded")
	}
}
