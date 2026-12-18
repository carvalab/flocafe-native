# LAN discovery and multi-device access: viability and simplification

Date: 2026-12-16. Scope: FloCafe to NSGo migration, LAN only (no cloud, no internet).

**Recommendation: GO, with conditions.** LAN host + multi-device clients are viable
on the planned NSGo TSX stack, and all seven simplifications H1-H7 hold in the
prototype. The conditions are: one HTTP server on one port (H1), NSGo's OS daemon
as the normal advertiser/browser (H2), one Go function table behind two transports
(H3), one TSX UI for native and web (H4), SSE plus POST instead of WebSocket (H5),
QR fingerprint pinning plus device tokens for native clients and the local CA only
where a browser needs it (H6), and DNS-SD printer browse with the 9100 scan as an
opt-in fallback (H7). Details and proof are below.

Evidence labels used in this file:

- **checked at source**: read in the named file, commit, RFC or Microsoft page.
- **probe**: ran in `lan/` (unit test, namespace test, real host or headless browser).
- **my guess**: not tested; depends on hardware, OS build or real network.

## 1. Sources read

| Source | Commit | What was read |
|---|---|---|
| FloCafe `FLOCAFE_DIR` (read only) | `c71c7e10` | `main/index.ts` (mDNS start/stop, TXT), `main/services/mdns-ip-watch.ts`, `main/printers/lan-discovery.ts`, `main/server-app.ts`, `main/kds-server.ts`, `main/services/kds.ts`, `main/routes/secure-network.ts`, `main/services/secure-network-wiring.ts`, `main/routes/{kds-info,pos-info,server-app-info}.ts`, `main/security/lan-tls/*`, `frontend/src/app/trust/page.tsx`, `frontend/src/lib/api.ts`, docs architecture/reference |
| NSGo `nsgo` (read only) | `49c80423e` | `core/discovery.go`, `core/env.go` (`CanDiscoverServices`), `internal/platform/{windows,apple,linux}/discovery.go`, `internal/platform/android/java/dev/oneo/nsgo/Discovery.java`, `internal/platform/android/protocol.go`, `docs/public/en/networking.md`, `docs/architecture/services.md` |
| nsgo-tsx `nsgo-tsx` (read only) | `e93ac99` | `README.md`, `docs/architecture/engines.md`, `docs/public/en/go-interop.md`, `pkg/tsx/goface.go`, `pkg/tsx/classes.go`, `pkg/tsx/web.go`, `pkg/websrc/web.js`, `docs/architecture/compiling.md` |
| RFC 6762 (mDNS), RFC 6763 (DNS-SD) | February 2013 | §6, §6.4, §10, §10.1, §10.2, §10.5, §11 (6762); §4.1, §6, §6.1, §6.4, §10, §12 (6763) |
| Microsoft Learn, `DnsServiceRegister` | fetched 2026-12-16 | Requirements: Minimum supported client "Windows 10 [desktop apps only]"; Header `windns.h`; Library `dnsapi.lib`; DLL `dnsapi.dll` |
| PostHog project | queries at 2026-12-16 | `execute-sql` read-only, `timestamp >= now() - INTERVAL 60 DAY`, raw results in `docs/data/lan-*.csv` |
| Go library repos | `gh api` at 2026-12-16 | metadata, commits, tags and open issue counts |

FloCafe's worktree HEAD is now `78635ea7`; this file reads `c71c7e10` as the
brief says. Line counts differ from an earlier summary: at `c71c7e10`,
`lan-discovery.ts` is 499 lines (the brief said 440), `server-app.ts` 829,
`kds-server.ts` 1297, `services/kds.ts` 1036.

## 2. How each platform does Bonjour today

### FloCafe (Electron, commit `c71c7e10`)

- **Responder/browser: own in-process JavaScript responder**, `bonjour-service`
  `^1.4.4` (checked at source: `FLOCAFE_DIR/package.json`, `main/index.ts:19`,
  `main/printers/lan-discovery.ts:10`). No OS daemon is used on any platform.
- **Advertisement**: `new Bonjour(); publish({ name: 'Flo', type: 'http', port: API
  port, host: 'flo.local', txt: { version, demo?, kds: '/kds', kds_port,
  server_app: '/server-standalone', server_app_port, https_port?,
  https_kds_port?, https_server_app_port?, ca_sha256? } })` (checked at source:
  `main/index.ts:1316-1358`). Service type is `_http._tcp`, not a FloCafe type.
- **Ports**: API `:3001`, standalone KDS `:3002`, Server App filtered proxy
  `:3003`; each retries upward on bind failure; Secure Network HTTPS fronts try
  443 then ladders 3441-3470 for the three surfaces (checked at source:
  `docs/contract-routes-1.md:8-17`, `main/services/secure-network-wiring.ts:19-52`).
- **IP change**: `mdns-ip-watch.ts` polls `getLocalIP` every 15 s
  (`DEFAULT_INTERVAL_MS = 15_000`, checked at source: `main/services/mdns-ip-watch.ts:8,23`);
  on change it unpublishes and republishes the advertisement.
- **Goodbye**: `stopMdns()` calls `instance.unpublishAll(callback)` with a shutdown
  timeout (checked at source: `main/index.ts:1370-1410`).
- **QR / fallback**: `kds-info.ts`, `pos-info.ts`, `server-app-info.ts` return
  `mdns_url` (`http://flo.local:<port>`), `ip_url`, `qr_url` (IPv4 URLs) and
  `ips_data` with QR data URLs per interface (checked at source:
  `kds-info.ts:42-46`, `pos-info.ts:40-44`, `server-app-info.ts:40-44`).
- **Printer discovery**: two paths run in parallel: a TCP connect probe of port
  9100 across up to 4 private `/24`s (virtual interfaces filtered) and a
  `bonjour-service` browse for `pdl-datastream`, `ipp`, `printer`; results merge
  by IPv4 (checked at source: `main/printers/lan-discovery.ts:16-19,124,267,356,460`).
