# FloCafe on NSGo TSX: cost and value of a full rewrite

Date: 2026-12-18. Inputs: FloCafe `c71c7e10` (upstream main on 2026-12-16), nsgo `v0.7.0`, nsgo-tsx `6898e31` (release 0.2.0, upstream main on 2026-12-18). Intent and constraints: `intent/migration.md`, `intent/usage-25.md`.

Update, 2026-12-23: the code now runs on nsgo `5e498d2` and nsgo-tsx `4b5c3ad`, both from `main`. CI runs the tests and renders every screen on macOS, Windows and Linux. The app now opens FloCafe's newest schema, v169 (`6e71bbc3`), and follows its new rules for kitchen stations, ticket time, cash differences, menu limits per person and deleted tables. What it does not have from v163 to v169 is in the README feature table. The measurements and the estimate below are from 2026-12-18 and were not repeated.

## Answer first

- **Value is measured.** On the same Linux machine, the MVP starts 4.7× faster, uses 2.6× to 2.8× less memory, uses 1 process instead of 6, sits at 0% CPU when idle (Electron: 4.2%), and ships about 6× smaller as a binary (468 MB vs 79.5 MB today with WhatsApp and the hub; the first slice was 48 MB). The bench ran at the first slice; section 5 says what that means.
- **Correctness is proved where money is.** Go code matches FloCafe's own TypeScript in 10 golden totals and tax cases, to the cent. It also matches FloCafe's ticket bytes, byte for byte, in ASCII and in 4 code pages with accented text.
- **No platform blocker was found.** Every MVP feature has a pure-Go path with `CGO_ENABLED=0`, USB printing through the OS queue included. The open risks are proofs that need hardware: Windows, macOS and a real printer.
- **It holds over time and on real-size data.** In a 30-minute soak on a 1-year database (54,857 orders), Electron grew from 450 MB to 1,034 MB. The MVP grew from 241 MB to 276 MB. The MVP dashboard answers in 49 ms; FloCafe's 6 report routes take 1,315 ms on the same data.
- **The MVP now has every screen and settings tab that 25% or more of installs use** (section 4, "Coverage"), but many are thinner than FloCafe's, and an end-to-end audit found money and access bugs: see `docs/E2E-REPORT.md` (74 works, 36 wrong, 37 missing, 14 polish). The 10 high bugs are now fixed, and a whole business day matches FloCafe row for row and receipt byte for byte (`app/scripts/day-diff.sh`, in the merge check). Each part has a round-trip through FloCafe's own routes or a golden from FloCafe's own code. Every status change on orders, items, bills, cash sessions, tables and WhatsApp messages goes through an explicit state machine, and a test enforces this rule.
- **More devices work, on one data hub.** The same binary runs as the POS hub, a waiter app or a kitchen screen; the kitchen screen also runs in a browser. A waiter order reaches the browser kitchen in a median of 133 ms (max 234 ms, 10 orders). The cashier pays at the POS, and FloCafe's own code reads the result with the same totals.
- **Cost (rewrite of the kept scope, about 295k FloCafe lines):** best 80, likely 200, worst 400 agent-hours, plus about 0.5 review hour per agent-hour. This is a calibrated guess; see "Estimate" for how it was made and its weak points.

## 1. What people use (PostHog, 2026-10-16 to 2026-12-16, 1,031 active installs)

Source: `usage.md`, raw `data/usage-*.csv`.

| Class | Screens and features (installs) |
|---|---|
| MVP (over 50%) | login 993, POS 949, settings 873, dashboard 844, products 834, orders 824, receipt printer settings 632 |
| Built too (25% to 50%) | tables 46.7%, QR menu 46.2%, tax 45.5%, server app 45.1%, WhatsApp 43.5%, data 39.8%, mobile access 37.2%, loyalty 33.1%, updates 31.1%, 7 smaller settings tabs (49.1% to 31.0%) |
| Later (10% to 25%) | about 24.5%, channel orders 23.3%, password recovery 13.2%, WhatsApp inbox 13.5% |
| Cut candidates (under 10%) | support 62; AI and MCP (28,921 code lines) not in top events |
| Undercounted | kitchen screen route 52, but the standalone kitchen and waiter apps send no events. Their settings tabs show the real use: kitchen display 68.7%, server app 45.1%, mobile access 37.2%. They are kept, and the MVP builds them (section 4). |

