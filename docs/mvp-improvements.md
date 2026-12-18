# MVP organization changes

Each line: what FloCafe does, file path, what the MVP does, why.

1. **One money module.** FloCafe computes line totals inline in routes (`main/routes/orders.ts`,
   `resolveOrderLevelDiscountAmount`, item subtotal/tax/total blocks) and order totals in
   `main/services/orders.ts`. The MVP has `app/money/money.go`: one pure package for charges,
   document taxes, discount scaling, rollup, totals and payable rounding, with golden tests.
   Why: one place to test and one place to change money rules.

2. **Charges in integer minor units.** FloCafe computes charges in `shared/charges.ts` with
   JavaScript `BigInt`. The MVP ports the same formula in `app/money/money.go` using Go `math/big`.
   Why: exact half-up percentages and 0-decimal currencies.

3. **Tax engine separate from settings and DB.** FloCafe mixes tax pack lookup and DB reads in
   `main/services/tax.ts`. The MVP keeps the engine pure in `app/tax/tax.go`, and DB loading in
   `app/native.go`. Why: tests run with no database; the engine handles many packs.

4. **Receipt document and ESC/POS in Go.** FloCafe builds documents in `shared/print/document.ts`
   and renders bytes in TypeScript (`main/printers/document-classic.ts`,
   `formatting-helpers.ts`) with Node `Buffer`. The MVP builds the classic receipt document and
   ESC/POS bytes in `app/receipt/receipt.go`; output matches FloCafe byte for byte on the fixture.
   Why: UI does not own business text or bytes; no Node runtime in TSX.

5. **TSX is UI only.** FloCafe logic sits in routes/services called by a Next.js frontend. The MVP
   `app/App.tsx` only reads Go results, shows screens and sends user input to registered Go
   functions in `app/native.go`. Why: no duplicated money math in the UI.

6. **No copied FloCafe TS in the app.** FloCafe TypeScript runs only in the golden scripts
   (`app/scripts/golden-from-flocafe.ts`, `golden-ticket-from-flocafe.ts`) from `FLOCAFE_DIR`,
   producing `app/testdata/golden.json` and `golden-ticket.json`. Why: the rewrite owns its code;
   the old code is only the oracle.

7. **Currency fraction digits without engine `Intl`.** FloCafe resolves fraction digits and symbols
   with `Intl.NumberFormat` (`main/countries.ts`), and the TSX engine (moejs) returned 2 digits for
   JPY instead of 0. The MVP uses an ISO 4217 table in `app/tax/tax.go`, matching Node FloCafe for
   every currency. Why: same answers on every engine.

8. **Old schema tolerated.** The local `flo.db` is schema v80, not v160. `app/native.go` checks
   `PRAGMA table_info` before writing optional columns and stores cash payment in
   `bills.payment_details` JSON. Why: the app opens the existing store DB; v80 has no
   `charges_breakdown` column.

9. **Simple Mac-like screens.** One main action per screen: Tables -> tap table; POS -> tap
   products, change quantity, Pay; Cash payment -> type received, Complete payment; Paid -> New
   order. No decoration. Why: owner UX rule and fewer states to test.

10. **No Go `vendor/` collision.** The Dart/TS idea of `app/vendor/flocafe/` cannot live in a Go
    module: Go treats top-level `vendor/` as module vendoring and fails. The MVP has no vendored
    TS directory at all; FloCafe TS stays only in `app/scripts/` (excluded from `tsconfig.json`).
    Why: clean Go module and direction "do not copy FloCafe TS into the app".

11. **Printer is one Go seam.** `printTicket(path, bytes)` in `app/native.go` writes ESC/POS bytes
    to a file with `// TODO: printer.Send after merge`. Why: lead wires the printer module later;
    no transport is built here.

12. **Ticket code pages with `x/text` charmap.** FloCafe encodes text with the JS
    `@point-of-sale/codepage-encoder` package and checks representability against its own
    hard-coded `CODE_PAGE_CHARACTERS` strings (`shared/print/thermal-capabilities.ts`), where
    windows1252 omits 0xA0-0xBF (for example `½`). The MVP `app/receipt/codepage.go` encodes with
    `golang.org/x/text/encoding/charmap` (`CodePage437`, `CodePage850`, `CodePage858`,
    `Windows1252`), keeps FloCafe's page order and per-line `ESC t n` switches so goldens stay
    byte-equal, and maps unmappable runes to `?` like FloCafe. Why: table-driven encoding from a
    maintained Go package.

