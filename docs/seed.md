# One-year FloCafe seed database

`bench/data/flo-1y.db` is a deterministic 365-day database of a medium cafe at
FloCafe's current schema. FloCafe and the MVP use it for benches, the memory
soak test and oracle tests. The exact counts, revenue, DB size, build time and
peak RSS live in `bench/results/seed-summary.json`.

## Source and schema

- FloCafe source: `FLOCAFE_DIR` at commit `78635ea7` (app version 3.18.0,
  read only). The schema target comes from that tree's migrations: `initDatabase()`
  reports schema **v161** (`add_partner_rider_cash_ledger`). `seed/check.sh`
  compares `PRAGMA user_version` with FloCafe's current last migration, not a
  fixed number.
- `seed/build.sh` copies `main/`, `shared/`, `package.json` and `tsconfig.json`
  into `bench/data/flocafe-src/` and symlinks FloCafe's `node_modules` (with a
  tiny read-only `electron` shim so headless node can run the modules). It
  copies `seed/generate.ts`, `seed/cafe-setup.ts` and `seed/cafe-closures.ts`
  into that copy and runs them with tsx. It never edits FloCafe and runs no git
  commands there.
- Database creation is FloCafe's own `initDatabase()` migration pipeline from
  an empty file: the schema is not written by hand. Then
  `seedSetupProfile(db, 'demo', 'finedine', 'en', 'US')` runs FloCafe's setup
  seed, whose demo catalog/tables/customers/users are then replaced by the
  medium-cafe profile below.
- Foreign keys are off only during the bulk load; all secondary indexes and
  triggers are saved from `sqlite_master`, dropped for the load, recreated with
  their exact SQL, and the FTS5 tables are rebuilt once at the end:
  `orders_search_fts` and `customers_search_fts` fully, and `audit_log_fts`
  over the newest 2,000 audit rows as a bulk-load speed shortcut (rebuild it
  fully if old audit search is needed). `PRAGMA integrity_check` and FloCafe's
  schema health check pass.

## Determinism, clock and memory

- Fixed RNG seed (`mulberry32(20261215)`) and a simulated clock: a `Date`
  shim makes FloCafe's `now()`, order-number dates, sequence buckets, closures
  and audit rows use each generated event's historical timestamp. The generator
  writes one transaction per day and never keeps rows in arrays.
- Prepared statements are cached for the run (FloCafe's route code prepares
  many short-lived statements per call). Native statements are freed by a GC
  and event-loop tick after each day; memory stays flat. Builds run under
  `systemd-run --user --scope -p MemoryMax=2G -p MemorySwapMax=0` and
  `node --max-old-space-size=1536`; RSS is printed every 30 days and the peak
  is written to `seed-summary.json`. A build over 2 GB fails alone.
- Domain events are suppressed for days outside the last 14 days and
  `integration_events` is trimmed to the newest 20,000 rows, matching FloCafe's
  retention cap. No `Math.random`, `randomUUID` or wall-clock value enters the
  generated rows.

## Profile (365 days ending 2026-12-15)

- Timezone UTC, country US, currency USD, service model `finedine`, business
  date start 00:00.
- Orders: about 150/day average (weekdays base 138, weekends 180, plus a mild
  seasonal sine and +/-8% daily jitter). Hour weights peak at 8-10, 12-14 and
  18-20. Order types: dine-in ~55% (assigned one of 15 tables in Main/Patio)
  and takeaway ~45%. About 35% of orders are linked to one of 800 customers.
  Average ~2.6 lines per order, 1-3 quantity, with variants on 20 drink products
  and add-ons on ~32% of lines.
- Catalog: 10 categories, 120 products (12 each), 72 variants (Small/Medium/
  Large on 20 drinks), 4 add-on groups with 13 add-ons, 12 bakery products with
  tracked stock.
- Staff: 5 users (owner, manager, cashier, server, chef), each with a bcrypt
  PIN. Owner password is `bench-pass-123`. PINs are listed in `seed/README.md`.
- Tax and charges: one installed community US tax pack (`community-united-states`
  7.5% sales tax) with tax overrides for packaging and service charge. Charge
  definitions in `settings.custom_charges`: 10% dine-in service charge and
  $0.50 takeaway packaging charge. All totals, item tax, charge tax, payable
  rounding and discount rescaling come from FloCafe's own code:
  `calculateDocumentTaxes`, `combineItemAndChargeTaxes`, `calculateOrderTotals`,
  `recomputeOrderTotals`, `buildAppliedCharges` and `applyPayableRounding`.