- **Secure Network**: in-process HTTPS fronts per surface, local ECDSA P-256 root
  CA and leaf certificates, CA private key encrypted with Electron `safeStorage`,
  Host allowlist (`localhost`, `flo.local`, `[::1]`, private IPv4), Windows firewall
  rule for ports 443 and 3441-3470, trust page and CA download (checked at source:
  `main/security/lan-tls/{ca-store,https-front,secure-network,x509}.ts`,
  `main/routes/secure-network.ts`, `docs/maintainers/releases.md:108-118`).
- **Auth**: JWT bearer tokens for API, KDS and Server App; KDS/Server App each
  duplicate login/PIN routes and rate limits; browser stores the JWT in
  `localStorage` (checked at source: `main/server-app.ts:132-170,305-382`,
  `main/kds-server.ts:175-220,306-372`, `frontend/src/lib/api.ts:107`); KDS
  WebSocket authenticates a token in a first message and sends snapshots
  (checked at source: `main/services/kds.ts:93-130,259-410,466-521`).

### NSGo (commit `49c80423e`)

NSGo exposes DNS-SD in Go: `(*core.Scope).AdvertiseService(service, onError)` and
`BrowseServices(serviceType, found)`, with `ErrDiscoveryUnavailable` when the
platform has none, and `cx.Env().CanDiscoverServices()` (checked at source:
`core/discovery.go:24-76`, `core/env.go:840-843`). TSX cannot call them directly
(searched `pkg/tsx/*.go`, `pkg/types/*.d.ts`: no discovery export); a registered Go
function calls them (checked at source: `docs/capabilities.md` section 4).

| Platform | Mechanism | Minimum / requirement | Evidence |
|---|---|---|---|
| Windows | `dnsapi.dll` via `syscall.NewLazySystemDLL` + `NewProc`: `DnsServiceConstructInstance`, `DnsServiceRegister`, `DnsServiceDeRegister`, `DnsServiceBrowse`, `DnsServiceBrowseCancel`, `DnsServiceResolve`, `DnsServiceResolveCancel`; callbacks via `syscall.NewCallback`; `dnsAvailable()` calls `proc.Find()` and reports unavailable if any symbol is missing | `DnsServiceRegister`: Windows 10, desktop apps only (checked at Microsoft Learn 2026-12-16). Exact Windows 10 build is not stated on the page; **my guess**: very early Windows 10 builds may lack it, and `dnsAvailable()` then returns false | checked at source: `internal/platform/windows/discovery.go:24-31,49-64,268` |
| macOS / iOS | `libSystem.B.dylib` `DNSServiceRegister`, `DNSServiceBrowse`, `DNSServiceResolve`, `DNSServiceSetDispatchQueue`, `DNSServiceRefDeallocate` through `purego`; callbacks on the main dispatch queue | Bonjour is built in; app needs `NSBonjourServices` and `NSLocalNetworkUsageDescription` in `apple.info` (macOS 15/iOS local network permission) | checked at source: `internal/platform/apple/discovery.go:64-68`, `docs/public/en/networking.md:116-117`, `docs/public/en/permissions.md:49,82` |
| Linux (desktop) | Avahi over D-Bus/GDBus with `purego` on libgio/libglib: watches `org.freedesktop.Avahi`, calls `Server2.EntryGroupNew`/`EntryGroup.AddService` to advertise and `Server2.ServiceBrowserPrepare` + `ServiceBrowser.Start` to browse. No Avahi daemon means `ErrDiscoveryUnavailable` / error | Requires `avahi-daemon` and a system D-Bus; minimal containers and some servers do not have it | checked at source: `internal/platform/linux/discovery.go:17-26,81-89,149-229` |
| Android | Java `Discovery.java` uses `android.net.nsd.NsdManager` with `PROTOCOL_DNS_SD`: `registerService`, `discoverServices`, `resolveService`; primary view and overlays share one UI-thread controller; older Android queues resolves (one at a time); holds a `WifiManager.MulticastLock` on releases that need it; capability bit `CAP_DISCOVER_SERVICES` (32) gates it | Android with NsdManager; `CHANGE_WIFI_MULTICAST_STATE` permission where the lock is needed | checked at source: `internal/platform/android/java/dev/oneo/nsgo/Discovery.java:1-120,152-188,277`, `docs/architecture/services.md:233`, `internal/platform/android/protocol.go:653` |
| Web target | No DNS-SD in the browser or NSGo web target; `CanDiscoverServices` is false (platform capabilities note "LAN discovery unavailable" for web) | Use the host's address (QR/manual) | checked at source: `platform-capabilities.yaml:878` |

**Consequence for H2**: on Windows 10+, macOS/iOS, normal Linux desktops and
Android, NSGo already advertises through the OS daemon. The OS owns multicast,
interface changes and conflict handling; FloCafe's `mdns-ip-watch.ts` is not
needed. Windows 7/8, Linux without Avahi and the web target need a fallback.

## 3. Go mDNS / DNS-SD library table

All dates from `gh api` on 2026-12-16. "Issue counts" are open issues matched by
GitHub search (`repo:<r> is:issue is:open <keyword>`), not a full triage.
Pure Go = `CGO_ENABLED=0` works, checked from the repositories' Go source and
`go.mod` (no cgo imports found in any of the six).