13. **Ticket preview PNG.** `ticketPreview(billID)` in `app/preview.go` rebuilds a paid bill's
    ESC/POS bytes and renders them to PNG with `github.com/adcondev/poster`
    `pkg/emulator.RenderBytesToPNG`, saved next to the ticket files and returned as a path. The
    preview decodes code page text bytes to UTF-8 first because poster ignores `ESC t`; the
    printer still receives the original bytes. Why: a visual check of a bill without a printer
    (`docs/img/ticket-preview.png`).

14. **PIN check in Go, same hash format.** FloCafe checks `users.pin_hash` with `bcryptjs`
    in `main/db.ts` (`verifyPin`) through an HTTP login route with rate-limit and JWT
    bookkeeping. The MVP ports the check to `app/auth/auth.go` with
    `golang.org/x/crypto/bcrypt`, reads active users with a PIN in FloCafe's role order,
    and keeps the signed-in user in the app session. A PIN set in FloCafe works in the MVP
    (test hash made by `app/scripts/pin-hash-from-flocafe.ts`). Why: no server or token in
    the desktop app, and one hash format stays compatible with FloCafe.

15. **Mac-style shell and one route table.** FloCafe uses Next.js routes with a web layout.
    The MVP uses `SidebarShell` and `Sidebar` from `nsgo/ui` with POS, Orders, Products,
    Dashboard and Settings; unbuilt screens show a placeholder. `app/App.tsx` holds the shell
    and one `routes` table, one screen per file in `app/screens/`. Why: several workers add
    screens without editing the same files.

16. **Logic split by domain.** One `native.go` held all Go code. The MVP has `app/store`,
    `app/pos` and `app/auth`, each with its own `register.go` on its own TSX module
    (`app/store`, `app/pos`, `app/auth`). No Go file is over 400 lines. Why: DB access stays
    in one package for the v160 schema change, and each domain has one owner.

17. **Settings in one Go package with an app-walk proof.** FloCafe spreads settings
    across `main/routes/settings.ts` (2,944 lines), `main/routes/printers.ts` and
    `main/routes/tax-packs.ts`. The MVP puts business, tax and printer settings in
    `app/settings/settings.go` (one file for the SQL) and exposes them through one
    `register.go`; `screens/Settings.tsx` is one Mac-style screen with Business, Tax
    and Receipt printer sections and rare options under Advanced. Why: one owner for
    the schema strings and one screen to test.

18. **Tax rate stored where FloCafe reads it.** FloCafe has no scalar tax-rate
    setting; rates live in the active country pack. The MVP edits the active
    `country_pack_versions.pack_json` and keeps `tax_categories`/`tax_rules` rows in
    step, and derives tax mode from `taxes_enabled` plus `inclusivePricingDefault`.
    Why: a rate saved in the MVP changes FloCafe's own tax calculation on the same DB
    (proved by `app/scripts/settings-roundtrip.sh`).

19. **Printer profile and code page in one place.** FloCafe chooses the code page
    from the printer profile (`main/printers/profiles.ts` and
    `shared/print/thermal-capabilities.ts`). The MVP stores the same `profile_id` in
    the default `printers` row and derives the preferred code page in
    `app/settings/profiles.go`; the POS ticket path uses the saved target, paper
    width columns and code page, and `FLO_PRINTER` remains only a test override. Why:
    both apps send the same bytes for the same DB. The Settings ticket preview renders
    the saved settings through `poster` as a data URL (`app/receipt/preview.go`).
20. **Split checks as one Go package over app/money.** FloCafe's split-check route mixes HTTP, audit,
    telemetry and four helpers across `main/routes/bills.ts` and `main/services/bill-item-projection.ts`.
    The MVP puts largest-remainder and equal-share allocation in `app/money/allocate.go` (with the
    existing money math), the pure split math in `app/split/split.go`, and all SQL in one file
    `app/split/sql.go` with `ColumnSet` so one write works on v80 (no `charges_breakdown` column) and
    v161. Saving writes FloCafe's exact rows: bills with `split_group_id`/`split_label`, `bill_items`
    rows, and payment rows in `bills.payment_details` (`cash_session_id`, `requested_amount`,
    `amount_omitted`, `tendered_amount`, `change_amount`). Why: same money results to the cent on
    equal 2/3/7 ways, by item, by amount, tax, discount, service charge and zero-decimal currency,
    against FloCafe's own routes as the golden oracle (`app/testdata/golden-split.json`).

