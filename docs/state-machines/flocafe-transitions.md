# FloCafe transition study (read-only oracle)

Date: 2026-12-16. FloCafe `FLOCAFE_DIR` at upstream/main `78635ea7`
(read only, no edits). MVP code is in this worktree at `app/` on
`pocket/fsm-app-machine-on-looplab-flocafe-trans-037dc7`. Method: `rg` and
targeted range reads. No FloCafe file was changed.

The goal is the transition table for the Go `app/machine` base. We mirror what
FloCafe allows, including odd moves, and flag them.

## Storage facts (FloCafe)

- `orders.status`: `pending` default (`main/db.ts:11465-11505`, default line
  11481). Values used: `pending`, `preparing`, `ready`, `served`, `completed`,
  `cancelled`. `release_status` and `checkout_stage` are separate columns.
- `order_items.status`: `pending` default (`main/db.ts:11506-11532`, default
  line 11529). Values used: `pending`, `preparing`, `ready`, `served`,
  `cancelled`, `voided`, `void_adjustment`, `refunded`, plus `completed` only
  in guards and helpers (no writer).
- `bills.payment_status`: `unpaid` default (`main/db.ts:11533-11565`, default
  line 11554). Values used: `unpaid`, `partial` (writer at
  `main/routes/bills.ts:3527`), `partially_paid` (reads only),
  `paid`, `partially_refunded`, `refunded`.
- `cash_sessions.status`: `open` / `closed`, with `CHECK` and a unique partial
  index for one open session (`main/db.ts:9590-9607`).
- `tables.status`: `available`, `occupied`, `reserved`, `held`
  (`main/db.ts:11413-11435`; writes below).
- No state machine exists today. Each route repeats status string checks.

## 1. Order (`orders.status`)

States: `pending`, `preparing`, `ready`, `served`, `completed`, `cancelled`.

Events:
- `set_status` via `PATCH /api/orders/:id/status` (`main/routes/orders.ts:3669`,
  write switch at `4092-4190`).
- `reconcile_kds` from item updates (`main/services/orders.ts:388-482`).
- `complete_settled_served` after a `served` item update
  (`main/db.ts:12680-12716`).
- `cancel_last_item` from item update or remove (`main/routes/orders.ts:6692`).
- `complete_on_settle` from bill payment reconcile (`main/routes/bills.ts:3192`).

Guards for `set_status`:
- Valid targets map `VALID_TRANSITIONS` (`main/routes/orders.ts:3919-3926`):
  `pending -> preparing|ready|served|completed|cancelled`,
  `preparing -> ready|served|completed|cancelled`,
  `ready -> served|completed|cancelled`,
  `served -> completed|cancelled`, `completed` and `cancelled` have none.
- Same-state request is an idempotent no-op (`main/routes/orders.ts:3898-3914`).
- Scheduled order not released refuses any move except `cancelled`
  (`main/routes/orders.ts:3701-3705`, `3933-3940`).
- Scheduled `cancelled` refuses if collected funds exist
  (`main/routes/orders.ts:3707-3718`, `4001-4007`).
- `completed` refuses without manager PIN when payment is unsettled or kitchen
  items are undelivered (`main/routes/orders.ts:3960-3997`, `4009-4038`).
- `cancelled` refuses without manager PIN when in progress or funds were
  collected (`main/routes/orders.ts:4009-4015`, `4028-4038`).
- Permission `orders.status.update`; cancel also needs `orders.item.cancel`
  (`main/routes/orders.ts:3759-3772`).

Status write sites:
- `main/routes/orders.ts:4096` preparing, `4102` ready, `4108` served,
  `4114` completed, `4183` cancelled.
- `main/services/orders.ts:453` served, `460` ready, `467` preparing,
  `474` preparing (derived `pending` weirdness, see odd moves).
- `main/db.ts:12701` completed (`completeSettledReleasedOrderIfServed`).
- `main/routes/bills.ts:3192` completed on settlement.
- `main/routes/orders.ts:6692` cancelled when the last active item is removed.
- Insert: `main/routes/orders.ts:2509` (default `pending`),
  `main/demo/seed.ts:249`.

MVP Go code:
- `app/pos/orders.go:112` insert `status = 'pending'`.
- `app/pos/actions_recompute.go:63,71` set order `cancelled` when all items
  are cancelled; `:133-134` keeps prior status.
