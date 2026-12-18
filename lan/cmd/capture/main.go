// Command capture listens on UDP 5353 and checks the _flocafe._tcp packets
// against RFC 6762/6763: announcement, goodbye, TTLs, cache-flush and TXT.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/ipv4"

	"flocafe-nsgo/lan/internal/mdns"
)

type packet struct {
	Time     string   `json:"time"`
	IfIndex  int      `json:"ifindex"`
	Src      string   `json:"src"`
	Dst      string   `json:"dst"`
	TTL      int      `json:"ip_ttl"`
	Response bool     `json:"response"`
	Records  []record `json:"records"`
	Kind     string   `json:"kind"` // announce, goodbye, query, response
}

type record struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	TTL   uint32 `json:"ttl"`
	Class uint16 `json:"class"`
	Data  string `json:"data"`
}

type verifier struct {
	announce, goodbye, ttlOK, flushOK, txtOK, ipTTLOK bool
	noFlushResponses                                  int
	errs                                              []string
}

func main() {
	timeout := flag.Duration("timeout", 8*time.Second, "how long to capture")
	verify := flag.Bool("verify", true, "check against RFC 6762/6763 and exit 1 on mismatch")
	stopAfter := flag.Duration("stop-after-goodbye", 2*time.Second, "after goodbye, wait this long then stop (0 = capture until timeout)")
	all := flag.Bool("all", false, "print packets of every service, not only _flocafe._tcp")
	service := flag.String("service", "_flocafe._tcp", "service type to check")
	ifaceName := flag.String("iface", "", "capture only this interface (default all non-loopback)")
	flag.Parse()

	pc, err := mdns.ListenShared("224.0.0.251:5353")
	if err != nil {
		fmt.Fprintln(os.Stderr, "bind:", err)
		os.Exit(1)
	}
	defer pc.Close()
	p4 := ipv4.NewPacketConn(pc)
	_ = p4.SetControlMessage(ipv4.FlagInterface|ipv4.FlagTTL|ipv4.FlagDst, true)
	_ = p4.SetMulticastTTL(255)
	group := &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251)}
	ifs, _ := net.Interfaces()
	joined := 0
	for i := range ifs {
		ifc := ifs[i]
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		if *ifaceName != "" && ifc.Name != *ifaceName {
			continue
		}
		if err := p4.JoinGroup(&ifc, group); err == nil {
			joined++
		}
	}
	fmt.Fprintf(os.Stderr, "capture: joined %d interfaces, service %s, timeout %s\n", joined, *service, *timeout)

	deadline := time.Now().Add(*timeout)
	var v verifier
	if err := p4.SetReadDeadline(deadline); err != nil {
		fmt.Fprintln(os.Stderr, "deadline:", err)
		os.Exit(1)
	}
	var goodbyeAt time.Time
	enc := json.NewEncoder(os.Stdout)
	buf := make([]byte, 9000)
	for {
		if !goodbyeAt.IsZero() && *stopAfter > 0 && time.Since(goodbyeAt) > *stopAfter {
			break
		}
		if err := p4.SetReadDeadline(deadline); err != nil {
			break
		}
		n, cm, src, err := p4.ReadFrom(buf)
		if err != nil {
			break
		}
		var msg dnsmessage.Message
		if err := msg.Unpack(buf[:n]); err != nil {
			continue
		}
		pk := toPacket(msg, cm, src, *service)
		if pk == nil {
			if *all {
				pk = toPacketAll(msg, cm, src)
			} else {
				continue
			}
		}
		if pk != nil {
			_ = enc.Encode(pk)
			if pk.Kind == "announce" || pk.Kind == "goodbye" || pk.Kind == "response" {
				if strings.Contains(pk.Records[0].Data+pk.Records[0].Name, *service) || pk.Kind != "" {
					checkPacket(&v, pk, *service)
					if pk.Kind == "goodbye" && goodbyeAt.IsZero() {
						goodbyeAt = time.Now()
					}
				}
			}
		}
	}
	if *verify {
		ok := v.announce && v.goodbye && v.ttlOK && v.flushOK && v.txtOK && v.ipTTLOK
		fmt.Fprintf(os.Stderr, "VERIFY service=%s announce=%v goodbye=%v ptr_ttl_4500_srv_txt_a_120=%v cache_flush=%v txt_keys=%v ip_ttl_255=%v responses_without_cache_flush=%d\n",
			*service, v.announce, v.goodbye, v.ttlOK, v.flushOK, v.txtOK, v.ipTTLOK, v.noFlushResponses)
		for _, e := range v.errs {
			fmt.Fprintln(os.Stderr, "FAIL:", e)
		}
		if !ok {
			os.Exit(1)
		}
	}
}