- Order outcomes: ~8% have an order-level discount (10% off or $5 off);
  ~3% are cancelled before billing (stock restored, no bill); ~5% of orders are
  dine-in checks split into two guest bills; ~2% of paid bills get a full or
  half refund; ~75% of paid bills are printed.
- Payments: cash 45%, card 45%, one custom payment method `Meal Voucher` 10%.
  Card and voucher lines carry unique `transaction_id`s recorded in
  `payment_transaction_refs`. Cash lines store `tendered_amount`,
  `change_amount` and the open `cash_session_id`.
- Shifts: two shifts per day (07:00-15:00, 15:00-23:00), one `opening_float`
  movement ($200) per day, session closures with `z_number`, then a day closure
  at 23:30. Closure totals are computed with FloCafe's own
  `computeSessionAggregates`, `sessionExpectedCash`, `computeDayAggregates` and
  `expectedCashFromAggregates`; small deterministic cash variances are included
  on some sessions/days. `nextZNumber()` allocates Z numbers from `sequences`.

## Tables written during the order, payment, shift and day-close flows

The generator replays FloCafe's normal writes with its own helpers, so a bench
or MVP sees the same tables and columns a real year of use would leave:

| Table | What fills it |
|---|---|
| `orders`, `order_items`, `order_item_addons` | Every order with tax snapshot/breakdown, discount columns, charges breakdown, kitchen/item statuses and add-on snapshots. |
| `products` (stock decrement), `inventory_movements` | Sale deductions for tracked bakery items, plus `cancel_restore` movements for cancelled orders (via `adjustProductStock`). |
| `tables` | Occupied/available status lifecycle for dine-in orders. |
| `bills`, `bill_items` | Bill per non-cancelled order, split child bills and guest-check item allocations, payment details and printed timestamps. |
| `payment_transaction_refs` | Unique card/voucher transaction references. |
| `print_logs` | Receipt print jobs for ~75% of paid bills, with `bills.printed_at`. |
| `refunds` | Full and partial refunds tied to bills, with approver, creator and session. |
| `cash_sessions`, `cash_closures`, `cash_drawer_movements` | Two shifts/day with float movement, session closures and one day closure with Z report snapshots. |
| `sequences` | Daily `orders`/`bills` counters and the lifetime `z_report` counter. |
| `order_audit_log` | Status transitions (`status_changed`), discounts (`order_discount_applied`) and refunds (`refund_issued`). |
| `audit_log` (and `audit_log_fts`) | FloCafe `recordAudit` rows for `order.created`, `bill.generated`, `bill.split`, `bill.payment_recorded`, session open/close, day close and custom payment method creation. FTS is rebuilt once at the end. |
| `integration_events` | Domain events emitted by `recordAudit`/inventory/reconciliation, trimmed to the newest 20,000 rows (last 14 days). |
| `auth_audit_log` | Successful `pin_login` rows for each shift opening. |

Setup tables also filled: `categories`, `product_variants`, `addon_groups`,
`addons`, `category_addon_groups`, `addon_group_product`, `customers`,
`users`, `payment_methods`, `settings`, `country_packs`,
`country_pack_versions`, `tax_categories`, `tax_rules`, `tax_overrides` and
`tax_config_audit`. Tables that only belong to optional or unused features
(AI, WhatsApp, delivery partners, online payments, loyalty) stay empty.

## Checking

`seed/check.sh` computes a fingerprint (schema version, integrity, row count of
every non-shadow table, order revenue, billed revenue and collected revenue),
runs `seed/build.sh` again and fails if the fingerprint changed. On a copy of
the DB it then runs:
1. `PRAGMA user_version` equals FloCafe's last migration version (161) and
   `PRAGMA integrity_check` = `ok`;
2. FloCafe's `runHealthCheck(db)` with zero findings;
3. FloCafe's HTTP server (`startServer()`, no Electron window) with owner login,
   calling `/api/orders`, `/api/reports/summary` and `/api/reports/sales` for
   the first and last dates in the DB and comparing order counts/totals, bill
   totals, collected totals and order-type breakdowns with SQL sums.

Not checked by the scripts: visual rendering of the DB in the FloCafe Electron
UI, and printer hardware output. Those are covered by later walks.