- `app/orders/orders.go:170-279` reads only (list/detail); no order status
  transition function exists.
- `app/scripts/staff-customers-write/main.go:135` insert with `status`.

## 2. Order item (`order_items.status`)

States: kitchen `pending`, `preparing`, `ready`, `served`; terminal
`cancelled`, `voided`, `void_adjustment`, `refunded`; `completed` is guarded
as terminal but has no writer (see odd moves).

Events:
- `kitchen_status` via `PATCH /api/order-items/:id/status`
  (`main/routes/order-items.ts:74`), `PATCH /api/kds/...`
  (`main/routes/kds.ts:508`), standalone KDS server
  (`main/kds-server.ts:813-1000`), and service path
  (`main/services/kds.ts:579-712`).
- `void_item` (negative `void_adjustment` row + original `voided`):
  `main/routes/orders.ts:6595-6621`, `7103`.
- `cancel_item`: `main/routes/orders.ts:1422`, `main/routes/orders.ts:4178`
  (bulk on order cancel).
- `complete_order_bulk_served`: `main/routes/orders.ts:4117`.
- `refund_item`: `main/services/refund.ts:675-710`.
- `add_item` / `restore_item`: insert `pending`
  (`main/routes/orders.ts:1142`, `2558`), restore sets `served` when no
  kitchen or `pending` otherwise (`main/routes/orders.ts:7468`).

Guards:
- Input status must be one of `pending|preparing|ready|served`
  (`main/routes/order-items.ts:103-115`, `main/routes/kds.ts:520-528`,
  `main/services/kds.ts:579-595`, `main/kds-server.ts:820-830`).
- Terminal refusals: `voided` locked, `void_adjustment` immutable,
  `completed|cancelled|refunded` terminal (`main/routes/order-items.ts:257-270`,
  `main/routes/kds.ts:591-601`, `main/services/kds.ts:618-628`,
  `main/kds-server.ts:900-914`).
- `requires_kitchen = 0` items refuse KDS moves
  (`main/routes/order-items.ts:314-318`, `main/routes/kds.ts:644-648`,
  `main/kds-server.ts:964-969`).
- Parent order missing or unreleased refuses (`main/routes/order-items.ts:281-289`,
  `main/routes/kds.ts:614-620`, `main/kds-server.ts:875-908`).
- Optional `expected_status` must match current status
  (`main/routes/order-items.ts:327-336`, `main/routes/kds.ts:650-659`,
  `main/kds-server.ts:973-990`) or conflict 409.
- Permission `kitchen.status.update` plus station/category scope
  (`main/routes/order-items.ts:77-95`, `189-230`).

Write sites: `main/routes/order-items.ts:328,333`;
`main/routes/kds.ts:652,657`; `main/services/kds.ts:687,692`;
`main/kds-server.ts:974,981`; `main/routes/orders.ts:1422,4117,4178,6621,7103,7468`;
`main/services/refund.ts:710`; insert `main/services/refund.ts:675`.

MVP Go code:
- `app/pos/actions.go:40-44` terminal item set.
- `app/pos/orders.go:151-154` insert `pending`; `app/pos/kot.go:243-256`
  insert `pending`.
- `app/pos/actions_items.go:246-249` insert `void_adjustment`;
  `:257` voided; `:262` cancelled.
- `app/refunds/refunds.go:172-180` insert `void_adjustment` + mark
  `refunded`; `app/refunds/refunds_util.go:212-218` eligible statuses.
- `app/split/split.go:255` excludes terminal items from split.
- No KDS status transition path in the Go core yet; fixtures in
  `app/scripts/pos-actions-write/main.go:57,83` write `preparing` and `served`.

## 3. Bill and payment (`bills.payment_status`)

States: `unpaid`, `partial` (writer) / `partially_paid` (legacy read alias),
`paid`, `partially_refunded`, `refunded`.

Events:
- `create_bill` (`main/routes/bills.ts:928`, `1034`, `2436`; split copy at
  `2436-2438`), value `unpaid`.
- `apply_payment`: full or partial (`main/routes/bills.ts:3527` computes
  `paid` or `partial`, write at `3579`).
- `settle_bill`: zero payment / direct settle (`main/routes/bills.ts:3256`,
  `3436`), writes `paid`.