| Library | Last real commit | Archived | Open issues | IPv6 issues | Interface issues | IP-change issues | cgo | RFC behaviour / notes |
|---|---|---|---|---|---|---|---|---|
| `hashicorp/mdns` v1.0.7 | `ab47e86` 2026-11-02 (pushed 2026-12-06) | no | 39 | 3 | 4 | 1 | no | Active. One multicast interface selected per server/client (`Config.Iface`), all records TTL 120 (`zone.go:17`), PTR is not 4500; no goodbye in `Shutdown`; no cache-flush bit in `zone.go` (`Class: dns.ClassINET` only); weak DNS-SD (last commit is a dependency bump) |
| `grandcat/zeroconf` v1.0.0 | `e4f60f8` 2023-01-19 (pushed 2023-12-07) | no | 57 | 4 | 8 | 2 | no | Stale (> 4 months, fails the dependency rule); many interface/IPv6 issues |
| `libp2p/zeroconf` v2.2.0 | `d8a283c` 2025-03-28 (pushed 2025-08-20) | no | 18 | 0 | 0 | 0 | no | Stale (> 4 months, fails the rule); fork of grandcat |
| `enbility/zeroconf/v3` v3.0.0 | `1c1d97d` 2026-11-30 | no | 3 | 1 | 1 | 0 | no | Active fork of grandcat; `InterfaceManager` handles changed interfaces, sets multicast TTL 255, cache-flush bit on records, default TTL 3200 for all records, no goodbye found, pulls `miekg/dns` |
| `brutella/dnssd` v1.2.14 | `8c9d3cd` 2026-02-27 | no | 15 | 1 | 4 | 2 | no | Technically closest to RFC: probing, goodbye on remove, PTR TTL 4500 / host TTL 120 (`dns.go`), interface watcher via netlink; pulls `miekg/dns`; last real commit is ~9.6 months old, so it fails the 4-month rule unless treated as the "older one that the feature needs" exception |
| `pion/mdns/v2` v2.2.2 | `9b6001e` 2026-11-23 | no | 5 | 1 | 2 | 0 | no | Active, Go 1.24, used in the prototype. DNS-SD `Register`/`Browse`/`UpdateTXT`, PTR TTL 4500, SRV/TXT/A TTL 120, TXT validation per RFC 6763 §6, IPv4 and IPv6. Gaps found in the prototype: no goodbye on `Unregister`/`Close` (we send it), no probing/conflict, multicast query responses lack the cache-flush bit (RFC 6762 §10.2), captures interface addresses at start (we added a 500 ms watcher and restart) |

Dependency-rule verdict: `pion/mdns/v2`, `hashicorp/mdns` and
`enbility/zeroconf/v3` pass the "real commit in the last 4 months" rule as of
2026-12-16. `grandcat/zeroconf`, `libp2p/zeroconf` and `brutella/dnssd` fail it.
`brutella/dnssd` has the best RFC coverage; if the fallback matters more than
the rule, ask the owner to accept it as the documented exception. Otherwise use
`pion/mdns/v2` with the small wrapper proven here.

## 4. Hypothesis verdicts

### H1: One Go `net/http` server on one port with paths (`/api`, `/kds`, `/waiter`)

**Verdict: GO.**

- Evidence: the prototype host listens on one TLS port and serves `/api/info`,
  `/pair`, `/api/fn/<name>`, `/events`, `/kds`, `/waiter`, `/ui.js`, `/ui.css`
  (`lan/host/server.go`). Tests fetch all paths from the same base URL and reject
  unauthenticated API/SSE with 401 (`lan/host/host_test.go`). All netns and
  interop clients use one `host:port`.
- FloCafe lines it replaces: the three servers and their retry/firewall/TLS
  ladders: `main/server-app.ts` (829 lines filtered proxy to
  `http://127.0.0.1:3001/api` at line 179), `main/kds-server.ts` (1297 lines,
  `:3002`), `main/kds-server.ts` WebSocket upgrade (1190-1237), the three HTTPS
  front ladders in `main/services/secure-network-wiring.ts:19-52`, and the
  Windows firewall rule for 443 + 3441-3470 (`docs/maintainers/releases.md:108-118`).
- Risk: port separation was coarse access control. With one port every LAN device
  reaches every path, so the function table must check device role (waiter: create
  order/read menu; KDS: read orders/update item status; POS/owner: everything).
  The prototype has one authenticated role and does not yet implement role scopes.
  Static `/kds` and `/waiter` pages are public HTML; data stays behind tokens.

### H2: No own responder: NSGo `AdvertiseService` (OS daemon), pure-Go library only as fallback

**Verdict: GO.**

- Evidence: NSGo calls the platform daemon on Windows, macOS/iOS, Linux (Avahi)
  and Android (NsdManager) (section 2). On this Linux host `avahi-browse -rt
  _flocafe._tcp` resolved our prototype host on the real network (probe:
  `lan/interop-test.sh`). `mdns-ip-watch.ts` is not needed there: the daemon
  follows interface/address changes. In the namespace test the pure-Go fallback
  needed a 500 ms address watcher and restart to follow the IP change
  (`lan/internal/mdns/mdns.go`, `lan/netns-test.sh`), which is exactly the cost
  that disappears with the OS daemon.
- Fallback gaps to accept: Windows 7/8 and early Windows 10 builds without
  `DnsServiceRegister`; Linux without Avahi; web target. The prototype's fallback
  is `pion/mdns/v2` plus a wrapper that sends RFC 6762 announcements and goodbyes
  itself (Pion has neither), watches IP changes and restarts, and accepts that
  Pion's multicast query responses lack the cache-flush bit. The RFC capture saw
  10 such response packets on the real host (probe: `lan/interop-test.sh`).
- FloCafe lines it replaces: `main/index.ts:1330-1410` (Bonjour publish, IP
  watch, stop/unpublish) and `main/services/mdns-ip-watch.ts` (56 lines); the
  `bonjour-service` dependency (`^1.4.4`) for advertising/browsing.
- Risk: OS daemons differ in TXT limits, conflict rename and error reporting;
  NSGo's Windows callbacks and Linux GDBus path are read-only evidence here, not
  run (needs Windows/macOS/Linux with Avahi). If the daemon is absent and the
  Pion fallback is used, keep the announcement/goodbye wrapper and the
  IP-change restart, or choose `brutella/dnssd` with an owner exception.

### H3: One function table, two transports (`RegisterFunctions` and JSON over HTTP)

**Verdict: GO.**

- Evidence: `lan/internal/fn` is a typed registry. `fn.Bind` adapts
  `func(context.Context, In) (Out, error)` for HTTP JSON
  (`POST /api/fn/<name>`, unknown fields rejected, 64 KiB body cap); the same
  functions are callable in-process (`Registry.Call`) without HTTP, which is what
  a TSX adapter calls (`lan/host/host_test.go` checks both). nsgo-tsx's
  `RegisterFunctions` uses reflection over the same Go function shape: leading
  `context.Context` runs on a goroutine and returns a Promise; structs map to
  objects and trailing `error` throws (checked at source:
  `pkg/tsx/goface.go:328-345`, `pkg/tsx/classes.go:344-405`,
  `docs/public/en/go-interop.md`). The web probe called a registered Go function
  from TSX in the browser (`greet=hi web`, `lan/tsxprobe`).
