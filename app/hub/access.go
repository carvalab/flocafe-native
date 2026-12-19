package hub

import (
	"encoding/base64"
	"fmt"
	"html"
	"net"
	"net/http"
	"sort"
	"strings"

	"app/store"

	"rsc.io/qr"
)

// qrDataURL renders a QR code as a PNG data URL, like FloCafe's
// QRCode.toDataURL(url, { errorCorrectionLevel: 'M', width: 256 })
// (main/routes/server-app-info.ts:25, main/routes/connect.ts:63).
// QRDataURL renders a QR code as a PNG data URL.
func QRDataURL(text string) string { return qrDataURL(text) }

// MenuCardHTML is FloCafe's printable A5 QR table card
// (frontend/src/lib/printer/menu-web-print.ts:258-267).
func MenuCardHTML(businessName, qrURL, scanPrompt string) string {
	return menuCardHTML(businessName, qrURL, scanPrompt)
}

func qrDataURL(text string) string {
	if text == "" {
		return ""
	}
	c, err := qr.Encode(text, qr.M)
	if err != nil {
		return ""
	}
	c.Scale = 256 / (c.Size + 8)
	if c.Scale < 1 {
		c.Scale = 1
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(c.PNG())
}

// serverAppEnabled mirrors FloCafe isServerAppEnabled: the setting is on
// unless it is the string "false" (main/db.ts:2638-2640). When off, FloCafe's
// server app routes answer 404 (main/server-app.ts:129).
func (h *Hub) serverAppEnabled() bool {
	db, err := store.Open()
	if err != nil {
		return true
	}
	defer db.Close()
	m, err := store.ReadSettings(db)
	if err != nil {
		return true
	}
	return m["server_app_enabled"] != "false"
}

// Session reports whether the request has a session for role.
func (h *Hub) Devices() []Device { return h.sessions.list() }

// RevokeDevice ends the session of the paired device with this id.
func (h *Hub) RevokeDevice(id string) bool { return h.sessions.revoke(id) }

// IPURL is one hub address with its QR code, like FloCafe's ips_data entries
// (main/routes/server-app-info.ts:26-34).
type IPURL struct {
	Ip        string
	Url       string
	QrDataUrl string
}

// ServerAppInfo is what the Server App settings tab shows: the hub addresses
// and QR codes.
type ServerAppInfo struct {
	IpUrl     string
	MdnsUrl   string
	QrDataUrl string
	Ips       []IPURL
	Port      int
}

// LocalIPv4s returns the host's LAN IPv4 addresses. Tests and the gallery
// replace it to fix the list the Server App tab shows.
var LocalIPv4s = findLocalIPv4s

func findLocalIPv4s() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	type cand struct {
		ip     string
		name   string
		weight int
	}
	var list []cand
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipnet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			ip := ip4.String()
			w := 2
			if strings.HasPrefix(ip, "192.168.") {
				w = 0
			} else if strings.HasPrefix(ip, "10.") {
				w = 1
			} else if strings.HasPrefix(ip, "172.") {
				w = 1
			}
			list = append(list, cand{ip: ip, name: ifc.Name, weight: w})
		}
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].weight != list[j].weight {
			return list[i].weight < list[j].weight
		}
		return list[i].name < list[j].name
	})
	out := make([]string, 0, len(list))
	for _, c := range list {
		out = append(out, c.ip)
	}
	return out
}

// Port returns the listening port, or the default port before Start.
func (h *Hub) listenPort() int {
	if p := h.Port(); p > 0 {
		return p
	}
	return 8443
}

// serverAppInfo builds the addresses the same way FloCafe does: every local
// IPv4 gets https://<ip>:<port> with a QR code, plus the stable mDNS URL
// (main/routes/server-app-info.ts:20-38).
func (h *Hub) ServerAppInfo() ServerAppInfo {
	port := h.listenPort()
	ips := LocalIPv4s()
	if len(ips) == 0 {
		ips = []string{"127.0.0.1"}
	}
	info := ServerAppInfo{
		MdnsUrl: fmt.Sprintf("https://flocafe-%s.local:%d", h.hostID, port),
		Port:    port,
		Ips:     make([]IPURL, 0, len(ips)),
	}
	for _, ip := range ips {
		u := fmt.Sprintf("https://%s:%d", ip, port)
		info.Ips = append(info.Ips, IPURL{Ip: ip, Url: u, QrDataUrl: qrDataURL(u)})
	}
	info.IpUrl = fmt.Sprintf("https://%s:%d", ips[0], port)
	info.QrDataUrl = qrDataURL(info.IpUrl)
	return info
}

