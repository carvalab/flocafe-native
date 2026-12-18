// Package mdns is the pure-Go fallback responder/browser used by the prototype.
// In the app, NSGo's OS-daemon AdvertiseService/BrowseServices replaces the
// responder except where no daemon exists (H2).
package mdns

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/pion/logging"
	pion "github.com/pion/mdns/v2"
	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/ipv4"
)

const (
	multicastGroup = "224.0.0.251:5353"
	ptrTTL         = 4500 // RFC 6763 §10: PTR 4500 s
	hostTTL        = 120  // RFC 6762 §10: unique records 120 s
	cacheFlush     = 0x8000
)

type Config struct {
	HostID   string
	Instance string
	Port     int
	TXT      []string
	Logger   func(format string, args ...any)
}

// Advertiser owns the Pion responder, sends RFC 6762 announcements and
// goodbyes ourselves (Pion has no goodbye), and restarts when the host's IPv4
// addresses change (Pion captures interface addresses when it starts).
type Advertiser struct {
	cfg Config
	log func(format string, args ...any)

	mu       sync.Mutex
	conn     *pion.Conn
	shared   net.PacketConn
	cancel   context.CancelFunc
	stopped  bool
	ips      []string
	changes  int
	stoppedC chan struct{}
}

func Start(cfg Config) (*Advertiser, error) {
	if cfg.Logger == nil {
		cfg.Logger = func(string, ...any) {}
	}
	a := &Advertiser{cfg: cfg, log: cfg.Logger, stoppedC: make(chan struct{})}
	if err := a.up(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	go a.watch(ctx)
	return a, nil
}

func (a *Advertiser) HostName() string { return "flocafe-" + a.cfg.HostID + ".local." }

func (a *Advertiser) InstanceName() string {
	return a.cfg.Instance + "._flocafe._tcp.local."
}

func (c Config) hostNameNoDot() string { return "flocafe-" + c.HostID + ".local" }

func (a *Advertiser) up() error {
	shared, err := ListenShared(multicastGroup)
	if err != nil {
		return fmt.Errorf("mdns bind: %w", err)
	}
	entries := make([]pion.TXTEntry, 0, len(a.cfg.TXT))
	for _, kv := range a.cfg.TXT {
		k, v, _ := strings.Cut(kv, "=")
		entries = append(entries, pion.NewTXTString(k, v))
	}
	factory := logging.NewDefaultLoggerFactory()
	factory.Writer = io.Discard
	pc4 := ipv4.NewPacketConn(shared)
	_ = pc4.SetMulticastTTL(255)
	_ = pc4.SetMulticastLoopback(true)
	conn, err := pion.NewServer(
		pc4, nil,
		pion.WithName("flocafe"),
		pion.WithLoggerFactory(factory),
		pion.WithLocalNames(a.cfg.hostNameNoDot()),
		pion.WithService(pion.ServiceInstance{
			Instance: a.cfg.Instance,
			Service:  "_flocafe._tcp",
			Port:     uint16(a.cfg.Port),
			Text:     entries,
		}),
	)
	if err != nil {
		_ = shared.Close()
		return fmt.Errorf("mdns server: %w", err)
	}
	a.conn = conn
	a.shared = shared
	a.ips = localIPv4s()
	a.log("mdns: advertising instance=%s host=%s port=%d ips=%v", a.InstanceName(), a.HostName(), a.cfg.Port, a.ips)
	a.sendAnnouncement(false)
	// RFC 6762 §8.3: send unsolicited announcements; two are enough here.
	time.AfterFunc(time.Second, func() {
		a.mu.Lock()
		defer a.mu.Unlock()
		if a.conn != nil && !a.stopped {
			a.sendAnnouncement(false)
		}
	})
	return nil
}

// Close sends the goodbye packets and releases the sockets.
func (a *Advertiser) Close() error {
	a.mu.Lock()
	if a.stopped {
		a.mu.Unlock()
		return nil
	}
	a.stopped = true
	if a.cancel != nil {
		a.cancel()
	}
	a.sendAnnouncement(true)
	if a.conn != nil {
		_ = a.conn.Close()
		a.conn = nil
	}
	if a.shared != nil {
		_ = a.shared.Close()
		a.shared = nil
	}
	a.mu.Unlock()
	close(a.stoppedC)
	return nil
}

// IPChanges counts how many times the interface address set changed.
func (a *Advertiser) IPChanges() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.changes
}

