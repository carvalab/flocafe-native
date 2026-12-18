# Frame-time gate (slice A4)

Contract: `docs/spec/ux-polish.md` A4 and `docs/spec/native-ui.md` Proof. The committed test is `app/zz-perf.test.tsx`. It drives the real app (`App.tsx`, 1280x800) on a target with the performance monitor:

```sh
go tool nsgo test -target linux -fps -v -run 'TestTSX/zz-perf'
```

The test skips itself on CI (the small demo DB) and says so in its name: `perf interactions skipped: 1-year DB not present (app/testdata/flo.db has N products, need the 1-year seed: ...)`).

## Interactions, between `PERF_MARK` console markers

1. `scroll-products`: scroll the POS product grid with 200 products (3 rounds of +700/-700 pt).
2. `add-12-lines`: add 12 lines to the cart (12 visible seeded products without variants or add-ons, one press each).
3. `open-payment`: open payment (`id:pay`).
4. `scroll-orders`: scroll the orders list with 500 orders (30-day range, first page of 20 plus 24 `Load more` presses = 500 rows, then 3 rounds of -1600/+1600 pt).
5. `open-ticket`: open a 40-line ticket (an order created by `startOrder` with 40 simple products on the last table, found by order number in the orders search, opened from the row).

Each phase ends with a 1.2 s real-time hold so the 1 Hz monitor logs a line for the frames of that interaction (the test runs on a manual clock, so `app.wait` returns at once). `-v` prints the `PERF_MARK` lines in order with the timestamped `perf fps` lines.

## Environment

- Host: this workstation, Linux, Xvfb `:173` (1400x900x24), `GDK_BACKEND=x11 GSK_RENDERER=cairo GDK_SCALE=1 GDK_DPI_SCALE=1`, `go tool nsgo test -target linux -fps -v -run TestTSX/zz-perf`, each run under `systemd-run --user --scope -p MemoryMax=3G -p MemorySwapMax=0`.
- Date: 2026-12-18, 18:06-18:13 -03.
- Data: a local copy of `bench/data/flo-1y.db` (807 MB, 54,857 orders, 120 products) migrated to schema v162 by FloCafe's `app/scripts/flocafe-migrate-db.ts` because the app refuses v161, placed at `app/testdata/flo.db` (git-ignored; restored by `app/scripts/copy-db.sh`). The test seeds 80 simple Bakery products to reach 200 and creates the 40-line order in its temp copy of the DB.
- Load average at the start of each run (1, 5, 15 min):

| Run | Load average |
|---|---|
| 1 | 4.44, 2.76, 2.46 |
| 2 | 2.45, 2.51, 2.39 |
| 3 | 3.59, 2.95, 2.56 |
| 4 | 2.56, 2.74, 2.52 |
| 5 | 1.56, 2.43, 2.43 |

## Readings

Reading per interaction = the 1 s `perf fps` line with the largest frame mean inside the interaction's marker window (its peak second); its `frame` value is the mean frame time and its `p95` value is the 95th percentile the monitor prints. Both are in milliseconds. The rolling monitor window is 120 frames (2 s at 60 Hz), so the first line of a phase still carries a few frames from the setup before it and later idle lines are lower.

| Interaction | Mean, per run (ms) | Mean avg / max (ms) | p95, per run (ms) | p95 avg / max (ms) |
|---|---|---:|---|---:|
| `scroll-products` | 0.98, 3.25, 3.99, 3.27, 3.41 | 2.98 / 3.99 | 4.47, 27.20, 31.39, 27.19, 27.05 | 23.46 / 31.39 |
| `add-12-lines` | 0.14, 0.17, 0.16, 0.15, 0.21 | 0.17 / 0.21 | 0.69, 0.84, 1.14, 1.48, 1.79 | 1.19 / 1.79 |
| `open-payment` | 0.38, 0.40, 0.32, 0.28, 0.33 | 0.34 / 0.40 | 1.69, 1.75, 1.76, 1.68, 1.82 | 1.74 / 1.82 |
| `scroll-orders` | 0.08, 0.07, 0.08, 0.08, 0.11 | 0.08 / 0.11 | 0.03, 0.02, 0.02, 0.03, 0.02 | 0.02 / 0.03 |
| `open-ticket` | 0.72, 0.71, 0.71, 0.73, 0.74 | 0.72 / 0.74 | 0.04, 0.02, 0.03, 0.03, 0.03 | 0.03 / 0.04 |

These are the first recorded baseline for this gate. The spec gate is: frame p95 must not get worse than this baseline. Other evidence: `/tmp/evidence/ux/a4/perf-run-1..5.log` and `/tmp/evidence/ux/a4/load-1..5.txt` (temporary, not committed).

## Limits and the local DB workaround

- The 1-year DB copy is not in git. `app/internal/testdb/users.go` (`SeedServerUser`, outside this slice's files) inserts `user-demo-server` with `INSERT OR REPLACE`; on the 1-year seed `usr-server` already has `server@demo.local`, so REPLACE deletes `usr-server` and trips the `orders.user_id` foreign key (`seed server user: FOREIGN KEY constraint failed`). For these runs the local copy had `UPDATE users SET email='server-1y@demo.local' WHERE id='usr-server'`. Fixing `SeedServerUser` to skip or update an existing server user would remove this step.
- The 1-year seed is schema v161; the app requires v162. The local copy was migrated with FloCafe's own script (`npx tsx app/scripts/flocafe-migrate-db.ts` from `FLOCAFE_DIR`, `FLO_E2E_DB_PATH=<copy>`).
- Run 1 had a lower scroll-products peak than runs 2-5 (load average 4.44 at its start from other workers); the per-run values are shown so the spread is visible.
- The monitor prints `p95` over its rolling 120-frame window; occasional layout frames show in `p99`/`max` (for example open-ticket had mean 0.72 ms, p95 0.04 ms, p99 12.6 ms, max 69 ms in run 1).
- Not checked: macOS and Windows frame times (Linux target only here).
