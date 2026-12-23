# FloCafe POS MVP (NSGo TSX)

Thin vertical slice of FloCafe: PIN login -> sidebar shell -> table picker -> POS cart ->
cash payment -> ESC/POS ticket. All business logic (money, tax, charges, totals, receipt
document, ESC/POS bytes, PIN check) is in Go packages under `app/`. TSX (`App.tsx` and
`screens/`) is UI only and calls registered Go functions. The scratch DB copy made by
`scripts/copy-db.sh` gives Demo Owner PIN `1234`.

## Setup

To only run the app, follow "Try it" in the root `README.md`; it needs Go and a ready-made
database. The steps below make that database from a FloCafe checkout at `d38df0e8`. Run them
from the repository root. The root `README.md` lists the requirements.

```sh
# Copy FloCafe's DB to app/testdata/flo.db and upgrade it to v162 with
# FloCafe's own migrations. The copy gives Demo Owner PIN 1234; the hash
# comes from FloCafe's bcryptjs.
sh app/scripts/copy-db.sh

# Optional: make a PIN hash with FloCafe's own code.
(cd "$FLOCAFE_DIR" && npx tsx <repo>/app/scripts/pin-hash-from-flocafe.ts 1234)
```

Golden values come from FloCafe (read only, commit c71c7e10):

```sh
cd "$FLOCAFE_DIR"
APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-from-flocafe.ts
APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-ticket-from-flocafe.ts
APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-split-from-flocafe.ts
APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-kot-from-flocafe.ts
```

## How to add a screen

1. Add `app/screens/<Name>.tsx` with `export function <Name>()`. Put shared UI helpers in `app/ui/`.
2. Add one Go file per domain in its own package under `app/` (for example `app/orders/orders.go`),
   register its functions in that package's `register.go` with
   `tsx.RegisterFunctions("app/orders", ...)`, and import the package for effect in `app/main.go`.
   The screen imports those functions from `"app/orders"`. Keep DB access and business logic in Go.
3. Add one line to `routes` in `app/App.tsx`:
   `{ id: "orders", label: "Orders", screen: () => <Orders /> }`.

Current Go modules: `app/store` (database, settings, tables, categories, products),
`app/pos` (quote, order, payment, ticket, preview), `app/auth` (PIN users and sign-in),
`app/split` (split checks: child bills, bill_items rows, partial cash payments, per-part ticket),
`app/settings` (business, tax pack and printer settings), `app/catalog` (category and product
management with variants), `app/payments` (custom payment methods),
`app/orders` (order history list with date/status/table filters, keyset paging, detail, reprint),
`app/dashboard` (sales, orders, average ticket, tax, discounts, payments by method, top
products, sales by hour), `app/staff` (staff list, create/edit, PIN reset, deactivate/reactivate)
and `app/customers` (customer search with visit/spend/wallet stats, detail with recent orders and
loyalty history, create/edit), `app/inventory` (supplies, stock movements, supplies CSV, sale stock
deduction), `app/expenses` (expense categories, expenses, summary), and kitchen order tickets in
`app/receipt/kot.go` with `app/pos/kot.go` (`sendToKitchen`, `printKOT`, open-order append and
auto-print).

## Checks

```sh
cd app
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go tool nsgo check
CGO_ENABLED=0 go tool nsgo test
```

The hidden screenshots were taken with the real app under Xvfb, driven over `nsgo mcp`:

```sh
xvfb-run -a -s "-screen 0 1280x1024x24" env GDK_BACKEND=x11 go tool nsgo mcp
```

- `docs/img/mvp-login.png`: staff list on the PIN login screen.
- `docs/img/mvp-shell.png`: sidebar shell and signed-in user after one cash sale.
- `docs/img/mvp-pos.png`: earlier POS screen.
- `docs/img/ticket-preview.png`: rendered ticket preview.
- `docs/img/mvp-split.png`: equal split screen from the POS checkout.
- `docs/img/mvp-orders.png`: Orders detail with the reprint ticket result.
- `docs/img/mvp-dashboard.png`: Dashboard cards, 7-day range and the hourly sales chart.
- `docs/img/mvp-inventory.png`: Inventory supplies, stock and recent movements (1366x768).
- `docs/img/mvp-expenses.png`: Expenses total cards, filters and rows (1366x768).
- `docs/img/mvp-kot-settings.png`: Settings Kitchen section with KDS, KOT, auto-print and printer.
- `docs/img/mvp-kot-preview.png`: rendered KOT poster preview in Settings.

## Orders and dashboard oracle

`app/scripts/orders-dashboard-oracle.sh` runs the MVP Go packages and FloCafe's own API routes
(`/api/orders`, `/api/orders/:id`, `/api/reports/sales`, `/api/reports/tax-components`,
`/api/reports/financial-summary`, `/api/reports/topProducts`, `/api/reports/insights`,
`/api/reports/daily-sales/export`) on the same migrated DB copy for today, the last 7 days and a
past month. Set `FLO_ORACLE_DB=<db copy>` to run it on another DB copy; without it uses
`app/testdata/flo.db` and seeds a fixture in its scratch copy when that DB has no orders.