func (a *Advertiser) watch(ctx context.Context) {
	t := time.NewTicker(500 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			a.mu.Lock()
			if a.stopped {
				a.mu.Unlock()
				return
			}
			now := localIPv4s()
			if equalStrings(a.ips, now) {
				a.mu.Unlock()
				continue
			}
			a.log("mdns: IP changed %v -> %v, restarting responder", a.ips, now)
			a.changes++
			// Old records are gone; tell caches, then restart on the new address.
			a.sendAnnouncement(true)
			if a.conn != nil {
				_ = a.conn.Close()
				a.conn = nil
			}
			if a.shared != nil {
				_ = a.shared.Close()
				a.shared = nil
			}
			a.mu.Unlock()
			if err := a.up(); err != nil {
				a.log("mdns: restart failed: %v", err)
				// Retry on the next tick with a fresh state.
				a.mu.Lock()
				a.ips = nil
				a.mu.Unlock()
			}
		}
	}
}

// sendAnnouncement sends PTR+SRV+TXT+A on every active interface with its own
// IPv4 address. With goodbye true, every record carries TTL 0 (RFC 6762 §10.1).
func (a *Advertiser) sendAnnouncement(goodbye bool) {
	ifs, err := net.Interfaces()
	if err != nil {
		return
	}
	writer, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4zero, Port: 0})
	if err != nil {
		return
	}
	defer writer.Close()
	pc := ipv4.NewPacketConn(writer)
	_ = pc.SetMulticastTTL(255) // RFC 6762 §11: mDNS packets use IP TTL 255
	_ = pc.SetMulticastLoopback(true)
	dst := &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}
	for _, ifc := range ifs {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		ip := firstIPv4(ifc)
		if ip == nil {
			continue
		}
		msg, err := buildMessage(a, ip, goodbye)
		if err != nil {
			continue
		}
		raw, err := msg.Pack()
		if err != nil {
			continue
		}
		_ = pc.SetMulticastInterface(&ifc)
		if _, err := pc.WriteTo(raw, &ipv4.ControlMessage{IfIndex: ifc.Index}, dst); err != nil {
			a.log("mdns: send on %s: %v", ifc.Name, err)
		}
		if !goodbye {
			// Second packet follows the first quickly (RFC 6762 §8.3 allows 2-8).
			time.Sleep(20 * time.Millisecond)
			if _, err := pc.WriteTo(raw, &ipv4.ControlMessage{IfIndex: ifc.Index}, dst); err != nil {
				a.log("mdns: send2 on %s: %v", ifc.Name, err)
			}
		}
	}
}

func buildMessage(a *Advertiser, ip net.IP, goodbye bool) (dnsmessage.Message, error) {
	svcName, err := dnsmessage.NewName("_flocafe._tcp.local.")
	if err != nil {
		return dnsmessage.Message{}, err
	}
	instName, err := dnsmessage.NewName(a.InstanceName())
	if err != nil {
		return dnsmessage.Message{}, err
	}
	hostName, err := dnsmessage.NewName(a.HostName())
	if err != nil {
		return dnsmessage.Message{}, err
	}
	ttl := uint32(ptrTTL)
	uttl := uint32(hostTTL)
	if goodbye {
		ttl, uttl = 0, 0
	}
	ip4 := ip.To4()
	var addr [4]byte
	copy(addr[:], ip4)
	msg := dnsmessage.Message{
		Header: dnsmessage.Header{Response: true, Authoritative: true},
		Answers: []dnsmessage.Resource{
			{
				Header: dnsmessage.ResourceHeader{Name: svcName, Type: dnsmessage.TypePTR, Class: dnsmessage.ClassINET, TTL: ttl},
				Body:   &dnsmessage.PTRResource{PTR: instName},
			},
		},
		Additionals: []dnsmessage.Resource{
			{
				Header: dnsmessage.ResourceHeader{Name: instName, Type: dnsmessage.TypeSRV, Class: dnsmessage.ClassINET | cacheFlush, TTL: uttl},
				Body:   &dnsmessage.SRVResource{Port: uint16(a.cfg.Port), Target: hostName},
			},
			{
				Header: dnsmessage.ResourceHeader{Name: instName, Type: dnsmessage.TypeTXT, Class: dnsmessage.ClassINET | cacheFlush, TTL: uttl},
				Body:   &dnsmessage.TXTResource{TXT: a.cfg.TXT},
			},
			{
				Header: dnsmessage.ResourceHeader{Name: hostName, Type: dnsmessage.TypeA, Class: dnsmessage.ClassINET | cacheFlush, TTL: uttl},
				Body:   &dnsmessage.AResource{A: addr},
			},
		},
	}
	return msg, nil
}