21. **Equal split first, rare modes under More, one ticket per part.** `screens/Split.tsx` defaults
    to equal cash parts on the remaining balance, puts by-item checks and custom amounts under
    "More", and sends each paid part through the existing `receipt.Build` and `PrintTicket` path so
    every part writes its own ticket file. Why: fewer choices on the default path and no second
    receipt code path.
22. **Catalog and custom payment methods as small Go packages.** FloCafe spreads category,
    product, variant and payment-method writes across `main/routes/categories.ts`,
    `main/routes/products.ts`, `main/services/category-writes.ts` and
    `main/routes/payment-methods.ts`. The MVP has `app/catalog` (categories, products,
    variants) and `app/payments` (custom methods), each with one `register.go` and all SQL
    in one file (`app/catalog/sql.go`, `app/payments/sql.go`). Validation sits at the Go
    boundary: required names, non-negative prices with currency decimals, tax categories
    from the active country pack, duplicate name rejection and FloCafe's reserved payment
    names. Categories and products soft-delete with `deleted_at`; a payment method with
    recorded bills cannot be deleted and must be hidden. On a v80 DB the catalog package
    applies FloCafe's `product_variants` DDL before writing a variant. Why: both apps read
    and write the same rows, proved by `app/scripts/catalog-roundtrip.sh` through FloCafe's
    own routes on a v80→v161 migrated copy. Unlike FloCafe, the MVP also rejects duplicate
    product names and prices with more currency decimals than the store uses.
23. **Products screen and payment methods in Settings.** `screens/Products.tsx` keeps the
    category list on the left, products on the right, and edits there in a sheet with
    common fields first (name, price, category, description, availability) and rare options
    under Advanced (SKU, tax category override, tax behavior, variants). Custom payment
    methods are their own section in `screens/Settings.tsx` (`screens/PaymentMethodsSection.tsx`).
    The POS and Split payment steps list Cash, Card and enabled custom methods. Why: the
    Mac-style default path stays short, rare fields stay reachable, and a new product or
    payment method is usable on the next POS order without restart (`docs/img/mvp-products.png`,
    `docs/img/mvp-payment-methods.png`, `docs/img/mvp-payment-step.png`).
24. **Orders history in one Go package with keyset paging.** FloCafe's orders list lives in
    `main/routes/orders.ts` (hydrating each order with items, bills, loyalty, WhatsApp and refund
    eligibility) and the screen fetches pages by order id (`nextCursor` = last id, plus a
    `before_id` lookup). The MVP `app/orders` lists order rows with date, status and table filters,
    orders by `(created_at, id)` and carries `(created_at, id)` in the cursor, so page 2 needs no
    extra lookup and no rows are skipped on equal timestamps. Detail loads one order, its items and
    its first bill; reprint rebuilds bytes with the shared `pos.TicketBytes` (`receipt.Build`) and
    sends them through `pos.PrintTicket`. Why: same totals, less query work on a 1-year DB, one
    receipt path.
25. **Dashboard numbers from one Go call.** FloCafe's dashboard calls several Next.js routes
    (`/reports/summary`, `/financial-summary`, `/tax-components`, `/topProducts`, `/sales`,
    `/insights`) and buckets hours in the front end with `Intl`. The MVP `app/dashboard` returns
    orders, gross/refunded/net, average ticket, tax, discounts, payments by method, top 5 products
    and 24 hourly sales buckets from one registered function (`getDashboard`), with SQL matching
    FloCafe's own routes (`payment_method_breakdown`, top products, daily-sales summary discounts)
    and tenant-timezone day bounds in Go. Date presets (`today`, `7d`, `30d`) live in Go so the
    TSX screen does no date math. Why: one call per screen, numbers match FloCafe, and the UI stays
    presentation only.