- `recalculate_bill`: may flip `paid`/`unpaid` for zero totals
  (`main/routes/bills.ts:2065-2070`).
- `refund`: `main/services/refund.ts:766` writes `partially_refunded` or
  `refunded`.

Guards:
- `paid` bills: zero/omitted payment path guarded by `bill.payment_status !== 'paid'`
  (`main/routes/bills.ts:3434`); `preparePaymentBatch` and settle paths use
  paid state (`main/routes/bills.ts:3370`, `3527`).
- Kitchen delivery before billing/settlement (`checkKitchenDeliveryStatus`
  `main/routes/bills.ts:293`, used at `3237`, `3396`, and on amount edits
  `2062`).
- Cash tender requires an open session (`requireOpenSessionForCashTender`
  used at `main/routes/bills.ts:3514`, and in refund `main/services/refund.ts:474`).
- Recalculate only touches unpaid/partial (or zero-closed) bills
  (`main/routes/bills.ts:2040-2043`).
- Insert default `unpaid` (`main/routes/bills.ts:928-933`).

MVP Go code:
- `app/pos/orders.go:193` insert `payment_status = 'unpaid'`;
  `app/split/save.go:118` dynamic split copy `unpaid`.
- `app/split/split.go:145-201` `ApplyPayment` / `ApplyMethodPayment` compute
  `partial` / `paid` with guard at `160`; `app/split/pay.go:11,16,36,59`
  persists through `app/split/sql.go:213`.
- `app/pos/pay.go:56-60` loads bill; `:90` refuses paid for card/custom only;
  `:110` writes `paid`.
- `app/pos/actions_recompute.go:101` picks an unpaid bill; `:112,119` updates
  totals only.
- `app/pos/actions_util.go:154-178` paid/refunded detection.

## 4. Refund (`refunds` row + bill/item status changes)

Refund has no status column. The flow state is derived from `bills.payment_status`
and `order_items.status`, plus the `refunds` row insert.

Events: `create_refund` (`main/routes/refunds.ts:144`, service
`main/services/refund.ts:558-810`). Item refund inserts a negative
`void_adjustment` row and marks the item `refunded` (`main/services/refund.ts:675-710`);
bill becomes `partially_refunded` or `refunded` (`main/services/refund.ts:764-766`).

Guards:
- Open cash session for a cash refund (`main/services/refund.ts:474`).
- Late refund requires owner PIN / higher role (`main/services/refund.ts:432-459`,
  `602-654`; route `main/routes/refunds.ts:281,320`).
- Item must belong to the bill's order, be allocated wholly in a split bill,
  and be in `preparing|ready|served|completed` (`main/services/refund.ts:36`,
  `493-512`).
- Refundable balance (`paid - refunded`) check (`main/services/refund.ts:546-552`,
  `getRefundableBalance` at `129`).
- Wallet refund needs loyalty enabled and a customer (`main/services/refund.ts:525-545`).
- **No order status check** (see odd moves).

MVP Go code:
- `app/refunds/refunds.go:46-219` `Create`: reads bill (`74-76`), late refund
  (`83`), item ownership/status eligibility (`117-137`), refundable balance
  (`102-109`), approver PIN (`refunds_util.go:162`), writes negative
  adjustment (`172`), item `refunded` (`180`), bill status (`192-196`).
- `app/refunds/refunds_util.go:83-97` open session, `113-160` late refund,
  `212-218` eligible item statuses. No order status check.

## 5. Cash session (`cash_sessions.status`)

States: `open`, `closed` (`main/db.ts:9597`). Events:
- `open_shift` `POST /api/cash-sessions/open` (`main/routes/cash-sessions.ts:205`),
  insert `open` at `283-284`.
- `close_shift` `POST /api/cash-sessions/:id/close`
  (`main/routes/cash-sessions.ts:503`), write `closed` in `closeSessionTxn`
  at `181`.
- `auto_close_stale` inside open: stale open sessions older than
  `stale_session_days` with no activity are closed with counted cash 0
  (`main/routes/cash-sessions.ts:225-260`, reusing `181`).

Guards:
- One open session (or one per staff when per-staff shifts are on)
  (`main/routes/cash-sessions.ts:260-275`).
