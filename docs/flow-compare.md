# MVP flows vs FloCafe (1366x768, same DB data)

Measured 2026-12-16/17 on fresh copies of `FloCafe's flo.db` (one copy for FloCafe,
one for the MVP, same 8 products, Table 1, `billing_type=prepaid`, Demo Owner PIN 1234).
FloCafe: Electron 45 (hidden on Xvfb `:97`, 1366x768, Playwright over CDP, window resized
with Xlib). MVP: `go tool nsgo mcp` dev build (hidden on Xvfb `:106`, 1366x768, window resized
with Xlib, `GDK_SCALE` unset). One app ran at a time, each under
`systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0`.

Flows picked from `docs/usage.md`: section 1 (`/pos/` 92.0%, `/orders/` 79.9%) and section 2
(the daily POS tasks). `split_checks created` is 3.0% of installs, so split is left out of the
top 6; it is flow 7 in the backlog.

Counting: "Taps" counts one press on a touch target, including the screen navigation tap from
the signed-in POS (`Orders` sidebar entry, `Cash` sidebar entry). "Typed" counts filled text
fields, not characters. "Before" is the MVP before this change, "After" is the MVP now.
The walk scripts drove the sidebar navigation with a direct screen load where noted: the
navigation tap is added by hand in the table below and is 1 tap in both apps.

## 1. Sell and pay cash (`/pos/`)

FloCafe steps: table picker (2 taps: table button, table) -> product (1) -> Place order (1)
-> Cash tender (1, auto-fills the exact total) -> Confirm Payment (1) -> Done (1).
The checkout modal has quick amounts (Exact due, 350, 400, 500) and a touch number pad
with `00`, backspace, Clear and Exact due.

| | FloCafe | MVP before | MVP after |
|---|---:|---:|---:|
| Taps | 7 | 6 + category | 5 |
| Typed fields | 0 | 1 (cash received) | 0 |
| Screens/dialogs | POS, table modal, checkout modal, recorded | Tables, POS, payment, done | Tables, POS, payment, done |
| Screenshot | `img/flow-01-cash-flocafe.png` | - | `img/flow-01-cash-mvp.png` |
| What differs | exact cash auto-fill, quick chips, number pad | no keypad, cash amount starts empty, must type | exact amount prefilled, quick chips (Exact, next 50/100/500), number pad, `All` category |

After: cash screen opens with the exact amount (`320`) already in the field and the keypad
beside it; the main button shows the amount (`Complete payment · ₹320.00`), and tapping it pays
with zero typing. Typing a custom amount works (input or pad), `Change` updates live. The
keypad follows FloCafe's checkout: 64x64 keys in a 320 pt right column, a tall `Exact` key
with the amount below it, and centered quick chips (the exact chip shows the amount and an
`Exact` caption). Checked at 1366x768 and 1024x768; the cash close screen was also checked at
1024x768.

## 2. Sell and pay card (`/pos/`)

FloCafe steps: table picker (2) -> product (1) -> Place order (1) -> Card tender (1,
auto-fills the amount) -> Confirm Payment (1) -> Done (1).

| | FloCafe | MVP before | MVP after |
|---|---:|---:|---:|
| Taps | 7 | 7 (extra category tap to reach Cola) | 6 |
| Typed fields | 0 | 0 | 0 |
| Screens/dialogs | POS, table modal, checkout modal, recorded | Tables, POS, payment, done | Tables, POS, payment, done |
| Screenshot | `img/flow-02-card-flocafe.png` | - | `img/flow-02-card-mvp.png` |
| What differs | card row next to cash, all products visible | menu starts on the first category only, so other categories need a tap | `All` category is the default and product search filters across categories |

## 3. Find a past order (`/orders/`)

FloCafe steps: sidebar `Orders` (1) -> search box or order row (1) -> detail appears beside the
list. Search matches order number, customer name and phone.

| | FloCafe | MVP before | MVP after |
|---|---:|---:|---:|
| Taps | 2 | 2 | 2 (+ search typing when used) |
| Typed fields | 0 (or 1 to search) | 0 | 0 (or 1 to search) |
| Screens/dialogs | Orders master-detail | Orders list, detail (Back to list) | Orders list, detail (Back to list) |
| Screenshot | `img/flow-03-order-flocafe.png` | - | `img/flow-03-order-mvp.png` |
| What differs | inline master-detail list and search | no search; one screen at a time | `searchOrders` Go function (order number, customer name, phone, digits) and a search field |

