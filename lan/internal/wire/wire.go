// Package wire holds the JSON types shared by the host, the Go clients and the browser UI.
package wire

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

const (
	ServiceType = "_flocafe._tcp"
	Version     = "0.1.0"
	Schema      = 1
)

// Pairing carries what the QR code (or a typed PIN screen) gives a device:
// the host identity, the pinned certificate fingerprint and the one-time PIN.
// Addr is optional; mDNS can find the host by HostID instead.
type Pairing struct {
	HostID      string `json:"host_id"`
	Fingerprint string `json:"fp"`
	PIN         string `json:"pin"`
	Addr        string `json:"addr,omitempty"`
}

var (
	hostIDRe = regexp.MustCompile(`^[a-z0-9]{8,32}$`)
	fpRe     = regexp.MustCompile(`^[0-9a-f]{64}$`)
	pinRe    = regexp.MustCompile(`^[0-9]{6}$`)
)

func (p Pairing) Validate() error {
	if !hostIDRe.MatchString(p.HostID) {
		return errors.New("pairing: bad host id")
	}
	if !fpRe.MatchString(strings.ToLower(p.Fingerprint)) {
		return errors.New("pairing: fingerprint must be 64 hex characters")
	}
	if !pinRe.MatchString(p.PIN) {
		return errors.New("pairing: PIN must be 6 digits")
	}
	return nil
}

// String renders the QR payload. The fingerprint travels out of band (screen to
// camera), so mDNS or DHCP cannot swap the host under the device.
func (p Pairing) String() string {
	u := url.URL{Scheme: "flocafe", Host: p.Addr, Path: "/"}
	q := u.Query()
	q.Set("host", p.HostID)
	q.Set("fp", strings.ToLower(p.Fingerprint))
	q.Set("pin", p.PIN)
	u.RawQuery = q.Encode()
	return u.String()
}

func ParsePairing(raw string) (Pairing, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "flocafe" {
		return Pairing{}, fmt.Errorf("pairing: not a flocafe:// string")
	}
	q := u.Query()
	p := Pairing{
		HostID:      strings.ToLower(q.Get("host")),
		Fingerprint: strings.ToLower(q.Get("fp")),
		PIN:         q.Get("pin"),
	}
	if u.Host != "" {
		p.Addr = u.Host
	}
	if err := p.Validate(); err != nil {
		return Pairing{}, err
	}
	return p, nil
}

type Item struct {
	Name       string `json:"name"`
	Qty        int    `json:"qty"`
	PriceCents int64  `json:"price_cents"`
}

type Order struct {
	ID       string `json:"id"`
	Client   string `json:"client"`
	Items    []Item `json:"items"`
	TotalCents int64 `json:"total_cents,omitempty"`
}

type Ack struct {
	ID         string `json:"id"`
	TotalCents int64  `json:"total_cents"`
	Seq        int64  `json:"seq"`
	Duplicate  bool   `json:"duplicate"`
}

type OrderEvent struct {
	Type  string `json:"type"`
	Order Order  `json:"order"`
	Seq   int64  `json:"seq"`
}

type Info struct {
	HostID  string `json:"host_id"`
	Version string `json:"version"`
	Schema  int    `json:"schema"`
	Port    int    `json:"port"`
}

type PairRequest struct {
	PIN  string `json:"pin"`
	Name string `json:"name"`
}

type PairResponse struct {
	Token  string `json:"token"`
	HostID string `json:"host_id"`
}
