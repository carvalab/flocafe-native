// Package host is the prototype single-port server: one HTTP(S) listener with
// /api/fn, /events, /kds and /waiter paths (H1, H3, H5), TLS with a pinned
// certificate and PIN pairing (H6), and one SQLite writer.
package host

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"embed"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"flocafe-nsgo/lan/internal/fn"
	"flocafe-nsgo/lan/internal/mdns"
	"flocafe-nsgo/lan/internal/wire"
)

//go:embed static/*
var staticFS embed.FS

type Config struct {
	Addr        string // listen address, default 0.0.0.0:0
	DBPath      string
	HostID      string // optional, random if empty
	QRAddr      string // host:port written into the QR string, default first LAN IP + port
	DisableMDNS bool
	Logger      func(format string, args ...any)
}

type Host struct {
	cfg    Config
	store  *Store
	hostID string
	pin    string
	fp     string
	cert   tls.Certificate
	ln     net.Listener
	srv    *http.Server
	port   int
	adv    *mdns.Advertiser
	reg    *fn.Registry
	hub    *sseHub
	fails  *failLimiter
	closed chan struct{}
	once   sync.Once
	logf   func(format string, args ...any)
	mdnsMu sync.Mutex
	mdnsOK bool
}

func New(cfg Config) (*Host, error) {
	if cfg.Addr == "" {
		cfg.Addr = "0.0.0.0:0"
	}
	if cfg.Logger == nil {
		cfg.Logger = func(string, ...any) {}
	}
	if cfg.HostID == "" {
		cfg.HostID = randHex(6)
	}
	store, err := OpenStore(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("store: %w", err)
	}
	h := &Host{
		cfg: cfg, store: store, hostID: cfg.HostID,
		pin: randPIN(), hub: newSSEHub(), fails: newFailLimiter(),
		closed: make(chan struct{}), logf: cfg.Logger,
	}
	if err := h.makeCert(); err != nil {
		store.Close()
		return nil, fmt.Errorf("certificate: %w", err)
	}
	ln, err := net.Listen("tcp", cfg.Addr)
	if err != nil {
		store.Close()
		return nil, err
	}
	h.ln = tls.NewListener(ln, &tls.Config{
		MinVersion:   tls.VersionTLS12,
		Certificates: []tls.Certificate{h.cert},
	})
	h.port = ln.Addr().(*net.TCPAddr).Port
	h.reg = fn.New(h.reqAuthed)
	h.registerFunctions()
	h.srv = &http.Server{
		Handler:           h.middleware(h.routes()),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    64 << 10,
		ErrorLog:          log.New(io.Discard, "", 0),
	}
	go func() {
		if err := h.srv.Serve(h.ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			h.logf("http: %v", err)
		}
	}()
	if !cfg.DisableMDNS {
		if err := h.startMDNS(); err != nil {
			h.logf("mdns: %v", err)
		} else {
			h.mdnsMu.Lock()
			h.mdnsOK = true
			h.mdnsMu.Unlock()
		}
	}
	return h, nil
}

func (h *Host) startMDNS() error {
	adv, err := mdns.Start(mdns.Config{
		HostID:   h.hostID,
		Instance: "FloCafe-" + h.hostID,
		Port:     h.port,
		TXT:      []string{"version=" + wire.Version, "schema=1", "host=" + h.hostID},
		Logger:   h.logf,
	})
	if err != nil {
		return err
	}
	h.adv = adv
	return nil
}

func (h *Host) MDNSRunning() bool {
	h.mdnsMu.Lock()
	defer h.mdnsMu.Unlock()
	return h.mdnsOK
}

func (h *Host) Port() int                { return h.port }
func (h *Host) HostID() string           { return h.hostID }
func (h *Host) Fingerprint() string      { return h.fp }
func (h *Host) PIN() string              { return h.pin }
func (h *Host) DB() *Store               { return h.store }
func (h *Host) Registry() *fn.Registry   { return h.reg }
func (h *Host) Addr() string             { return net.JoinHostPort(h.qrHost(), fmt.Sprint(h.port)) }
func (h *Host) IPChanges() int {
	if h.adv == nil {
		return 0
	}
	return h.adv.IPChanges()
}

func (h *Host) qrHost() string {
	if h.cfg.QRAddr != "" {
		host, _, err := net.SplitHostPort(h.cfg.QRAddr)
		if err == nil {
			return host
		}
		return h.cfg.QRAddr
	}
	if ip := firstLANIPv4(); ip != "" {
		return ip
	}
	return "127.0.0.1"
}

func (h *Host) Pairing() wire.Pairing {
	return wire.Pairing{HostID: h.hostID, Fingerprint: h.fp, PIN: h.pin, Addr: h.Addr()}
}

func (h *Host) QR() string { return h.Pairing().String() }

func (h *Host) Close() error {
	var first error
	h.once.Do(func() {
		close(h.closed)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := h.srv.Shutdown(ctx); err != nil {
			first = err
		}
		if h.adv != nil {
			_ = h.adv.Close()
		}
		if err := h.store.Close(); err != nil && first == nil {
			first = err
		}
	})
	return first
}