- Business day already closed refuses open (`main/routes/cash-sessions.ts:276-279`).
- Close requires session `open` (`main/routes/cash-sessions.ts:525-526`);
  close permission `cash.shifts.close` (`503`).
- Closing writes a `cash_closures` row first (`main/routes/cash-sessions.ts:128-179`).

MVP Go code:
- `app/cashsessions/cashsessions.go:66-140` `Open`, insert `open` at `105-106`;
  `186-283` `Close`, guard `session.Status != "open"` at `220`, update
  `closed` at `270`; `144-181` `Current` reads open session.
- Schema: `app/cashsessions/schema.go:42-50` has `DEFAULT 'open'` and unique
  open index (no CHECK in MVP schema).
- MVP has no stale auto-close path.

## 6. KOT and kitchen (`order_items.status`)

FloCafe has no KOT status column. KOT/kitchen state is `order_items.status`
plus `requires_kitchen`. Kitchen items move `pending -> preparing -> ready -> served`
through the KDS events in flow 2; KDS disable guard `requireKdsEnabled` on
routes (`main/routes/order-items.ts:74-78`, `main/routes/kds.ts:508-512`).
Order status follows items through `reconcileActiveOrderStatusFromItems`
(`main/services/orders.ts:388-482`) and completes on served + settled
(`main/db.ts:12680-12716`).
Write sites are the item write sites in flow 2.

MVP Go code:
- `app/pos/kot.go:42-53` `PrintKOT`; `:74-92` selects items and skips
  `served`, `ready`, `cancelled`, `voided`, `void_adjustment`, `refunded`;
  `:194` pending items for add-to-order KOT; inserts `pending` at `243-256`.
- `app/pos/ticket.go:65-73` reads item status; `app/pos/checkout.go:73`
  ticket line status.
- No KDS server or item status transition command in MVP; kitchen screen is
  under 10% use and out of scope (`docs/intent/migration.md`).

## 7. LAN pairing (design only, no FloCafe oracle)

FloCafe LAN uses JWT login for API, KDS and Server App (`docs/lan.md` section 2);
it has no pairing state machine. The design comes from
`docs/intent/migration.md` ("Native clients pair by QR (certificate fingerprint
pin plus device token). Browsers cannot pin, so a browser client needs the CA
mode or a native client.") and `docs/lan.md` H6 (`lines 252-280`, flow `342-351`,
prototype `lan/`).

Proposed states (design, not implemented in `app/machine` yet):
- `unpaired`: no device token; only `/pair` and discovery info reachable.
- `pairing`: host shows QR (`flocafe://host:port/?host=<id>&fp=<sha256>&pin=<6 digits>`),
  PIN window open.
- `paired`: device verified the leaf fingerprint, sent host id + valid PIN,
  and holds a 192-bit token stored as SHA-256 (`lan/host/store.go:44-72`,
  `lan/host/server.go:345-362`).
- `revoked`: token refused (design gap, `docs/lan.md:277-278`).

Proposed events and guards:
- `show_pairing`: host opens QR + one-time PIN window.
- `pair`: fingerprint matches pinned leaf (`lan/client/client.go:45-65`),
  host id valid, PIN 6 digits (`lan/internal/wire/wire.go:19-47`), PIN not
  expired and not rate limited (`lan/host/server.go:588`). Returns token.
- `reconnect`: mDNS resolve or cached address, pinned TLS handshake, token
  hash present (`lan/host/store.go:69-72`). A new IP keeps the pairing
  (`docs/lan.md:331-335`).
- `revoke`: remove device token; guard only host owner action.
- `rotate_pin`: new PIN after first pairing (`docs/lan.md:424-425`).
- Browser clients cannot pin a certificate fingerprint; they need the local CA
  mode or a native client (`docs/lan.md:272-280`, `401-434`).

MVP Go code: prototype only in `lan/host/server.go:241,345-362`,
`lan/host/store.go:44-72`, `lan/client/client.go:45-147`,
`lan/internal/wire/wire.go:19-47`. Not wired into `app/` yet.

## Odd moves FloCafe allows (mirror and flag)

