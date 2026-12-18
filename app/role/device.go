// Package role picks the device role at first start and, in the Waiter and
// Kitchen roles, sends Go function calls to the hub instead of the local DB.
package role

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// Role is the role of this device. Pos is the hub with the database.
type Role string

const (
	Pos     Role = "pos"
	Waiter  Role = "waiter"
	Kitchen Role = "kitchen"
)

const appID = "dev.nsgo.app"

// DataDir is the app's data folder on this device.
func DataDir() string {
	if p := os.Getenv("FLO_DATA_DIR"); p != "" {
		return p
	}
	switch runtime.GOOS {
	case "android":
		return filepath.Join(os.Getenv("NSGO_DATA_DIR"), appID)
	case "windows":
		base := os.Getenv("APPDATA")
		if base == "" {
			base, _ = os.UserConfigDir()
		}
		return filepath.Join(base, appID)
	case "darwin", "ios":
		home, _ := os.UserHomeDir()
		return filepath.Join(home, "Library", "Application Support", appID)
	default:
		base := os.Getenv("XDG_DATA_HOME")
		if base == "" || !strings.HasPrefix(base, "/") {
			home, _ := os.UserHomeDir()
			base = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(base, appID)
	}
}

type deviceState struct {
	Role       Role   `json:"role,omitempty"`
	HubAddress string `json:"hubAddress,omitempty"`
	HubPin     string `json:"hubPin,omitempty"`
	LastUserID string `json:"lastUserId,omitempty"`
}

var stateMu sync.Mutex

func statePath(dir string) string { return filepath.Join(dir, "device.json") }

func loadState() (deviceState, error) { return loadStateFrom(DataDir()) }

func loadStateFrom(dir string) (deviceState, error) {
	var s deviceState
	b, err := os.ReadFile(statePath(dir))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return deviceState{}, err
	}
	return s, nil
}

func saveState(s deviceState) error { return saveStateTo(DataDir(), s) }

func saveStateTo(dir string, s deviceState) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := statePath(dir) + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, statePath(dir))
}

func validRole(r Role) bool {
	return r == Pos || r == Waiter || r == Kitchen
}

// CurrentRole returns the stored role of this device, or "" at first start.
func CurrentRole() Role {
	s, err := loadState()
	if err != nil {
		return ""
	}
	return s.Role
}

// SelectRole stores the role of this device and drops any hub session.
func SelectRole(r Role) error {
	if !validRole(r) {
		return errors.New("role must be pos, waiter or kitchen")
	}
	stateMu.Lock()
	defer stateMu.Unlock()
	s, err := loadState()
	if err != nil {
		return err
	}
	s.Role = r
	if err := saveState(s); err != nil {
		return err
	}
	resetClient()
	return nil
}

// SetHubAddress stores a manual hub address (host:port) as the fallback when
// mDNS finds no hub. An empty address clears it.
func SetHubAddress(addr string) error {
	addr = strings.TrimSpace(addr)
	addr = strings.TrimPrefix(addr, "https://")
	addr = strings.TrimPrefix(addr, "http://")
	addr = strings.TrimSuffix(addr, "/")
	stateMu.Lock()
	defer stateMu.Unlock()
	s, err := loadState()
	if err != nil {
		return err
	}
	s.HubAddress = addr
	if err := saveState(s); err != nil {
		return err
	}
	resetClient()
	return nil
}