- FloCafe lines it replaces: duplicated Express routes and auth middleware across
  `main/server.ts` + `main/routes/*`, `main/kds-server.ts` (KDS REST
  `/api/kds/orders`, `/api/kds/items/:id/status`, lines 668, 814), and the
  `main/server-app.ts` filtered proxy (829 lines) that re-implements login, PIN
  and rate limits.
- Risk: reflection for TSX adds about 20 MB to a stripped native binary (checked
  at source: `docs/capabilities.md` section 1). The HTTP transport needs the
  device/cookie auth that TSX in-process calls skip; put authorization next to
  the function entry, not in a second route layer. Struct/JSON mapping differences
  (omitted vs zero values) need tests per function.

### H4: One UI: same TSX for native and `-target web`; host serves the web build; client mode is the same binary

**Verdict: GO.**

- Evidence: `go tool nsgo build -target web` on `lan/tsxprobe` succeeded in 35.0 s
  and produced a 89.5 MB site: 54 MB `app.wasm`, 13 MB `.wasm.gz` / `.gzip`, 11 MB
  `.wasm.br`, plus ~200 KB JS/CSS (probe). Headless Chromium loaded it and the DOM
  showed: TSX components rendered, `greet=hi web` (Go function via
  `RegisterFunctions`), `fetch=hello`, `WebSocket=function`,
  `EventSource=function`, `EventSource-ctor=ok`, `WebSocket-ctor=ok` (probe:
  `lan/tsxprobe/README.md`). On the web target the browser engine runs the bundle
  in a hidden same-origin iframe and Go runs as WebAssembly (`pkg/tsx/web.go`,
  `internal/js`, `docs/architecture/engines.md`; checked at source).
- FloCafe lines it replaces: Next.js static export (28 `page.tsx` files) plus
  separate standalone pages (`/kds-standalone`, `/server-standalone`) and their
  manifests, and the duplicated HTML/JS entry points; one TSX app can route
  `/kds` and `/waiter` modes.
- Risk: 54 MB wasm (11 MB brotli) is a heavier first load than a small static
  page on old tablets; the web build has no certificate pinning (section H6); TSX
  is v0.1.0 pre-1.0 and the web target uses a different JS engine (browser vs
  moejs), so date/locale behaviour can differ; `localStorage` is available on the
  web app realm and must not hold tokens. Client mode (same binary pointed at a
  host URL) was tested in Go (prototype client), not in a native NSGo TSX binary;
  the TSX side would call remote functions through the same registered names.

### H5: SSE + POST instead of a WebSocket library

**Verdict: GO.**

- Evidence: the host streams order events on `GET /events` with standard
  `net/http` (`http.Flusher`, `text/event-stream`, `retry`, keepalive every 15 s,
  `id: <seq>`, `event: order`, `data: <json>`), and writes use
  `POST /api/fn/orders.create` (`lan/host/server.go`, `lan/host/static/ui.js`).
  The Go client read a real `order` event (`lan/client/client.go`,
  `lan/host/host_test.go`, netns `event=="ok"`), and the browser UI uses
  `EventSource` (`lan/host/static/ui.js`). TSX on the web target has a working
  `EventSource` (probe, `EventSource-ctor=ok`). The Go side uses no WebSocket
  dependency at all.
- FloCafe lines it replaces: `ws` `^8.23.1`, `setupKdsWebSocket` and the
  heartbeat/broadcast machinery in `main/services/kds.ts` (1036 lines; admission
  limits lines 60-130, auth message 466-521, heartbeat 349-407, snapshots 765+),
  and the `WebSocketServer` upgrades in `main/kds-server.ts:1190-1237` and
  `main/server.ts`.
- Risk: SSE is one-way; client actions (item status, order create, view filter)
  become POSTs. Reconnect must catch up: `orders.list` (or `orders.since(seq)`)
  after reconnect; there is no replay buffer in the prototype, a slow client
  drops events after 64 queued. Long-lived responses need `WriteTimeout = 0`
  (prototype sets no write timeout) and `X-Accel-Buffering: no`. Browsers allow
  about 6 HTTP/1.1 connections per origin; one `EventSource` per tab is fine.
  Bidirectional low-latency needs (e.g. sub-100 ms collaborative editing) would
  justify WebSocket later; KDS snapshots/actions do not need it.

### H6: LAN security without our own CA: QR/PIN pairing with certificate fingerprint pinning + device token

**Verdict: GO for native clients; partial for browsers; must be completed with
staff auth and role scopes before it is "not weaker than FloCafe".**

- Evidence: the prototype generates an ECDSA P-256 self-signed leaf per start,
  shows a QR string `flocafe://host:port/?host=<id>&fp=<sha256>&pin=<6 digits>`,
  and the Go client verifies the leaf SHA-256 with `VerifyPeerCertificate` +
  constant-time compare and `MinVersion TLS1.2` (`lan/client/client.go`). Wrong
  PIN and wrong fingerprint are refused (`lan/host/host_test.go`). Pairing returns
  a 192-bit random device token stored only as SHA-256 in SQLite; the browser gets
  it as an `HttpOnly; Secure; SameSite=Strict` cookie, Go clients as a Bearer
  header. The host rejects foreign `Host` headers (421), cross-origin POSTs (403),
  limits failed PINs to 5 per IP per 5 minutes and caps request bodies
  (`lan/host/server.go`, `lan/host/host_test.go`). The CSRF/Origin check and
  security headers pass in tests.
- FloCafe lines it replaces: root CA creation/storage/rotation and trust-page
  instructions (`main/security/lan-tls/*`, 1690 lines; `main/routes/secure-network.ts`,
  231 lines; `frontend/src/app/trust`), the HTTPS port ladders and Windows
  firewall rule. Kept only as an optional mode for browsers.