Fragile today: print failures are mostly USB through the OS queue (`offline` on 29 installs), network printers 2 installs.

## 2. What must be rebuilt (`contract.md`)

- 324,625 TS/JS code lines in 1,022 files. Largest: settings, i18n and UI 78,814; orders, bills, payments 53,372; printing 36,908; backup and diagnostics 31,616; AI and MCP 28,921.
- Schema v160 with 126 objects, versioned by `PRAGMA user_version`. 530 HTTP routes, 28 screens, IPC.
- Money math is spread across routes and services (`main/routes/orders.ts`, `main/services/tax.ts`, `shared/charges.ts`, `main/routes/bills.ts`).

## 3. What NSGo TSX gives (`capabilities.md`, `gap-matrix.md`)

| Need | Path, all pure Go |
|---|---|
| UI | TSX on moejs (pure Go engine), NSGo components |
| Business logic | Go packages, called from TSX (`tsx.RegisterFunctions`) |
| SQLite | `ncruces/go-sqlite3` (cgo builds are refused by `nsgo build`) |
| Network printer | `printer/`: raw TCP 9100, same chunking as FloCafe |
| USB printer | `printer/`: winspool through `syscall` on Windows, `lp -o raw` on Linux and macOS |
| Ticket code pages | `golang.org/x/text/encoding/charmap` |
| Ticket preview | `adcondev/poster` `pkg/emulator` (ESC/POS to PNG) |
| LAN discovery | NSGo `core/discovery.go` (DNS-SD) |
| Auto-update | NSGo `updater`, TSX `pkg/ota` |
| Installers | Windows and Linux built from Linux; macOS needs a Mac |
| Missing | PDF output; TSX access to files, file dialogs, WebSocket, second windows (each one needs a Go function) |

## 4. The MVP (`app/`, `printer/`)

Started from `nsgo init -template github.com/nsgo-dev/nsgo-tsx#mixed`. First slice: table → POS → pay cash → ticket to the printer (`FLO_PRINTER=tcp://…` or `queue://…`). The night run added the other screens with more than 50% use.

![POS](img/mvp-pos.png)