26. **Sidebar collapses to an icon rail, with 44 pt rows.** FloCafe collapses its
    sidebar to an icon rail (`frontend/src/components/layout/Sidebar.tsx:301`
    `<Sidebar collapsible="icon">`, `SIDEBAR_WIDTH_ICON` = 3rem in
    `frontend/src/components/ui/sidebar.tsx:30`, one tooltip per item, width in
    `localStorage` `flo_sidebar_width`). NSGo has no icon-rail mode, so the MVP
    keeps `SidebarShell` open (`open={true}`) and switches its `width` getter
    between the rail (64 pt) and the full sidebar (240 pt, drag 200 to 320), with
    `minWidth={64}` so the shell accepts the rail width. `Sidebar` is replaced by
    the app's own nav list in both states: 44 pt icon-and-text rows in the full
    sidebar, and 44x44 `IconButton`s in the rail whose `accessibilityLabel` is
    also their tooltip. `sidebar` and `nav-<id>` keep their testIDs in both
    states; the rail footer is a 44 pt Sign out `IconButton` (`testID="sign-out"`),
    the full footer keeps the user name and Sign out. The default is unchanged:
    full at 1200 pt wide or more, rail below it, the user's choice kept for the
    session. Why: the collapse now narrows the sidebar as FloCafe's does, and the
    rows meet the 44 pt touch target (`docs/img/mvp-pos.png` full,
    `docs/img/mvp-pos-sidebar-hidden.png` rail).