func toPacket(msg dnsmessage.Message, cm *ipv4.ControlMessage, src net.Addr, service string) *packet {
	relevant := false
	for _, res := range allRecords(msg) {
		if strings.Contains(strings.ToLower(res.Header.Name.String()), service) {
			relevant = true
		}
		switch b := res.Body.(type) {
		case *dnsmessage.PTRResource:
			if strings.Contains(strings.ToLower(b.PTR.String()), service) {
				relevant = true
			}
		case *dnsmessage.SRVResource:
			if strings.Contains(strings.ToLower(b.Target.String()), service) {
				relevant = true
			}
		}
	}
	for _, q := range msg.Questions {
		if strings.Contains(strings.ToLower(q.Name.String()), service) {
			relevant = true
		}
	}
	if !relevant {
		return nil
	}
	return buildPacket(msg, cm, src)
}

func toPacketAll(msg dnsmessage.Message, cm *ipv4.ControlMessage, src net.Addr) *packet {
	return buildPacket(msg, cm, src)
}

func buildPacket(msg dnsmessage.Message, cm *ipv4.ControlMessage, src net.Addr) *packet {
	pk := &packet{
		Time: time.Now().UTC().Format(time.RFC3339Nano), Response: msg.Header.Response,
		Records: []record{},
	}
	if cm != nil {
		pk.IfIndex, pk.TTL = cm.IfIndex, cm.TTL
		if cm.Dst != nil {
			pk.Dst = cm.Dst.String()
		}
	}
	if src != nil {
		pk.Src = src.String()
	}
	for _, r := range allRecords(msg) {
		rec := record{
			Name: r.Header.Name.String(), Type: r.Header.Type.String(),
			TTL: r.Header.TTL, Class: uint16(r.Header.Class),
		}
		switch b := r.Body.(type) {
		case *dnsmessage.PTRResource:
			rec.Data = b.PTR.String()
		case *dnsmessage.SRVResource:
			rec.Data = fmt.Sprintf("port=%d target=%s", b.Port, b.Target.String())
		case *dnsmessage.TXTResource:
			rec.Data = strings.Join(b.TXT, ",")
		case *dnsmessage.AResource:
			rec.Data = net.IP(b.A[:]).String()
		case *dnsmessage.AAAAResource:
			rec.Data = net.IP(b.AAAA[:]).String()
		}
		pk.Records = append(pk.Records, rec)
	}
	switch {
	case !msg.Header.Response:
		pk.Kind = "query"
	case len(msg.Answers) > 0 && msg.Answers[0].Header.Type == dnsmessage.TypePTR && msg.Answers[0].Header.TTL == 0:
		pk.Kind = "goodbye"
	case len(msg.Answers) == 0:
		pk.Kind = "response"
	case msg.Header.ID != 0 || len(msg.Questions) > 0:
		pk.Kind = "response"
	case len(msg.Questions) == 0 && len(allRecords(msg)) >= 4:
		pk.Kind = "announce"
	default:
		pk.Kind = "response"
	}
	return pk
}

func allRecords(msg dnsmessage.Message) []dnsmessage.Resource {
	out := make([]dnsmessage.Resource, 0, len(msg.Answers)+len(msg.Additionals)+len(msg.Authorities))
	out = append(out, msg.Answers...)
	out = append(out, msg.Additionals...)
	out = append(out, msg.Authorities...)
	return out
}