## 4. Send to kitchen

FloCafe has no separate send button in the POS. The order goes to the kitchen when the sale
is placed: in prepaid mode the KOT prints after payment (in postpaid mode on Place order).
Steps: table picker (2) -> product (1) -> Place order (1) -> (pay steps) - KOT printed
automatically. Screenshot of the cart before Place order: `img/flow-04-kitchen-flocafe.png`.

| | FloCafe | MVP before | MVP after |
|---|---:|---:|---:|
| Taps to KOT | 0 extra (part of place/pay) | 1 (`Send to kitchen`) | 1 (`Send to kitchen`) |
| Dead end? | no | **yes**: the open order had no payment path | no |
| Screenshot | `img/flow-04-kitchen-flocafe.png` | - | `img/flow-04-kitchen-mvp.png` |
| What differs | KOT at place/pay | after KOT the cart cleared and no button paid the open order | `Pay open order ORD-… · ₹…` button on POS pays the open bill (adds new cart items to the order first); Orders detail also has `Take payment` |

## 5. Refund a paid bill (`/orders/`)

FloCafe steps: sidebar `Orders` (1) -> order row (1) -> `Refund` (1) opens the refund modal
(amount prefilled, method select, reason, manager PIN) -> `Issue refund` (1).

| | FloCafe | MVP before | MVP after |
|---|---:|---:|---:|
| Taps | 4 | 3 (+ Back) | 3 (+ Back) |
| Typed fields | 2 (reason, PIN) | 2 (reason, PIN) | 2 (reason, PIN) |
| Screens/dialogs | Orders, order detail, refund modal | Orders, order detail with inline refund panel | same |
| Screenshot | `img/flow-05-refund-flocafe.png` | - | `img/flow-05-refund-mvp.png` |
| What differs | refund is a modal | refund panel sits below the fold in the detail scroll | unchanged; the MVP shot shows the detail top (the panel is below it) |

Money protection kept: both ask for the manager PIN and a reason. The refund amount is
prefilled with the refundable balance in both.

## 6. Open and close the cash shift (`Cash` / status bar)

FloCafe steps open: `Open shift` in the status bar (1) -> opening float (typed) -> `Open shift`
in the modal (1). Close: shift button in the POS top bar (1) -> counted cash (typed; the field
starts empty) -> `Close shift` (1).

| | FloCafe | MVP before | MVP after |
|---|---:|---:|---:|
| Open taps | 2 | 2 (`Cash` nav, `Open shift`) | 2 |
| Open typed | 1 (float) | 1 (float) | 1 (float) |
| Close taps | 2 | 1 (`Close shift` after nav) | 2 |
| Close typed | 1 (counted cash) | 0 (prefilled with expected) | 1 (counted cash; field starts empty) |
| Screens/dialogs | POS, shift modals | Cash screen | Cash screen |
| Screenshot | `img/flow-06-shift-flocafe.png` | - | `img/flow-06-shift-mvp.png` |
| What differs | counted cash must be typed | counted cash was prefilled with the expected amount (skips the money check) | counted cash starts empty, expected shown in the placeholder; closing with an empty field shows the error banner |

## Error display (shared pattern)

All screens now show Go errors through one component, `app/ui/ErrorBanner.tsx`
(`ErrorBanner` and `errorText`): red banner with `role="alert"`, the Go refusal message text,
and no raw code (a bare machine code such as `event_not_allowed` shows a plain sentence).
Screens: Pos, Orders, Split, Cash, Settings, Products, Staff, Customers, Inventory,
Expenses, Dashboard, Login, PaymentMethodsSection. Pos `Short cash` shows the Go message
"cash tendered … is less than total …" in the banner instead of a code.

## Not measured / limits

- The FloCafe walk used direct page loads for `/orders/` and `/pos/` when resetting between
  flows; the sidebar tap is counted by hand (1 tap, same in both apps).
- FloCafe's Getting Started tour and "What's new" modal were dismissed before the flows.
- FloCafe printed no KOT because the copy has no printer (`No Printer`); the KOT path in
  FloCafe was read in its code (`printKotIfEnabled` after place/pay), not observed on paper.
- Split check (flow 7) was not re-walked after these changes; only the category default and
  payment layout it shares with POS changed.
