# End-to-end audit: the MVP against FloCafe (golden oracle)

Date: 2026-12-18. MVP `mvp-analysis` at `ad07bea` (nsgo v0.7.0, nsgo-tsx v0.2.0). FloCafe `FLOCAFE_DIR` (upstream `35453793`).
Method: 4 audit workers on fresh DB copies (FloCafe demo v80, the v161 fixture). FloCafe ran hidden in Electron and through its own HTTP routes. The MVP ran as the native app (`nsgo mcp`), the TSX harness and its Go functions. No app code changed in the audit.
Details per area: `docs/e2e/day-diff.md`, `daily.md`, `backoffice.md`, `lan-robust.md`. Screenshots: `/tmp/evidence/e2e-*/` (gallery on port 9876).

## Status after the v162 wave (2026-12-18, `mvp-analysis` `c701c29`)

- **All 10 high items are fixed.** Each fix has a test that failed before it. Merges: W-B money `59fb67d` (items 1 to 5), W-C access `5ff82e5` (items 6 to 10).
- **Fixed in the medium list:** receipts (`Rs` and the whole FloCafe currency list, order banner, customer, date, line order, no zero-change lines, tax lines merged by title and rate), the bill now made only at bill generate, the nested tax breakdown, the void `variant_selection`, Settings view for all staff, and the Pay button that was cut off.
- **Schema:** the MVP targets v162 only. The test DB is FloCafe's demo DB, upgraded by FloCafe's own code. Any other version is refused at start, before a write.
- **`app/scripts/day-diff.sh` finds 0 differences** with FloCafe for a whole business day, receipt bytes included. It is now part of the merge check.
- **Still open:** the Missing list below, the 4 settings that save but do nothing (not checked again), the card terminal number, the per-IP lockout, and the stale bench probe.

The rest of this file is the audit as it was found.

## Answer first

- **Does it work end to end? Partly.** A whole business day runs from start to end in the MVP: open the shift, sell (dine-in, takeaway, sizes, add-ons, discounts, tax, service charge), send to the kitchen, run the kitchen and waiter apps over the LAN, pay (cash, card, custom, split, loyalty wallet), refund, close the shift. Nothing crashes, and `kill -9` mid-sale leaves the DB whole.
- **But the money does not match FloCafe in 4 places**, so it is not ready for a real store: split-check payments drop out of the shift close (expected cash ₹432 off), the shift close saves empty breakdowns, the cash drawer pay-in and pay-out do not exist, and a cancelled order loses its totals and reason.
- **Access control has 5 gaps** (high): the POS discount limit is not enforced, the role permission editor is missing, the hub accepts the wrong roles on waiter and kitchen devices, a manager sees the owner-only Dashboard, and a chef sees no stations on the kitchen board.
- **The "25% coverage" claim was too strong.** Every screen and tab with 25%+ use exists, but many are thin: 37 FloCafe items are missing (for example the X/Z report, cancel with reason, the postpaid Place Order, printer options, role permissions), and 4 settings save but change nothing.
- **What is good:** the core prices, tax, stock, loyalty, refunds, expenses, kitchen tickets and day report numbers match FloCafe; the LAN loop, revoke, restart and crash recovery work; taps are the same as FloCafe; memory is about half.

## Counts

| Area | Works | Wrong | Missing | Polish | Total |
|---|---:|---:|---:|---:|---:|
| Business-day diff (W1) | 13 | 17 | 1 | 0 | 31 |
| Daily screens walk (W2) | 17 | 6 | 15 | 6 | 45 (+1 not covered) |
| Back office and settings (W3) | 28 | 5 | 20 | 5 | 58 |
| LAN, roles, robustness (W4) | 16 | 8 | 1 | 3 | 28 |
| **All** | **74** | **36** | **37** | **14** | **162** |

High severity: 16 rows, 10 distinct problems (below). The lead checked 6 of them in the code (marked ✔).

## Wrong: must fix before a real store (high)

| # | Problem | Cause (MVP) | FloCafe (oracle) |
|---|---|---|---|
| 1 ✔ | Split-check payments have `cash_session_id: 0`, so the shift close drops 2 bills (₹504 gross); expected cash is ₹432 low and the variance is wrong | `app/split/split.go:181` | each payment carries the open session |
| 2 | Shift close saves `staff_sales_json`, `tax_components_json`, `cash_movements_json` as `[]` | `app/cashsessions/cashsessions.go:388` | stores staff sales, GST parts and drawer movements |
| 3 | No cash drawer pay-in, pay-out or safe drop (no screen, no Go function) | missing | `main/routes/cash-closures.ts:1198`, `CashDrawerMovementModal.tsx` |
| 4 | Cancelling an order zeroes subtotal, tax and total and writes reason "All items cancelled" | `app/pos/actions_recompute.go:53-88` | `main/routes/orders.ts:4183` keeps totals and the user's reason |
| 5 ✔ | POS checkout ignores the saved discount limit and approval: 25% went through with a 10% max (total ₹264); no reason field, no manager PIN | `app/pos/checkout.go` and `quote.go` never call `discountErrors` (only open-order actions do) | `main/routes/orders.ts:5053,5098` |
| 6 | Role permission editor missing; staff History, Reset PIN/password, Delete/Reactivate missing | missing | Staff page, role matrix |
| 7 ✔ | Chef gets `Insufficient permissions` on the kitchen board: no stations | `app/stations/guard.go:5` needs `kitchen.stations.manage` to list | chef can view stations |
| 8 | Hub signs in a cashier or chef on the waiter device, and a cashier or server on the kitchen device | hub login checks the PIN only | 403 for the wrong role |
| 9 | Manager sees the Dashboard | screen gate | `dashboard.view` is owner-only (`shared/permissions.ts:400`) |
| 10 | Native waiter login with 5 staff: the Sign in button falls off the 800 px window, no scroll | layout | n/a |

