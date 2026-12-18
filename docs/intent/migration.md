# Statement of intent (confirmed by the owner, 2025-12-16)

- **Outcome:** a working NSGo TSX MVP and a report that prove a full rewrite of FloCafe is worth it and what it costs.
- **User:** the FloCafe maintainers (FreeOpenSourcePOS) get the pitch; the owner decides with them.
- **Why now:** nsgo-tsx is now fast, close to plain nsgo and far ahead of Electron + Next.js. Electron costs memory, startup time and complexity.
- **Success:** the cost estimate comes from the real build hours; golden tests match FloCafe totals and tax to the cent; the app opens an existing `flo.db`; the Electron vs MVP numbers come from the same bench.
- **Constraints:**
  - All business logic (money, tax, orders, receipts) in Go. TSX is UI only. FloCafe's TS runs only in tests, as the golden oracle.
  - Pure Go: `CGO_ENABLED=0` always. To call an OS library, use `github.com/ebitengine/purego`.
  - Dependencies: a direct dependency must be maintained, not archived or deprecated, with a real commit in the last 4 months. Use an older one only when none exists and the feature needs it, still without cgo. Indirect dependencies can be older (updated 2025-12-16), because we do not control them.
  - Go stack: `golang.org/x/text/encoding/charmap` for ticket code pages, our `app/receipt` for ticket commands, our `printer/` for transport, `shopspring/decimal`, `ncruces/go-sqlite3`, `ebitengine/purego`, and `adcondev/poster` for ticket preview (ESC/POS to PNG), logos and QR.
  - UI and UX: simple, in the Mac way. Same features, good defaults; rare options go to an advanced area; one main action per screen.
  - The philosophy of https://nuejs.org/docs/why-nue (standards, few dependencies, logic apart from design apart from content), without the Nue library.
- **Path:** a full rewrite, then one switch day. The new app must open each store's existing `flo.db`.
- **Out of scope:** step-by-step migration and Electron running beside the new app; copying FloCafe TS into the app; features under 10% use in the MVP (kitchen screen, support, AI); a store pilot; Windows, macOS and real printer runs (none here).

## LAN and multi-device (owner approved 2026-12-16, evidence in `docs/lan.md`)
- One Go HTTP server on one port; paths for API, kitchen screen and waiter devices.
- Discovery through NSGo's OS DNS-SD service (Windows `dnsapi`, Apple `dns_sd`, Linux Avahi, Android `NsdManager`); a pure-Go library only where no OS service exists.
- One Go function table: TSX calls it in process, other devices call it as JSON over HTTP.
- One TSX UI for native and `-target web`; another PC runs the same binary in client mode.
- Live updates with SSE plus POST, no WebSocket library.
- Native clients pair by QR (certificate fingerprint pin plus device token). Browsers cannot pin, so a browser client needs the CA mode or a native client.
- Printer discovery by DNS-SD browse; the port 9100 scan is only a fallback.