```sh
sh app/scripts/orders-dashboard-oracle.sh
```

Benchmarks take `FLO_BENCH_DB` (default `app/testdata/flo.db`):

```sh
cd app && CGO_ENABLED=0 go test ./orders ./dashboard -run '^$' -bench . -benchtime 20x -count 1
```

## Dependencies

| Dependency | Version | Last commit | Why |
|---|---|---|---|
| `github.com/ncruces/go-sqlite3` | v0.39.0 | 2026-12-09 | Pure-Go SQLite, no cgo; opens FloCafe `flo.db` |
| `github.com/shopspring/decimal` | v1.6.0 | 2026-11-01 | Decimal math, precision 40, half-up rounding |
| `golang.org/x/text` | v0.45.0 | 2026-12-09 | `encoding/charmap` code page tables for receipt text |
| `golang.org/x/crypto` | v0.62.0 | 2026-12-09 | `bcrypt` PIN check against FloCafe `users.pin_hash` |
| `github.com/adcondev/poster` | v1.8.1-0.20261018211152-5719181bd5c0 | 2026-10-18 | Ticket preview PNG (`pkg/emulator.RenderBytesToPNG`). The v4 tags have a module path mismatch with their major version, so go.mod uses the master commit that has `pkg/emulator`. |
| `flocafe-nsgo/printer` | local `../printer` | 2026-12-16 | Raw ESC/POS transport (`printer.Send`) |
| `github.com/nsgo-dev/nsgo` | `5e498d2` (main, after v0.7.0) | 2026-12-23 | App framework, pure Go |
| `github.com/nsgo-dev/nsgo-tsx` | `4b5c3ad` (main, after v0.2.0) | 2026-12-22 | TSX UI runtime. Its `pkg/ui` (sidebar shell) pulls `chroma/v2` and `regexp2/v2` as indirect dependencies |

`github.com/ebitengine/purego` is not needed: no Go function calls an OS library directly.

## Database schema note

FloCafe's dev `flo.db` reports `PRAGMA user_version = 80`. `app/scripts/copy-db.sh`
copies it and upgrades the copy with FloCafe's own migrations to v162. The app reads
and writes only schema v162 (`app/store/db.go`) and refuses any other version at start.

## Settings screen and round-trip check

`app/settings` (with `register.go` on the TSX module `app/settings`) reads and writes
business, tax and printer settings in FloCafe's keys and formats: `settings` rows,
the active `country_pack_versions.pack_json` with its `tax_categories`/`tax_rules`
rows, and the default `printers` row with `profile_id`. All SQL for this domain is in
`app/settings/settings.go`. The ticket code page comes from FloCafe's printer profile
rules (`app/settings/profiles.go`), not from a separate setting.

The POS ticket path reads the saved printer settings; `FLO_PRINTER` stays only as a
test override.

```sh
# Write settings with the MVP package, then read them through FloCafe's own API
# routes on a migrated DB copy and compare both apps' values.
sh app/scripts/settings-roundtrip.sh
```

- `docs/img/mvp-settings.png`: Settings screen (Business and Tax) in the hidden app walk.
- `docs/img/mvp-printer.png`: Receipt printer section with a found queue, Test print to
  a fake TCP printer, and the poster ticket preview.

Kitchen tickets (`app/receipt/kot.go`) match FloCafe `renderKotViaDocument` byte for byte on
the five cases in `testdata/kot-fixture.json` (new order, added items, notes, accented cp858,
narrow 32 columns); `testdata/golden-kot.json` comes from FloCafe's own renderer. The Kitchen
settings use FloCafe's keys (`kds_enabled`, `kot_printing_enabled`, `auto_print_kot`) and the
default `printers` row; `scripts/settings-roundtrip.sh` checks them through FloCafe's
`/api/settings/printing`. Not built: `kitchen_stations` routing and ticket copies (FloCafe has
no copies setting).

## Catalog and custom payment methods

