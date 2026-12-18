# FloCafe usage from raw PostHog events

Source: PostHog project via `posthog-cli api call execute-sql` (read-only). FloCafe code read at
`FLOCAFE_DIR` commit `c71c7e10`.

## Window and identity

- Date range: `timestamp >= now() - INTERVAL 90 DAY` at query time.
- First event in window: `2026-10-16T02:36:56.328Z`. Last event: `2026-12-16T16:38:19.273Z`.
  Total events in window: 283,065. Raw: `docs/data/usage-range.csv`.
- "Install" = distinct `properties.install_ref`. Active installs in the window: **1,031**
  (`docs/data/usage-active_installs.csv`; 1,030 installs have at least one `$pageview`).
- Routes are the scrubbed `properties.$pathname` value (no query, no ids; the app's
  `scrubPathname` writes it) and `$current_url` is not needed for route ranking.
- FloCafe writes `install_ref` and `staff_ref`, not `install_id`.

Query (`usage-range.csv`):

```sql
SELECT min(timestamp) AS first_event, max(timestamp) AS last_event, count() AS events
FROM events
WHERE timestamp >= now() - INTERVAL 90 DAY
```

Query (`usage-active_installs.csv`):

```sql
SELECT uniq(properties.install_ref) AS active_installs,
       uniqIf(properties.install_ref, event = '$pageview') AS with_pageview,
       uniqIf(properties.install_ref, event = 'daily_ping') AS with_daily_ping,
       uniqIf(properties.install_ref, NOT (event IN ('$set','$identify','$create_alias'))) AS without_identity_events
FROM events
WHERE timestamp >= now() - INTERVAL 90 DAY
  AND properties.install_ref IS NOT NULL AND properties.install_ref != ''
```

## Event inventory (90 days)

Raw: `docs/data/usage-events.csv`.

```sql
SELECT event, count() AS events, uniq(properties.install_ref) AS installs,
       uniq(distinct_id) AS users
FROM events
WHERE timestamp >= now() - INTERVAL 90 DAY
GROUP BY event
ORDER BY installs DESC, events DESC
LIMIT 30
```

| Event | Events | Installs | Users |
|---|---:|---:|---:|
| `$pageview` | 189,470 | 1,030 | 1,062 |
| `daily_ping` | 7,623 | 865 | 911 |
| `app_launch` | 7,268 | 704 | 759 |
| `first_order_created` | 673 | 671 | 661 |
| `setup_completed` | 651 | 651 | 611 |
| `first_bill_paid` | 628 | 625 | 617 |
| `diagnostics_prompt_shown` | 376 | 262 | 265 |
| `feature_used` | 469 | 199 | 193 |
| `api_slow_request` | 2,049 | 121 | 123 |
| `$exception` | 57,613 | 111 | 248 |
| `operation_failed` | 2,244 | 68 | 135 |
| `diagnostics_prompt_accepted` | 69 | 68 | 68 |
| `printer_failed` | 1,142 | 36 | 73 |
| `first_product_created` | 12 | 12 | 11 |
| `first_receipt_printed` | 9 | 9 | 8 |
| `first_day_closed` | 2 | 2 | 2 |

`$set`, `$identify`, `$create_alias` are identity plumbing and carry no `install_ref` on their own.

## 1. Screen usage (`$pageview` by route)

Raw: `docs/data/usage-pageviews.csv`. Percent is share of 1,031 active installs.

```sql
SELECT properties.$pathname AS route,
       count() AS pageviews,
       uniq(properties.install_ref) AS installs,
       uniq(distinct_id) AS users
FROM events
WHERE event = '$pageview'
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY route
ORDER BY installs DESC, pageviews DESC
LIMIT 100
```