## Wrong: medium and low

- **Receipts** (W1 ✔): ₹ prints as `?` (FloCafe prints `Rs`, `shared/print/currency.ts:10`; MVP `app/receipt/codepage.go:173`); no customer name and phone even when the setting is on; no order number; US date format; zero-change cash lines; service charge before GST. The earlier receipt goldens did not cover INR with these settings.
- **Bills:** the MVP creates an unpaid bill for every open order (FloCafe only at bill generate, `main/routes/bills.ts:761`). This adds invoice numbers and moves the day's tax report by ₹6.
- **Tax breakdown shape:** flat list in the MVP, nested per item in FloCafe (`main/routes/orders.ts:2723-2754`). FloCafe's own screens may read the MVP rows wrong after the switch.
- **v80 databases:** FloCafe migrates v80 to v162 at start; the MVP does not. So on v80 the MVP writes no `charges_breakdown` and does not track add-on stock. The MVP must run FloCafe's migrations, or refuse an old DB.
- **Settings that save but do nothing:** orders layout, counters, scheduled orders, usage sharing.
- **Roles:** cashier, server and chef cannot open Settings (FloCafe shows the view to all staff). Lockout counts per user across all devices (FloCafe: per IP and user, other text).
- **Card payment** has no terminal transaction number field.
- **Void row** misses `variant_selection` (`app/pos/actions_items.go:262`).
- **Bench harness** (`bench/mvp/probe.py`) is stale: the app now opens on Login.

## Missing (FloCafe has it, the MVP does not)

- **POS:** order notes; discount reason, quick chips and manager PIN; create a customer from the POS; postpaid "Place order" (pending order, table stays occupied); receipt print, preview and WhatsApp share on the paid screen.
- **Orders:** status tabs (Active, Unpaid, Completed, Held, Cancelled), type and table filters, manage invoices; cancel with reason; void with confirm and a voided-items section; print history.
- **Cash and reports:** X report, Z report, close day, movement history; the dashboard has 3 KPIs where FloCafe has 15+ cards, a date/month/range picker, shifts and exports.
- **Tables:** reserve with customer and phone; floor plan editor.
- **Customers:** birthday, nickname, dietary note, marketing consent, last visit, sorting, CSV import, ledger.
- **Products and inventory:** image, barcode, cost price, cashback, tags, search, archived, CSV, print menu, add-on groups page; inventory recipes and movements tabs.
- **Settings:** store country, time zone, business day start, billing type, logo; most printer options (auto-print, cash drawer pulse, Unicode, trim decimals, languages, bill content) and printer discovery; accent colour; drive-through; offline mode; payment rules (card number required, open shift required, one shift per staff); "Require kitchen delivery before billing" UI (Go reads it); KDS pairing QR and customer display.

## Polish

- The paid screen shows a raw ticket file path (`/tmp/.../INV-....bin`) instead of a print button.
- The POS Pay button is cut off at 1280x800 once the cart has an item.
- The void button removes at once, with no confirm.
- Smaller items per area in `docs/e2e/*.md`.

## Good (matches FloCafe or better)

- **Money core** (business-day diff, v80 and v161): orders, items with sizes and add-ons, bill totals and payment details, refunds (partial cash with approver, to wallet), loyalty earn and redeem, expenses, product, size and supply stock, table status, kitchen ticket bytes, day report (paid orders, bill count, gross, refunds, net, discounts, payments, top products).
- **LAN:** waiter PIN login, order with size, add-on and note, kitchen by station, live Ready over SSE, POS pay, table frees; 10 orders median 138 ms; two kitchens moving one item get FloCafe's refusal text; revoke survives restarts; a hub restart keeps devices signed in.
- **Robustness:** `kill -9` right after a send and right after a payment: `integrity_check ok`, no foreign key errors, the right state after restart.
- **Back office:** tax panel, test print, theme, custom payment methods, add product, supply and expense, order prefix, QR menu download.
- **Taps:** the 6 daily flows take the same taps as FloCafe (`docs/flow-compare.md`).
- **Better than FloCafe:** one binary is POS, waiter, kitchen and hub; device list with revoke; 1 process; PSS 236 MB at ready today against 487 MB for Electron (different probe, busy machine: re-bench before quoting).

## Not tested

- Windows, macOS, real printers, touch screens, two real devices, a real store DB, a real WhatsApp link, any cloud call.
- Tablet (820x1180) and phone (390x844) layouts, dark mode screenshots.
- Screen timings on the 1-year DB; bad inputs on FloCafe forms.
- The PC rebooted at about 09:53 (memory): part of W2 and W4 evidence was lost; W2 checked postpaid, split and card completion from the source and the TSX tests only.

## Re-run

`sh app/scripts/day-diff.sh app/testdata/fixtures/flo-v161.db` (and `app/testdata/flo.db`): exits 1 with a diff table while a difference is left. It is not in the merge check yet, because it fails today by design; add it there once the 10 high items are fixed.