- Screens: POS (discount, hold, send to kitchen, add-ons and sizes), Split checks (split again), Orders (search, void, refund), Cash sessions, Products (recipes) and payment methods, Customers, Staff (PIN lockout), Inventory, Expenses (payments), Dashboard, Settings (kitchen stations, kitchen ticket language). The UI uses 44 pt touch targets and a sidebar that collapses to an icon rail, as in FloCafe.
- Stock moves as in FloCafe, checked against FloCafe's own code: product, size and add-on stock on sale; recipe ingredients on sale; what a cancel, a void and a refund give back (each one differs, and the MVP copies each one).
- Go: about 35,100 code lines in 53 packages, plus 15,800 lines of tests and `printer/` (860 lines). TSX: about 16,000 lines, UI only, plus 2,100 lines of TSX tests. Roles are checked in Go, with FloCafe's own permission table, not only by hiding screens.
- Reads and writes FloCafe's own tables in a copy of `flo.db`. The same DB file opens in both apps.
- Phones: `github.com/nyaruka/phonenumbers/v2` v2.1.1 (pure Go, metadata v9.0.45) replaces the hand parser in `app/customers/`, checked against a 53-case FloCafe `libphonenumber-js` golden; the static binary grows from 69.31 MB to 71.05 MB (+1.73 MB).
- Checks (all pass, `CGO_ENABLED=0`, on a fresh DB copy after every merge, on FloCafe's newest schema, v162, made by FloCafe's own migrations): `go vet`, `go test`, `nsgo check`, `nsgo test` (286 TSX tests), 16 round-trip, oracle and day-diff scripts, and the LAN end-to-end script. The app refuses any other schema version at start, before it writes. Goldens run FloCafe's own code: totals, tax, split (13, with split again), void and discount (8), kitchen tickets (7 cases byte-equal, plus 5 station routing cases, one in Spanish), receipts in 4 code pages, add-on and size stock, recipes. Round-trips through FloCafe's own routes: settings, catalog, staff and customers, inventory and expenses, POS actions, orders and dashboard, cash sessions on the 1-year DB.
- **Flows are as short as FloCafe's or shorter** (`flow-compare.md`, 6 top flows walked in both apps). Cash pay: FloCafe 7 taps, MVP 5, both with no typing. Card pay: 7 vs 6. Steps that protect money stay; for example, the counted cash at shift close is typed, as in FloCafe.
- **The real data found real bugs.** On FloCafe's v161 schema, every new order failed in the MVP (`no such module: fts5`), because the Go SQLite build lacked FTS5. The 1-year DB found it, and the fix is 1 line (`29d962e`). The v161 test run then found 2 more: with "require an open shift" on, every payment hung (a DB deadlock), and the open-shift rule was per store, not per user as in FloCafe migration 120.
- **Kitchen screen and waiter app** (`intent/kds-waiter.md`, owner decisions). One binary; each device picks a role at first start: POS hub, Waiter or Kitchen. The POS hub keeps the one `flo.db` and serves one HTTPS port. Devices find it by mDNS, and staff log in with their PIN (FloCafe's lockout holds across devices). A device pins the hub key at its first connect.
  - The existing Go functions go over the network through one registry (`app/internal/fn`), so no TSX call changed. The hub takes the user from the PIN session, never from the device, and each role has an allow list. A test fails if an allowed function could take the user from the wire.
  - Kitchen: tickets by station (FloCafe's chef station filter), preparing, ready and served, the elapsed time, live updates over SSE, and FloCafe's conflict refusal when 2 screens move the same item. The web build (`-target web`, kitchen only) is 10.9 MB brotli.
  - Waiter: tables, menu, sizes, add-ons, note, send to kitchen, live ready. "Served" shows only with FloCafe's `kitchen.status.update` permission. Taps equal FloCafe's waiter app: 7 on a phone, 6 on a tablet (counted from its source).
  - Order rules after an item move follow FloCafe: the order status follows its items, a payment that settles the order completes it and frees the table (`bills.ts:3146-3210`), item moves go to `audit_log` where it exists.
  - Proof: `app/scripts/lan-e2e.sh` (about 1 minute, in the merge check) runs a hub, the web kitchen in a headless browser and a waiter process, then pays and reads the DB with FloCafe's code. The Android APK builds (24 MB); it is not run. Out of scope, as the owner chose: waiter payment, offline devices, QR pairing, the kitchen board and tabs views, partner badges.
- **Coverage of the parts with 25% use or more** (`intent/usage-25.md`, built 2026-12-17 23:41 to 2026-12-18 02:32). Each line has a round-trip through FloCafe's own routes or a golden from FloCafe's own code:
  - Tables screen: list and floor view, open, move, archive, status by hand, held orders. Table status goes through a new table machine. A tap on a busy table opens its order, as in FloCafe.
  - Tax: manual groups, prices with tax included, overrides per product and per charge, used by the POS and the receipts.
  - WhatsApp: `go.mau.fi/whatsmeow` (pure Go), FloCafe's send rules, message status through the flow machine. The link session lives in its own file, outside `flo.db`. `libsignal` is GPL-3.0, the same license FloCafe ships today through Baileys.
  - Data and updates: backup, restore, export, health check, Master PIN with FloCafe's 5-try limit. A MVP backup restores in FloCafe, and a FloCafe backup restores in the MVP. Updates use the NSGo updater.
  - QR menu, mobile access, server app: the hub serves a public, read-only menu page (a test proves a guest reaches no staff function), the paired device list with revoke, and the server app on/off switch.
  - Loyalty: earn on payment, wallet redeem, refund credit, birthday multiplier, points on the receipt (byte-equal golden). A round-trip pays the same bill in both apps and compares every ledger row.
  - Settings: a section list, theme, auto-lock, POS sort, the refund window and manager approval with FloCafe's PIN rate limit, Indian grouping (1,00,000.00), and 7 smaller tabs.
  - Every cloud call (FloAdmin, hosted QR menu, Drive) goes through one Go interface (`app/cloud`). Tests use a fake. No real cloud call ran.
- **Gaps left inside that scope**, each one named by the worker and checked by the lead: no floor plan editor or reservations screen; no WhatsApp campaigns, sweeps or server ACK; no official tax pack download (cloud); no reset to a fresh DB and no data-only restore; the orders split layout setting has no effect; loyalty has no split-check payment and no bill-archive reversal; device sessions are kept in a file (FloCafe uses signed tokens); the Master PIN limit is per hub, not per client IP.
- **The usage-25 run found a money bug in the MVP itself.** A refused short-cash payment left a pending order on the table. The bug was hidden until a tap on a busy table opened its order. Fixed in `776a291`, with a test that fails without the fix.
- Improvements over FloCafe, listed with paths in `mvp-improvements.md`. For example: one money module instead of math in routes; charges in integer minor units; tax engine apart from DB; one printer seam.

## 5. Bench (`bench.md`, same harness, 7 runs, medians)

| Measure | Electron + Next.js | MVP | Gain |
|---|---:|---:|---:|
| Cold start to ready | 1,765 ms | 376 ms | 4.7× |
| Memory (PSS) at ready | 487 MB | 189 MB | 2.6× |
| Memory 10 s later | 518 MB | 188 MB | 2.8× |
| Processes | 6 | 1 | |
| Idle CPU, 30 s | 4.23% | 0% | |
| Wakeups, 30 s | 1,966 | 0 | |
| Ship size | 468 MB folder | 79.5 MB Linux binary today (stripped), with WhatsApp, the hub and the kitchen and waiter roles (48 MB, 19 MB `.deb`, 20 MB AppImage at the first slice) | about 6× (binary) |
| Windows / macOS binary | | 68 MB / 62 to 66 MB today, `app/scripts/build-all.sh` (built, not run) | |

Fairness: the bench ran when the MVP had one flow, and Electron had the whole app, so part of the memory and size gap closes as features arrive. The binary grew from 48 MB to 79.5 MB as the coverage went from 1 flow to every part with 25% use; WhatsApp alone added 8.4 MB. The bench was not run again on today's build. Electron ran with GPU in the owner's session; the MVP ran under Xvfb without GPU (harder for the MVP). The pay flow was timed only on Electron (612 ms); the MVP release binary has no automation hook.

### 30-minute soak on a 1-year database (`soak.md`)

Both apps ran the same loop for 30 minutes on a copy of `flo-1y.db` (54,857 orders): sign in, open a table, add items, pay cash. Each app had a 3 GB cap, and neither app reached it.

![Soak memory over 30 minutes](img/soak.svg)

| | Electron | MVP |
|---|---:|---:|
| Sales done, errors | 341, 0 | 751, 0 |
| PSS at sign-in | 450 MB | 241 MB |
| PSS at 30 min | 1,034 MB | 276 MB |
| Growth per 10 min | +134 MB | +10 MB |
| Processes | 7 | 1 |

Electron grew 2.3× in 30 minutes. It did not reach 2 GB in this run. The MVP stayed almost flat, but it went up a little the whole time. 30 minutes cannot tell slow growth from caches that fill up.

Caveats, all on the database copies only. On the MVP copy we dropped 8 FTS5 triggers, because of an MVP bug that is now fixed (`29d962e`). On the Electron copy we set `billing_type=prepaid`, so the cash dialog opens. Both ran under Xvfb. The MVP was the dev build, and the run restarted once because of a sampler bug. Not run: more than 30 minutes, a real display, Windows and macOS.

## 6. Estimate

Method: reference class from this run's real hours (`mvp-hours.md`).

- The slice ported the logic of about 10,700 FloCafe code lines (tax engine, tax service, charges, classic receipt, formatting, printer transports). Only part of `thermal.ts` (5,323 lines) was needed, so the real ported share is about 6,000 to 8,000 lines.
- Agent time: about 52 minutes for the app, about 35 minutes for `printer/`, 13 minutes for code pages: about 1.7 agent-hours. This includes 15 minutes lost to the change of direction.
- Throughput on this slice: about 3,500 to 4,500 FloCafe lines per agent-hour. This slice is the easy class: pure logic with an oracle (FloCafe TS gives the exact answer).

Kept scope: 324,625 lines minus AI and MCP (28,921) and demo (977) = about 295,000 lines. WhatsApp (7,828) and the kitchen screen (7,406) are kept, because their real use is high (section 1). The Electron-only parts (Server App proxy, Secure Network CA, IPC) shrink too, but they are not subtracted.

| Case | Assumption | Agent-hours |
|---|---|---:|
| Best | all code ports at this slice's rate | ~80 |
| Likely | UI, settings and integrations go at about 40% of the rate (no oracle, needs app walks) | ~200 |
| Worst | about 20% of the rate (hardware loops, data migration edge cases) | ~400 |

Add about 0.5 hour of lead and review per agent-hour (this run: about 3 h of lead time for the research, MVP and bench). Not in the numbers: tests on Windows, macOS and real printers, store data migration on switch day, translations review.

### UI slices, real hours (night run, `mvp-hours.md`)

The night run built the slow class of the estimate: 10 screens with UI, app walks and FloCafe round-trips. These are POS, Settings, Split, Products and payment methods, Orders, Dashboard, Staff and Customers, Inventory and Expenses, Kitchen tickets, and Cash with void, discount and refund. It also built the bigger touch UI and the icon rail.

- The log has 32 timed entries, 8.4 agent-hours in total. About 3.2 of those hours are the soak harness and its 2 runs. That leaves about 5.2 agent-hours of feature work.
- 10 entries have only a start time, mostly the POS actions slice (about 19:00 to 20:36). My guess: about 1.5 agent-hours for them, so about 6.7 agent-hours of UI and feature work in total.
- Workers ran in parallel, so the wall time was shorter than the agent time.
- Not measured: lead and review time for these slices, and FloCafe lines ported per hour on UI work. So these hours do not yet confirm or change the 40% "likely" rate. Every slice here had a FloCafe oracle (routes or goldens). Screens with no oracle, and real hardware, were not in the run.

Weak points: one calibration point, and from the easiest class. The factors 40% and 20% are my guess. The next slice below turns them into a measurement.

### State machines (`intent/state-machines.md`, `state-machines/`)

FloCafe has status rules spread over its routes. Only orders have a transition table. The MVP now has one explicit machine per flow, in the style of XState v6: a pure transition, effects as data, and refusals with a reason code.

| Flow | States | Moves | Odd moves kept from FloCafe |
|---|---:|---:|---|
| Order | 6 | 31 | 6 skips, 3 backward moves from the kitchen screen |
| Item | 9 | 37 | the kitchen screen can set any status; bulk cancel and serve |
| Bill | 6 | 15 | a recalculation can set `paid` back to `unpaid` |
| Cash session | 2 | 2 | auto-close of an old open session (not wired yet) |
| Table | 5 | release only | FloCafe writes `tables.status` in about 10 places; only the release after an order closes is ported |
| LAN pairing | 4 | 7 | design only (the owner chose mDNS + staff PIN for V1) |

- **One writer.** Only `app/flows/runner.go` writes a status column. It writes with compare-and-set, so 2 devices on the LAN cannot overwrite each other. A test fails if any other file writes a status; a probe proved that it fails.
- **FloCafe stays the oracle.** The 14 user moves of the order machine equal FloCafe's `VALID_TRANSITIONS` exactly (a script reads it, a test compares). Odd moves are kept and listed with file and line, for upstream to decide.
- **Base:** `looplab/fsm` v1.0.4 (3,435 stars, no dependencies) behind the house package `app/machine` (about 300 lines). The library survey is in `state-machine-libs.md`.
- **It fixed MVP bugs that FloCafe does not have.** The machines now refuse what FloCafe refuses: a payment on a paid bill (`bills.ts:2892`), a payment on a refunded bill (`bills.ts:2880`), payment with undelivered kitchen items or without an open shift when those settings are on, and the cancel of a completed order.
- Diagrams: `state-machines/order.md`, `item.md`, `bill.md`, `cash-session.md`, `pairing.md`.

### LAN and more devices (`lan.md`)

GO, with conditions: 1 server on 1 port, OS DNS-SD with a pure-Go fallback, 1 Go function table, 1 TSX UI for native and web, SSE instead of WebSocket. Built in the MVP for the kitchen and waiter core loop (section 4). The browser kitchen shows a certificate warning once, because the hub key is self-made; FloCafe's local CA (H6) removes it.

Real time: the hub, both screens, the order rules and the proof took about 3.6 agent-hours (2.5 hours wall time, 6 workers). That is the core loop with a FloCafe oracle, not full parity of FloCafe's 2 apps (about 9,400 lines).

### Parts with 25% use or more, real hours (`night-plan.md`, 2026-12-17 23:41 to 2026-12-18 02:32)

10 worker slices in 2 waves of at most 4 workers built 9 screens and settings areas (section 4, "Coverage"). The wall time was 2.9 hours. Each worker had a 100-minute cap and finished inside it, so the agent time is at most about 15 hours; my guess from the commit times is 10 to 12 hours. The lead spent about 1.5 hours on merges, 4 conflict fixes, and 3 bugs that the merged branches showed only together (a lost session field, a revoke that a restart undid, an orphan order on short cash).

This is the slow class of the estimate: settings UI, integrations (WhatsApp, cloud seams) and hub features. Every slice still had a FloCafe oracle. The run does not change the estimate table; it is one more point for the "likely" case, and not a measurement of it.

## 7. Blockers and risks, in order

1. **Windows USB printing** through winspool: compiles, never ran. It needs one run on a Windows PC with a USB receipt printer. USB through the OS queue is where most print failures happen today.
2. **Data on switch day:** the MVP reads and writes FloCafe's v169 schema only (v162 until 2026-12-23). A store on an older FloCafe has to upgrade its DB with a FloCafe at v169. Each new FloCafe schema needs a check here before this app opens it. Porting FloCafe's migrations to Go would be about 13,600 lines. Not tested: a real store DB.
3. **macOS** builds need a Mac. Code signing on Windows and macOS is not tested.
4. **Version skew, closed on 2026-12-18:** on 2026-12-16, nsgo main did not build with nsgo-tsx main (`updater.State.Available`). On 2026-12-18 nsgo `v0.7.0` and nsgo-tsx `6898e31` (0.2.0) build together. The MVP moved to both (`9c98c4b`), with no local `replace` left for NSGo, and the full check passed. nsgo-tsx 0.2.0 has no git tag yet, so the MVP pins its commit.
5. **PDF** (reports, invoices) has no NSGo path yet: a Go PDF library or a cut.
6. **TSX gaps:** files, file dialogs, WebSocket, second windows each need a Go function.

## 8. Next slices (to make the pitch firm)

1. One run on Windows with a USB printer, with `docs/hardware-check.md` (5 checks).
2. A copy of one real store DB through all 7 round-trips.
3. The gaps in section 4 that touch money: loyalty on split checks, and the bill-archive reversal of points.
4. A bench run on today's build, to replace the first-slice numbers in section 5.

The gaps listed earlier are closed: add-ons and sizes, recipes, expense payments, kitchen stations and ticket languages, stale cash-session auto-close, split again, category delete when not empty, the ticket sample. FloCafe has no separate staff shifts: its shift is the cash session.

## Checked and not checked

- Checked: every number above comes from a committed file in this repo (`usage.md`, `contract.md`, `bench/results/*.json`, `mvp-hours.md`, `night-plan.md`), or from a command run on 2026-12-18 (line counts, binary size, the NSGo version check). The lead re-ran the MVP checks after each merge and spot-checked one claim of every research worker at its source.
- Not checked: Windows, macOS, real printers, touch screens, a real store DB, the MVP flow time on the release binary, visible-window paint time, runs longer than 30 minutes, a LAN with 2 real devices, the Android APK on a phone, the native kitchen and waiter windows by hand (TSX tests cover them; the browser kitchen was walked). The dashboard reads are not one snapshot. No `go test -race` run. Since usage-25: a real WhatsApp phone link, any real cloud call (FloAdmin, Drive, Dropbox, the update server, the tax catalog), the QR menu on a real phone.