| Route | Installs | % active | Pageviews | Label |
|---|---:|---:|---:|---|
| `/auth/login/` | 993 | 96.3% | 14,224 | MVP (auth) |
| `/pos/` | 949 | 92.0% | 45,962 | MVP (core order→pay) |
| `/settings/` | 873 | 84.7% | 27,314 | MVP (setup/config) |
| `/dashboard/` | 844 | 81.9% | 30,573 | MVP |
| `/products/` | 834 | 80.9% | 10,622 | MVP |
| `/orders/` | 824 | 79.9% | 35,969 | MVP (core) |
| `/inventory/` | 709 | 68.8% | 3,537 | MVP |
| `/expenses/` | 666 | 64.6% | 3,223 | MVP |
| `/` | 663 | 64.3% | 6,304 | MVP |
| `/staff/` | 654 | 63.4% | 2,495 | MVP |
| `/customers/` | 613 | 59.5% | 2,324 | MVP |
| `/tables/` | 481 | 46.7% | 2,843 | Later |
| `/channel-orders/` | 240 | 23.3% | 2,322 | Later |
| `/audit/` | 145 | 14.1% | 357 | Later |
| `/whatsapp/` | 139 | 13.5% | 1,025 | Later |
| `/auth/recover/` | 136 | 13.2% | 174 | Later |
| `/support/` | 62 | 6.0% | 94 | Cut (not core) |
| `/kds/` | 52 | 5.0% | 77 | Cut (not core; KDS settings is separate) |
| `/setup/` | 19 | 1.8% | 27 | MVP (required; page is one-time, so low pageviews) |

Settings tabs are pageviews on `/settings/?tab=<tab>`, keyed by `properties.settings_tab`
(`docs/data/usage-settings_tabs.csv`). The 804 installs with `settings_tab = null` viewed
`/settings/` without an explicit `tab` query. Aliases: `general` and `orderflow` map to `store`;
`printers` maps to `receipts-printers`.

Query:

```sql
SELECT properties.settings_tab AS settings_tab,
       count() AS pageviews,
       uniq(properties.install_ref) AS installs
FROM events
WHERE event = '$pageview' AND properties.$pathname = '/settings/'
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY settings_tab
ORDER BY installs DESC, pageviews DESC
LIMIT 30
```

| Settings tab | Installs | % active | Pageviews | Label |
|---|---:|---:|---:|---|
| `kds` | 708 | 68.7% | 2,677 | MVP (print/KOT config) |
| `receipts-printers` | 632 | 61.3% | 2,283 | MVP (print) |
| `payments` | 540 | 52.4% | 1,264 | MVP (pay) |
| `appearance` | 506 | 49.1% | 1,079 | Later |
| `pos` | 503 | 48.8% | 1,282 | Later |
| `account` | 483 | 46.8% | 1,029 | Later |
| `kitchen-stations` | 476 | 46.2% | 1,171 | Later |
| `qr-menu` | 476 | 46.2% | 1,155 | Later |
| `tax` | 469 | 45.5% | 966 | Later |
| `server-app` | 465 | 45.1% | 1,444 | Later |
| `whatsapp` | 448 | 43.5% | 952 | Later |
| `data` | 410 | 39.8% | 920 | Later |
| `mobile-access` | 384 | 37.2% | 835 | Later |
| `counters` | 342 | 33.2% | 711 | Later |
| `loyalty` | 341 | 33.1% | 614 | Later |
| `discounts` | 325 | 31.5% | 615 | Later |
| `privacy` | 325 | 31.5% | 573 | Later |
| `updates` | 321 | 31.1% | 627 | Later |
| `orderflow` | 320 | 31.0% | 597 | Later |
| `about` | 253 | 24.5% | 414 | Later |
| `general` | 190 | 18.4% | 253 | Later |
| `customers` | 123 | 11.9% | 190 | Later |
| `printers` | 120 | 11.6% | 185 | Later |
| `demo` | 108 | 10.5% | 187 | Later |
| `sounds` | 103 | 10.0% | 167 | Later |
| `online-ordering` | 86 | 8.3% | 164 | Cut (not core) |
| `integrations` | 71 | 6.9% | 130 | Cut (not core) |
| `ai` | 56 | 5.4% | 85 | Cut (not core) |
| `store` | 1 | 0.1% | 1 | MVP (default tab; low count is the missing `tab` param) |

## 2. Feature and failure rankings

### `feature_used` by feature and action

Raw: `docs/data/usage-features.csv`.

```sql
SELECT properties.feature AS feature,
       properties.action AS action,
       count() AS events,
       uniq(properties.install_ref) AS installs,
       uniq(distinct_id) AS users
FROM events
WHERE event = 'feature_used'
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY feature, action
ORDER BY installs DESC, events DESC
```

