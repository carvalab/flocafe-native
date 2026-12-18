package role

import (
	"bufio"
	"bytes"
	"context"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"app/hub"
	"app/internal/mdns"
)

// Config configures a hub connection for one device.
type Config struct {
	DataDir         string
	Address         string // manual hub address, host:port
	Role            Role
	Discover        bool // try mDNS first
	DiscoverTimeout time.Duration
}

// Client talks to the hub over pinned HTTPS.
type Client struct {
	Base   string
	Source string // "mdns" or "manual"
	Role   Role
	Pin    string

	hc  *http.Client
	sc  *http.Client // stream client without a whole-request timeout
	dir string

	mu      sync.RWMutex
	token   string
	user    User
	pinned  string
	seenPin string
}

// Connect finds the hub (mDNS first, manual address as fallback), checks its
// public key against the stored pin, and pins the key on the first connect.
func Connect(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.DiscoverTimeout == 0 {
		cfg.DiscoverTimeout = 2500 * time.Millisecond
	}
	if cfg.DataDir == "" {
		cfg.DataDir = DataDir()
	}
	state, err := loadStateFrom(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	pinned := state.HubPin
	var base, source string
	var discoverErr error
	if cfg.Discover {
		svc, err := mdns.Find(ctx, hub.ServiceType, cfg.DiscoverTimeout, func(mdns.Service) bool { return true })
		if err == nil {
			base = "https://" + net.JoinHostPort(svc.Addr.String(), strconv.Itoa(svc.Port))
			source = "mdns"
		} else {
			discoverErr = err
		}
	}
	if base == "" && cfg.Address != "" {
		addr := strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(cfg.Address), "https://"), "http://")
		addr = strings.TrimSuffix(addr, "/")
		if _, _, err := net.SplitHostPort(addr); err != nil {
			addr = net.JoinHostPort(addr, "8443")
		}
		base, source = "https://"+addr, "manual"
	}
	if base == "" {
		if discoverErr != nil {
			return nil, fmt.Errorf("hub not found by mDNS (%v) and no manual address is set", discoverErr)
		}
		return nil, errors.New("hub not found by mDNS and no manual address is set")
	}
	c := &Client{Base: base, Source: source, Role: cfg.Role, dir: cfg.DataDir, pinned: pinned}
	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: true, // the hub's key pin replaces the CA check
		VerifyPeerCertificate: func(rawCerts [][]byte, _ [][]*x509.Certificate) error {
			return c.verifyPeer(rawCerts)
		},
	}
	tr := &http.Transport{TLSClientConfig: tlsCfg, IdleConnTimeout: 60 * time.Second}
	c.hc = &http.Client{Transport: tr, Timeout: 15 * time.Second}
	c.sc = &http.Client{Transport: tr}
	// A first request checks the pin (or records it) and confirms the hub.
	infoCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	if _, err := c.Info(infoCtx); err != nil {
		tr.CloseIdleConnections()
		return nil, err
	}
	c.Pin = c.seenPin
	if c.pinned == "" && c.Pin != "" {
		state.HubPin = c.Pin
		if err := saveStateTo(cfg.DataDir, state); err != nil {
			return nil, err
		}
		c.pinned = c.Pin
	}
	return c, nil
}

func (c *Client) verifyPeer(rawCerts [][]byte) error {
	if len(rawCerts) == 0 {
		return errors.New("hub sent no certificate")
	}
	got, err := hub.SPKIPin(rawCerts[0])
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.seenPin = got
	want := c.pinned
	c.mu.Unlock()
	if want == "" {
		return nil // first connect: trust on first use
	}
	if subtle.ConstantTimeCompare([]byte(want), []byte(got)) != 1 {
		return fmt.Errorf("hub key changed: this device pinned %s, but the hub now has %s", want, got)
	}
	return nil
}

type Info struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	HostID  string `json:"host_id"`
	Schema  int    `json:"schema"`
}

func (c *Client) Info(ctx context.Context) (Info, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+"/api/info", nil)
	if err != nil {
		return Info{}, err
	}
	res, err := c.hc.Do(req)
	if err != nil {
		return Info{}, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode != http.StatusOK {
		return Info{}, fmt.Errorf("hub info failed: %s", res.Status)
	}
	var info Info
	if err := json.Unmarshal(data, &info); err != nil {
		return Info{}, errors.New("hub info is not valid JSON")
	}
	return info, nil
}

