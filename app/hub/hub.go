// Package hub is the POS server: one HTTPS listener with the remote function
// call, PIN login sessions, SSE events and mDNS advertising.
package hub

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"app/flows"
	"app/internal/mdns"
)

const (
	// Version is the hub protocol version advertised in mDNS TXT.
	Version = "1"
	// ServiceType is the DNS-SD service the hub advertises.
	ServiceType = "_flocafe._tcp"
	// DefaultAddr is the hub's one port.
	DefaultAddr = "0.0.0.0:8443"
)

type Config struct {
	Addr        string           // listen address; empty means DefaultAddr
	DataDir     string           // app data folder: TLS key and certificate, host id
	HostID      string           // optional; stored in DataDir when empty
	DisableMDNS bool             // tests turn it off
	Now         func() time.Time // session clock; nil means time.Now
	Logger      func(format string, args ...any)
}

type Hub struct {
	cfg      Config
	hostID   string
	cert     tls.Certificate
	pin      string
	sessions *sessions
	events   *broker
	mux      *http.ServeMux
	stopObs  func()

	mu     sync.Mutex
	ln     net.Listener
	srv    *http.Server
	port   int
	adv    *mdns.Advertiser
	closed bool
	once   sync.Once
	logf   func(format string, args ...any)
}

// New prepares the hub: TLS key and certificate, routes and the status
// observer. Call Start to listen and advertise.
func New(cfg Config) (*Hub, error) {
	if cfg.DataDir == "" {
		return nil, errors.New("hub: DataDir is required")
	}
	if cfg.Addr == "" {
		cfg.Addr = DefaultAddr
	}
	if cfg.Logger == nil {
		cfg.Logger = func(string, ...any) {}
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	hostID := cfg.HostID
	if hostID == "" {
		id, err := loadOrCreateHostID(cfg.DataDir)
		if err != nil {
			return nil, err
		}
		hostID = id
	}
	cert, err := loadOrCreateCert(cfg.DataDir)
	if err != nil {
		return nil, err
	}
	if len(cert.Certificate) == 0 {
		return nil, errors.New("hub: certificate has no leaf")
	}
	pin, err := SPKIPin(cert.Certificate[0])
	if err != nil {
		return nil, err
	}
	h := &Hub{
		cfg:      cfg,
		hostID:   hostID,
		cert:     cert,
		pin:      pin,
		sessions: newSessions(cfg.DataDir, cfg.Now),
		events:   newBroker(),
		logf:     cfg.Logger,
	}
	h.mux = h.routes()
	h.stopObs = flows.Observe(h.observe)
	setCurrent(h)
	return h, nil
}

var (
	currentMu sync.Mutex
	currentH  *Hub
)

// Current returns the hub this process started, for the server app settings
// functions that run in the POS process. It is nil before New and after Close.
func Current() *Hub {
	currentMu.Lock()
	defer currentMu.Unlock()
	return currentH
}

// SetCurrent registers the hub that the settings functions read.
func SetCurrent(h *Hub) { setCurrent(h) }

func setCurrent(h *Hub) {
	currentMu.Lock()
	currentH = h
	currentMu.Unlock()
}

func loadOrCreateHostID(dir string) (string, error) {
	p := filepath.Join(dir, "hub-id")
	if b, err := os.ReadFile(p); err == nil {
		if id := strings.TrimSpace(string(b)); id != "" {
			return id, nil
		}
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	id := hex.EncodeToString(buf)
	if err := os.WriteFile(p, []byte(id+"\n"), 0o600); err != nil {
		return "", err
	}
	return id, nil
}

// HostID returns the hub's stable id.
func (h *Hub) HostID() string { return h.hostID }

// Cert returns the hub's TLS certificate.
func (h *Hub) Cert() tls.Certificate { return h.cert }

// Handler returns the HTTPS handler for tests and Start.
func (h *Hub) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		h.mux.ServeHTTP(w, r)
	})
}

// Start listens with TLS and advertises _flocafe._tcp unless mDNS is off.
func (h *Hub) Start() error {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return errors.New("hub: closed")
	}
	if h.srv != nil {
		h.mu.Unlock()
		return errors.New("hub: already started")
	}
	ln, err := net.Listen("tcp", h.cfg.Addr)
	if err != nil {
		h.mu.Unlock()
		return err
	}
	tlsLn := tls.NewListener(ln, &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{h.cert},
	})
	port := ln.Addr().(*net.TCPAddr).Port
	srv := &http.Server{
		Handler:           h.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	h.ln, h.srv, h.port = tlsLn, srv, port
	h.mu.Unlock()

	go func() {
		if err := srv.Serve(tlsLn); err != nil && !errors.Is(err, http.ErrServerClosed) {
			h.logf("hub: serve: %v", err)
		}
	}()
	if !h.cfg.DisableMDNS {
		adv, err := mdns.Start(mdns.Config{
			HostID:   h.hostID,
			Instance: "FloCafe-" + h.hostID,
			Port:     port,
			TXT:      []string{"version=" + Version, "schema=" + strconv.Itoa(h.schemaVersion()), "host=" + h.hostID},
			Logger:   h.logf,
		})
		if err != nil {
			h.logf("hub: mdns: %v", err)
		} else {
			h.mu.Lock()
			h.adv = adv
			h.mu.Unlock()
		}
	}
	return nil
}

// Port returns the listening port after Start.
func (h *Hub) Port() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.port
}

// Close stops the listener, mDNS and the status observer.
func (h *Hub) Close() error {
	var first error
	h.once.Do(func() {
		h.mu.Lock()
		h.closed = true
		adv, srv := h.adv, h.srv
		h.mu.Unlock()
		if h.stopObs != nil {
			h.stopObs()
		}
		if srv != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if err := srv.Shutdown(ctx); err != nil {
				first = err
			}
		}
		if adv != nil {
			_ = adv.Close()
		}
		currentMu.Lock()
		if currentH == h {
			currentH = nil
		}
		currentMu.Unlock()
	})
	return first
}

// observe reads what it needs from the write's own transaction and returns the
// publish to run after the commit. The runner drops it when the transaction
// rolls back, so a client never hears about a status that did not land.
func (h *Hub) observe(ctx context.Context, x flows.Execer, table string, id any, status string) func() {
	switch table {
	case "orders":
		if oid, ok := toInt64(id); ok {
			return func() { h.events.publish("order", oid) }
		}
	case "order_items":
		var oid int64
		if err := x.QueryRowContext(ctx, `SELECT order_id FROM order_items WHERE id = ?`, id).Scan(&oid); err == nil {
			return func() { h.events.publish("item", oid) }
		}
	}
	return nil
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int64:
		return n, true
	case int:
		return int64(n), true
	case int32:
		return int64(n), true
	default:
		return 0, false
	}
}
