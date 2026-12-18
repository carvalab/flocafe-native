# Intent: every part with 25% use or more

Date: 2026-12-17. Owner ask: "Screen 25% usage above and all the before proposal complete."
Source of use: `docs/usage.md` (PostHog, 1,031 active installs).

## Objective

The MVP covers every screen and settings tab that 25% or more of active installs use.
FloCafe stays the oracle: its behavior wins, and each rule cites FloCafe file:line.

## Scope (not yet in the MVP)

| Part | Use | Slice |
|---|---:|---|
| `/tables/` screen | 46.7% | A1 tables |
| Tax tab (full panel) | 45.5% | A2 tax |
| WhatsApp tab and sending | 43.5% | A3 whatsapp |
| Appearance, POS, order flow, counters, discounts, account, privacy tabs | 49.1% to 31.0% | A4 settings |
| Data tab (backup, restore, export, health) and updates tab | 39.8%, 31.1% | B1 data |
| QR menu, mobile access, server app tabs | 46.2%, 37.2%, 45.1% | B2 access |
| Loyalty tab | 33.1% | B3 loyalty |
| Open items from the LAN work | | B4 small |

Done already: kitchen stations (46.2%), kitchen display, receipt printers, payments.
Below 25%: about (24.5%), channel orders (23.3%) and the rest stay out.

## Owner decisions (2026-12-17)

- WhatsApp: port with `go.mau.fi/whatsmeow` (pure Go, last commit 2026-12-16). Link by QR, send as FloCafe sends. Same account-ban risk as FloCafe's Baileys.
- Cloud (mobile access, hosted QR menu, Drive and Dropbox backup): build the local parts. Each cloud call goes through one Go interface with a fake in tests. The report marks real cloud calls "not run".
- Upstream: draft the pitch PR text and the nsgo build-break issue. Nothing is sent until the owner says send.

## Rules for every slice

- Same rules as `intent/migration.md` and `intent/state-machines.md`: pure Go, `CGO_ENABLED=0`, a status write only through `app/flows`, DB stays FloCafe-compatible (v80 and v161), no new table or column.
- Each new settings tab is its own file in `app/screens/`, mounted in `Settings.tsx` with at most 3 lines.
- Each slice adds a FloCafe round-trip or golden where FloCafe has an oracle, and TSX tests for the screen.
- UI: simple, Mac style, FloCafe taps or fewer; rare options under "Advanced".

## Done when

- Every row above is built or listed in `REPORT.md` as a gap with a reason.
- The full merge check (`docs/night-plan.md`, with `lan-e2e`) passes after each merge.
- `REPORT.md` has the new coverage, real hours and gaps; the PR text and the nsgo issue are drafts in `docs/upstream/`.