`app/catalog` creates, edits, hides and soft-deletes FloCafe categories and products and writes
variants to `product_variants` (it applies FloCafe's table DDL when a v80 DB has none). All SQL
is in `app/catalog/sql.go`. `app/payments` manages FloCafe's `payment_methods` rows; the POS
and Split payment steps show Cash, Card and enabled custom methods, and custom payments write
FloCafe's `bills.payment_details` rows with `method`, `payment_method_id`, `amount`,
`requested_amount`, `amount_omitted`, `cash_session_id` and `timestamp`.

```sh
# The MVP creates, edits and deletes a category, products (one with a variant) and a
# custom payment method, then pays a bill with the custom method. FloCafe's own API
# routes read the same migrated DB copy and compare every value.
sh app/scripts/catalog-roundtrip.sh
```

- `docs/img/mvp-products.png`: Products screen with categories on the left and products on the right.
- `docs/img/mvp-products-edit.png`: Product edit sheet with variants under Advanced.
- `docs/img/mvp-payment-methods.png`: Settings' Payment methods section.
- `docs/img/mvp-payment-step.png`: POS payment step with Cash, Card and the custom method.


## Staff, customers and PIN lockout

`app/staff` and `app/customers` write FloCafe's `users` and `customers` rows; `app/auth` adds
the same PIN lockout (5 failed attempts, 15 minutes) and `auth_audit_log` rows as FloCafe's
PIN login. `app/scripts/staff-customers-roundtrip.sh` creates, edits and deactivates staff and
creates, edits and searches customers with the MVP packages, then reads them back through
FloCafe's own `/api/staff`, `/api/auth/pin-login`, `/api/customers` and `/api/customers/:id`
routes on the same migrated DB copy, and compares lockout responses and audit rows.

```sh
sh app/scripts/staff-customers-roundtrip.sh
```

Customer search benchmark (`FLO_BENCH_DB`, 1-year DB copy):

```sh
FLO_BENCH_DB=<copy> systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 -- \
  bash -c 'cd app && CGO_ENABLED=0 go test ./customers -run "^$" -bench . -benchtime 20x -count 1'
```

- `docs/img/mvp-staff.png`: Staff list with the created staff member.
- `docs/img/mvp-customers.png`: Customers search result after creating a customer.
- `docs/img/mvp-login-locked.png`: PIN screen with the lockout message and minutes left.

## Order actions, refunds and cash sessions

`app/perm` holds FloCafe's `shared/permissions.ts` role defaults and sparse override tables;
every screen call passes the signed-in staff id from `app/ui/session.ts`, and Go checks the
current DB role again (`app/perm.Require`). `App.tsx` has the matching route role map:
POS and Cash are owner/manager/cashier, Orders and Customers are sales roles, Products, Staff,
Inventory, Expenses, Dashboard and Settings are owner/manager. KOT and kitchen ticket functions
require `printing.execute`, and `kotPreview` requires `printers.manage`. The Cash shift route shows the open shift, its
expected cash and the close form.

`app/pos` adds `applyOrderDiscount`, `applyItemDiscount` and `removeOrderItem` (cancel pending
items; void in-progress items with a manager PIN and a negative `void_adjustment` row). They
recompute the order with `app/money`, sync the unpaid bill and write `order_audit_log`.
`app/refunds` records cash-back and item refunds with an approver PIN (`refunds.initiate`),
updates `bills.payment_status` and writes `order_audit_log`; `app/cashsessions` opens and closes
shifts with FloCafe's expected-cash formula (`opening_float + cash sales - cash refunds +
pay-ins - pay-outs - safe drops`) and stores a `scope='session'` row in `cash_closures`.

```sh
# Goldens: 8 order discount/cancel/void cases through FloCafe's routes
cd "$FLOCAFE_DIR" && APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-actions-from-flocafe.ts
cd app && CGO_ENABLED=0 go test ./pos -run TestGoldenOrderActionsMatchFloCafe

# Round-trip: MVP writes discount, cancel, void, refunds and an open cash session;
# FloCafe's /api/orders, /api/refunds and /api/cash-sessions/current read the same rows
sh app/scripts/pos-actions-roundtrip.sh

# Golden: expected cash matches FloCafe's route on the same 1-year copy for 3 sessions
sh app/scripts/golden-cash-sessions-1y.sh
```

- `docs/img/mvp-discount.png`: POS order discount (10% on ₹540 = ₹54, total ₹486).
- `docs/img/mvp-void.png`: Orders detail for a held order with item Remove/Void and order discount.
- `docs/img/mvp-refund.png`: Orders detail after a ₹100 cash refund with manager PIN.
- `docs/img/mvp-cash-session.png`: closed cash shift with Z number, expected/counted ₹1320.00 and ₹0.00 variance.
## Inventory and expenses

`app/inventory` manages FloCafe `supplies` and `supply_movements` (create, edit, archive with a
recipe-used guard, receive/count/adjustment/waste movements with unit conversion and weighted unit
cost, supplies CSV export and FloCafe's two-step import with review token) and applies FloCafe's DDL
on a v80 DB. `pos.CreateOrder` calls it to deduct tracked product stock (`track_inventory` or
`inventory_product_id`) and writes `inventory_movements` (`sale`, `reference_type = 'order_item'`)
inside the order transaction; insufficient stock rolls the order back, like FloCafe. `app/expenses`
manages `expense_categories` and immutable `expenses`: edit replaces (voids the source and links
`replaces_expense_id`), delete voids, both require a reason and are refused when payments exist; the
list filters from/to/category/status with a keyset cursor and the summary totals active expenses
incurred in a range per currency and category. Not included: recipes UI/CSV and recipe depletion,
expense payment writes.

```sh
# MVP writes supplies, a sale and expenses; FloCafe's own routes read them and write
# their own; the MVP reads FloCafe's rows back. Set FLO_ORACLE_DB to a 1-year copy to
# also compare expense summary totals on it.
sh app/scripts/inventory-expenses-roundtrip.sh

# Benchmarks take FLO_BENCH_DB (default app/testdata/flo.db):
cd app && CGO_ENABLED=0 go test ./inventory ./expenses -run '^$' -bench . -benchtime 20x -count 1
```
