// Package access holds the Go side of the QR menu, Mobile Access and Server
// App settings tabs. It sits apart from app/settings because the hub settings
// read app/hub, and app/hub tests import app/settings.
package access

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"app/cloud"
	"app/hub"
	"app/internal/fn"
	"app/perm"
	"app/store"
)

func init() {
	fn.Register("app/settings", map[string]any{
		"getServerApp":          fn.Actor(GetServerAppAs),
		"saveServerApp":         fn.Actor(SaveServerAppAs),
		"revokeServerAppDevice": fn.Actor(RevokeServerAppDeviceAs),
		"getMobileAccess":       fn.Actor(GetMobileAccessAs),
		"registerCloud":         fn.Actor(RegisterCloudAs),
		"setCloudSync":          fn.Actor(SetCloudSyncAs),
		"getQRMenu":             fn.Actor(GetQRMenuAs),
		"publishCloudQRMenu":    fn.Actor(PublishCloudQRMenuAs),
		"setQRMenuSharing":      fn.Actor(SetQRMenuSharingAs),
		"downloadQRMenu":        fn.Actor(DownloadQRMenuAs),
		"printQRMenuCard":       fn.Actor(PrintQRMenuCardAs),
	})
}

func readMap() (map[string]string, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return store.ReadSettings(db)
}

func boolString(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func writeKeys(entries map[string]string) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := store.NowDB()
	for k, v := range entries {
		if _, err := tx.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
			k, v, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// requireAny passes when the actor holds at least one of the permissions,
// like FloCafe's requireAnyPermission (main/routes/settings.ts:1556).
func requireAny(actorID string, perms ...string) error {
	for _, p := range perms {
		if perm.Allowed(actorID, p) {
			return nil
		}
	}
	if _, err := perm.Lookup(actorID); err != nil {
		return err
	}
	return errors.New("Insufficient permissions")
}

// ─── Server App tab (ServerAppSettingsTab.tsx) ─────────────────────────────

// ServerAppSettings are the two server app settings FloCafe stores:
// server_app_enabled defaults to true (main/db.ts:2638-2640) and
// server_app_bill_printing_enabled defaults to false (main/db.ts:2649-2651).
type ServerAppSettings struct {
	Enabled      bool `json:"enabled"`
	BillPrinting bool `json:"billPrinting"`
}

func GetServerAppSettings() (ServerAppSettings, error) {
	m, err := readMap()
	if err != nil {
		return ServerAppSettings{}, err
	}
	return ServerAppSettings{
		Enabled:      m["server_app_enabled"] != "false",
		BillPrinting: m["server_app_bill_printing_enabled"] == "true",
	}, nil
}

// SaveServerAppSettings stores the two keys, like PUT /api/settings/:key with
// the allowed key list at main/routes/settings.ts:2368-2370.
func SaveServerAppSettings(s ServerAppSettings) (ServerAppSettings, error) {
	err := writeKeys(map[string]string{
		"server_app_enabled":               boolString(s.Enabled),
		"server_app_bill_printing_enabled": boolString(s.BillPrinting),
	})
	if err != nil {
		return ServerAppSettings{}, err
	}
	return GetServerAppSettings()
}

// ServerAppView is what the Server App tab shows: the settings, the hub
// addresses and QR codes (FloCafe main/routes/server-app-info.ts:20-38), the
// paired device sessions and the HTTPS key fingerprint (SecureNetworkCard.tsx).
type ServerAppView struct {
	Enabled       bool              `json:"enabled"`
	BillPrinting  bool              `json:"billPrinting"`
	HubRunning    bool              `json:"hubRunning"`
	Info          hub.ServerAppInfo `json:"info"`
	Devices       []hub.Device      `json:"devices"`
	Fingerprint   string            `json:"fingerprint"`
	SecureNetwork bool              `json:"secureNetwork"`
}

func serverAppView() (ServerAppView, error) {
	s, err := GetServerAppSettings()
	if err != nil {
		return ServerAppView{}, err
	}
	v := ServerAppView{Enabled: s.Enabled, BillPrinting: s.BillPrinting, Devices: []hub.Device{}, SecureNetwork: true}
	h := hub.Current()
	if h == nil {
		v.Info = hub.ServerAppInfo{MdnsUrl: "https://flocafe.local:8443", Port: 8443, Ips: []hub.IPURL{}, IpUrl: "https://127.0.0.1:8443"}
	} else {
		v.HubRunning = true
		v.Info = h.ServerAppInfo()
		v.Devices = h.Devices()
		v.Fingerprint = h.Pin()
	}
	return v, nil
}

// GetServerAppAs reads the Server App tab. Settings view permission, like the
// other settings tabs.
func GetServerAppAs(actorID string) (ServerAppView, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return ServerAppView{}, err
	}
	return serverAppView()
}

// SaveServerAppAs stores the two toggles. settings.manage, like the generic
// settings route.
func SaveServerAppAs(actorID string, s ServerAppSettings) (ServerAppView, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return ServerAppView{}, err
	}
	if _, err := SaveServerAppSettings(s); err != nil {
		return ServerAppView{}, err
	}
	return serverAppView()
}