| Feature | Action | Events | Installs | % active | Label |
|---|---|---:|---:|---:|---|
| `custom_payment_methods` | added | 192 | 138 | 13.4% | Later |
| `split_checks` | enabled | 109 | 101 | 9.8% | Cut (below 10%, not core) |
| `split_checks` | created | 137 | 31 | 3.0% | Cut |
| `custom_payment_methods` | disabled | 13 | 13 | 1.3% | Cut |
| `custom_payment_methods` | enabled | 10 | 10 | 1.0% | Cut |
| `custom_payment_methods` | merged | 4 | 4 | 0.4% | Cut |
| `flo_connect_paired` | first_used | 1 | 1 | 0.1% | Cut |
| `gateway` | first_used | 1 | 1 | 0.1% | Cut |
| `flo_connect` | first_used | 1 | 1 | 0.1% | Cut |
| `menu_import` | first_used | 1 | 1 | 0.1% | Cut |

### `printer_failed` by failure class, step, kind

Raw: `docs/data/usage-printer_failed.csv`.

```sql
SELECT properties.failure_class AS failure_class,
       properties.failure_step AS failure_step,
       properties.kind AS kind,
       count() AS events,
       uniq(properties.install_ref) AS installs
FROM events
WHERE event = 'printer_failed'
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY failure_class, failure_step, kind
ORDER BY installs DESC, events DESC
LIMIT 15
```

| failure_class | failure_step | kind | Events | Installs |
|---|---|---|---:|---:|
| offline | pre_spool | receipt | 555 | 21 |
| offline | pre_spool | kot | 201 | 17 |
| offline | (null) | receipt | 110 | 7 |
| timeout | (null) | receipt | 90 | 5 |
| needs_attention | pre_spool | receipt | 34 | 5 |
| timeout | timeout | receipt | 30 | 5 |
| offline | (null) | kot | 50 | 4 |
| timeout | timeout | kot | 22 | 4 |
| unsupported | (null) | receipt | 5 | 3 |
| timeout | (null) | kot | 11 | 2 |
| needs_attention | pre_spool | kot | 4 | 2 |
| needs_attention | (null) | receipt | 3 | 2 |
| queue_unavailable | (null) | receipt | 6 | 1 |
| queue_unavailable | open | kot | 4 | 1 |
| timeout | (null) | payment_ticket | 2 | 1 |

By connection type and failure class (`docs/data/usage-printer_failed_diag.csv`):

```sql
SELECT properties.connection_type AS connection_type,
       properties.failure_class AS failure_class,
       count() AS events,
       uniq(properties.install_ref) AS installs
FROM events
WHERE event = 'printer_failed'
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY connection_type, failure_class
ORDER BY events DESC
LIMIT 15
```

| connection_type | failure_class | Events | Installs |
|---|---|---:|---:|
| usb | offline | 917 | 29 |
| usb | timeout | 130 | 8 |
| usb | needs_attention | 42 | 7 |
| network | timeout | 27 | 2 |
| usb | queue_unavailable | 14 | 2 |
| usb | unsupported | 11 | 3 |
| network | unknown | 2 | 0 |

### `operation_failed` by operation, reason, stage

Raw: `docs/data/usage-operation_failed.csv`.

```sql
SELECT properties.operation AS operation,
       properties.reason_code AS reason_code,
       properties.stage AS stage,
       count() AS events,
       uniq(properties.install_ref) AS installs
FROM events
WHERE event = 'operation_failed'
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY operation, reason_code, stage
ORDER BY installs DESC, events DESC
LIMIT 15
```

| operation | reason_code | stage | Events | Installs |
|---|---|---|---:|---:|
| diagnostics.delivery | diagnostics.delivery_gap | delivery | 817 | 19 |
| app.main_process | app.main_thread_stall | runtime | 284 | 18 |
| payment.create | payment.invalid | validation | 459 | 17 |
| order.create | order.stock_insufficient | validation | 180 | 16 |
| order.append | validation.rejected | validation | 79 | 13 |
| order.discount | discount.rejected | validation | 48 | 12 |
| payment.refund | refund.rejected | validation | 28 | 9 |
| product.manage | product.input_rejected | validation | 39 | 8 |
| cash.session.open | cash.session_rejected | validation | 27 | 7 |
| customer.manage | customer.duplicate_phone | validation | 20 | 6 |
| addon_group.manage | addon_group.selection_bounds_invalid | validation | 13 | 6 |
| app.child_process | app.child_process_failed | runtime | 23 | 5 |
| supplies.manage | supply.input_rejected | validation | 10 | 5 |
| addon_group.manage | addon_group.input_rejected | validation | 9 | 5 |
| order.create | validation.rejected | validation | 48 | 4 |