- Risk: **browsers cannot pin a certificate fingerprint from JavaScript**, and the
  web target has no custom TLS verifier. A tablet browser must either trust a CA
  (FloCafe's model) or click through a certificate warning, which removes MITM
  protection. The prototype browser UI therefore uses the HTTPS warning path and
  is not secure against an active LAN attacker; the native client is. Also not
  implemented yet: staff login/roles on top of device tokens, token revocation UI,
  persistent host key (a restart re-pairs), PIN rotation after first pairing,
  SPKI pinning to survive certificate renewal. Threat model comparison is in
  section 6.

### H7: Printer discovery by DNS-SD browse, 9100 scan only as fallback

**Verdict: GO.**

- Evidence: our Go browser found a fake `_pdl-datastream._tcp` printer published
  with Avahi (port 9100, TXT `ty=Test Model`, `lan/` probe output recorded in
  section 8) and found FloCafe's own `_http._tcp` record; FloCafe's browse code
  uses the same `bonjour-service` `find({type})` path for `pdl-datastream`, `ipp`
  and `printer` (checked at source: `main/printers/lan-discovery.ts:16-17,267-330`).
  NSGo's `BrowseServices` covers the same DNS-SD types on every daemon platform.
- FloCafe lines it replaces: most of `main/printers/lan-discovery.ts` (499 lines
  at `c71c7e10`): `localScanTargets`, `scanPort9100`, `probePort`, parallel
  merging and virtual-interface filtering; keep a small manual/opt-in TCP 9100
  probe for printers that do not advertise.
- Risk: cheap thermal printers often do not advertise DNS-SD; guest Wi-Fi blocks
  multicast (our blocked namespace needed the fallback); IPP printers on 631 may
  not accept raw 9100; IPv6/link-local results need filtering; scanning a `/24`
  takes seconds and can look like a port scan. Make the scan a explicit fallback
  or a "scan all" action, not the default parallel path.

## 5. Design

**Topology.** One host binary owns the database and serves one HTTPS listener on
one port. It advertises `_flocafe._tcp` (instance `FloCafe-<hostid>`, host
`flocafe-<hostid>.local.`) with TXT `version`, `schema`, `host`. Paths:
`/pair`, `/api/info`, `/api/fn/<name>`, `/events`, `/kds`, `/waiter`, `/` and
static assets. Native POS is a host. Other POS PCs, KDS screens and waiter
tablets are clients in the same binary pointed at a host URL, or the same TSX web
build in a browser.

**Who writes.** Only the host writes SQLite: one connection (`MaxOpenConns(1)`)
and one write mutex in `lan/host/store.go`. Every client write is a function call
(`orders.create`, later `orders.status`, `orders.pay`) over HTTPS; the host
validates and computes money fields (prototype recomputes `total_cents` from
items), inserts with `ON CONFLICT(id) DO NOTHING`, and broadcasts the event on
SSE. Order ids are client-generated unique ids (`client-seq`); a retry returns
the stored ack with `Duplicate=true` and does not add a row. Reads (`orders.list`)
and SSE come from the host; KDS/waiter never open the database remotely.

**Offline clients.** Each client keeps a small local outbox (SQLite or file) of
unsent orders with their client ids. On reconnect it replays the outbox; host
idempotency prevents duplicate orders. KDS keeps the last `orders.list` snapshot
and a last `seq`; after an SSE reconnect it calls `orders.list` or an
`orders.since(seq)` function instead of trusting missed events. A client shows
"offline, N queued" and retries with backoff. (Design only; the prototype does
not implement the outbox, and its SSE has no replay buffer.)

**Host IP change.** Primary path: NSGo's OS daemon follows the address change; the
service record and A/AAAA update without our code. Clients re-resolve on connect
failure and keep the host id + pinned fingerprint, so a new IP does not need a new
pairing. The prototype's fallback responder watches IPv4 addresses every 500 ms,
sends a goodbye, restarts the Pion responder and re-announces (netns test:
`10.99.0.1 -> 10.99.0.200`, new client resolved the new address). The QR string's
numeric address becomes stale; the owner re-scans the host screen QR, or the
client asks for the new address after mDNS fails. The TLS leaf pin should be an
SPKI (public key) pin stored with a persistent host key so a new certificate for
the new IP keeps the same pin; the prototype pins the leaf and regenerates it at
each start.

**Pairing.**
1. Host shows QR (or typed host id + fingerprint + 6-digit PIN) on screen.
2. Device scans/reads it and resolves the host by mDNS matching the host id, or
   uses the QR address when multicast is blocked.
3. Device verifies the host leaf fingerprint during TLS handshake, sends the PIN
   to `/pair`, and gets a device token (hashed at rest). Browser gets an HttpOnly
   Secure SameSite=Strict cookie.
4. Host records the device name, role and creation time; owner can revoke a
   device in settings. Recommended: PIN is one-time or rotates after N minutes;
   staff login/PIN on top of the device token binds orders to a staff user.
5. Fallback: manual `host:port` entry plus the same fingerprint and PIN; QR
   string is the easiest way to carry all three.

**Printer discovery.** Browse `_pdl-datastream._tcp`, `_printer._tcp`,
`_ipp._tcp` through NSGo `BrowseServices` (Go function called from TSX). Prefer
the `_pdl-datastream` SRV port (usually 9100); verify the target with a TCP
connect before offering it. Only when browse returns nothing, or when the user
presses "scan network", probe port 9100 on the local subnet with a concurrency
limit and short timeout, and allow manual IP entry.

**Roles.** One authenticated device token carries a role. Waiter: create order,
read menu/table state. KDS: read orders, update item status. POS/owner: full
functions, printer config, device revocation. Role checks live in the function
table or its HTTP wrapper, not in a port or a separate proxy.

## 6. Threat model: FloCafe Secure Network vs H6 pinning

**Assets**: order/bill data, customer and payment details, staff identities,
device tokens, printer/KDS control, host certificate key. **Boundaries**: the LAN
is hostile (shared Wi-Fi, guest devices, ARP/DHCP/mDNS spoofing, rogue DHCP,
malicious web pages in a tablet browser); the host screen and QR are the
out-of-band trust channel; the server is the host process; each device is its
own boundary.

**FloCafe Secure Network (checked at source: `main/security/lan-tls/*`,
`main/routes/secure-network.ts`, `frontend/src/app/trust/page.tsx`)**
- Root CA (ECDSA P-256, name constraints to `.local`, `localhost`, private IPv4)
  signs short-lived leaves with SANs for `flo.local`, localhost and current LAN
  IPs. CA private key is encrypted with Electron `safeStorage`; CA key never in
  DB/backups.
- Devices download the public CA over HTTP and install it in the OS trust store
  after the owner compares the SHA-256 fingerprint with the host settings screen.
  The trust page gets only the HTTPS port over HTTP, never a fingerprint, because
  an unauthenticated HTTP value proves nothing.
- HTTPS terminates in-process and dispatches to the same handlers, so the real
  LAN source address is preserved (no reverse proxy that could pass POS-only
  guards). Host header allowlist and TLS 1.2 minimum. Windows firewall rule
  scoped to the app and ports.
- Auth: staff password/PIN login → JWT; role checks per route; KDS WebSocket
  token in first message, origin allowlist, client caps, heartbeat and
  revocation; server app proxy forwards the JWT. Browser stores JWT in
  `localStorage`.
- Strengths: browser-friendly and OS-trusted; certificate rotation without
  re-trust; real remote address; one CA covers three surfaces and WebUSB secure
  origin. Weaknesses: the CA private key is a single high-value secret; every
  device that installs the CA trusts any leaf it signs (so host compromise or key
  theft is network-wide); trust setup is manual per device; fingerprint comparison
  relies on the owner reading the host screen; JWT in `localStorage` is exposed to
  XSS; separate ports/proxies add paths and code.

**H6 pinning + device token (prototype, `lan/client/client.go`,
`lan/host/server.go`)**
- Host generates a leaf key/cert; QR carries host id, leaf SHA-256 fingerprint and
  PIN. Device pins the exact leaf in `VerifyPeerCertificate` (constant-time
  compare, TLS 1.2+, expiry check). No CA is installed on the device and no CA
  key exists to steal. mDNS/DHCP/ARP spoofing cannot redirect the device to
  another host because the leaf pin fails. PIN goes only inside the pinned TLS
  channel.
- Pairing returns a 192-bit device token, stored as SHA-256; browser cookie is
  HttpOnly/Secure/SameSite=Strict; native sends Bearer. Host allowlist, origin
  check, body caps, 5 failed PINs/5 min/IP, Host header allowlist.
- Strengths: smallest trust footprint for native app clients; no OS certificate
  store change; works with a pure-Go client (no browser); no CA rotation risk;
  browser cookie avoids `localStorage`. Weaknesses found:
  - **Browsers cannot pin**: web fetch uses the browser trust store, so a tablet
    browser either needs the FloCafe CA or clicks through a warning (no MITM
    protection). The prototype browser UI uses the warning path and is therefore
    weaker than FloCafe for browsers.
  - Leaf pin changes if the certificate is regenerated (prototype regenerates on
    restart). Fix: persist the host key and pin SPKI.
  - Device token proves a device, not a staff user; staff login and roles are
    still needed for audit/void/refund.
  - PIN is 6 digits (~20 bits). The failure limiter makes online guessing slow,
    but a stolen QR includes PIN + fingerprint + address; make the PIN one-time
    or short-lived and rotate it after pairing.
  - Prototype host key is in memory, not encrypted at rest; tokens have no
    revocation UI yet; no per-IP global connection cap yet.
  - A lost or stolen paired tablet keeps its token until revoked; bind tokens to
    device names and allow revocation.

**Comparison verdict**: for **native clients**, pinning + random device token +
pinned TLS is at least as strong as FloCafe Secure Network against LAN MITM and
rogue hosts, with fewer secrets. For **browser clients**, it is not yet as strong
without the local CA; keep FloCafe's CA mode for browsers (H6 does not remove the
CA code for tablets, it makes it optional). Before "not weaker" is complete, add:
persistent key + SPKI pin, one-time PIN, staff login/roles, token revocation,
connection caps, and encrypted key storage at rest.