func deviceName(role string) string {
	if role == "" {
		return "Device on " + runtime.GOOS
	}
	return strings.ToUpper(role[:1]) + role[1:] + " on " + runtime.GOOS
}

// User is a staff member as the hub returns it after login.
type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
}

// Login checks a staff PIN on the hub and stores the session token.
func (c *Client) Login(ctx context.Context, userID, pin string) (User, error) {
	body, _ := json.Marshal(map[string]string{
		"user_id": userID, "pin": pin, "role": string(c.Role),
		"device": deviceName(string(c.Role)),
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/api/login", bytes.NewReader(body))
	if err != nil {
		return User{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.hc.Do(req)
	if err != nil {
		return User{}, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 16<<10))
	if res.StatusCode != http.StatusOK {
		return User{}, errors.New(errorMessage(data, res.Status))
	}
	var out struct {
		Token string `json:"token"`
		User  User   `json:"user"`
	}
	if err := json.Unmarshal(data, &out); err != nil || out.Token == "" {
		return User{}, errors.New("hub login returned an invalid answer")
	}
	c.mu.Lock()
	c.token, c.user = out.Token, out.User
	c.mu.Unlock()
	return out.User, nil
}

// PinUser is one entry of the hub's PIN picker.
type PinUser struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// PinUsers reads the hub's public PIN picker (GET /api/pin-users, FloCafe
// main/routes/auth.ts:434).
func (c *Client) PinUsers(ctx context.Context) ([]PinUser, error) {
	// The kitchen picker lists only kitchen staff (FloCafe
	// GET /api/auth/pin-users?scope=kds, main/routes/auth.ts:434).
	url := c.Base + "/api/pin-users"
	if c.Role == Kitchen {
		url += "?scope=kds"
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	res, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if res.StatusCode != http.StatusOK {
		return nil, errors.New(errorMessage(data, res.Status))
	}
	var out struct {
		Users []PinUser `json:"users"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, errors.New("hub pin users returned an invalid answer")
	}
	return out.Users, nil
}

// Logout drops the session on the hub and forgets the token here.
func (c *Client) Logout() {
	c.mu.Lock()
	token := c.token
	c.token, c.user = "", User{}
	c.mu.Unlock()
	if token == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/api/logout", nil)
	if err != nil {
		return
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if res, err := c.hc.Do(req); err == nil {
		res.Body.Close()
	}
}

func (c *Client) SignedIn() User {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.user
}

func errorMessage(data []byte, status string) string {
	var e struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(data, &e) == nil && e.Error != "" {
		return e.Error
	}
	return "hub request failed: " + status
}

// Call sends one function call to the hub and returns its generic JSON result.
func (c *Client) Call(ctx context.Context, pkg, name string, args ...any) (any, error) {
	c.mu.RLock()
	token := c.token
	c.mu.RUnlock()
	if token == "" {
		return nil, errors.New("not signed in")
	}
	if _, has := ctx.Deadline(); !has {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
	}
	if args == nil {
		args = []any{}
	}
	body, err := json.Marshal(map[string]any{"args": args})
	if err != nil {
		return nil, err
	}
	u := c.Base + "/api/fn/" + pkg + "/" + name
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, errors.New(errorMessage(data, res.Status))
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var out struct {
		Result any `json:"result"`
	}
	if err := dec.Decode(&out); err != nil {
		return nil, errors.New("hub call returned an invalid answer")
	}
	return out.Result, nil
}

// Events listens to the hub SSE stream until ctx ends or the stream closes.
func (c *Client) Events(ctx context.Context, onEvent func(hub.Event)) error {
	c.mu.RLock()
	token := c.token
	c.mu.RUnlock()
	if token == "" {
		return errors.New("not signed in")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+"/events", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := c.sc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(res.Body, 4<<10))
		return errors.New(errorMessage(data, res.Status))
	}
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 0, 64<<10), 256<<10)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data: ") {
			continue
		}
		var ev hub.Event
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &ev); err != nil {
			continue
		}
		onEvent(ev)
	}
	return sc.Err()
}