Capture points (`docs/data/usage-operation_failed_point.csv`):

```sql
SELECT properties.operation AS operation,
       properties.capture_point AS capture_point,
       count() AS events,
       uniq(properties.install_ref) AS installs
FROM events
WHERE event = 'operation_failed'
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY operation, capture_point
ORDER BY events DESC
LIMIT 15
```

| operation | capture_point | Events | Installs |
|---|---|---|---:|---:|
| diagnostics.delivery | fc.diagnostics.delivery.queue_gap | 817 | 19 |
| payment.create | fc.backend.payment.create.validation | 459 | 17 |
| app.main_process | fc.electron.main.stall | 284 | 18 |
| order.create | fc.backend.order.create.stock_validation | 180 | 16 |
| order.append | fc.backend.order.append.validation | 79 | 13 |
| order.discount | fc.backend.order.discount.validation | 48 | 12 |
| order.create | fc.backend.order.create.other_validation | 48 | 4 |
| payment.refund | fc.backend.payment.refund.validation | 28 | 9 |
| cash.session.open | fc.backend.cash.session.open.validation | 27 | 7 |
| cash.session.close | fc.backend.cash.session.close.validation | 25 | 1 |
| app.child_process | fc.electron.child.process_gone | 23 | 5 |
| product.manage | fc.backend.product.update.validation | 22 | 4 |
| customer.manage | fc.backend.customer.duplicate_phone | 20 | 6 |
| recipe.manage | fc.backend.recipe.save.invalid_component | 18 | 3 |
| product.manage | fc.backend.product.create.validation | 17 | 5 |

### `$exception` by message and route

Raw: `docs/data/usage-exceptions_message.csv`.

```sql
SELECT properties.$exception_message AS message,
       count() AS events,
       uniq(properties.install_ref) AS installs
FROM events
WHERE event = '$exception'
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY message
ORDER BY installs DESC, events DESC
LIMIT 15
```

| `$exception_message` | Events | Installs |
|---|---:|---:|
| Network Error | 2,895 | 63 |
| GET /api/settings/cloud/account | 43,047 | 41 |
| Request failed with status code `<n>` | 240 | 41 |
| POST /api/printers/print-bill | 584 | 40 |
| GET /api | 161 | 32 |
| POST /api/printers/print-kot | 237 | 28 |
| POST /api/printers/:id/test | 43 | 11 |
| ResizeObserver loop completed with undelivered notifications. | 18 | 11 |
| POST /api/cash-closures/:id/print | 65 | 10 |
| GET /api/tax-packs/catalog | 13 | 5 |
| POST /api/auth/recover-password/cloud/request | 5 | 4 |
| POST /api/printers/test-active | 5 | 4 |
| POST /api/settings/google-drive/connect | 4 | 4 |
| POST /api/settings/google-drive/qr-menu/generate | 4 | 3 |
| prompt() is not supported. | 34 | 2 |

Route view (`docs/data/usage-exceptions_route.csv`):

```sql
SELECT coalesce(nullIf(properties.$pathname,''), properties.http_route, '(none)') AS route,
       count() AS events,
       uniq(properties.install_ref) AS installs
FROM events
WHERE event = '$exception'
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY route
ORDER BY installs DESC, events DESC
LIMIT 15
```

| Route or pathname | Events | Installs |
|---|---:|---:|
| `/api/settings/cloud/account` | 43,047 | 41 |
| `/api/printers/print-bill` | 584 | 40 |
| `(none)` | 11,177 | 38 |
| `/pos/` | 1,099 | 38 |
| `/api` | 162 | 32 |
| `/orders/` | 434 | 28 |
| `/api/printers/print-kot` | 237 | 28 |
| `/dashboard/` | 424 | 26 |
| `/settings/` | 129 | 12 |
| `/api/printers/:id/test` | 43 | 11 |
| `/api/cash-closures/:id/print` | 65 | 10 |
| `/products/` | 60 | 6 |
| `/api/tax-packs/catalog` | 13 | 5 |
| `/api/printers/test-active` | 5 | 4 |
| `/api/auth/recover-password/cloud/request` | 5 | 4 |