## 7. PostHog numbers (60 days, read-only)

Window: `timestamp >= now() - INTERVAL 60 DAY` at 2026-12-16. Active installs:
**1,031** (`docs/data/lan-active_installs.csv`). Raw CSVs are in
`docs/data/lan-*.csv`; event names from `docs/usage.md`.

| Question | Result (installs) | Source / caveat |
|---|---|---|
| Installs with KDS enabled | **820 true (79.5%)**, 81 false (7.9%), rest missing | `daily_ping` property `kds_enabled` (`lan-kds_enabled.csv`); best usage proxy for the KDS feature |
| KDS settings tab viewed | **709 (68.8%)**, 2,687 pageviews | `/settings/` `settings_tab='kds'` (`lan-settings_tabs.csv`); mostly KOT/kitchen printer setup, not proof of a standalone KDS screen |
| `/kds/` dashboard page | **52 (5.0%)**, 77 pageviews | `$pageview` (`lan-routes.csv`); standalone `/kds-standalone` has no PostHog bootstrap in its layout (checked at source), so standalone KDS opens are **not measured** |
| Server App settings tab viewed | **466 (45.2%)**, 1,452 pageviews | `settings_tab='server-app'` (`lan-settings_tabs.csv`); this is settings interest, not active waiter tablets |
| Mobile access settings tab | 386 (37.4%) | `settings_tab='mobile-access'` |
| Server App standalone page | **not instrumented** | no PostHog bootstrap in `frontend/src/app/server-standalone/layout.tsx`; no events found with `/server-standalone` pathname |
| LAN printer discovery | **not instrumented** | `main/printers/lan-discovery.ts` has no PostHog capture; no discovery event exists. Proxy: `printer_failed` with `connection_type='network'` = **2 installs** / 29 events (27 timeout + 2 unknown), versus USB 34 installs / 1,119 events (`lan-printer_failed.csv`, `lan-printer_all.csv`) |
| Discovery / connection failures | **63 installs**, 2,919 `Network Error` exceptions | `$exception` message `Network Error` (`lan-network_error.csv`); mixed causes (cloud account API, renderer fetches), not LAN-specific. Exceptions by route: `/pos/` 30, `/orders/` 22, `/dashboard/` 21, `/settings/` 7 (`lan-exceptions.csv`) |
| Printers settings tab | 633 (61.4%) | `settings_tab='receipts-printers'` (`lan-settings_tabs.csv`) |
| `feature_used` LAN/KDS/Server App | none | `lan-features.csv`; `feature_used` has only payment/split/connect features |