func checkPacket(v *verifier, pk *packet, service string) {
	var ptr, srv, txt, a []*record
	for i := range pk.Records {
		r := &pk.Records[i]
		relevant := strings.Contains(strings.ToLower(r.Name), service) || strings.Contains(strings.ToLower(r.Data), service)
		switch r.Type {
		case dnsmessage.TypePTR.String():
			if relevant { ptr = append(ptr, r) }
		case dnsmessage.TypeSRV.String():
			if relevant { srv = append(srv, r) }
		case dnsmessage.TypeTXT.String():
			if relevant { txt = append(txt, r) }
		case dnsmessage.TypeA.String():
			if len(ptr) > 0 || strings.HasPrefix(strings.ToLower(r.Name), "flocafe-") {
				a = append(a, r)
			}
		}
	}
	if len(ptr) == 0 && len(srv) == 0 && len(txt) == 0 {
		return
	}
	if pk.Kind == "announce" {
		// Pion answers queries without the cache-flush bit; count those apart
		// from our own unsolicited announcements, which do carry it.
		hasFlush := false
		for _, r := range append(append(srv, txt...), a...) {
			if r.Class&0x8000 != 0 {
				hasFlush = true
			}
		}
		if !hasFlush {
			v.noFlushResponses++
			return
		}
		v.announce = true
		if pk.TTL != 255 {
			v.errs = append(v.errs, fmt.Sprintf("announcement IP TTL %d != 255 (RFC 6762 §11)", pk.TTL))
		} else {
			v.ipTTLOK = true
		}
		if len(ptr) == 1 && ptr[0].TTL == 4500 {
			// correct
		} else {
			v.errs = append(v.errs, "announcement PTR TTL is not 4500 (RFC 6763 §10)")
			return
		}
		for _, r := range srv {
			if r.TTL != 120 {
				v.errs = append(v.errs, "SRV TTL is not 120")
				return
			}
			if r.Class&0x8000 == 0 {
				v.errs = append(v.errs, "SRV lacks cache-flush bit")
				return
			}
		}
		for _, r := range txt {
			if r.TTL != 120 {
				v.errs = append(v.errs, "TXT TTL is not 120")
				return
			}
			if r.Class&0x8000 == 0 {
				v.errs = append(v.errs, "TXT lacks cache-flush bit")
				return
			}
			kv, txtErr := parseTXT(r.Data)
			if txtErr != nil {
				v.errs = append(v.errs, "TXT violates RFC 6763 §6.4: "+txtErr.Error())
				return
			}
			if kv["version"] == "" || kv["schema"] == "" || kv["host"] == "" {
				v.errs = append(v.errs, "TXT lacks version/schema/host keys: "+r.Data)
				return
			}
			v.txtOK = true
		}
		for _, r := range a {
			if r.TTL != 120 {
				v.errs = append(v.errs, "A TTL is not 120")
				return
			}
			if r.Class&0x8000 == 0 {
				v.errs = append(v.errs, "A lacks cache-flush bit")
				return
			}
		}
		if len(ptr) > 0 && len(srv) > 0 && len(txt) > 0 && len(a) > 0 && len(v.errs) == 0 {
			v.ttlOK = true
			v.flushOK = true
		}
		return
	}
	if pk.Kind == "goodbye" {
		v.goodbye = true
		if pk.TTL != 255 && pk.TTL != 0 {
			v.errs = append(v.errs, fmt.Sprintf("goodbye IP TTL %d != 255", pk.TTL))
		}
		for _, r := range append(append(ptr, srv...), txt...) {
			if r.TTL != 0 {
				v.errs = append(v.errs, fmt.Sprintf("goodbye %s TTL %d != 0 (RFC 6762 §10.1)", r.Type, r.TTL))
				return
			}
		}
	}
}

// parseTXT checks RFC 6763 §6.4: keys are printable US-ASCII without '=',
// keys are unique (case-insensitive), values keep any later '='.
func parseTXT(s string) (map[string]string, error) {
	out := map[string]string{}
	seen := map[string]bool{}
	for _, part := range strings.Split(s, ",") {
		if part == "" {
			continue
		}
		k, val, ok := strings.Cut(part, "=")
		if k == "" {
			return nil, fmt.Errorf("empty key in %q", part)
		}
		for i := 0; i < len(k); i++ {
			if k[i] < 0x20 || k[i] > 0x7e || k[i] == '=' {
				return nil, fmt.Errorf("bad key character in %q", k)
			}
		}
		lower := strings.ToLower(k)
		if seen[lower] {
			return nil, fmt.Errorf("duplicate key %q", k)
		}
		seen[lower] = true
		if ok {
			out[k] = val
		} else {
			out[k] = ""
		}
	}
	return out, nil
}