Fragile areas, ranked by distinct affected installs: cloud account API 5xx (41), print routes
(print-bill 40, print-kot 28, printer test 11, cash-closure print 10), renderer network errors
(63), and printer `offline` on USB (29).

## 3. Activation funnel

Raw: `docs/data/usage-funnel.csv`, `docs/data/usage-milestones.csv`,
`docs/data/usage-app_launch_vs_setup.csv`.

**Caveat on event timestamps.** `app_launch` never precedes `setup_completed` in the window
(0 of 343 installs that have both; `usage-app_launch_vs_setup.csv`). The app sends `app_launch`
only after setup ends, so the funnel starts at `setup_completed`.

Query (`usage-app_launch_vs_setup.csv`):

```sql
SELECT
  countIf(t_launch > 0 AND t_setup > 0) AS both,
  countIf(t_launch > 0 AND t_setup > 0 AND t_launch <= t_setup) AS launch_before_or_at_setup,
  countIf(t_launch > 0 AND t_setup > 0 AND t_launch > t_setup) AS launch_after_setup
FROM (
  SELECT properties.install_ref AS install_ref,
    minIf(toUnixTimestamp(timestamp), event = 'app_launch') AS t_launch,
    minIf(toUnixTimestamp(timestamp), event = 'setup_completed') AS t_setup
  FROM events
  WHERE event IN ('app_launch','setup_completed')
    AND timestamp >= now() - INTERVAL 90 DAY
    AND properties.install_ref IS NOT NULL AND properties.install_ref != ''
  GROUP BY install_ref
)
```

Also, most milestone events are
sent later, on the first milestone check after setup, and carry `properties.backfilled = true`
(`usage-milestones.csv`: 536 of 671 installs for `first_order_created`, 475 of 625 for
`first_bill_paid`). Treat milestone timestamps as send time, not order time.

Funnel query (`usage-funnel.csv`):

```sql
SELECT
  count() AS installs_total,
  countIf(t_launch > 0) AS app_launch,
  countIf(t_setup > 0) AS setup_completed,
  countIf(t_order > 0) AS first_order_created,
  countIf(t_bill > 0) AS first_bill_paid,
  countIf(t_setup > 0 AND t_order >= t_setup) AS setup_then_order,
  countIf(t_setup > 0 AND t_order >= t_setup AND t_bill >= t_order) AS setup_then_order_then_bill,
  countIf(t_launch > 0 AND t_setup > 0 AND t_launch <= t_setup) AS launch_before_setup
FROM (
  SELECT properties.install_ref AS install_ref,
    minIf(toUnixTimestamp(timestamp), event = 'app_launch') AS t_launch,
    minIf(toUnixTimestamp(timestamp), event = 'setup_completed') AS t_setup,
    minIf(toUnixTimestamp(timestamp), event = 'first_order_created') AS t_order,
    minIf(toUnixTimestamp(timestamp), event = 'first_bill_paid') AS t_bill
  FROM events
  WHERE event IN ('app_launch','setup_completed','first_order_created','first_bill_paid')
    AND timestamp >= now() - INTERVAL 90 DAY
    AND properties.install_ref IS NOT NULL AND properties.install_ref != ''
  GROUP BY install_ref
)
```

| Step | Installs |
|---|---:|
| Active installs with any step event | 1,016 |
| `app_launch` | 704 |
| `setup_completed` | 651 |
| `first_order_created` | 671 |
| `first_bill_paid` | 625 |
| `setup_completed` then `first_order_created` (timestamps) | 366 |
| ... then `first_bill_paid` | 326 |
| `app_launch` before or at `setup_completed` | 0 |

Milestone backfill query (`usage-milestones.csv`):

```sql
SELECT event,
       coalesce(toString(properties.backfilled), 'false') AS backfilled,
       count() AS events,
       uniq(properties.install_ref) AS installs
FROM events
WHERE event IN ('setup_completed','first_order_created','first_bill_paid','first_product_created','first_receipt_printed','first_day_closed')
  AND timestamp >= now() - INTERVAL 90 DAY
GROUP BY event, backfilled
ORDER BY event, backfilled
```

