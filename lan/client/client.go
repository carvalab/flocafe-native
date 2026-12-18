// Package client is the Go LAN client: find the host by DNS-SD or fallback
// address, pin the host certificate, pair once for a device token, then call
// the same JSON functions over HTTPS and listen to the SSE stream.
package client

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"flocafe-nsgo/lan/internal/mdns"
	"flocafe-nsgo/lan/internal/wire"
)

type Config struct {
	Pairing       wire.Pairing
	Name          string
	Discover      bool
	DiscoverWait  time.Duration
	Token         string // reuse an existing device token (optional)
	ForceFallback bool   // skip mDNS, use the QR address (multicast-blocked test)
}

type Client struct {
	Base   string
	Source string // "mdns" or "fallback"
	Token  string
	hc     *http.Client
}

// PinTransport accepts only the leaf certificate whose SHA-256 equals the
// fingerprint carried by the QR/PIN pairing. No CA install is needed.
func PinTransport(fingerprint string) *http.Client {
	pin := strings.ToLower(strings.TrimSpace(fingerprint))
	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				MinVersion:         tls.VersionTLS12,
				InsecureSkipVerify: true, // chain check is replaced by the leaf pin below
				VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
					if len(raw) == 0 {
						return errors.New("no certificate")
					}
					sum := sha256.Sum256(raw[0])
					got := hex.EncodeToString(sum[:])
					if subtle.ConstantTimeCompare([]byte(got), []byte(pin)) != 1 {
						return fmt.Errorf("certificate fingerprint mismatch: got %s", got)
					}
					cert, err := x509.ParseCertificate(raw[0])
					if err != nil {
						return errors.New("cannot parse certificate")
					}
					if time.Now().After(cert.NotAfter) {
						return errors.New("host certificate expired")
					}
					return nil
				},
			},
			IdleConnTimeout: 60 * time.Second,
		},
		Timeout: 15 * time.Second,
	}
}

// Discover locates the host advertised as _flocafe._tcp whose TXT host equals
// the pairing host id. It returns the HTTPS base URL.
func Discover(ctx context.Context, hostID string, timeout time.Duration) (string, error) {
	svc, err := mdns.Find(ctx, wire.ServiceType, timeout, func(s mdns.Service) bool {
		return s.TXT["host"] == hostID
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("https://%s", net.JoinHostPort(svc.Addr.String(), fmt.Sprint(svc.Port))), nil
}

func Connect(ctx context.Context, cfg Config) (*Client, error) {
	if err := cfg.Pairing.Validate(); err != nil {
		return nil, err
	}
	if cfg.Name == "" {
		cfg.Name = "go-client"
	}
	if cfg.DiscoverWait == 0 {
		cfg.DiscoverWait = 4 * time.Second
	}
	var (
		base   string
		source string
	)
	useMDNS := cfg.Discover && !cfg.ForceFallback
	if useMDNS {
		b, err := Discover(ctx, cfg.Pairing.HostID, cfg.DiscoverWait)
		if err == nil {
			base, source = b, "mdns"
		}
	}
	if base == "" {
		if cfg.Pairing.Addr == "" {
			return nil, errors.New("host not found by mDNS and no fallback address in pairing")
		}
		base, source = "https://"+cfg.Pairing.Addr, "fallback"
	}
	c := &Client{Base: base, Source: source, hc: PinTransport(cfg.Pairing.Fingerprint), Token: cfg.Token}
	if c.Token == "" {
		if err := c.Pair(ctx, cfg.Pairing.PIN, cfg.Name); err != nil {
			return nil, err
		}
	}
	return c, nil
}

func (c *Client) Pair(ctx context.Context, pin, name string) error {
	body, _ := json.Marshal(wire.PairRequest{PIN: pin, Name: name})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/pair", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 8<<10))
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("pair failed: %s: %s", res.Status, strings.TrimSpace(string(data)))
	}
	var out wire.PairResponse
	if err := json.Unmarshal(data, &out); err != nil {
		return err
	}
	if out.Token == "" {
		return errors.New("pair: empty token")
	}
	c.Token = out.Token
	return nil
}

// Call invokes one host function over HTTPS and returns the raw JSON result.
func (c *Client) Call(ctx context.Context, name string, args any) (json.RawMessage, error) {
	body, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Base+"/api/fn/"+name, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	res, err := c.hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s: %s", name, res.Status, strings.TrimSpace(string(data)))
	}
	return data, nil
}

// CreateOrder posts one order and measures the full write latency.
func (c *Client) CreateOrder(ctx context.Context, o wire.Order) (wire.Ack, time.Duration, error) {
	start := time.Now()
	raw, err := c.Call(ctx, "orders.create", o)
	d := time.Since(start)
	if err != nil {
		return wire.Ack{}, d, err
	}
	var ack wire.Ack
	if err := json.Unmarshal(raw, &ack); err != nil {
		return wire.Ack{}, d, err
	}
	return ack, d, nil
}

func (c *Client) ListOrders(ctx context.Context) ([]wire.Order, error) {
	raw, err := c.Call(ctx, "orders.list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var out []wire.Order
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// WaitEvent opens the SSE stream and waits for the first order event matching
// want. It proves the SSE path with a real HTTP client.
func (c *Client) WaitEvent(ctx context.Context, want func(wire.OrderEvent) bool, timeout time.Duration) (wire.OrderEvent, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Base+"/events", nil)
	if err != nil {
		return wire.OrderEvent{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	// SSE is long-lived: do not use the client's short overall timeout.
	hc := *c.hc
	hc.Timeout = 0
	res, err := hc.Do(req)
	if err != nil {
		return wire.OrderEvent{}, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return wire.OrderEvent{}, fmt.Errorf("events: %s", res.Status)
	}
	sc := bufio.NewScanner(res.Body)
	sc.Buffer(make([]byte, 64<<10), 1<<20)
	var event string
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			event = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: ") && event == "order":
			var oe wire.OrderEvent
			if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &oe); err != nil {
				continue
			}
			if want == nil || want(oe) {
				return oe, nil
			}
		}
	}
	if err := sc.Err(); err != nil {
		return wire.OrderEvent{}, err
	}
	return wire.OrderEvent{}, errors.New("event stream ended")
}

func (c *Client) Close() {
	if tr, ok := c.hc.Transport.(*http.Transport); ok {
		tr.CloseIdleConnections()
	}
}