func firstIPv4(ifc net.Interface) net.IP {
	addrs, err := ifc.Addrs()
	if err != nil {
		return nil
	}
	for _, addr := range addrs {
		ipnet, ok := addr.(*net.IPNet)
		if !ok || ipnet.IP.To4() == nil || ipnet.IP.IsLoopback() || ipnet.IP.IsLinkLocalUnicast() {
			continue
		}
		return ipnet.IP.To4()
	}
	return nil
}

func localIPv4s() []string {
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
		for _, addr := range addrs {
			ipnet, ok := addr.(*net.IPNet)
			if !ok || ipnet.IP.To4() == nil || ipnet.IP.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, ifc.Name+"="+ipnet.IP.String())
		}
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Service is one resolved DNS-SD instance.
type Service struct {
	Instance string
	Addr     netip.Addr
	Port     int
	TXT      map[string]string
}

// Find browses serviceType until match returns true or timeout ends. It returns
// the latest view of a matching service. Updates (IP change) replace the entry.
func Find(ctx context.Context, serviceType string, timeout time.Duration, match func(Service) bool) (Service, error) {
	conn, err := newBrowserConn()
	if err != nil {
		return Service{}, err
	}
	defer conn.Close()
	var (
		mu    sync.Mutex
		found Service
		ok    bool
		done  = make(chan struct{})
		once  sync.Once
	)
	conn.OnServiceDiscovered(func(evt pion.ServiceEvent) {
		s := warp(evt)
		if match != nil && !match(s) {
			return
		}
		mu.Lock()
		found, ok = s, true
		mu.Unlock()
		once.Do(func() { close(done) })
	})
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := conn.Browse(ctx, serviceType); err != nil {
		return Service{}, err
	}
	select {
	case <-done:
		mu.Lock()
		defer mu.Unlock()
		return found, nil
	case <-ctx.Done():
		mu.Lock()
		defer mu.Unlock()
		if ok {
			return found, nil
		}
		return Service{}, errors.New("mdns: service not found before timeout")
	}
}

// Browse collects every service of serviceType seen during timeout.
func Browse(ctx context.Context, serviceType string, timeout time.Duration) ([]Service, error) {
	conn, err := newBrowserConn()
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	var mu sync.Mutex
	seen := map[string]Service{}
	conn.OnServiceDiscovered(func(evt pion.ServiceEvent) {
		s := warp(evt)
		mu.Lock()
		seen[s.Instance] = s
		mu.Unlock()
	})
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	if err := conn.Browse(ctx, serviceType); err != nil {
		return nil, err
	}
	<-ctx.Done()
	mu.Lock()
	defer mu.Unlock()
	out := make([]Service, 0, len(seen))
	for _, s := range seen {
		out = append(out, s)
	}
	return out, nil
}

func warp(evt pion.ServiceEvent) Service {
	txt := map[string]string{}
	for _, e := range evt.Instance.Text {
		if e.Value == nil {
			txt[e.Key] = ""
		} else {
			txt[e.Key] = string(e.Value)
		}
	}
	return Service{
		Instance: evt.Instance.Instance,
		Addr:     evt.Addr,
		Port:     int(evt.Instance.Port),
		TXT:      txt,
	}
}

func newBrowserConn() (*pion.Conn, error) {
	shared, err := ListenShared(multicastGroup)
	if err != nil {
		return nil, fmt.Errorf("mdns browse bind: %w", err)
	}
	factory := logging.NewDefaultLoggerFactory()
	factory.Writer = io.Discard
	pc4 := ipv4.NewPacketConn(shared)
	_ = pc4.SetMulticastTTL(255)
	_ = pc4.SetMulticastLoopback(true)
	conn, err := pion.NewServer(
		pc4, nil,
		pion.WithName("flocafe-browse"),
		pion.WithLoggerFactory(factory),
	)
	if err != nil {
		_ = shared.Close()
		return nil, fmt.Errorf("mdns browse: %w", err)
	}
	return conn, nil
}
