package role

import (
	"context"
	"errors"
	"os"
	"sync"
	"time"

	"app/internal/fn"
)

var (
	activeMu  sync.Mutex
	active    *Client
	activeKey string
)

func init() {
	fn.SetTransport(deviceTransport{})
	fn.RegisterLocal("app/role", map[string]any{
		"currentRole":   CurrentRole,
		"selectRole":    SelectRole,
		"setHubAddress": SetHubAddress,
		"signIn":        SignIn,
		"signOut":       SignOut,
		"status":        Status,
		"pinUsers":      PinUsers,
		"nextEvent":     NextEvent,
	})
}

// deviceTransport sends domain function calls to the hub in the Waiter and
// Kitchen roles. In the POS role the fn wrappers call local functions.
type deviceTransport struct{}

func (deviceTransport) Remote() bool {
	r := CurrentRole()
	return r == Waiter || r == Kitchen
}

func (deviceTransport) Call(ctx context.Context, pkg, name string, args []any) (any, error) {
	r := CurrentRole()
	if r != Waiter && r != Kitchen {
		return nil, errors.New("remote call is only for the waiter and kitchen roles")
	}
	c, err := ensureClient(ctx, r)
	if err != nil {
		return nil, err
	}
	return c.Call(ctx, pkg, name, args...)
}

func resetClient() {
	stopEventWatch()
	activeMu.Lock()
	if active != nil {
		active.hc.CloseIdleConnections()
		active.sc.CloseIdleConnections()
	}
	active, activeKey = nil, ""
	activeMu.Unlock()
}

func ensureClient(ctx context.Context, r Role) (*Client, error) {
	s, err := loadState()
	if err != nil {
		return nil, err
	}
	addr := s.HubAddress
	if addr == "" {
		addr = os.Getenv("FLO_HUB_ADDR")
	}
	key := string(r) + "|" + DataDir() + "|" + addr
	activeMu.Lock()
	defer activeMu.Unlock()
	if active != nil && activeKey == key {
		return active, nil
	}
	discover := os.Getenv("FLO_NO_MDNS") == ""
	c, err := Connect(ctx, Config{
		DataDir:  DataDir(),
		Address:  addr,
		Role:     r,
		Discover: discover,
	})
	if err != nil {
		return nil, err
	}
	if active != nil {
		active.hc.CloseIdleConnections()
		active.sc.CloseIdleConnections()
	}
	active, activeKey = c, key
	return c, nil
}

// SignIn logs this device in to the hub with a staff PIN.
func SignIn(userID, pin string) (User, error) {
	r := CurrentRole()
	if r != Waiter && r != Kitchen {
		return User{}, errors.New("choose the Waiter or Kitchen role first")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	c, err := ensureClient(ctx, r)
	if err != nil {
		return User{}, err
	}
	u, err := c.Login(ctx, userID, pin)
	if err != nil {
		return User{}, err
	}
	s, err := loadState()
	if err == nil {
		s.LastUserID = userID
		_ = saveState(s)
	}
	return u, nil
}

// SignOut drops this device's hub session.
func SignOut() error {
	stopEventWatch()
	activeMu.Lock()
	c := active
	activeMu.Unlock()
	if c != nil {
		c.Logout()
	}
	return nil
}

// Status describes the hub connection of this device for the role screen.
type DeviceStatus struct {
	Role       string `json:"role"`
	HubAddress string `json:"hubAddress"`
	Base       string `json:"base"`
	Source     string `json:"source"`
	Pin        string `json:"pin"`
	SignedIn   bool   `json:"signedIn"`
	UserID     string `json:"userId"`
	UserName   string `json:"userName"`
	Error      string `json:"error"`
}

// Status tries to find the hub and reports the connection state.
func Status() DeviceStatus {
	s, _ := loadState()
	out := DeviceStatus{Role: string(s.Role), HubAddress: s.HubAddress}
	if s.Role != Waiter && s.Role != Kitchen {
		return out
	}
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	c, err := ensureClient(ctx, s.Role)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	out.Base, out.Source, out.Pin = c.Base, c.Source, c.Pin
	u := c.SignedIn()
	out.SignedIn = u.ID != ""
	out.UserID, out.UserName = u.ID, u.Name
	return out
}
