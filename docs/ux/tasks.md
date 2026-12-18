# Top tasks (cashier and owner) and the KLM gate

Slice A1 of `docs/spec/ux-polish.md`. This file picks the top 5 cashier tasks and the
top owner task from `docs/usage.md`, lists the exact operator sequence for FloCafe and
the MVP per task, and gives the predicted time that `scripts/klm.py` computes from the
fenced block at the end.

Source commits:
- FloCafe: `~/Work/FloCafe` at `2504482a` (read only; line numbers below are at this commit).
- MVP: this branch; measured walks in `docs/flow-compare.md` (2026-12-16/17) and
  `docs/bench.md`; dashboard timings from `docs/REPORT.md:10`, `docs/mvp-hours.md:68-93`
  and `docs/night-plan.md:65`.
- Usage numbers: `docs/usage.md` (90 days, 1,031 active installs).

## 1. The tasks and the numbers that pick them

`docs/usage.md` ranks screens by active installs out of 1,031 and pageviews:

| Rank | Route | Installs | % active | Pageviews |
|---:|---|---:|---:|---:|
| 1 | `/auth/login/` | 993 | 96.3% | 14,224 |
| 2 | `/pos/` | 949 | 92.0% | 45,962 |
| 3 | `/settings/` | 873 | 84.7% | 27,314 |
| 4 | `/dashboard/` | 844 | 81.9% | 30,573 |
| 5 | `/products/` | 834 | 80.9% | 10,622 |
| 6 | `/orders/` | 824 | 79.9% | 35,969 |

Login and setup are one-time steps, not repeated operator sequences. `/pos/` and
`/orders/` carry the daily cashier work (45,962 and 35,969 pageviews); `/dashboard/`
carries the owner's daily numbers (30,573 pageviews). The 6 tasks below come from those
routes and the events that mark a completed sale (first_order_created 671 installs,
first_bill_paid 625 installs) and its failures (payment.create 17 installs,
payment.refund 9 installs, cash.session.open 7 installs).

| # | Task id | Task | Usage evidence (`docs/usage.md`) |
|---:|---|---|---|
| 1 | `sell-pay-cash` | Sell and pay cash | `/pos/` 949 installs (92.0%), 45,962 pageviews: the busiest route. `first_bill_paid` 625 installs. `payment.create` failed on 17 installs (459 events). Cash is the default tender in both apps. |
| 2 | `sell-pay-card` | Sell and pay card | Same `/pos/` route and payment screen as task 1; Card is the built-in tender next to Cash (`payment-methods.ts:3-6`, `PrepaidCheckoutModal.tsx:317`). Usage.md has no separate card event, so it shares task 1's route numbers. |
| 3 | `send-kitchen-pay` | Send to kitchen then pay | `kds` settings tab 708 installs (68.7%), `receipts-printers` 632 (61.3%): KOT is configured by most installs. `printer_failed` with `kind=kot`: 201 events on 17 installs plus 50 on 4 installs. `first_order_created` 671 installs. Flow 4 of `docs/flow-compare.md`. |
| 4 | `find-order-refund` | Find a past order and refund | `/orders/` 824 installs (79.9%), 35,969 pageviews (second busiest). `payment.refund` failed on 9 installs (28 events). `split_checks created` is 3.0%, so split is left out (flow 7 in `docs/flow-compare.md`). Flow 5 of `docs/flow-compare.md`. |
| 5 | `close-cash-shift` | Close the cash shift | Money-safety close of the day. `cash.session.open` failed on 7 installs (27 events), `cash.session.close` on 1 install (25 events); the `payments` tab is 540 installs (52.4%). Flow 6 of `docs/flow-compare.md`. |
| 6 | `check-today-sales` | Check today's sales (owner) | `/dashboard/` 844 installs (81.9%), 30,573 pageviews: more than task 5. Owner-only permission `dashboard.view` (`shared/permissions.ts:399-403`, cited in `docs/e2e/lan-robust.md:26`). |

Frequency caveat: `/settings/` (873 installs) ranks above `/orders/` by installs, and
`first_day_closed` is backfilled on only 2 installs. Tasks 1 to 4 are the busiest daily
cashier sequences; task 5 is kept because the brief names it, it is the money-safety
boundary of the day, and flow 6 measured it. Task 6 adds the owner task the brief names:
`/dashboard/` is 844 installs (81.9%) and 30,573 pageviews.