func (h *Host) makeCert() error {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return err
	}
	hostname := "flocafe-" + h.hostID + ".local"
	tmpl := x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "FloCafe Host " + h.hostID, Organization: []string{"FloCafe"}},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().AddDate(1, 0, 0),
		KeyUsage:              x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{"localhost", hostname},
		IPAddresses:           []net.IP{net.ParseIP("127.0.0.1")},
	}
	for _, ip := range lanIPv4s() {
		tmpl.IPAddresses = append(tmpl.IPAddresses, net.ParseIP(ip))
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(der)
	h.fp = hex.EncodeToString(sum[:])
	h.cert = tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
	return nil
}

func (h *Host) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /pair", h.handlePair)
	mux.HandleFunc("GET /api/info", h.handleInfo)
	mux.Handle("/api/fn/", h.reg)
	mux.HandleFunc("GET /events", h.handleEvents)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/waiter", http.StatusFound)
	})
	mux.HandleFunc("GET /kds", h.static("kds.html", "text/html; charset=utf-8"))
	mux.HandleFunc("GET /waiter", h.static("waiter.html", "text/html; charset=utf-8"))
	mux.HandleFunc("GET /ui.js", h.static("ui.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /ui.css", h.static("ui.css", "text/css; charset=utf-8"))
	return mux
}

func (h *Host) static(name, ctype string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := staticFS.ReadFile("static/" + name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", ctype)
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(data)
	}
}