// MenuURL is the public, read-only menu page address on the LAN.
func (h *Hub) MenuURL() string {
	info := h.ServerAppInfo()
	return strings.TrimSuffix(info.IpUrl, "/") + "/menu"
}

// menuCardHandler serves the printable QR table card, ported from FloCafe's
// buildQrTableCardHtml (frontend/src/lib/printer/menu-web-print.ts:258-267).
func (h *Hub) menuCardHandler(w http.ResponseWriter, r *http.Request) {
	name := "Store"
	if db, err := store.Open(); err == nil {
		if m, err := store.ReadSettings(db); err == nil {
			if v := strings.TrimSpace(m["business_name"]); v != "" {
				name = v
			}
		}
		db.Close()
	}
	url := h.MenuURL()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, menuCardHTML(name, qrDataURL(url), "Scan for our menu"))
}

func menuCardHTML(businessName, qrURL, scanPrompt string) string {
	return `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>` + html.EscapeString(scanPrompt) + `</title><style>@page{size:A5 portrait;margin:10mm}*{box-sizing:border-box}body{align-items:center;color:#2c2119;display:flex;font-family:Arial,sans-serif;justify-content:center;margin:0;min-height:180mm;text-align:center}.card{border:3px solid #8d6038;border-radius:18px;padding:18mm 12mm;width:100%}.qr{height:90mm;image-rendering:pixelated;width:90mm}h1{font-size:24px;margin:8px 0 18px}p{font-size:20px;font-weight:700;margin:16px 0 0}</style></head><body><main class="card"><h1>` +
		html.EscapeString(businessName) + `</h1><img class="qr" src="` + html.EscapeString(qrURL) + `" alt=""><p>` + html.EscapeString(scanPrompt) + `</p></main></body></html>`
}

// menuHandler serves the public, read-only guest menu: menu data only, no
// staff data and no session. It shows active categories and active products
// with FloCafe's visible category rule (frontend/src/lib/printer/menu-web-print.ts:9-27).
func (h *Hub) menuHandler(w http.ResponseWriter, r *http.Request) {
	name := "Store"
	symbol := ""
	if db, err := store.Open(); err == nil {
		if m, err := store.ReadSettings(db); err == nil {
			if v := strings.TrimSpace(m["business_name"]); v != "" {
				name = v
			}
			symbol = strings.TrimSpace(m["currency_symbol"])
		}
		db.Close()
	}
	cats, err := store.ListCategories()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "menu unavailable")
		return
	}
	prods, err := store.ListProducts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "menu unavailable")
		return
	}
	byCat := map[string][]store.Product{}
	for _, p := range prods {
		byCat[p.CategoryID] = append(byCat[p.CategoryID], p)
	}
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>`)
	b.WriteString(html.EscapeString(name))
	b.WriteString(`</title><style>body{font:16px/1.5 Arial,sans-serif;color:#171717;margin:0 auto;max-width:720px;padding:16px}h1{font-size:28px;letter-spacing:.08em;text-transform:uppercase;text-align:center}h2{font-size:18px;text-transform:uppercase;border-bottom:1px solid #999;padding-bottom:4px;margin:22px 0 8px}.item{display:flex;justify-content:space-between;gap:12px;padding:6px 0}.desc{color:#666;font-size:14px;margin:0 0 8px}.price{white-space:nowrap}</style></head><body><h1>`)
	b.WriteString(html.EscapeString(name))
	b.WriteString(`</h1>`)
	for _, c := range cats {
		list := byCat[c.ID]
		if len(list) == 0 {
			continue
		}
		b.WriteString(`<section><h2>`)
		b.WriteString(html.EscapeString(c.Name))
		b.WriteString(`</h2>`)
		for _, p := range list {
			b.WriteString(`<div class="item"><span>`)
			b.WriteString(html.EscapeString(p.Name))
			b.WriteString(`</span><span class="price">`)
			b.WriteString(html.EscapeString(formatMenuPrice(p.Price, symbol)))
			b.WriteString(`</span></div>`)
			if p.Description != "" {
				b.WriteString(`<p class="desc">`)
				b.WriteString(html.EscapeString(p.Description))
				b.WriteString(`</p>`)
			}
		}
		b.WriteString(`</section>`)
	}
	b.WriteString(`<footer>Powered by FloCafe</footer></body></html>`)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(b.String()))
}

func formatMenuPrice(v float64, symbol string) string {
	if symbol != "" {
		return fmt.Sprintf("%s%.2f", symbol, v)
	}
	return fmt.Sprintf("%.2f", v)
}