## 2. Operators, values and M placement rules

Values (from `docs/spec/ux-polish.md` A1, touch input):

| Operator | Meaning | Value |
|---|---|---:|
| P | Point and tap one touch target | 1.1 s |
| K | One key or digit | 0.28 s |
| M | One mental step | 1.35 s |
| R(t) | Wait for the system, measured | t seconds |

Sources: Card, Moran and Newell (1983), *The Psychology of Human-Computer Interaction*,
as summarised in D. Kieras, "Using the Keystroke-Level Model to Estimate Execution
Times" (2001), https://web.eecs.umich.edu/~kieras/docs/GOMS/KLM.pdf. Kieras recommends
1.2 s for M; this gate uses the 1.35 s value fixed in the spec.

M placement rules used for both apps (same rules on both sides):

1. **Start of task / choosing a target.** One M before the first tap of the task and
   before a tap that selects one item among alternatives or opens another screen:
   table button, table, product, tender, sidebar entry, order row. (Kieras: "Initiating
   a task"; "Pointing to an object on the screen should be preceded by a mental
   operator to locate the object.")
2. **Typing a value.** One M before the first K of each typed value (a chunk). No M
   before the following Ks of the same value. (Kieras: "Retrieving a chunk from
   memory"; "Thinking of a task parameter".)
3. **Confirming money.** One M before the tap that commits money or closes the money
   day: Place Order (opens checkout), Confirm Payment, Complete payment, Pay open order,
   Issue refund, Close shift. (Brief rule "before confirming money"; Kieras: "Verifying
   that a specification or action is correct".)
4. **Fixed follow-through.** No M before the tap that only closes a finished screen when
   its target is fixed and already known: Done, New order. (Kieras: experienced users
   skip routine verification; continuous motor sequence.)
5. **System waits.** R(t) follows the tap that starts the wait, with the measured value
   from `docs/bench.md` (payment flow) or `docs/REPORT.md` and `docs/mvp-hours.md`
   (dashboard). No M is added around an R. When no wait was measured, no R is entered;
   that wait is listed as "not measured" in section 5.1.

## 3. Steps, sources and operators per task

Notation: `M` mental, `P` tap, `K` key, `R(t)` wait. In every task the cashier is already
signed in and stands at the POS (or the nav rail on the MVP).

### Task 1: `sell-pay-cash` (Sell and pay cash)

| Step | FloCafe | FloCafe source (`~/Work/FloCafe`) | Operators |
|---|---|---|---|
| 1 | Tap the table button to open the picker | `frontend/src/components/pos/PosTopbar.tsx:107-113` (button, `onClick={onShowTablePicker}` at `:110`); modal drawn in `frontend/src/app/(dashboard)/pos/page.tsx:4945-4953` | M P |
| 2 | Tap the table | `frontend/src/components/pos/TablePickerModal.tsx:96-100` (dialog), `:124-136` (table button, `:129`) | M P |
| 3 | Tap the product card | `frontend/src/components/pos/ProductGrid.tsx:570-582` (`data-testid="pos-product-card"` at `:572`) | M P |
| 4 | Tap Place Order (opens prepaid checkout; measured `docs/flow-compare.md:20-35`) | `frontend/src/components/pos/CartPanel.tsx:1287-1294` (also `:1329-1336`, `:1384-1391`, `:1404-1410` for the other layouts) | M P |
| 5 | Wait: checkout modal opens | `frontend/src/components/pos/PrepaidCheckoutModal.tsx:2184-2192` (`data-tour="pos-pay"` at `:2186`); 19 ms in `docs/bench.md:52` | R(0.019) |
| 6 | Tap Cash tender (amount auto-fills) | `frontend/src/components/pos/PrepaidCheckoutModal.tsx:1920-1935` (`title={label}` and `onClick={() => handleTenderButtonClick(idx)}` at `:1931`); handler `:578-606`; Cash and Card list `:317`, `:388` | M P |
| 7 | Wait: preview and exact amount fill | 311 ms in `docs/bench.md:53` | R(0.311) |
| 8 | Tap Confirm Payment | `frontend/src/components/pos/PrepaidCheckoutModal.tsx:932-938` (label `confirmPaymentAmount`), button `:2184-2192` | M P |
| 9 | Wait: payment recorded | 129 ms in `docs/bench.md:54` | R(0.129) |
| 10 | Tap Done | `frontend/src/components/pos/PrepaidCheckoutModal.tsx:1195-1202` (`tCommon('done')` at `:1201`) | P |

| Step | MVP | MVP source (this repo) | Operators |
|---|---|---|---|
| 1 | Tap the table on the Tables screen | `app/flows` walk: `app/flow-polish.test.tsx:10-11`; `app/screens/Pos.tsx:609-611`; table button `app/screens/PosTablePicker.tsx:28-30` | M P |
| 2 | Tap the product | `app/flow-polish.test.tsx:17`; `app/screens/Pos.tsx:700-708` (`testID={"product-" + p().id}` at `:703`) | M P |
| 3 | Tap Pay (payment screen opens; exact cash is prefilled) | `app/flow-polish.test.tsx:18-19`; `app/screens/Pos.tsx:820-829` (`testID="pay"` at `:822`); `goPay` sets the exact amount at `Pos.tsx:361-389` | M P |
| 4 | Wait: payment screen opens | 121.82 ms in `docs/bench.md:118` (dev build, includes about 100 ms automation settle; see section 5) | R(0.122) |
| 5 | Tap Complete payment | `app/flow-polish.test.tsx:30-31`; `app/screens/Pos.tsx:897-906` (`testID="complete-payment"` at `:899`) | M P |
| 6 | Wait: payment recorded | 140.13 ms in `docs/bench.md:120` | R(0.140) |
| 7 | Tap New order | `app/flow-polish.test.tsx:32`; `app/screens/PosPaid.tsx:37-44` (`testID="new-order"` at `:44`) | P |

Predicted: FloCafe 7 taps, 6 M, 0 K, R 0.459 s = **16.259 s**.
MVP 5 taps, 4 M, 0 K, R 0.262 s = **11.162 s**. MVP is better by 2 taps.

### Task 2: `sell-pay-card` (Sell and pay card)

| Step | FloCafe | Operators |
|---|---|---|
| 1-5 | Same as task 1 steps 1-5 (table button, table, product, Place Order, checkout wait 0.019 s) | M P, M P, M P, M P, R(0.019) |
| 6 | Tap Card tender | M P |
| 7 | Tap Confirm Payment | M P |
| 8 | Wait: payment recorded (129 ms, `docs/bench.md:54`) | R(0.129) |
| 9 | Tap Done | P |

FloCafe sources: same files as task 1; tender rows `PrepaidCheckoutModal.tsx:1920-1935`
(Cash and Card are the two `PAYMENT_METHODS`, `frontend/src/lib/payment-methods.ts:3-6`).
No extra typed field: flow 2 of `docs/flow-compare.md:43-54` measured 0 typed fields.
The Card preview wait was not measured separately in `docs/bench.md`, so step 6 has no R.

| Step | MVP | MVP source | Operators |
|---|---|---|---|
| 1-2 | Tap table, tap product | as task 1 | M P, M P |
| 3 | Tap Pay | `app/screens/Pos.tsx:822` | M P |
| 4 | Wait: payment screen opens (121.82 ms, `docs/bench.md:118`) | | R(0.122) |
| 5 | Tap Card method chip | `app/screens/Pos.tsx:847-856` (`testID={"method-" + m().key}` at `:851`; Card comes from `Pos.tsx:101-114`) | M P |
| 6 | Tap Complete payment | `app/screens/Pos.tsx:899` | M P |
| 7 | Wait: payment recorded (140.13 ms, `docs/bench.md:120`) | | R(0.140) |
| 8 | Tap New order | `app/screens/PosPaid.tsx:44` | P |

The card flow has a measured screenshot at `docs/img/flow-02-card-mvp.png` and the same
state machine as cash (`Pos.tsx:843-877`, `Pos.tsx:429-489`); no TSX test types a card
payment.

Predicted: FloCafe 7 taps, 6 M, R 0.148 s = **15.948 s**.
MVP 6 taps, 5 M, R 0.262 s = **13.612 s**. MVP is better by 1 tap.

### Task 3: `send-kitchen-pay` (Send to kitchen then pay)

FloCafe has no Send button; in prepaid mode the KOT prints automatically after payment
(`docs/flow-compare.md:69-81`; `frontend/src/app/(dashboard)/pos/page.tsx:1358-1375`
`printKotIfEnabled`, called on the paid path at `:3598-3599`). So the FloCafe list is the
same as task 1: 7 taps, no extra tap.

| Step | FloCafe | Operators |
|---|---|---|
| 1-5 | Same as task 1 steps 1-5 (table button, table, product, Place Order, checkout wait 0.019 s) | M P, M P, M P, M P, R(0.019) |
| 6 | Tap Cash tender | M P |
| 7 | Wait: preview fills (311 ms) | R(0.311) |
| 8 | Tap Confirm Payment | M P |
| 9 | Wait: payment recorded and KOT printed (129 ms; KOT is part of the same path at `pos/page.tsx:3598`) | R(0.129) |
| 10 | Tap Done | P |

| Step | MVP | MVP source | Operators |
|---|---|---|---|
| 1-2 | Tap table, tap product | `app/flow-polish.test.tsx:53-54` | M P, M P |
| 3 | Tap Send to kitchen | `app/flow-polish.test.tsx:55-56`; `app/screens/Pos.tsx:795-805` (`testID="send-kitchen"` at `:797`) | M P |
| 4 | Tap Pay open order (new primary button; closes the old dead end, `docs/flow-compare.md:69-81`) | `app/flow-polish.test.tsx:57-58`; `app/screens/Pos.tsx:807-818` (`testID="pay-open-order"` at `:810`) | M P |
| 5 | Wait: payment screen opens | 121.82 ms at `docs/bench.md:118`, same pay screen path as task 1 | R(0.122) |
| 6 | Tap Complete payment | `app/flow-polish.test.tsx:61`; `app/screens/Pos.tsx:899` | M P |
| 7 | Wait: payment recorded | 140.13 ms at `docs/bench.md:120` | R(0.140) |
| 8 | Tap New order | `app/flow-polish.test.tsx:65`; `app/screens/PosPaid.tsx:44` | P |

The Go `sendToKitchen` call has no measured wait in the searched sources (`docs/bench.md:206`
states that printing flows are not measured; see section 5.1), so step 3 has no R.

Predicted: FloCafe 7 taps, 6 M, R 0.459 s = **16.259 s**.
MVP 6 taps, 5 M, R 0.262 s = **13.612 s**. MVP is better by 1 tap.

### Task 4: `find-order-refund` (Find a past order and refund)

Scenario: one paid order in the list, refund reason `mistake` (7 keys), manager PIN
`1234` (4 keys), amount prefilled, method default Cash. Flow 5 of `docs/flow-compare.md`.

| Step | FloCafe | FloCafe source | Operators |
|---|---|---|---|
| 1 | Tap Orders in the sidebar | `frontend/src/components/layout/Sidebar.tsx:106-109` | M P |
| 2 | Tap the order row (search box is optional: `orders/page.tsx:2276-2282`; not typed in flow 5) | `frontend/src/components/orders/OrdersMasterList.tsx:59-62` | M P |
| 3 | Tap Refund (opens the modal) | `frontend/src/components/orders/OrderDetailPanel.tsx:955-963` (`tOrders('refundButton')` at `:962`) | P |
| 4 | Type the reason, 7 keys | `frontend/src/components/orders/RefundModal.tsx:625-637` (`id="refundReason"` at `:631`) | M K K K K K K K |
| 5 | Type the approver PIN, 4 keys | `frontend/src/components/orders/RefundModal.tsx:703-714` (`id="refundPin"` at `:707`); method select `:594-620` defaults to Cash; amount is prefilled (`RefundModal.tsx:391-395`) | M K K K K |
| 6 | Tap Issue refund | `frontend/src/components/orders/RefundModal.tsx:736-742` (`t('refundSubmit')` = "Issue refund", `en.json:869`, at `:741`) | M P |

| Step | MVP | MVP source | Operators |
|---|---|---|---|
| 1 | Tap Orders in the sidebar | `app/flow-polish.test.tsx:77`; `app/App.tsx:178-204` (`testID={"nav-" + r.id}` at `:178`, `:196`) | M P |
| 2 | Tap the order row | `app/flow-polish.test.tsx:84`; `app/screens/Orders.tsx:272` (`order-latest`), `:362` (row button) | M P |
| 3 | Tap Refund (opens the refund sheet) | `app/polish-refund-sheet.test.tsx:22-26`; `app/screens/Orders.tsx:436` (`testID="refund-open"`) | P |
| 4 | Type the reason, 7 keys | `app/app.test.tsx:552`; `app/screens/Orders.tsx:755-761` (`testID="refund-reason"` at `:756`) | M K K K K K K K |
| 5 | Type the PIN, 4 keys | `app/app.test.tsx:553`; `app/screens/Orders.tsx:782-789` (`testID="refund-pin"` at `:783`) | M K K K K |
| 6 | Tap Refund (submit) | `app/app.test.tsx:554-556`; `app/screens/Orders.tsx:790-792` (`testID="refund-apply"` at `:790`) | M P |

Both apps keep the money-safety steps (reason, manager PIN, prefilled amount). Note: the
MVP sheet opens from the detail header (`docs/flow-compare.md:83-97`, pinned by `app/polish-refund-sheet.test.tsx:12-30`), not below the
fold. Forecast: equal taps, equal keys, equal M.

Waits (Orders list load, order detail open, refund sheet open, refund submit): not
measured on either side in the searched sources (section 5.1), so no R is entered on
either side.

Predicted: FloCafe 4 taps, 5 M, 11 K = **14.230 s**.
MVP 4 taps, 5 M, 11 K = **14.230 s**. Equal on the measured operators.

### Task 5: `close-cash-shift` (Close the cash shift)

| Step | FloCafe | FloCafe source | Operators |
|---|---|---|---|
| 1 | Tap the shift button to open Close shift | `frontend/src/components/layout/StatusBar.tsx:676-690` (`data-testid="status-bar-shift"` at `:682`), which calls `frontend/src/components/dashboard/ShiftQuickAction.tsx:26-36` and opens the close modal when a shift is open. The POS menu has the same action behind the more-actions menu (`frontend/src/components/pos/PosTopbar.tsx:260-268`, 2 taps if used); flow 6 counted 1 tap (`docs/flow-compare.md:99-113`) | M P |
| 2 | Type the counted cash, 4 keys (`1000`); the field starts empty | `frontend/src/components/dashboard/ShiftCloseModal.tsx:171-186` (`id="shift-counted-cash"` at `:178`) | M K K K K |
| 3 | Tap Close shift | `frontend/src/components/dashboard/ShiftCloseModal.tsx:244-247` (`t('closeShiftSession')` = "Close shift", `en.json:371`, at `:246`) | M P |

Open shift (same flow, `docs/flow-compare.md:101-102`): status bar button (1) + float
typed + Open shift button (1): `ShiftOpenModal.tsx:65-75` (float input) and `:81-84`
(Open shift button). MVP matches at 2 taps and 1 typed field (`Cash.tsx:204-211`).

| Step | MVP | MVP source | Operators |
|---|---|---|---|
| 1 | Tap Cash in the sidebar | `app/flow-polish.test.tsx:96`; `app/App.tsx:178-204`; `Cash.tsx` screen at `app/screens/Cash.tsx:174` | M P |
| 2 | Type the counted cash, 4 keys (`1000`); the field starts empty | `app/flow-polish.test.tsx:100-104`; `app/screens/Cash.tsx:229-237` (`testID="cash-counted"` at `:231`) | M K K K K |
| 3 | Tap Close shift | `app/flow-polish.test.tsx:105-106`; `app/screens/Cash.tsx:246` (`testID="cash-close"`, text "Close shift") | M P |

Waits (shift open screen/modal, shift close preview and submit): not measured on either
side in the searched sources (section 5.1), so no R is entered on either side.

Predicted: FloCafe 2 taps, 3 M, 4 K = **7.370 s**.
MVP 2 taps, 3 M, 4 K = **7.370 s**. Equal on the measured operators.

### Task 6: `check-today-sales` (Check today's sales, owner)

Scenario: the owner is signed in on the POS screen in both apps. FloCafe's landing page
for an owner is `/pos` as well, because `pos.use` is first in `LANDING_PAGE_CANDIDATES`
(`frontend/src/components/layout/AuthGuard.tsx:14-17`); the MVP signs in on POS
(`app/App.tsx:104`). The task is one sidebar tap, the dashboard read, and reading the
Today's Sales total.

| Step | FloCafe | FloCafe source | Operators |
|---|---|---|---|
| 1 | Tap Dashboard in the sidebar | `frontend/src/components/layout/Sidebar.tsx:92-95` (`href: '/dashboard'`, permission `dashboard.view`) | M P |
| 2 | Wait for the dashboard report routes | `frontend/src/app/(dashboard)/dashboard/page.tsx:364` (`daily-stats`), `:369` (`summary`), `:399` (`financial-summary`), `:408` (`topProducts`), `:412` (`recentOrders`), `:419` (`insights`). Measured: all 6 report routes run back to back take 1315.0 ms on the 1-year DB (`docs/mvp-hours.md:85-91`); also `docs/REPORT.md:10` and `docs/night-plan.md:65` | R(1.315) |
| 3 | Read Today's Sales (net collected) | `frontend/src/app/(dashboard)/dashboard/page.tsx:699-700` (`t('todaySales')`, `financialSummary.netCollected`) | M |

| Step | MVP | MVP source | Operators |
|---|---|---|---|
| 1 | Tap Dashboard in the sidebar | `app/app.test.tsx:194`; `app/App.tsx:32-41` (`id: "dashboard"` at `:41`), nav rows `app/App.tsx:178-204` | M P |
| 2 | Wait for the dashboard read (default range Today) | `app/screens/Dashboard.tsx:20-29` (`load`), `:24` calls `getDashboard`, `:32` calls `load("today")`; Go `app/dashboard/dashboard.go:119` (`Get`). Measured 49.15 ms for `Get("30d", "")` on the 1-year DB (`docs/mvp-hours.md:70`, `:93`); 49 ms in `docs/REPORT.md:10`; 50 ms in `docs/night-plan.md:65` | R(0.049) |
| 3 | Read the Sales total | `app/screens/Dashboard.tsx:75-79` (`Sales` label at `:75`, `testID="dash-sales"` at `:76`); `app/app.test.tsx:196-197` | M |

R notes: the FloCafe value is the 6 report routes the dashboard needs, run back to back
on the same 1-year DB and window (`docs/mvp-hours.md:89-93`). The MVP measured value is
the 30-day preset `Get("30d", "")` (`docs/mvp-hours.md:70`); the Today preset
(`Dashboard.tsx:32`) was not timed separately, so the 30-day read is used as the measured
dashboard wait. `docs/bench.md:113-120` measures only the POS payment flow; the dashboard
values come from `docs/REPORT.md:10` and `docs/mvp-hours.md:85-93`.

Predicted: FloCafe 1 tap, 2 M, R 1.315 s = **5.115 s**.
MVP 1 tap, 2 M, R 0.049 s = **3.849 s**. MVP is better by 1.266 s (same tap count).

## 4. Operator lists (read by `scripts/klm.py`)

```klm
# <task-id> <flocafe|mvp> <operators...>
# P=tap (1.1 s), K=key (0.28 s), M=mental (1.35 s), R(seconds)=measured system wait
sell-pay-cash flocafe M P M P M P M P R(0.019) M P R(0.311) M P R(0.129) P
sell-pay-cash mvp M P M P M P R(0.122) M P R(0.140) P
sell-pay-card flocafe M P M P M P M P R(0.019) M P M P R(0.129) P
sell-pay-card mvp M P M P M P R(0.122) M P M P R(0.140) P
send-kitchen-pay flocafe M P M P M P M P R(0.019) M P R(0.311) M P R(0.129) P
send-kitchen-pay mvp M P M P M P M P R(0.122) M P R(0.140) P
find-order-refund flocafe M P M P P M K K K K K K K M K K K K M P
find-order-refund mvp M P M P P M K K K K K K K M K K K K M P
close-cash-shift flocafe M P M K K K K M P
close-cash-shift mvp M P M K K K K M P
check-today-sales flocafe M P R(1.315) M
check-today-sales mvp M P R(0.049) M
```

Run `python3 scripts/klm.py` for the table, `python3 scripts/klm.py --check` for the gate.

## 5. Predicted times, gate result and gaps

| Task | FloCafe taps | MVP taps | FloCafe time (s) | MVP time (s) | Gate |
|---|---:|---:|---:|---:|---|
| `sell-pay-cash` | 7 | 5 | 16.259 | 11.162 | PASS |
| `sell-pay-card` | 7 | 6 | 15.948 | 13.612 | PASS |
| `send-kitchen-pay` | 7 | 6 | 16.259 | 13.612 | PASS |
| `find-order-refund` | 4 | 4 | 14.230 | 14.230 | PASS |
| `close-cash-shift` | 2 | 2 | 7.370 | 7.370 | PASS |
| `check-today-sales` | 1 | 1 | 5.115 | 3.849 | PASS |

Gaps: **none**. No MVP task has more taps or a longer predicted time than FloCafe, so
`scripts/klm.py --check` exits 0 and no fix is asked of the app in this slice. Tasks 4
and 5 are equal on the measured operators because their waits are not measured on either
side (section 5.1).

### 5.1 Waits with no measured value

Searched on 2026-12-18: `docs/bench.md`, `docs/soak.md`, `docs/flow-compare.md`,
`docs/e2e/*.md` and `bench/results/*`. No measured wait was found for the waits below.
No FloCafe live measurement was run (Electron is not allowed). None was guessed.

| Task | Wait | FloCafe | MVP | Note |
|---|---|---|---|---|
| `find-order-refund` | Orders list load | not measured | not measured | `docs/mvp-hours.md:93` states `/api/orders` and `/api/orders/:id` were not timed |
| `find-order-refund` | Order detail open | not measured | not measured | no value in the searched sources |
| `find-order-refund` | Refund sheet open | not measured | not measured | no value in the searched sources |
| `find-order-refund` | Refund submit | not measured | not measured | the 0.13 ms `refunds` row in `docs/mvp-hours.md:61` is a dashboard read query, not the refund action |
| `close-cash-shift` | Shift open screen or modal | not measured | not measured | no value in the searched sources |
| `close-cash-shift` | Shift close preview and submit | not measured | not measured | no value in the searched sources |
| `send-kitchen-pay` | KOT send (MVP Send to kitchen) | not measured separately; KOT prints in the paid path at `pos/page.tsx:3598` | not measured | `docs/bench.md:206` says printing flows are not measured; the 138 ms LAN median is waiter to browser kitchen delivery (`docs/e2e/lan-robust.md:15`), not the POS KOT send |
| `sell-pay-card` | Card tender preview wait | not measured | not measured (local state switch) | `docs/bench.md:53` measured Cash only |

One-sided MVP number, not entered in the block: `docs/night-plan.md:65` reports an
Orders page 1 read of 3.2 ms on the 1-year DB (1.52 ms on the dev DB, `docs/mvp-hours.md:27`).
FloCafe `/api/orders` was not timed (`docs/mvp-hours.md:93`). The number is outside the
searched source list, it is a Go page read and not an end-to-end screen wait, and it has
no FloCafe value to compare. If it is entered on the MVP side alone, task 4 becomes
14.233 s against 14.230 s and the gate fails on that 3 ms measurement gap.

Notes and limits:
- **R values (payment flow).** FloCafe R comes from `docs/bench.md:52-54` (hidden Electron
  window, DOM clicks, same 1366x768 flow). MVP R comes from `docs/bench.md:118-120` (dev
  build over `nsgo mcp`); each MCP call waits about 100 ms for the app to settle, so the
  MVP R is an upper bound that works against the MVP. On a release build the MVP waits
  can only be shorter. Not measured on the release binary: stated in `docs/bench.md:87-94`.
- **R values (dashboard).** FloCafe 1,315 ms is the 6 report routes in sequence
  (`docs/REPORT.md:10`; per-route medians in `docs/mvp-hours.md:85-91`). MVP 49 ms is
  `Get("30d", "")` on the 1-year DB (`docs/REPORT.md:10`; 49.15 ms in
  `docs/mvp-hours.md:70`). `docs/bench.md` has no dashboard value.
- **Waits with no R entered.** Listed in section 5.1. Tasks 4 and 5 are judged on taps,
  keys and mental steps only. That is fair while both sides have no measured wait;
  measure both before claiming a speed win on those two tasks.
- **M rule choice.** Rules 1-5 in section 2 give the same number of M to both sides when
  the physical steps match (tasks 4 and 5; task 6 has 2 M on both sides). If a rule is
  changed, change it for both apps in the same commit and re-run the check.
- **Not in the operator lists.** Search typing in Orders (task 4) is optional and equal
  in both apps: 1 tap + 1 typed field when used (`docs/flow-compare.md:56-67`). Sign-in
  and app start are before every task and not counted.
- **Card flow evidence.** No TSX test presses Card; the card steps come from
  `app/screens/Pos.tsx:843-877` and the measured walk `docs/img/flow-02-card-mvp.png`.
- **Close shift frequency.** Ranking caveat in section 1: `first_day_closed` is 2
  installs; the pick rests on the cash session failure events and the brief. Task 6
  covers the owner side (`/dashboard/`, 844 installs).