1. **Refund on a cancelled order.** `validateRefundPreconditions` checks bill,
   item status, alloc and balance, but never `orders.status`
   (`main/services/refund.ts:476-552`). Cancelling an order leaves paid bills
   as `paid` (`main/routes/orders.ts:4183`), so a bill-level refund succeeds on
   a cancelled order. Item refunds do refuse `cancelled` items through the
   eligible list (`main/services/refund.ts:36,510`). MVP mirrors this:
   `app/refunds/refunds.go:74-137` has no order status check.
2. **Order status skips.** `pending` can jump to `ready`, `served` or
   `completed`; `preparing` to `completed` (`main/routes/orders.ts:3919-3926`).
   Completing an order marks `pending|preparing|ready` items `served`
   (`main/routes/orders.ts:4117-4120`); cancelling marks all non-terminal
   items `cancelled` (`main/routes/orders.ts:4178-4180`).
3. **Order status moves backward via KDS.** Derived `pending` from items on an
   order in `ready`/`served` writes `preparing` and clears timestamps
   (`main/services/orders.ts:470-476`); `ready` clears `served_at` (`460`);
   `preparing` clears `ready_at`/`served_at` (`467`). Only
   `RECONCILABLE_ORDER_STATUSES` are touched (`main/services/orders.ts:346,430`).
4. **KDS item status moves arbitrarily.** Any of
   `pending|preparing|ready|served` is accepted from any non-terminal state,
   with no transition map (e.g. `served -> pending`, `ready -> preparing`):
   `main/routes/order-items.ts:103-115,328-333`,
   `main/routes/kds.ts:520-528,652-657`,
   `main/services/kds.ts:579-595,687-692`,
   `main/kds-server.ts:820-830,974-983`. MVP mirrors no KDS transition yet,
   only fixtures `app/scripts/pos-actions-write/main.go:57,83`.
5. **Dead `completed` item state.** `completed` is treated as terminal and
   refund-eligible (`main/routes/order-items.ts:266`, `main/routes/kds.ts:598`,
   `main/services/kds.ts:625`, `main/kds-server.ts:908-912`,
   `main/services/refund.ts:36`), but no code writes
   `order_items.status = 'completed'`. MVP mirrors it in
   `app/refunds/refunds_util.go:214` and `app/pos/actions.go:40-44` omits it.
6. **Cancel with collected funds only needs a PIN.** Only scheduled orders
   refuse cancel until refunded (`main/routes/orders.ts:3707-3718`); ordinary
   orders with paid bills cancel with manager PIN override
   (`main/routes/orders.ts:4001-4038`), leaving a cancelled order with a paid
   bill.
7. **Payment status vocabulary and reverse move.** Reads accept `partial` and
   `partially_paid` (`main/routes/bills.ts:813,1876,2041`,
   `main/services/scheduled-orders.ts:228`), but writes only `partial`
   (`main/routes/bills.ts:3527`). Recalculating a zero-total paid bill flips
   `paid -> unpaid` (`main/routes/bills.ts:2065-2070`). MVP writes `partial`
   (`app/split/split.go:193-200`) and does not write `partially_paid`.
8. **Stale cash session auto-close inside open.** Opening a shift can close
   old open sessions with counted cash 0 and no manager action
   (`main/routes/cash-sessions.ts:225-260`, write at `181`). MVP has no
   auto-close.
9. **Void as a negative pseudo-item.** A void inserts a negative
   `void_adjustment` row and marks the original `voided`
   (`main/routes/orders.ts:6595-6621`; refund path
   `main/services/refund.ts:675-710`). MVP mirrors it
   (`app/pos/actions_items.go:246-257`, `app/refunds/refunds.go:172-180`).
10. **Restore resets item status.** Re-adding a depleted item writes `served`
    when it does not need the kitchen, else `pending`
    (`main/routes/orders.ts:7468`), bypassing any transition.
11. **MVP cash payment gap (mirror note).** FloCafe checks paid state for
    payment lines; MVP `PayBillWithMethod` refuses `paid` only for
    `card`/`custom` (`app/pos/pay.go:90`), so a cash payment on a paid bill
    reaches the `UPDATE` at `110`.

Adjacent column: `tables.status` is written at `main/db.ts:12665`
(`releaseTableIfUnoccupied`), `main/routes/orders.ts:2864`,
`main/routes/tables.ts:774,909,912`, `main/routes/held-orders.ts:357,419`.
MVP has no tables writes. Include `tables.status` in the enforce column set
if a table flow is added.
