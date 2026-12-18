// Package cloud is the one interface for every FloCafe cloud call that the
// MVP does not run for real: FloAdmin mobile access (reporting, bill sync)
// and the hosted QR menu (Google Drive). Owner decision 2026-12-17: the local
// parts are built, each cloud call goes through this one Go interface, and
// tests use Fake. Real cloud calls are marked "not run" in the report.
package cloud

import (
	"errors"
	"sync"
)

// MobileStatus is the FloAdmin cloud state the Mobile Access tab shows
// (frontend/src/components/settings/MobileAccessSettingsTab.tsx:24-36).
type MobileStatus struct {
	RegistrationStatus string `json:"registration_status"` // unregistered, registered, rejected, registration_failed
	Connected          bool   `json:"connected"`
	ServicesStopped    bool   `json:"services_stopped"`
	LastHeartbeat      string `json:"last_heartbeat"`
	LastError          string `json:"last_error"`
	SyncEnabled        bool   `json:"sync_enabled"`
	LastSync           string `json:"last_sync"`
}

// QRMenuStatus is the hosted QR menu state (QrMenuSettingsTab.tsx:36-48).
type QRMenuStatus struct {
	Connected      bool   `json:"connected"`
	Published      bool   `json:"published"`
	SharingEnabled bool   `json:"sharing_enabled"`
	FileName       string `json:"file_name"`
	WebViewLink    string `json:"web_view_link"`
	UpdatedAt      string `json:"updated_at"`
}

// Service is the one Go interface for every cloud call.
type Service interface {
	MobileStatus() (MobileStatus, error)
	Register(email string) (MobileStatus, error)
	SetSync(enabled bool) (MobileStatus, error)
	QRMenuStatus() (QRMenuStatus, error)
	PublishQRMenu(html string) (QRMenuStatus, error)
	SetQRSharing(enabled bool) (QRMenuStatus, error)
}

// ErrNotConfigured is returned by the real service in this build.
var ErrNotConfigured = errors.New("cloud services are not configured in this build")

type notConfigured struct{}

func (notConfigured) MobileStatus() (MobileStatus, error) {
	return MobileStatus{RegistrationStatus: "unregistered"}, nil
}
func (notConfigured) Register(string) (MobileStatus, error) { return MobileStatus{}, ErrNotConfigured }
func (notConfigured) SetSync(bool) (MobileStatus, error)    { return MobileStatus{}, ErrNotConfigured }
func (notConfigured) QRMenuStatus() (QRMenuStatus, error)   { return QRMenuStatus{}, nil }
func (notConfigured) PublishQRMenu(string) (QRMenuStatus, error) {
	return QRMenuStatus{}, ErrNotConfigured
}
func (notConfigured) SetQRSharing(bool) (QRMenuStatus, error) {
	return QRMenuStatus{}, ErrNotConfigured
}

var (
	mu     sync.Mutex
	active Service = notConfigured{}
)

// Current returns the cloud service in use.
func Current() Service {
	mu.Lock()
	defer mu.Unlock()
	return active
}

// SetService replaces the cloud service. Tests call it with a Fake and
// restore the old one with defer.
func SetService(s Service) Service {
	mu.Lock()
	old := active
	active = s
	mu.Unlock()
	return old
}

// Fake is an in-memory cloud service for tests.
type Fake struct {
	mu     sync.Mutex
	mobile MobileStatus
	menu   QRMenuStatus
}

// NewFake returns a fake cloud service in the unregistered state.
func NewFake() *Fake {
	return &Fake{mobile: MobileStatus{RegistrationStatus: "unregistered"}}
}

func (f *Fake) MobileStatus() (MobileStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.mobile, nil
}

func (f *Fake) Register(email string) (MobileStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mobile.RegistrationStatus = "registered"
	f.mobile.Connected = true
	f.mobile.LastHeartbeat = "2026-12-17T10:00:00Z"
	return f.mobile, nil
}

func (f *Fake) SetSync(enabled bool) (MobileStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mobile.SyncEnabled = enabled
	if enabled {
		f.mobile.LastSync = "2026-12-17T10:05:00Z"
	}
	return f.mobile, nil
}

func (f *Fake) QRMenuStatus() (QRMenuStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.menu, nil
}

func (f *Fake) PublishQRMenu(html string) (QRMenuStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.menu = QRMenuStatus{
		Connected: true, Published: true, SharingEnabled: true,
		FileName: "menu.pdf", WebViewLink: "https://drive.example.com/menu.pdf",
		UpdatedAt: "2026-12-17T10:10:00Z",
	}
	return f.menu, nil
}

func (f *Fake) SetQRSharing(enabled bool) (QRMenuStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.menu.SharingEnabled = enabled
	return f.menu, nil
}