// RevokeServerAppDeviceAs ends one paired device's hub session. FloCafe's
// connect device routes require mobile-access.manage (main/routes/connect.ts:143-160).
func RevokeServerAppDeviceAs(actorID, deviceID string) (ServerAppView, error) {
	if _, err := perm.Require(actorID, "mobile-access.manage"); err != nil {
		return ServerAppView{}, err
	}
	h := hub.Current()
	if h == nil {
		return ServerAppView{}, errors.New("hub is not running")
	}
	if !h.RevokeDevice(deviceID) {
		return ServerAppView{}, errors.New("device not found")
	}
	return serverAppView()
}

// ─── Mobile Access tab (MobileAccessSettingsTab.tsx) ───────────────────────

// MobileAccessView is the Mobile Access tab: the FloAdmin cloud state through
// the cloud interface plus the local hub address and QR code that phones use.
type MobileAccessView struct {
	CanManage      bool
	CanManageCloud bool
	Cloud          cloud.MobileStatus
	HubUrl         string
	QrDataUrl      string
	HubRunning     bool
}

func mobileAccessView() (MobileAccessView, error) {
	m, err := cloud.Current().MobileStatus()
	if err != nil {
		return MobileAccessView{}, err
	}
	v := MobileAccessView{Cloud: m}
	h := hub.Current()
	if h != nil {
		v.HubRunning = true
		info := h.ServerAppInfo()
		v.HubUrl = info.IpUrl
		v.QrDataUrl = info.QrDataUrl
	}
	return v, nil
}

// GetMobileAccessAs shows "no access" like FloCafe's MobileAccessSettingsTab
// (MobileAccessSettingsTab.tsx:70-80) when the actor lacks mobile-access.manage.
func GetMobileAccessAs(actorID string) (MobileAccessView, error) {
	if _, err := perm.Lookup(actorID); err != nil {
		return MobileAccessView{}, err
	}
	v, err := mobileAccessView()
	if err != nil {
		return MobileAccessView{}, err
	}
	v.CanManage = perm.Allowed(actorID, "mobile-access.manage")
	v.CanManageCloud = perm.Allowed(actorID, "cloud.manage")
	return v, nil
}

// RegisterCloudAs registers the store with FloAdmin through the cloud interface.
func RegisterCloudAs(actorID, email string) (MobileAccessView, error) {
	if _, err := perm.Require(actorID, "cloud.manage"); err != nil {
		return MobileAccessView{}, err
	}
	if _, err := cloud.Current().Register(email); err != nil {
		return MobileAccessView{}, err
	}
	return mobileAccessView()
}

// SetCloudSyncAs turns bill sync to FloAdmin on or off through the cloud interface.
func SetCloudSyncAs(actorID string, enabled bool) (MobileAccessView, error) {
	if _, err := perm.Require(actorID, "cloud.manage"); err != nil {
		return MobileAccessView{}, err
	}
	if _, err := cloud.Current().SetSync(enabled); err != nil {
		return MobileAccessView{}, err
	}
	return mobileAccessView()
}

