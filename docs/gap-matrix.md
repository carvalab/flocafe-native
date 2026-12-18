# Gap matrix: FloCafe MVP features × NSGo TSX

Sources: `usage.md` (installs of 1,031 active, 2026-10-16 to 2026-12-16), `contract.md` (FloCafe c71c7e10), `capabilities.md` (nsgo 49c80423e, nsgo-tsx e93ac99).

Status: **native** (NSGo or TSX has it), **reuse** (FloCafe TS runs unchanged in TSX), **workaround** (a small Go module), **missing** (real work or no path yet).

## MVP features

| Feature | Use | What it needs | Status | How |
|---|---|---|---|---|
| POS screen (`/pos/`) | 949 (92%) | grid, order panel, keypad | native | TSX components |
| Orders (`/orders/`) | 824 | long lists, filters | native | TSX list |
| Products (`/products/`) | 834 | CRUD forms, images | native | TSX forms; images via Go file read |
| Dashboard (`/dashboard/`) | 844 | charts, aggregates | native / missing charts | SQL in Go; no chart component found (not checked in depth) |
| Settings (`/settings/`) | 873 | many forms, i18n | native | TSX + `i18n` |
| Login / PIN | 993 | JWT today, PIN | native | local session in Go; no HTTP auth needed for one terminal |
| Money and tax | every order | `decimal.js`, rounding | reuse | `shared/charges.ts`, `main/services/tax-engine.ts` are pure TS; decimal.js runs on moejs (probe) |
| Receipt documents | every bill | `shared/print/**` builders and renderers | reuse | pure TS kernel, no Node imports |
| Database | all | SQLite, schema v160, `user_version` | workaround | `ncruces/go-sqlite3` (pure Go, `CGO_ENABLED=0`) on the same `flo.db` |
| Print: network 9100 | 2 installs fail | raw TCP | workaround | Go `net.Dial`, ~50 lines |
| Print: USB via OS queue | 29+ installs fail (most) | Windows winspool RAW, CUPS `lp -o raw` | workaround | FloCafe itself shells out (PowerShell P/Invoke, `lp`). Go: `golang.org/x/sys/windows` winspool calls (no cgo), `lp` on Linux/macOS |
| Cash drawer | with print | ESC/POS pulse bytes | reuse | bytes in the ticket |
| Printer settings (`receipts-printers`) | 632 (61%) | list OS printers | workaround | Go: `EnumPrintersW` / `lpstat -e` |
| Auto-update | all | signed updates | native | `nsgo/updater`, `pkg/ota` |
| Installers | all | Win NSIS-like, Linux, macOS | native / missing mac | Windows and Linux build here; macOS needs a Mac |

## Later (10% to 50%)

| Feature | Use | Status | Note |
|---|---|---|---|
| WhatsApp (baileys) | 139 | missing | Node library; keep as a separate service or drop |
| Custom payment methods | 138 | reuse | data and settings only |
| Split checks | 101 | reuse | logic in TS |
| LAN multi-terminal, KDS WebSocket | KDS 52 | workaround | DNS-SD native in Go; no TSX WebSocket, needs Go HTTP/WS server |
| Cloud backup (Drive, Dropbox) | not measured | workaround | Go HTTP clients |
| PDF (reports, html-to-pdf) | not measured | missing | no PDF in NSGo |

## Cut candidates (under 10%)

`/kds/` 52, `/support/` 62, AI & MCP (28,921 code lines; usage not in top events), Server App proxy `:3003`, Secure Network HTTPS CA (only needed for WebUSB and LAN browsers).

## Blockers, in order

1. Windows USB printing through winspool from Go: must be proved with a Windows cross-build and a run on a real Windows machine (not available here).
2. macOS builds need a Mac.
3. No PDF in NSGo: reports and invoices need a plan (Go PDF library or drop).
4. TSX gaps: file dialogs, file system, WebSocket, second windows: each needs a Go function.