// middleware adds security headers, a Host allowlist (like FloCafe's HTTPS
// front) and a same-origin check for browser POSTs (CSRF defence on top of
// SameSite=Strict cookies).
func (h *Host) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; style-src 'self'; img-src 'self' data:")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		w.Header().Set("Cache-Control", "no-store")
		if !allowedHostHeader(r.Host, h.hostID) {
			http.Error(w, `{"error":"unexpected host"}`, http.StatusMisdirectedRequest)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if origin := r.Header.Get("Origin"); origin != "" {
				u, err := url.Parse(origin)
				if err != nil || !strings.EqualFold(u.Host, r.Host) {
					http.Error(w, `{"error":"cross-origin request refused"}`, http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func allowedHostHeader(hostport, hostID string) bool {
	if hostport == "" {
		return false
	}
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.ToLower(strings.Trim(host, "[]"))
	switch host {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	if host == "flocafe-"+hostID+".local" {
		return true
	}
	if ip := net.ParseIP(host).To4(); ip != nil {
		return ip[0] == 10 || (ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31) || (ip[0] == 192 && ip[1] == 168)
	}
	return false
}

func (h *Host) handleInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, wire.Info{HostID: h.hostID, Version: wire.Version, Schema: wire.Schema, Port: h.port})
}

func (h *Host) handlePair(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if !h.fails.allow(ip) {
		time.Sleep(250 * time.Millisecond)
		http.Error(w, `{"error":"too many attempts, wait a few minutes"}`, http.StatusTooManyRequests)
		return
	}
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		http.Error(w, `{"error":"content type must be application/json"}`, http.StatusUnsupportedMediaType)
		return
	}
	var req wire.PairRequest
	body := http.MaxBytesReader(w, r.Body, 4<<10)
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(req.Name)
	if len(name) > 64 {
		http.Error(w, `{"error":"name too long"}`, http.StatusBadRequest)
		return
	}
	if name == "" {
		name = "device"
	}
	if subtle.ConstantTimeCompare([]byte(req.PIN), []byte(h.pin)) != 1 {
		h.fails.fail(ip)
		http.Error(w, `{"error":"wrong PIN"}`, http.StatusUnauthorized)
		return
	}
	token := randToken()
	if err := h.store.AddDevice(r.Context(), name, hashToken(token)); err != nil {
		h.logf("pair: store device: %v", err)
		http.Error(w, `{"error":"could not pair"}`, http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: "flocafe_token", Value: token, Path: "/", MaxAge: 30 * 24 * 3600,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
	writeJSON(w, wire.PairResponse{Token: token, HostID: h.hostID})
}

func (h *Host) tokenOf(r *http.Request) string {
	if auth := r.Header.Get("Authorization"); strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	if c, err := r.Cookie("flocafe_token"); err == nil {
		return c.Value
	}
	return ""
}

func (h *Host) reqAuthed(r *http.Request) bool {
	tok := h.tokenOf(r)
	if len(tok) < 20 || len(tok) > 128 {
		return false
	}
	return h.store.HasDevice(r.Context(), hashToken(tok))
}

func (h *Host) handleEvents(w http.ResponseWriter, r *http.Request) {
	if !h.reqAuthed(r) {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, `{"error":"streaming unsupported"}`, http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	ch, cancel := h.hub.Subscribe()
	defer cancel()
	fmt.Fprint(w, "retry: 1000\n: connected\n\n")
	flusher.Flush()
	keep := time.NewTicker(15 * time.Second)
	defer keep.Stop()
	for {
		select {
		case ev := <-ch:
			var oe wire.OrderEvent
			if err := json.Unmarshal(ev, &oe); err != nil {
				continue
			}
			fmt.Fprintf(w, "id: %d\nevent: order\ndata: %s\n\n", oe.Seq, ev)
			flusher.Flush()
		case <-keep.C:
			fmt.Fprint(w, ": keepalive\n\n")
			flusher.Flush()
		case <-r.Context().Done():
			return
		case <-h.closed:
			return
		}
	}
}

var orderIDRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

func validateOrder(o *wire.Order) error {
	if !orderIDRe.MatchString(o.ID) {
		return errors.New("order id must be 1-64 safe characters")
	}
	if !orderIDRe.MatchString(o.Client) {
		return errors.New("client must be 1-64 safe characters")
	}
	if len(o.Items) == 0 || len(o.Items) > 100 {
		return errors.New("order must have 1-100 items")
	}
	var total int64
	for i := range o.Items {
		it := &o.Items[i]
		it.Name = strings.TrimSpace(it.Name)
		if it.Name == "" || len(it.Name) > 80 {
			return fmt.Errorf("item %d: name must be 1-80 characters", i)
		}
		if it.Qty < 1 || it.Qty > 999 {
			return fmt.Errorf("item %d: quantity must be 1-999", i)
		}
		if it.PriceCents < 0 || it.PriceCents > 100_000_000 {
			return fmt.Errorf("item %d: invalid price", i)
		}
		line := int64(it.Qty) * it.PriceCents
		if total > 1_000_000_000_000-line {
			return errors.New("order total too large")
		}
		total += line
	}
	o.TotalCents = total
	return nil
}

func (h *Host) registerFunctions() {
	fn.Bind(h.reg, "host.info", func(ctx context.Context, _ struct{}) (wire.Info, error) {
		return wire.Info{HostID: h.hostID, Version: wire.Version, Schema: wire.Schema, Port: h.port}, nil
	})
	fn.Bind(h.reg, "orders.create", func(ctx context.Context, o wire.Order) (wire.Ack, error) {
		if err := validateOrder(&o); err != nil {
			return wire.Ack{}, err
		}
		ack, err := h.store.CreateOrder(ctx, o)
		if err != nil {
			return wire.Ack{}, errors.New("could not save order")
		}
		if !ack.Duplicate {
			ev, _ := json.Marshal(wire.OrderEvent{Type: "order", Order: o, Seq: ack.Seq})
			h.hub.Broadcast(ev)
		}
		return ack, nil
	})
	fn.Bind(h.reg, "orders.list", func(ctx context.Context, _ struct{}) ([]wire.Order, error) {
		orders, err := h.store.ListOrders(ctx)
		if err != nil {
			return nil, errors.New("could not list orders")
		}
		if orders == nil {
			orders = []wire.Order{}
		}
		return orders, nil
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func hashToken(tok string) string {
	sum := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(sum[:])
}

func randBytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return b
}

func randHex(n int) string { return hex.EncodeToString(randBytes(n)) }

func randToken() string { return base64.RawURLEncoding.EncodeToString(randBytes(24)) }

func randPIN() string {
	v, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", v.Int64())
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func lanIPv4s() []string {
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var out []string
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok || ipnet.IP.To4() == nil || ipnet.IP.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, ipnet.IP.String())
		}
	}
	return out
}

func firstLANIPv4() string {
	ips := lanIPv4s()
	if len(ips) > 0 {
		return ips[0]
	}
	return ""
}

// sseHub fans out order events. A slow subscriber drops events instead of
// blocking the writer; a reconnecting client catches up with orders.list.
type sseHub struct {
	mu   sync.Mutex
	subs map[chan []byte]struct{}
}

func newSSEHub() *sseHub { return &sseHub{subs: map[chan []byte]struct{}{}} }

func (h *sseHub) Subscribe() (chan []byte, func()) {
	ch := make(chan []byte, 64)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		delete(h.subs, ch)
		h.mu.Unlock()
	}
}

func (h *sseHub) Broadcast(ev []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		select {
		case ch <- ev:
		default:
		}
	}
}

// failLimiter allows 5 failed PIN attempts per IP in 5 minutes; a valid PIN
// does not count, so many devices can pair at once.
type failLimiter struct {
	mu    sync.Mutex
	fails map[string][]time.Time
}

func newFailLimiter() *failLimiter { return &failLimiter{fails: map[string][]time.Time{}} }

func (l *failLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := time.Now().Add(-5 * time.Minute)
	keep := l.fails[ip][:0]
	for _, t := range l.fails[ip] {
		if t.After(cut) {
			keep = append(keep, t)
		}
	}
	if len(keep) == 0 {
		delete(l.fails, ip)
	} else {
		l.fails[ip] = keep
	}
	return len(keep) < 5
}

func (l *failLimiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.fails) > 1000 {
		l.fails = map[string][]time.Time{}
	}
	l.fails[ip] = append(l.fails[ip], time.Now())
}
