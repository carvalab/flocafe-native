package access_test

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"app/access"
	"app/cloud"
	"app/hub"
	"app/internal/testdb"
)

const (
	ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
	pin1234 = "$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC"
)

func startHub(t *testing.T) *hub.Hub {
	t.Helper()
	h, err := hub.New(hub.Config{DataDir: t.TempDir(), HostID: "accesshub", DisableMDNS: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

func seedUser(t *testing.T, id, name, role string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT OR REPLACE INTO users (id, name, email, password, role, pin_hash, is_active)
		VALUES (?, ?, ?, 'x', ?, ?, 1)`, id, name, id+"@test.local", role, pin1234); err != nil {
		t.Fatal(err)
	}
}

func TestServerAppSettingsSaveAndPermissions(t *testing.T) {
	testdb.Copy(t)
	startHub(t)
	seedUser(t, "u-server", "Server", "server")

	view, err := access.GetServerAppAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if !view.Enabled || view.BillPrinting {
		t.Fatalf("defaults: enabled=%v bill=%v, want true/false", view.Enabled, view.BillPrinting)
	}
	if !view.HubRunning || view.Fingerprint == "" {
		t.Fatalf("hub info missing: %+v", view)
	}
	if len(view.Info.Ips) == 0 || !strings.HasPrefix(view.Info.IpUrl, "https://") || !strings.HasPrefix(view.Info.QrDataUrl, "data:image/png;base64,") {
		t.Fatalf("server app info: %+v", view.Info)
	}
	if _, err := access.SaveServerAppAs("u-server", access.ServerAppSettings{Enabled: false, BillPrinting: true}); err == nil {
		t.Fatal("server role saved server app settings")
	}
	saved, err := access.SaveServerAppAs(ownerID, access.ServerAppSettings{Enabled: false, BillPrinting: true})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Enabled || !saved.BillPrinting {
		t.Fatalf("saved: %+v", saved)
	}
	again, err := access.GetServerAppAs(ownerID)
	if err != nil || again.Enabled || !again.BillPrinting {
		t.Fatalf("read back: %+v err=%v", again, err)
	}
}

func TestMobileCloudThroughFake(t *testing.T) {
	testdb.Copy(t)
	startHub(t)
	seedUser(t, "u-server", "Server", "server")
	old := cloud.SetService(cloud.NewFake())
	defer cloud.SetService(old)

	v, err := access.GetMobileAccessAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if !v.CanManage || !v.CanManageCloud || v.Cloud.RegistrationStatus != "unregistered" {
		t.Fatalf("initial view: %+v", v)
	}
	if v.HubUrl == "" || !strings.HasPrefix(v.QrDataUrl, "data:image/png;base64,") {
		t.Fatalf("local hub address missing: %+v", v)
	}
	reg, err := access.RegisterCloudAs(ownerID, "")
	if err != nil {
		t.Fatal(err)
	}
	if reg.Cloud.RegistrationStatus != "registered" || !reg.Cloud.Connected {
		t.Fatalf("register: %+v", reg.Cloud)
	}
	on, err := access.SetCloudSyncAs(ownerID, true)
	if err != nil || !on.Cloud.SyncEnabled {
		t.Fatalf("sync on: %+v err=%v", on.Cloud, err)
	}
	if _, err := access.RegisterCloudAs("u-server", ""); err == nil {
		t.Fatal("server role registered cloud")
	}
	sv, err := access.GetMobileAccessAs("u-server")
	if err != nil {
		t.Fatal(err)
	}
	if sv.CanManage || sv.CanManageCloud {
		t.Fatalf("server role can manage: %+v", sv)
	}
}

func TestQRMenuLocalAndCloud(t *testing.T) {
	testdb.Copy(t)
	startHub(t)
	seedUser(t, "u-server", "Server", "server")
	old := cloud.SetService(cloud.NewFake())
	defer cloud.SetService(old)
	dir := t.TempDir()
	t.Setenv("FLO_DOWNLOAD_DIR", dir)

	v, err := access.GetQRMenuAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(v.Url, "/menu") || !strings.HasPrefix(v.QrDataUrl, "data:image/png;base64,") {
		t.Fatalf("qr view: %+v", v)
	}
	pub, err := access.PublishCloudQRMenuAs(ownerID, "<html>menu</html>")
	if err != nil {
		t.Fatal(err)
	}
	if !pub.Cloud.Published || pub.Cloud.FileName != "menu.pdf" {
		t.Fatalf("publish: %+v", pub.Cloud)
	}
	off, err := access.SetQRMenuSharingAs(ownerID, false)
	if err != nil || off.Cloud.SharingEnabled {
		t.Fatalf("sharing off: %+v err=%v", off.Cloud, err)
	}
	if _, err := access.GetQRMenuAs("u-server"); err == nil {
		t.Fatal("server role read qr menu")
	}
	qrPath, err := access.DownloadQRMenuAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(qrPath) != "qr-menu.png" || !strings.HasPrefix(qrPath, dir) {
		t.Fatalf("qr path = %q", qrPath)
	}
	if b, err := os.ReadFile(qrPath); err != nil || len(b) == 0 || b[0] != 0x89 {
		t.Fatalf("qr png = %v err=%v", len(b), err)
	}
	cardPath, err := access.PrintQRMenuCardAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	card, err := os.ReadFile(cardPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(card), "data:image/png;base64,") || !strings.Contains(string(card), "@page{size:A5") {
		t.Fatalf("card html missing QR or A5 rule: %s", card)
	}
}
