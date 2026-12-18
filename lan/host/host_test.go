package host_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"flocafe-nsgo/lan/client"
	"flocafe-nsgo/lan/host"
	"flocafe-nsgo/lan/internal/wire"
)

func newTestHost(t *testing.T) *host.Host {
	t.Helper()
	h, err := host.New(host.Config{
		Addr:        "127.0.0.1:0",
		DBPath:      filepath.Join(t.TempDir(), "lan.db"),
		QRAddr:      "127.0.0.1:0",
		DisableMDNS: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = h.Close() })
	return h
}

func TestPairingOrderSSEAndSurfaces(t *testing.T) {
	h := newTestHost(t)
	p := h.Pairing()
	if p.Addr != fmt.Sprintf("127.0.0.1:%d", h.Port()) {
		t.Fatalf("pairing addr = %q, want actual port", p.Addr)
	}
	parsed, err := wire.ParsePairing(h.QR())
	if err != nil {
		t.Fatalf("QR does not parse: %v", err)
	}
	if parsed.HostID != h.HostID() || parsed.Fingerprint != h.Fingerprint() || parsed.PIN != h.PIN() {
		t.Fatalf("QR field mismatch: %+v", parsed)
	}
	ctx := context.Background()

	// Wrong PIN is refused.
	if _, err := client.Connect(ctx, client.Config{
		Pairing: wire.Pairing{HostID: p.HostID, Fingerprint: p.Fingerprint, PIN: "000000", Addr: p.Addr},
		Name:    "badpin", Discover: true,
	}); err == nil {
		t.Fatal("wrong PIN connected")
	}

	// Wrong pinned fingerprint is refused before any request.
	bad := p
	bad.Fingerprint = strings.Repeat("0", 64)
	if _, err := client.Connect(ctx, client.Config{Pairing: bad, Name: "badfp"}); err == nil {
		t.Fatal("wrong fingerprint connected")
	}

	// Correct pairing, fallback path (mDNS is off in this test).
	c, err := client.Connect(ctx, client.Config{Pairing: p, Name: "pc1", Discover: true})
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer c.Close()
	if c.Source != "fallback" {
		t.Fatalf("source = %q, want fallback", c.Source)
	}

	// SSE receives the order created below.
	evCh := make(chan error, 1)
	go func() {
		ev, err := c.WaitEvent(ctx, func(e wire.OrderEvent) bool { return e.Order.ID == "pc1-1" }, 5*time.Second)
		if err == nil && ev.Order.TotalCents != 2*250+180 {
			err = fmt.Errorf("event total = %d", ev.Order.TotalCents)
		}
		evCh <- err
	}()
	time.Sleep(250 * time.Millisecond)

	o := wire.Order{ID: "pc1-1", Client: "pc1", Items: []wire.Item{
		{Name: "Coffee", Qty: 2, PriceCents: 250},
		{Name: "Croissant", Qty: 1, PriceCents: 180},
	}}
	ack, d, err := c.CreateOrder(ctx, o)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if ack.Duplicate || ack.Seq <= 0 || ack.TotalCents != 680 {
		t.Fatalf("unexpected ack: %+v", ack)
	}
	if d <= 0 {
		t.Fatal("no latency measured")
	}
	if err := <-evCh; err != nil {
		t.Fatalf("SSE: %v", err)
	}

	// Same id again: idempotent, no duplicate row.
	ack2, _, err := c.CreateOrder(ctx, o)
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if !ack2.Duplicate || ack2.Seq != ack.Seq {
		t.Fatalf("retry ack = %+v, want duplicate of %+v", ack2, ack)
	}

	// Input validation at the boundary.
	badOrders := []wire.Order{
		{ID: "bad id", Client: "pc1", Items: o.Items},
		{ID: "pc1-x", Client: "pc1", Items: nil},
		{ID: "pc1-x", Client: "pc1", Items: []wire.Item{{Name: "Coffee", Qty: 0, PriceCents: 1}}},
		{ID: "pc1-x", Client: "pc1", Items: []wire.Item{{Name: "", Qty: 1, PriceCents: 1}}},
		{ID: "pc1-x", Client: "pc1", Items: []wire.Item{{Name: "Coffee", Qty: 1, PriceCents: -1}}},
	}
	for _, bo := range badOrders {
		if _, _, err := c.CreateOrder(ctx, bo); err == nil {
			t.Fatalf("accepted invalid order %+v", bo)
		}
	}
	// Unknown JSON field rejected by Bind's DisallowUnknownFields.
	_, err = c.Call(ctx, "orders.create", map[string]any{"id": "pc1-z", "bogus": 1})
	if err == nil {
		t.Fatal("unknown field accepted")
	}
	orders, err := c.ListOrders(ctx)
	if err != nil || len(orders) != 1 {
		t.Fatalf("list = %d, err %v", len(orders), err)
	}

	// One server, one port: UI paths answer on the same base URL.
	hc := client.PinTransport(h.Fingerprint())
	for _, path := range []string{"/waiter", "/kds", "/ui.js", "/ui.css"} {
		res, err := hc.Get(c.Base + path)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != 200 || len(body) == 0 {
			t.Fatalf("GET %s = %d (%d bytes)", path, res.StatusCode, len(body))
		}
		if res.Header.Get("Content-Security-Policy") == "" || res.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("security headers missing on %s", path)
		}
	}
	// Unauthenticated API and SSE are refused.
	unauth := client.PinTransport(h.Fingerprint())
	for _, path := range []string{"/api/fn/orders.list", "/events"} {
		method := "GET"
		if strings.Contains(path, "/api/fn/") {
			method = "POST"
		}
		req, _ := http.NewRequest(method, c.Base+path, strings.NewReader("{}"))
		res, err := unauth.Do(req)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusUnauthorized {
			t.Fatalf("%s without token = %d, want 401", path, res.StatusCode)
		}
	}
	// Host header allowlist rejects a foreign name.
	req, _ := http.NewRequest("GET", c.Base+"/api/info", nil)
	req.Host = "evil.example"
	res, err := unauth.Do(req)
	if err != nil {
		t.Fatalf("bad host request: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusMisdirectedRequest {
		t.Fatalf("bad Host = %d, want 421", res.StatusCode)
	}
	// Cross-origin POST is refused.
	req, _ = http.NewRequest("POST", c.Base+"/api/fn/orders.list", strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Origin", "https://evil.example")
	res, err = unauth.Do(req)
	if err != nil {
		t.Fatalf("cross-origin: %v", err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin = %d, want 403", res.StatusCode)
	}

	// H3: the same function table is callable locally, without HTTP.
	raw, err := h.Registry().Call(ctx, "host.info", nil)
	if err != nil {
		t.Fatalf("local call: %v", err)
	}
	var info wire.Info
	if err := json.Unmarshal(raw, &info); err != nil || info.HostID != h.HostID() || info.Schema != wire.Schema {
		t.Fatalf("local info = %+v, err %v", info, err)
	}
	if _, err := h.Registry().Call(ctx, "no.such", nil); err == nil {
		t.Fatal("unknown function accepted")
	}
}

func TestConcurrentOrdersSingleWriter(t *testing.T) {
	h := newTestHost(t)
	ctx := context.Background()
	c, err := client.Connect(ctx, client.Config{Pairing: h.Pairing(), Name: "load", Discover: false, ForceFallback: true})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	const clients, per = 20, 25
	var wg sync.WaitGroup
	errs := make(chan error, clients*per)
	seen := sync.Map{}
	for i := 0; i < clients; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for j := 0; j < per; j++ {
				o := wire.Order{
					ID: fmt.Sprintf("c%d-%d", i, j), Client: fmt.Sprintf("c%d", i),
					Items: []wire.Item{{Name: "Coffee", Qty: 1, PriceCents: 250}},
				}
				ack, _, err := c.CreateOrder(ctx, o)
				if err != nil {
					errs <- err
					return
				}
				if ack.Duplicate || ack.ID != o.ID {
					errs <- fmt.Errorf("bad ack %+v", ack)
					return
				}
				if _, dup := seen.LoadOrStore(ack.Seq, true); dup {
					errs <- fmt.Errorf("duplicate seq %d", ack.Seq)
					return
				}
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	n, err := h.DB().CountOrders(ctx)
	if err != nil || n != clients*per {
		t.Fatalf("count = %d, err %v, want %d", n, err, clients*per)
	}
	orders, err := h.DB().ListOrders(ctx)
	if err != nil || len(orders) != clients*per {
		t.Fatalf("list = %d, err %v", len(orders), err)
	}
	ids := map[string]bool{}
	for _, o := range orders {
		if ids[o.ID] {
			t.Fatalf("duplicate order id %s", o.ID)
		}
		ids[o.ID] = true
	}
}

func TestPairingRateLimit(t *testing.T) {
	h := newTestHost(t)
	hc := client.PinTransport(h.Fingerprint())
	var last int
	for i := 0; i < 7; i++ {
		body, _ := json.Marshal(wire.PairRequest{PIN: "000000", Name: "x"})
		req, _ := http.NewRequest("POST", fmt.Sprintf("https://127.0.0.1:%d/pair", h.Port()), strings.NewReader(string(body)))
		req.Header.Set("Content-Type", "application/json")
		res, err := hc.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		last = res.StatusCode
		if i == 4 && last != http.StatusUnauthorized {
			t.Fatalf("attempt %d = %d, want 401 before the cap", i+1, last)
		}
	}
	if last != http.StatusTooManyRequests {
		t.Fatalf("after 5 failures = %d, want 429", last)
	}
}

func TestPairingStringAndFingerprint(t *testing.T) {
	p := wire.Pairing{HostID: "abcdef123456", Fingerprint: strings.Repeat("ab", 32), PIN: "123456", Addr: "192.0.2.5:8443"}
	q := p.String()
	got, err := wire.ParsePairing(q)
	if err != nil || got != p {
		t.Fatalf("roundtrip %q -> %+v, err %v", q, got, err)
	}
	for _, bad := range []string{"http://x/?host=abcdef123456", "flocafe://h/?host=x&fp=ab&pin=123456", "flocafe://h/?host=abcdef123456&fp=" + strings.Repeat("ab", 32) + "&pin=123"} {
		if _, err := wire.ParsePairing(bad); err == nil {
			t.Fatalf("accepted bad pairing %q", bad)
		}
	}
}
