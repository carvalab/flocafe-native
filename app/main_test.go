package main

import (
	"crypto/tls"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/hub"
	"app/internal/testdb"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// startTestHub runs an in-process hub on a random port for the TSX tests that
// use the Waiter role. It is a test hub on the same DB copy, not the POS app.
func startTestHub() func() {
	dir, err := os.MkdirTemp("", "flo-test-hub-")
	if err != nil {
		return func() {}
	}
	h, err := hub.New(hub.Config{DataDir: filepath.Join(dir, "hub"), HostID: "testhub", DisableMDNS: true})
	if err != nil {
		os.RemoveAll(dir)
		return func() {}
	}
	srv := httptest.NewUnstartedServer(h.Handler())
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{h.Cert()}}
	srv.StartTLS()
	os.Setenv("FLO_HUB_ADDR", strings.TrimPrefix(srv.URL, "https://"))
	os.Setenv("FLO_NO_MDNS", "1")
	os.Setenv("FLO_DATA_DIR", filepath.Join(dir, "device"))
	return func() {
		srv.Close()
		_ = h.Close()
		_ = os.RemoveAll(dir)
	}
}

// TestMain gives the TSX app tests a fresh DB copy per run, so a second
// `go tool nsgo test` does not see rows left by the first, and a test hub for
// the waiter app role.
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		stop := startTestHub()
		defer stop()
		return testdb.Main(m)
	})
}

// Keep TSX test backups and exports out of the owner's real folders.
func init() {
	dir, err := os.MkdirTemp("", "flo-test-data-")
	if err == nil {
		os.Setenv("FLO_BACKUP_DIR", filepath.Join(dir, "backups"))
		os.Setenv("FLO_LOCAL_BACKUP_DIR", filepath.Join(dir, "local-backups"))
		os.Setenv("FLO_EXPORT_DIR", filepath.Join(dir, "exports"))
	}
}
