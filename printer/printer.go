// Package printer sends raw ESC/POS bytes to receipt printers over TCP, the OS
// print queue, or a file. It matches FloCafe's desktop transports with no cgo.
package printer

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Printer is one OS print queue.
type Printer struct {
	Name string
}

// Send writes data to target. Targets:
//
//	tcp://host:9100   raw TCP (port defaults to 9100)
//	queue://<name>    OS print queue (winspool RAW on Windows, lp -o raw elsewhere)
//	file:///path      write the bytes to a local file
func Send(ctx context.Context, target string, data []byte) error {
	switch {
	case strings.HasPrefix(target, "tcp://"):
		return sendTCP(ctx, target, data)
	case strings.HasPrefix(target, "queue://"):
		return sendQueue(ctx, strings.TrimPrefix(target, "queue://"), data)
	case strings.HasPrefix(target, "file://"):
		path := strings.TrimPrefix(target, "file://")
		if path == "" {
			return fmt.Errorf("printer: file target needs a path")
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			return fmt.Errorf("printer: write %s: %w", path, err)
		}
		return nil
	default:
		return fmt.Errorf("printer: unsupported target %q", target)
	}
}

// List returns the OS print queues.
func List(ctx context.Context) ([]Printer, error) {
	return listQueues(ctx)
}

// parseTCPTarget validates a tcp:// target and splits it into host and port.
func parseTCPTarget(target string) (host, port string, err error) {
	u, err := url.Parse(target)
	if err != nil {
		return "", "", fmt.Errorf("printer: invalid target %q: %w", target, err)
	}
	host = u.Hostname()
	port = u.Port()
	if port == "" {
		port = "9100"
	}
	if host == "" {
		return "", "", fmt.Errorf("printer: invalid printer host or IP address")
	}
	if err := validateHost(host); err != nil {
		return "", "", err
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return "", "", fmt.Errorf("printer: invalid printer port %q", port)
	}
	return host, port, nil
}

var (
	metadataIPs = []netip.Addr{
		netip.MustParseAddr("169.254.169.254"),
		netip.MustParseAddr("169.254.170.2"),
		netip.MustParseAddr("fd00:ec2::254"),
	}
	nat64Prefix = netip.MustParsePrefix("64:ff9b::/96")
)

// validateHost applies FloCafe's network-target rules to a host name or IP.
// Resolved addresses get the same IP checks in dialTCP's Control hook.
func validateHost(host string) error {
	h := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(host)), ".")
	if h == "" {
		return fmt.Errorf("printer: invalid printer host or IP address")
	}
	for _, r := range h {
		if r <= 0x20 || r == 0x7f {
			return fmt.Errorf("printer: invalid printer host or IP address")
		}
	}
	switch h {
	case "metadata.google.internal", "metadata", "instance-data":
		return fmt.Errorf("printer: printer address cannot target a cloud metadata service")
	}
	if ip, err := netip.ParseAddr(strings.Split(h, "%")[0]); err == nil {
		return validateAddr(ip)
	}
	return nil
}

func validateAddr(addr netip.Addr) error {
	addr = addr.WithZone("")
	if addr.Is6() && nat64Prefix.Contains(addr) {
		b := addr.As16()
		addr = netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]})
	}
	if addr.Is4In6() {
		addr = addr.Unmap()
	}
	if addr.IsUnspecified() || addr == netip.MustParseAddr("255.255.255.255") {
		return fmt.Errorf("printer: printer address cannot be an unspecified or broadcast address")
	}
	for _, m := range metadataIPs {
		if addr == m {
			return fmt.Errorf("printer: printer address cannot target a cloud metadata service")
		}
	}
	return nil
}

const (
	dialTimeout   = 5 * time.Second
	idleTimeout   = 5 * time.Second
	statusTimeout = 800 * time.Millisecond
)

// dialTCP connects to host:port and rejects resolved IPs that FloCafe's
// network-target rules forbid (metadata services, unspecified, broadcast).
func dialTCP(ctx context.Context, host, port string, timeout time.Duration) (net.Conn, error) {
	if err := validateHost(host); err != nil {
		return nil, err
	}
	dialer := &net.Dialer{
		Timeout: timeout,
		Control: func(network, address string, _ syscall.RawConn) error {
			h, _, err := net.SplitHostPort(address)
			if err != nil {
				return nil
			}
			ip, err := netip.ParseAddr(h)
			if err != nil {
				return nil
			}
			return validateAddr(ip)
		},
	}
	return dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
}