Caveats: KDS is enabled in 4 of 5 installs, but that mixes kitchen ticket
printing with the standalone KDS screen; Server App usage is a settings-tab proxy
(45%) and its standalone page is not instrumented; LAN printer discovery has no
event, and network printer failures are rare in the sampled data (2 installs), so
lan discovery may simply be unused or untracked. That is enough to justify
keeping multi-device LAN support and simplifying it, not enough to claim heavy
active use of the standalone screens.

Queries used (examples; all in `docs/data/lan-*.csv`):

```sql
-- KDS enabled (60 days)
SELECT properties.kds_enabled AS kds_enabled, uniq(properties.install_ref) AS installs
FROM events
WHERE event = 'daily_ping' AND timestamp >= now() - INTERVAL 60 DAY
GROUP BY kds_enabled ORDER BY installs DESC;

-- Settings tabs
SELECT properties.settings_tab AS tab, count() AS pageviews,
       uniq(properties.install_ref) AS installs
FROM events
WHERE event = '$pageview' AND properties.$pathname = '/settings/'
  AND properties.settings_tab IN ('kds','server-app','mobile-access','receipts-printers','kitchen-stations','qr-menu')
  AND timestamp >= now() - INTERVAL 60 DAY
GROUP BY tab ORDER BY installs DESC;

-- Network printer failures
SELECT properties.connection_type AS connection_type,
       properties.failure_class AS failure_class, properties.failure_step AS failure_step,
       count() AS events, uniq(properties.install_ref) AS installs
FROM events
WHERE event = 'printer_failed' AND timestamp >= now() - INTERVAL 60 DAY
GROUP BY connection_type, failure_class, failure_step ORDER BY events DESC;
```

Files: `lan-settings_tabs.csv`, `lan-routes.csv`, `lan-printer_failed.csv`,
`lan-printer_all.csv`, `lan-exceptions.csv`, `lan-kds_enabled.csv`,
`lan-features.csv`, `lan-active_installs.csv`, `lan-network_error.csv`.

## 8. Test results

All commands ran on Linux (arch host, Go 1.27.5, `CGO_ENABLED=0`), `avahi-daemon`
active, no sudo.

### Go unit tests (`cd lan && CGO_ENABLED=0 go vet ./... && CGO_ENABLED=0 go test ./...`)

- `ok flocafe-nsgo/lan/host 8.9s`; `go vet` clean.
- `TestPairingOrderSSEAndSurfaces`: wrong PIN refused, wrong pinned fingerprint
  refused, correct pairing, SSE event, idempotent retry (`Duplicate=true`, same
  seq), invalid orders/unknown JSON fields rejected, one HTTPS port serves
  `/waiter`, `/kds`, `/ui.js`, `/ui.css` with CSP/nosniff, unauthenticated API/SSE
  401, foreign Host 421, cross-origin POST 403, local function-table call works.
- `TestConcurrentOrdersSingleWriter`: 20 goroutines × 25 orders = 500, unique
  seqs, 500 rows, no duplicate ids.
- `TestPairingRateLimit`: 5 wrong PINs then 429.
- `TestPairingStringAndFingerprint`: QR parse/validation.

### Rootless namespace test (`cd lan && bash netns-test.sh`)

`unshare -rn`, bridge `br0` 10.99.0.1/24 with multicast snooping off, 5 child
namespaces (`pc1`, `pc2`, `pc3`, `blocked`, `load`), `nft` drops multicast
(224.0.0.251) and UDP source port 5353 in `blocked` (dropping only multicast was
not enough: Pion queries from an ephemeral port and a responder answers unicast
per RFC 6762 legacy-query rules; checked in probe). Output:

```
PASS host up: flocafe://10.99.0.1:45275/?fp=...&host=f6ca7c3eeb13&pin=272593
PASS 3 PCs found the host by DNS-SD and posted 2 orders each (SSE ok)
PASS multicast-blocked PC used the QR address fallback
PASS host IP change 10.99.0.1 -> 10.99.0.200: mDNS followed it
PASS fallback with updated QR address after IP change
PASS 20 load clients finished
LOAD clients=20 orders=1000 sources=['mdns'] write_ms_p50=2.895 write_ms_p95=7.354 min=0.304 max=8.571
capture: joined 1 interfaces, service _flocafe._tcp, timeout 1m0s
VERIFY service=_flocafe._tcp announce=true goodbye=true ptr_ttl_4500_srv_txt_a_120=true cache_flush=true txt_keys=true ip_ttl_255=true responses_without_cache_flush=0
PASS UDP 5353 capture: announce, goodbye, TTL, cache-flush, TXT, IP TTL
orders=1010 distinct_ids=1010 prefix_clients=20
PASS SQLite: 1010 orders, every load client 50, no duplicate ids
ALL NETNS TESTS PASSED
```

Load result: 20 clients × 50 orders = 1,000 orders, zero lost, zero duplicates;
write latency p50 **2.895 ms**, p95 **7.354 ms** (SQLite `ncruces/go-sqlite3`,
single writer, 1,010 total orders in the run). A second run gave p50 **4.280 ms**,
p95 **13.432 ms**, with one 6.16 s cold-start outlier (first client's WASM/SQLite
warm-up). This is a local bridge, not a real Wi-Fi.

### Real host proof (`cd lan && bash interop-test.sh`, plus manual runs)

```
PASS our Go browser found FloCafe's bonjour-service _http._tcp (Flo, port 34567, TXT)
PASS FloCafe's browse code (bonjour-service) found our Go host (TXT host/schema/version)
PASS avahi-browse -rt _flocafe._tcp resolved the host on the real network
PASS Go client found the host by DNS-SD, paired, posted 1 order and got the SSE event
capture: joined 1 interfaces, service _flocafe._tcp, timeout 30s
VERIFY service=_flocafe._tcp announce=true goodbye=true ptr_ttl_4500_srv_txt_a_120=true cache_flush=true txt_keys=true ip_ttl_255=true responses_without_cache_flush=10
PASS UDP 5353 capture on wlp4s0: announce, goodbye, TTL, cache-flush, TXT, IP TTL
INTEROP TESTS PASSED
```