| Event | backfilled | Events | Installs |
|---|---|---:|---:|
| `setup_completed` | false | 651 | 651 |
| `first_order_created` | false | 136 | 135 |
| `first_order_created` | true | 537 | 536 |
| `first_bill_paid` | false | 152 | 150 |
| `first_bill_paid` | true | 476 | 475 |
| `first_product_created` | false | 2 | 2 |
| `first_product_created` | true | 10 | 10 |
| `first_receipt_printed` | true | 9 | 9 |
| `first_day_closed` | true | 2 | 2 |

## 4. Event and route to code map

Capture is in `main/` (main process) and `frontend/src` (renderer). Line numbers at `c71c7e10`.

| Event | Emitter |
|---|---|
| `$pageview` | `frontend/src/components/analytics/PostHogBootstrap.tsx:231` (per-screen capture, throttled; screen + `settings_tab`) |
| `$exception` | `main/services/posthog.ts:870` `capturePostHogApiFailure` → `:692` `capturePostHogException` (API 5xx, mounted `main/server.ts:242`); renderer autocapture and `before_send` at `frontend/src/components/analytics/PostHogBootstrap.tsx:99-126`; error boundary `frontend/src/lib/posthog-client.ts:29` and `frontend/src/lib/report-renderer-error.ts:14` |
| `app_launch` | `main/services/telemetry.ts:476` (`sendEvent('app_launch')`), mirrored to PostHog at `main/services/telemetry.ts:226` → `main/services/posthog.ts:454` |
| `daily_ping` | `main/services/posthog.ts:614` `maybeSendPostHogDailyPing` (PostHog); collector ping `main/services/telemetry.ts:437` |
| `setup_completed` | `main/routes/auth.ts:1957` |
| `first_order_created`, `first_bill_paid`, `first_product_created`, `first_receipt_printed`, `first_day_closed` | `main/services/posthog.ts:500-508` (SQL list) and `:575` in `checkPostHogMilestones` |
| `feature_used` (`first_used`) | `main/services/usage-first-use.ts:60` → `main/services/posthog.ts:616` |
| `feature_used` (`split_checks` enabled) | `main/routes/settings.ts:2923` |
| `feature_used` (`split_checks` created) | `main/routes/bills.ts:2493` |
| `feature_used` (`custom_payment_methods` added/enabled/disabled/merged) | `main/routes/payment-methods.ts:84,125,248` |
| `printer_failed` | `main/services/posthog.ts:730` `capturePostHogPrintFailure`, called from `main/printers/thermal.ts:1969` |
| `operation_failed` | `main/services/posthog.ts:820` `capturePostHogOperationFailure`, called from `main/services/cloud-sync.ts:2528` |
| `api_slow_request` | `main/services/posthog.ts:950/974` `apiSlowRequestMiddleware`, mounted `main/server.ts:238` |
| `diagnostics_prompt_shown` / `_accepted` | diagnostics prompt in `main/` (not traced line-by-line; same PostHog client) |
| `$identify` / `$set` / `$create_alias` | `main/services/posthog.ts:448-454` (identity sync) |

Routes:

| Route | Page file |
|---|---|
| `/auth/login/` | `frontend/src/app/auth/login/page.tsx` |
| `/auth/recover/` | `frontend/src/app/auth/recover/page.tsx` |
| `/setup/` | `frontend/src/app/setup/page.tsx` |
| `/` | `frontend/src/app/page.tsx` |
| `/pos/` | `frontend/src/app/(dashboard)/pos/page.tsx` (`components/pos/ProductGrid.tsx`, `CartPanel.tsx`) |
| `/orders/` | `frontend/src/app/(dashboard)/orders/page.tsx` (`components/pos/PaymentModal.tsx`) |
| `/dashboard/` | `frontend/src/app/(dashboard)/dashboard/page.tsx` |
| `/products/` | `frontend/src/app/(dashboard)/products/page.tsx` |
| `/inventory/` | `frontend/src/app/(dashboard)/inventory/page.tsx` |
| `/expenses/` | `frontend/src/app/(dashboard)/expenses/page.tsx` |
| `/staff/` | `frontend/src/app/(dashboard)/staff/page.tsx` |
| `/customers/` | `frontend/src/app/(dashboard)/customers/page.tsx` |
| `/tables/` | `frontend/src/app/(dashboard)/tables/page.tsx` |
| `/channel-orders/` | `frontend/src/app/(dashboard)/channel-orders/page.tsx` |
| `/audit/` | `frontend/src/app/(dashboard)/audit/page.tsx` |
| `/whatsapp/` | `frontend/src/app/(dashboard)/whatsapp/page.tsx` |
| `/support/` | `frontend/src/app/(dashboard)/support/page.tsx` |
| `/kds/` | `frontend/src/app/(dashboard)/kds/page.tsx` |
| `/settings/` | `frontend/src/app/(dashboard)/settings/page.tsx` |

