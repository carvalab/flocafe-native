# flocafe-native

[FloCafe](https://github.com/FreeOpenSourcePOS/FloCafe) rebuilt in Go and [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx), as an MVP for the FloCafe team. I'm one of the FloCafe maintainers. I built this so the team can judge the stack on our own app and our own data, not on a demo. It is an experiment, not a FloCafe release.

The UI is TSX, every rule and every write is Go, and the result is one native binary per OS. It reads and writes FloCafe's SQLite schema v169, so the same `flo.db` opens in both apps. One binary is the POS, the kitchen display, the waiter app and the LAN hub; the kitchen display also runs in a browser.

## Try it

You need Git and Go 1.27.5 or later. An older Go (1.21+) from go.dev downloads the right version by itself; Fedora's package does not.

| OS | Install first |
|---|---|
| Windows 10 or 11 | [Go](https://go.dev/dl/), [Git](https://git-scm.com/downloads) |
| macOS | `brew install go git` |
| Ubuntu 24.04+ or Debian 13+ | Go from [go.dev/dl](https://go.dev/dl/), then `sudo apt install git libgtk-4-1` |
| Fedora | `sudo dnf install golang git gtk4` |
| Arch | `sudo pacman -S go git gtk4` |

Node.js, a C compiler and a FloCafe checkout are not needed to run the app.

macOS and Linux:

```sh
git clone https://github.com/carvalab/flocafe-native
cd flocafe-native/app
curl -fL -o testdata/flo.db https://carvalab.github.io/flocafe-native/flo.db
FLO_ROLE=pos go tool nsgo dev
```

Windows (PowerShell):

```powershell
git clone https://github.com/carvalab/flocafe-native
cd flocafe-native\app
curl.exe -fL -o testdata\flo.db https://carvalab.github.io/flocafe-native/flo.db
$env:FLO_ROLE = "pos"
go tool nsgo dev
```

The first start downloads the Go modules and builds the app; allow a few minutes. Later starts take seconds. Choose **Demo Owner** and type PIN **1234**.

`flo.db` is FloCafe's own demo database (8 products, 1 table), made in CI with FloCafe's code. To start again from zero, download it again. Do not point the app at the live database of a store: it writes to the file it opens.

Next: [`docs/team-start.md`](docs/team-start.md) has a 10-minute tour, the known limits and the questions I'd like the team to answer.

## What it shows

Measured on the same Linux machine against FloCafe's Electron build (`docs/bench.md`, 7 runs, medians):

| | FloCafe (Electron + Next.js) | This MVP |
|---|---:|---:|
| Cold start to ready | 1,765 ms | 376 ms |
| Memory (PSS) at ready | 487 MB | 189 MB |
| Processes | 6 | 1 |
| Idle CPU over 30 s | 4.23% | 0% |
| Memory after 30 min of selling on a 1-year DB (54,857 orders) | 1,034 MB | 276 MB |
| Dashboard on that DB | 1,315 ms (6 report routes) | 49 ms |
| What ships | 468 MB folder | 79.5 MB Linux binary (68 MB Windows, 62 to 66 MB macOS) |

The bench ran when the MVP had one flow and Electron had the whole app, so part of the memory and size gap closes as features arrive. `docs/REPORT.md` explains this and gives the rest.

### Memory over a shift

![Memory over a 30-minute shift on the 1-year database](docs/img/soak.svg)

Both apps ran the same scripted shift for 30 minutes on a copy of a 1-year database (54,857 orders): open a table, add items, pay cash, again and again. FloCafe went from 450 MB to 1,034 MB, about 134 MB more every 10 minutes, and it was still climbing at the end. The MVP went from 241 MB to 276 MB and did more than twice the work in the same time (751 sales against 341). Details and the script to run it again are in `docs/soak.md`.

The 30-minute run stopped at about 1 GB. On my machine, a longer FloCafe session kept growing past 4 GB, and the PC ran out of memory and rebooted. The MVP ran all week on the same machine and the same data, through hundreds of test runs, and never came near that. The longer FloCafe number is what I saw, not a logged measurement; at the measured rate, FloCafe would pass 4 GB after about 4 hours.

Money is checked against FloCafe's own code. Totals, tax, split checks, voids and discounts match FloCafe's TypeScript to the cent in golden tests, kitchen tickets and receipts match byte for byte, and a whole business day matches row for row (`app/scripts/day-diff.sh`). The six most used flows take the same or fewer taps than FloCafe (`docs/flow-compare.md`), and steps that protect money stay.

The app is not ready to replace FloCafe in a store. The table under [Features](#features) says what works and what is missing in each area.

## See the screens

Every push renders all screens on macOS, Windows and Linux, in light and dark, and publishes them at <https://carvalab.github.io/flocafe-native/>. Each push gets its own page that marks the screens that changed since the one before. GitHub's runners have no live compositor, so the macOS glass and Windows Mica materials do not show there.

## Read next

- `docs/team-start.md`: start here if you are on the FloCafe team.
- `docs/REPORT.md`: cost and value of a full rewrite, with the estimate and its weak points.
- `docs/E2E-REPORT.md` and `docs/e2e/`: the end-to-end audit against FloCafe.
- `docs/bench.md` and `docs/soak.md`: how the numbers above were measured.
- `docs/flow-compare.md`: taps and screens per flow, FloCafe next to the MVP, with screenshots.
- `docs/mvp-improvements.md`: what the Go side does better than FloCafe today, with paths.
- `docs/capabilities.md`: what NSGo and NSGo TSX give, and the workarounds where they do not.
- `docs/state-machines/`: the explicit state machines for orders, bills, cash sessions and tables.
- `docs/lan.md`: the hub, the waiter app and the kitchen display.
- `docs/spec/ux-polish.md`: the UI work in progress, judged by measurable gates.
- NSGo: <https://github.com/nsgo-dev/nsgo> (docs in `docs/public/en/`). NSGo TSX: <https://github.com/nsgo-dev/nsgo-tsx>.

## Set up for development

"Try it" above is enough to run the app and change a screen. The full check and the oracle scripts compare against FloCafe's own code, so they need more.

### Requirements

- Go 1.27.5, the version in `app/go.mod`.
- Node.js 22 or later and npm, for FloCafe and its oracle scripts.
- `sqlite3` on the PATH, for `app/scripts/copy-db.sh`.
- A FloCafe checkout at commit `6e71bbc3`, the last one on schema v169 that this repo was checked against. Point `FLOCAFE_DIR` at it. The scripts default to `../FloCafe` next to this repository.

### Database

The app needs a FloCafe database at schema **v169**. It refuses any other schema version at start. It never migrates a database; FloCafe does.

The test database is FloCafe's demo database, upgraded with FloCafe's own migration code:

```sh
# 1. Get FloCafe and its dependencies into FLOCAFE_DIR.
git clone https://github.com/FreeOpenSourcePOS/FloCafe "$FLOCAFE_DIR"
git -C "$FLOCAFE_DIR" checkout 6e71bbc3
(cd "$FLOCAFE_DIR" && npm ci)

# 2. Make a v169 test database if the checkout has no flo.db yet.
#    This uses FloCafe's initDatabase and its demo seed.
(cd "$FLOCAFE_DIR" && FLOCAFE_DIR="$FLOCAFE_DIR" FLO_E2E_DB_PATH="$FLOCAFE_DIR/flo.db" \
  npx tsx "$(git rev-parse --show-toplevel)/app/scripts/flocafe-make-db.ts")

# 3. Copy it into app/testdata/flo.db with Demo Owner PIN 1234.
sh app/scripts/copy-db.sh
```

To use a real store database, set `FLO_DB` to its path. It must be at v169.

### Build and test

```sh
cd app
CGO_ENABLED=0 go build ./...
go vet ./...
CGO_ENABLED=0 go test ./...
go tool nsgo check
go tool nsgo test
```

Build a binary with `cd app && go tool nsgo build -target linux_x64` (or another target from `app/nsgo.yaml`). Run it from `app/` so it finds `testdata/flo.db`, or set `FLO_DB`. The test database gives Demo Owner PIN 1234. The first time a device starts without `FLO_ROLE`, the app asks for its role (POS hub, Waiter or Kitchen); after "POS hub" it asks for one restart.

For a hidden development run with automation: `cd app && xvfb-run -a go tool nsgo mcp`.

### Oracle checks

The oracle scripts run the Go packages and FloCafe's own routes on the same database copy and compare the results. They need `FLOCAFE_DIR`:

```sh
sh app/scripts/settings-roundtrip.sh
sh app/scripts/day-diff.sh
sh app/scripts/access-roundtrip.sh
```

`docs/E2E-REPORT.md` lists the audit and `docs/e2e/` has the per-area details.

## Features

Checked against the code on 2026-12-23. **Works** means the area can do its job today, and its rules are tested against FloCafe's own code; small gaps are listed. **Partial** means you can use it, but parts that FloCafe has are missing. **Not built** means there is no screen for it.

| Area | State | What works | What is missing |
|---|---|---|---|
| Money and tax | Works | Totals, tax groups, tax-inclusive prices, charges, rounding | Downloading official tax packs |
| Refunds | Works | Cash or card, reason, manager approval, stock given back | A button to refund to the loyalty wallet (the Go side supports it) |
| Split checks | Works | Split in equal parts, by item or by amount, pay each part, split again | Loyalty wallet on a split part |
| Expenses | Works | Categories, expenses, partial payments, cash from the drawer | |
| Backup and data | Works | Backup, restore, export, health check, Master PIN, start over with an empty database | A dialog to choose the backup folder, Drive and Dropbox backup |
| POS and checkout | Partial | Sizes, add-ons, discounts with limit, reason and manager PIN, hold, takeaway, cash, card, wallet | Order notes, item notes (the waiter app has them), creating a customer from the POS, card terminal number, WhatsApp share and print button on the paid screen, creating, applying or redeeming coupons (a coupon set in FloCafe stays on the order), changing the price of one item |
| Orders | Partial | Search, filters by date, status and table, void, cancel with reason, discount, pay, refund, reprint | Adding items or changing the customer from this screen, correcting the payment method, print history, confirm step before removing an unsent item |
| Cash and shifts | Partial | Open and close a shift, pay-in, pay-out, safe drop, void a movement, automatic close of old shifts | X and Z reports, close of day, past shifts, setting the allowed cash difference (a value set in FloCafe is used) |
| Dashboard | Partial | Sales, orders, average ticket, sales by hour, top products, payments; today, 7 or 30 days | Custom dates, margins, table and kitchen times, exports to CSV, Excel and PDF, staff reports |
| Products | Partial | Categories, sizes, SKU, tax, recipes, visibility | Photos, barcode, cost price, tags, search, CSV import, managing add-on groups (the POS does sell them) |
| Inventory | Partial | Supplies, movements, low-stock level, CSV import and export, stock used by each sale | Search, a low-stock filter, a page with all recipes |
| Customers and loyalty | Partial | Search, details, order and points history, earn and redeem points | Birthday, nickname, diet and consent fields, CSV import, sorting, deleting or anonymizing |
| Tables | Partial | List and floor view, move, archive, status, held orders | Drag-and-drop floor plan, table shapes, reservations with a customer, managing floors, bulk create |
| Kitchen | Partial | Tickets by station, each station taking picked items, every item or everything else, live updates, preparing, ready and served, several screens at once, runs in a browser | Kanban view, pairing by QR, customer display, sounds |
| Waiter app | Partial | Tables, menu, sizes, add-ons, notes, send to kitchen, live "ready" | Taking payment, working offline. The Android APK builds but was never run on a phone |
| Printing | Partial | Receipts and kitchen tickets identical to FloCafe's byte for byte, network printers and the system's print queues, one printer per station, 80 and 58 mm | A list of kitchen tickets that failed, with reprint, opening the cash drawer, finding printers on the network, store logo, choosing what the receipt shows, merging identical lines on the receipt (FloCafe does this by default). Never tested on a real printer |
| Staff and access | Partial | PIN login and lockout, roles, permission editor, history, reset PIN and password, deactivate | Audit log page, password recovery, a screen for menu limits per person (limits set in FloCafe are applied) |
| Settings | Partial | All 20 sections that 25% or more of stores open | Country, time zone, logo, accent color, offline mode. Four switches save but do nothing yet: scheduled orders, orders layout, counters, usage sharing |
| WhatsApp | Partial | Link by QR, automatic message when a bill is paid, send limits | Editing the messages, campaigns, sharing receipts and reports. Never linked to a real account |
| Updates | Partial | Check, download and install, proven on Linux with a test key | A real signing key and a first signed release |
| FloCafe cloud | Not built | The buttons are there, behind a fake service | Registration, cloud sync, hosted QR menu |
| Languages | Not built | English only; kitchen tickets print in other languages | FloCafe's other 31 interface languages |
| Delivery channels | Not built | | Channel orders, which 23% of stores open |
| Other FloCafe areas | Not built | | First-run setup, drive-through, online payments, AI, integrations, support tickets |

The percentages come from `docs/usage.md`. The original audit, item by item, is in `docs/E2E-REPORT.md`; it dates from 2026-12-18 and several of its items are fixed since.

## Not tested

CI runs the tests on Windows, macOS and Linux and renders every screen in light and dark. Nobody has checked these yet:

- A real receipt printer, a touch screen, or a screen reader.
- Two real devices on one network, and the Android APK on a phone.
- The live database of a real store.
- A real WhatsApp account, or any call to FloCafe's cloud.
- Installing and running it on a physical Windows PC or Mac.

## Contributing

Read `CONTRIBUTING.md` first. The main rule: screens are built from the shared components in `app/ui/`, and each component owns its look on macOS, Windows and Linux. CI enforces it.

## Licensing

The project is MIT. `LICENSE` keeps FloCafe's notice ("Copyright (c) 2025-2026 FloCafe Contributors") for the ported code and strings and adds "Copyright (c) 2026 Pablo Carvajal".

`THIRD_PARTY_NOTICES.txt` and the files in `licenses/` carry the notices generated by `go tool nsgo licenses` in `app/`. `docs/licenses.md` lists the modules by license.

WhatsApp uses `go.mau.fi/whatsmeow`, which pulls in `go.mau.fi/libsignal` under GPL-3.0. A binary that links it is a GPL-3.0 work as a whole, so share the matching source under GPL-3.0 terms when you distribute such a binary. FloCafe has the same dependency through `@whiskeysockets/baileys`. See `docs/licenses.md` for the options.

## Name and receipt line

This repository uses the FloCafe name and keeps the "Powered by FloPOS (flopos.com)" receipt line (FloCafe `main/printers/formatting-helpers.ts:38`; here `app/receipt/receipt.go:753`) because it is a maintainer's experiment for the FloCafe team. If any of it ships to stores, the team decides the name and the branding.

## Docs

- `docs/contract.md`: schema, routes and behaviour contract.
- `docs/publish/history-audit.md`: what was scrubbed or removed for the public export.
- `docs/publish/publish.md`: publish steps and the post-push gitleaks check.
- `docs/licenses.md` and `docs/usage.md`: dependency licenses and the feature usage data.

The public repository has a new, clean history made by `scripts/export-public.sh`. It excludes the raw PostHog CSV exports (`docs/data/*.csv`), database files and old compiled binaries.