27. **Kitchen order tickets in one Go renderer, byte-equal to FloCafe.**
    FloCafe builds KOTs in `shared/print/document.ts` (`buildKotDocument`) and
    `main/printers/document-kot.ts` (`renderKotDocumentToLines`) and routes the
    bytes through `main/routes/printers.ts` `/print-kot`, with single-use
    `printers` rows and `kitchen_stations` for routing. The MVP ports the
    document and line layout into `app/receipt/kot.go` on the same ESC/POS
    builder as receipts, with FloCafe-rendered goldens for new orders, added
    items (served lines skipped), notes, accented cp858 and narrow 32 columns.
    The POS `Send to kitchen` action creates an open order, then appends new
    items and prints only the new item rows on later sends
    (`app/pos/kot.go`, like FloCafe's `added_items` KOT path); checkout also
    auto-prints when `auto_print_kot` is on. Settings keeps FloCafe's keys
    (`kds_enabled`, `kot_printing_enabled`, `auto_print_kot`) and the default
    `printers` row, checked by the settings round-trip through FloCafe's own
    `/api/settings/printing`. The Kitchen section renders a poster preview
    through `app/receipt/preview.go` (`kotPreview`). Why: one Go path for
    paper bytes and a small, testable kitchen settings screen. Not built:
    `kitchen_stations` routing (one default printer) and a copies setting
    (FloCafe has no copies key).

**NSGo findings from the sidebar rail (not changed: NSGo is another repo):**

- `ui.Sidebar` rows are a fixed 32 pt (`nsgo/ui/sidebar.go`: `const height
  core.Points = 32`), with no row-height option. This is why the MVP uses its own
  list for both states; the same list keeps one look for the full sidebar and the
  rail.
- `SidebarShell` has no icon-rail mode: `open=false` hides the whole pane, and its
  width is clamped between `MinWidth` (160 pt when 0) and `MaxWidth`, so a rail
  needs `minWidth` at or below the rail width.
- Plain props of `SidebarShell` (`fixed`, `minWidth`, `maxWidth`, `defaultWidth`)
  are read when the component is made, so changing one makes the shell again and
  remounts its content. A first version passed `fixed={!open}` and toggling lost
  an open POS order. Only getter props (`width func() core.Points`) and the event
  props are followed in place. Because `Fixed` has no getter, the rail keeps the
  shell's resize handle (`resizeAccessibilityLabel="Resize sidebar"`) and its drag
  does nothing while collapsed; the full sidebar clamps the drag to 200 pt itself.
- A signal read directly in a `sidebar` or `sidebarFooter` slot expression also
  remade the shell and remounted the screen. Wrapping the switch in `<If
  when={sidebarOpen()}>` keeps that read in the `If`'s own region, and the order
  survives a collapse and an expand (checked in the running app and in
  `app/app.test.tsx`).
28. **Staff as one Go package with the same rules as FloCafe.** FloCafe's staff routes
    (`main/routes/staff.ts`, 743 lines) mix HTTP, permission overrides, cloud sync and audit
    around `users`. The MVP `app/staff` has one `register.go`, all SQL in `staff/sql.go`, and
    validation at the Go boundary: required name/email/password/role, valid email, password at
    least 4 characters, roles owner/manager/cashier/server/chef, PIN 4-6 digits hashed with
    bcrypt cost 10 (same format as FloCafe), duplicate email rejection, last active owner
    protection, deactivate/reactivate instead of delete. A PIN set in the MVP signs in through
    FloCafe's own `/api/auth/pin-login` (`app/scripts/staff-customers-roundtrip.sh`). Unlike
    FloCafe, the auth lockout and audit rows live in `app/auth` for the desktop app with no
    HTTP server. Why: both apps read and write the same `users` rows and hash format.
29. **Customers with fast list search, order history and loyalty balance in one package.**
    FloCafe's customer list (`main/services/customer-list.ts`) aggregates all orders and loyalty
    before filtering. The MVP `app/customers` first limits the matching customers by name/email
    or phone digits, then aggregates orders and loyalty only for those ids, returning visits,
    total spent, wallet balance and last visit; detail also returns recent orders (10) and
    loyalty rows (50). Create and edit match FloCafe's boundaries: required name, E.164 phone
    normalization with the store country, duplicate phone rejection, reactivation of an
    inactive customer with the same phone, and address length from
    `max_customer_address_length` (default 300). Rare fields (address, notes) sit under
    Advanced in `screens/Customers.tsx`; `screens/Staff.tsx` keeps name, email and PIN first,
    with role, new password and deactivate/reactivate in the sheet. The Staff route is visible
    only to owner and manager, as FloCafe's `staff.view` default. Customer search on the
    1-year DB copy (800 customers, 54,857 orders) runs in 6.8 ms for "Smith" and 21.5 ms for
    the default list, under 100 ms. Why: one screen call per search, fast on a full-year DB,
    and every value matches FloCafe's own routes (`app/scripts/staff-customers-roundtrip.sh`).
30. **Inventory and expenses as two small Go packages, same FloCafe rows.** FloCafe spreads inventory across
    `main/routes/inventory.ts`, `inventory-csv.ts`, `supplies.ts`, `recipes.ts` and `main/services/inventory.ts`,
    `supplies.ts`, `inventory-csv.ts`, `recipes.ts`; expenses live in `main/routes/expenses.ts` and
    `main/services/expenses.ts` (1,410 lines with idempotency receipts, audit, drawer payments). The MVP has
    `app/inventory` (supplies, movements, supplies CSV export/two-step import with review token, and
    `ResolveSale`/`ApplySaleDeduction` called inside `pos.CreateOrder`) and `app/expenses` (categories, immutable
    expenses with replace/void, keyset list filters, summary totals), each with `register.go` and all SQL in
    `sql.go`. Both apply FloCafe's table DDL when a v80 DB has none and validate at the Go boundary like FloCafe
    (required names, units and conversions, reason required for adjustment/waste, weighted unit cost on receive,
    positive integer minor units, store currency, active category, no future date, void/replace blocked when
    payments exist). Why: both apps read and write the same rows, proved both ways by
    `app/scripts/inventory-expenses-roundtrip.sh` through FloCafe's own routes on a migrated copy, plus the
    expense summary totals on a 1-year copy, and a sale through `app/pos` moves tracked product stock exactly
    like FloCafe's own `POST /api/orders` (delta -2, sale movement, stock_after matched).
31. **Inventory and Expenses screens with Mac-style defaults.** `screens/Inventory.tsx` lists supplies with stock
    and low-stock marker, recent movements, add/edit sheet with opening stock only on create, stock movement
    sheet, Archive, and CSV export/template/preview/import under Advanced. `screens/Expenses.tsx` defaults to the
    current month (`monthStart`..`businessDate` from Go, avoiding TSX date math), offers This month / 7 days /
    Today presets plus From/To inputs, category and status filters, incurred/expenses/due cards, add/edit sheet
    (edit = replace with required reason, Void with required reason) and a categories sheet. Why: short default
    path, rare options under Advanced, and every value comes from one Go call per action. Screenshots
    `docs/img/mvp-inventory.png` and `docs/img/mvp-expenses.png` at 1366x768.
32. **Role permission defaults disagree between FloCafe files.** `shared/permissions.ts` ships
    `orders.item.void` and `orders.discount.apply` as `SALES` and `OWNER_MANAGER_CASHIER`, while
    `shared/role-permissions.ts` capabilities `orderItemVoid`, `orderCustomerDiscounts` and
    `billDiscounts` list `ownerManager`. FloCafe's routes read the permission defaults (via
    `requirePermission` and `hasPermission`), but the settings permission matrix reads the
    capabilities. The MVP `app/perm` mirrors the route defaults (the runtime gate) and `App.tsx`
    maps screens to the same role groups; Settings is owner/manager because its only write is
    `settings.manage`. Why: a role check must match the route FloCafe actually runs, not a
    display table.