Settings tab components (all under `frontend/src/components/settings/`):

| Tab | Component |
|---|---|
| `store`, `general`, `orderflow` | `GeneralSettingsTab.tsx` |
| `payments` | `PaymentMethodsSettings.tsx` |
| `appearance` | `AppearanceSettingsTab.tsx` |
| `tax` | `TaxConfigurationPanel.tsx` |
| `pos` | `PosWorkflowSettingsTab.tsx` |
| `kitchen-stations` | `KitchenStationsSettingsTab.tsx` |
| `qr-menu` | `QrMenuSettingsTab.tsx` |
| `counters` | `CountersSettingsTab.tsx` |
| `kds` | `KdsSettingsTab.tsx` |
| `server-app` | `ServerAppSettingsTab.tsx` |
| `customers` | `CustomersSettingsTab.tsx` |
| `loyalty` | `LoyaltySettingsTab.tsx` |
| `discounts` | `DiscountsSettingsTab.tsx` |
| `account` | `AccountSettingsTab.tsx` |
| `privacy` | `PrivacySettingsTab.tsx` |
| `integrations` | `IntegrationsSettingsTab.tsx` |
| `online-ordering` | `OnlineOrderingSettingsTab.tsx` |
| `demo` | `DemoSettingsTab.tsx` |
| `ai` | `AiSettingsTab.tsx` |
| `sounds` | `SoundsSettingsTab.tsx` |
| `receipts-printers`, `printers` | `PrintersSettingsTab.tsx` |
| `data` | `DatabaseSettingsTab.tsx` |
| `whatsapp` | inline in `frontend/src/app/(dashboard)/settings/page.tsx:4778` |
| `mobile-access` | `MobileAccessSettingsTab.tsx` |
| `about` | `AboutSettingsTab.tsx` |
| `updates` | `UpdatesSettingsTab.tsx` |

## 5. Scope rule and labels

Denominator: **1,031** active installs.

- **MVP**: at least 50% of active installs (>= 516) **or** required by the order → pay → print flow
  (login, POS/orders, payments, receipts-printers, kds setup, setup).
- **Later**: 10% to 50% (103–515 installs), and not required by the core flow.
- **Cut**: less than 10% (< 103 installs), and not required by the core flow.

Notes:
- KDS has two distinct things: the `kds` settings tab (708 installs, mostly KOT/kitchen printer
  config) is MVP, while the standalone `/kds/` route (52 installs) is a cut candidate.
- `feature_used` is sparse (199 installs total). `custom_payment_methods` is the only feature
  above 10% (138 installs); `split_checks` sits at 9.8% enabled and 3.0% created; the `first_used`
  one-install features are cut candidates.
- `first_receipt_printed` (9 installs) and `first_day_closed` (2) are too rare to rank features
  from; they are backfilled once per install.

## Files

- `docs/data/usage-events.csv`
- `docs/data/usage-pageviews.csv`
- `docs/data/usage-settings_tabs.csv`
- `docs/data/usage-features.csv`
- `docs/data/usage-printer_failed.csv`
- `docs/data/usage-printer_failed_diag.csv`
- `docs/data/usage-operation_failed.csv`
- `docs/data/usage-operation_failed_point.csv`
- `docs/data/usage-exceptions_message.csv`
- `docs/data/usage-exceptions_route.csv`
- `docs/data/usage-funnel.csv`
- `docs/data/usage-milestones.csv`
- `docs/data/usage-app_launch_vs_setup.csv`
- `docs/data/usage-active_installs.csv`
- `docs/data/usage-range.csv`