// ─── QR Menu tab (QrMenuSettingsTab.tsx) ───────────────────────────────────

// QRMenuView is the QR Menu tab: the local hub menu page address and QR code
// (the local part) plus the hosted menu state through the cloud interface.
type QRMenuView struct {
	Url        string
	QrDataUrl  string
	Cloud      cloud.QRMenuStatus
	HubRunning bool
}

func qrMenuView() (QRMenuView, error) {
	c, err := cloud.Current().QRMenuStatus()
	if err != nil {
		return QRMenuView{}, err
	}
	v := QRMenuView{Cloud: c}
	if h := hub.Current(); h != nil {
		v.HubRunning = true
		v.Url = h.MenuURL()
	}
	if v.Url == "" {
		v.Url = "https://localhost:8443/menu"
	}
	v.QrDataUrl = hub.QRDataURL(v.Url)
	return v, nil
}

// GetQRMenuAs reads the QR Menu tab. FloCafe requires catalog.manage or
// google-drive.manage for the QR menu routes (main/routes/settings.ts:1556).
func GetQRMenuAs(actorID string) (QRMenuView, error) {
	if err := requireAny(actorID, "catalog.manage", "google-drive.manage"); err != nil {
		return QRMenuView{}, err
	}
	return qrMenuView()
}

// PublishCloudQRMenuAs publishes the menu page through the cloud interface.
func PublishCloudQRMenuAs(actorID, html string) (QRMenuView, error) {
	if err := requireAny(actorID, "catalog.manage", "google-drive.manage"); err != nil {
		return QRMenuView{}, err
	}
	if strings.TrimSpace(html) == "" {
		return QRMenuView{}, errors.New("menu_pdf_invalid")
	}
	if _, err := cloud.Current().PublishQRMenu(html); err != nil {
		return QRMenuView{}, err
	}
	return qrMenuView()
}

// SetQRMenuSharingAs pauses or resumes the hosted menu sharing.
func SetQRMenuSharingAs(actorID string, enabled bool) (QRMenuView, error) {
	if err := requireAny(actorID, "catalog.manage", "google-drive.manage"); err != nil {
		return QRMenuView{}, err
	}
	if _, err := cloud.Current().SetQRSharing(enabled); err != nil {
		return QRMenuView{}, err
	}
	return qrMenuView()
}

func downloadDir() string {
	if d := os.Getenv("FLO_DOWNLOAD_DIR"); d != "" {
		return d
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Downloads")
	}
	return os.TempDir()
}

// DownloadQRMenu saves the QR code as qr-menu.png and returns its path, like
// FloCafe's downloadQr (QrMenuSettingsTab.tsx:317-323).
func DownloadQRMenuAs(actorID string) (string, error) {
	v, err := GetQRMenuAs(actorID)
	if err != nil {
		return "", err
	}
	if v.QrDataUrl == "" {
		return "", errors.New("no QR available")
	}
	raw := strings.TrimPrefix(v.QrDataUrl, "data:image/png;base64,")
	return saveDataFile("qr-menu.png", raw, true)
}

// PrintQRMenuCardAs saves FloCafe's printable A5 QR card as qr-menu-card.html
// and returns its path, like FloCafe's printCard (QrMenuSettingsTab.tsx:325-336).
func PrintQRMenuCardAs(actorID string) (string, error) {
	v, err := GetQRMenuAs(actorID)
	if err != nil {
		return "", err
	}
	name := "Store"
	if m, err := readMap(); err == nil {
		if b := strings.TrimSpace(m["business_name"]); b != "" {
			name = b
		}
	}
	html := hub.MenuCardHTML(name, v.QrDataUrl, "Scan for our menu")
	return saveDataFile("qr-menu-card.html", html, false)
}

func saveDataFile(name, data string, base64Data bool) (string, error) {
	dir := downloadDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	var b []byte
	if base64Data {
		dec, err := base64.StdEncoding.DecodeString(data)
		if err != nil {
			return "", err
		}
		b = dec
	} else {
		b = []byte(data)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return "", err
	}
	return path, nil
}