- `avahi-browse -rt _flocafe._tcp` resolved `FloCafe-<id>` on `wlp4s0`,
  `docker0` and `br-...` with hostname `flocafe-<id>.local`, port, and TXT
  `version=0.1.0`, `schema=1`, `host=<id>`.
- FloCafe's advertise code ran alone with `FLOCAFE_DIR/node_modules`:
  `name Flo`, `type http`, `port 34567`, `host flo.local`, TXT `kds`,
  `kds_port 3002`, `server_app`, `server_app_port 3003`, `version`.
  `lan/interop/flocafe-advertise.mjs` mirrors `main/index.ts:1333-1343`.
- FloCafe's browse path (`lan/interop/flocafe-browse.mjs`, mirroring
  `lan-discovery.ts:267-330` `bonjour.find({type})` and address selection) found
  our Go host and its TXT.
- H7 probe: `avahi-publish-service "TestPrinter" _pdl-datastream._tcp 9100 "ty=Test Model"`
  then `client -browse _pdl-datastream._tcp` returned `{"addr":"172.18.0.1",
  "instance":"TestPrinter","port":9100,"txt":{"ty":"Test Model"}}`.
- RFC capture (`lan/cmd/capture`, `golang.org/x/net/ipv4` +
  `dnsmessage`): checks unsolicited announcement (`PTR` TTL 4500, `SRV`/`TXT`/`A`
  TTL 120, cache-flush bit, TXT keys `version`/`schema`/`host`, IP TTL 255),
  goodbye (TTL 0, RFC 6762 §10.1), and reports Pion's query responses lacking
  cache-flush (`responses_without_cache_flush=10` on the real host). The wrapper
  sends its own announcements/goodbyes because Pion 2.2.2 has no goodbye.
- TSX web probe: build 35.0 s; headless Chromium DOM output recorded in
  `lan/tsxprobe/README.md`: `greet=hi web`, `fetch=hello`, `WebSocket=function`,
  `EventSource=function`, `EventSource-ctor=ok`, `WebSocket-ctor=ok`.

### What was not run (needs hardware/OS)

- Windows 10 real machine: NSGo `dnsapi.dll` calls through `syscall` (only read
  at source and Microsoft Learn requirements), Windows Defender firewall, old
  Windows without `DnsServiceRegister`, `DnsServiceRegister` on real NICs with
  multiple adapters/VPN.
- macOS/iOS: `DNSServiceRegister` via `purego`, `NSBonjourServices` /
  `NSLocalNetworkUsageDescription`, iOS/macOS local network permission prompts.
- Android: `NsdManager` in the Java runtime, multicast lock, one-resolve queue.
- Real routers/Wi-Fi: AP/client isolation, multicast disabled on guest networks,
  large subnets, IPv6-only networks, multiple adapters and route metric changes,
  DHCP lease change, sleep/resume, mDNS name conflicts between two hosts.
- Real printers: ESC/POS models that do or do not advertise `_pdl-datastream`,
  IPP printers, 9100 scan timing on a large network.
- Real tablets/browsers: self-signed warning UX, TSX web build on Safari/iPad,
  54 MB wasm load over Wi-Fi, camera QR scanning.
- NSGo TSX native app: the prototype host/client are Go programs; the TSX web
  probe proves components/RegisterFunctions/fetch/SSE in the browser, not a full
  native TSX client. `go tool nsgo build -target web` was not timed on Windows.

## 9. Pros and cons

**Pros**

- One server, one port, one TLS listener, one firewall rule; no filtered proxy
  hop; real client address stays visible.
- One function table serves native TSX and remote clients; no duplicate route
  layers or auth code.
- OS daemon handles mDNS on all common platforms; no `mdns-ip-watch`, no
  `bonjour-service` dependency, proper conflict handling (my guess for daemon
  behaviour; source shows the calls).
- SSE + POST uses the standard library; no `ws` dependency; Go client and browser
  both tested.
- Native pinning needs no CA install and no CA private key; per-device tokens and
  HttpOnly cookies are simple and revocable.
- Printer discovery by DNS-SD is fast and standard; the 9100 scan stays as a
  narrow fallback.
- Prototype is small: `lan/` is about 3,400 lines including the TSX probe, tests and scripts (no file over 1,000 lines).

**Cons / open work**

- Browser tablets still need a trusted CA (FloCafe's CA mode) or accept a
  warning; pinning does not exist in browser TLS.
- Fallback pure-Go responder has RFC gaps (no goodbye/probing in Pion, missing
  cache-flush on query responses) and needs a wrapper and IP watcher; `brutella/dnssd`
  has better RFC behaviour but fails the 4-month dependency rule.
- Role/permission checks, staff login, token revocation, offline outbox, SSE
  catch-up and SPKI pinning are design items, not in the prototype.
- TSX web builds are large (54 MB wasm) and pre-1.0; two JS engines to test.
- Real OS/network/printer/tablet behaviour is unverified.

## 10. Go / no-go

**GO** for LAN discovery and multi-device access with the simplifications above.
Start with H1-H5 and H7; implement H6 in two modes: native clients pin the host
SPKI from the QR/PIN and use device tokens; browsers use the local CA path kept
from FloCafe until a browser-safe pinning story exists.

Next steps before the migration lands:

1. Call NSGo `AdvertiseService`/`BrowseServices` from registered Go functions in
   the TSX app; keep the Pion wrapper only for targets where
   `CanDiscoverServices()` is false.
2. Move the host to one `net/http` server and the function table with role
   checks; serve the TSX web build at `/kds` and `/waiter`.
3. Add the outbox, `orders.since(seq)` SSE catch-up, persistent host key/SPKI
   pin, one-time PIN rotation, staff login and token revocation.
4. Test on real Windows 10, macOS, Linux without Avahi, Android and a real
   printer/tablet/router before release.

Not checked here: real Windows/macOS/Android runs, real Wi-Fi AP isolation,
real printers, and a native TSX client binary. My guesses are marked above.