33. **Order discount leaves item rows at their pre-discount tax.** FloCafe's
    `resolveOrderLevelDiscountAmount` plus `recomputeOrderTotals` scale the order/bill tax and
    total, but the golden case `order-pct-10-us` shows the two `order_items` rows still store
    tax 27.00 and 4.50 while the order stores 28.35. Item discounts do rewrite that item's
    subtotal, tax and total. The MVP reproduces the same rows so FloCafe's own routes read equal
    values (`app/testdata/golden-actions.json`, 8 cases, 6+ discount/void). Why: matching the
    golden oracle today; item-level tax reports in FloCafe can disagree with the order tax.
34. **Refund item allocation is simplified in the MVP.** FloCafe's
    `computeBillItemRefundAllocations` (main/services/refund.ts) allocates the bill total over
    billed items with `allocateMinorUnits`, excluding standard/applied charges and their
    exclusive tax from snapshots and scaling split `bill_items` quantities. The MVP
    `itemRefundAllocation` uses each active item's stored `total` as the weight and the bill
    total as the pool, handles split `bill_items` quantity ratios, and does not parse
    `charges_breakdown` or tax snapshots for charge exclusion. Normal item refunds match
    (`app/scripts/pos-actions-roundtrip.sh` refunds a served item through FloCafe's
    `/api/refunds`); a bill with configured service/packaging charges needs the full snapshot
    parsing before item refunds are exact. Why: no charges in the MVP order flow yet.
35. **A freshly paid MVP bill cannot be item-refunded until its item moves forward.** FloCafe
    only refunds an item in `preparing`, `ready`, `served` or `completed`; its payment route
    advances items. The MVP `payBill` leaves items `pending` (the round-trip script sets the
    item to `served`), so the full-amount cash-back refund works at once while a per-item refund
    returns "Item is not eligible for refund" on a pending line. Why: the MVP POS has no kitchen
    status flow.
36. **Cash sessions omit stale auto-close and audit rows.** `POST /api/cash-sessions/open` in
    FloCafe auto-closes an open session older than `stale_session_days` when the store had no
    activity, and both open and close write `audit_log` rows and Z-report extras
    (`computeCashReportExtras`). The MVP creates the v80-missing `cash_sessions`,
    `cash_closures` and `cash_drawer_movements` tables, mirrors the opening float as the day's
    `opening_float` movement, computes the same expected cash (cash sales − cash refunds +
    pay-ins − pay-outs − safe drops, ownership by `cash_session_id` with legacy timestamp
    fallback) and stores a `scope='session'` closure with a Z number; it does not auto-close
    stale shifts or fill staff/tax extras. `payBill` attaches the open shift id, but without an
    actor it uses the single open session; with `one_shift_per_staff` and several concurrent
    shifts the line could attach to another cashier's session. Why: one store shift per drawer
    is the default and the golden 1-year check covers 3 sessions.
37. **v80 refunds table lacks `cash_session_id`.** The dev DB copy (`PRAGMA user_version = 80`)
    predates FloCafe migration 91, which added `refunds.cash_session_id`; `app/refunds` adds the
    column when missing, so FloCafe's migrated reader sees the same value as the MVP session
    id. Why: the MVP must open existing `flo.db` files without a FloCafe migration step.

