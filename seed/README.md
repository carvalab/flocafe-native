# FloCafe year seed (bench/data/flo-1y.db)

Deterministic one-year database of a medium cafe for benches, soak tests and
oracle tests. The schema comes from FloCafe's own `initDatabase()` migration
path, read from `FLOCAFE_DIR` (read only, current commit `78635ea7`, schema
v161). `build.sh` copies `main/`, `shared/`, `package.json` and `tsconfig.json`
into `bench/data/flocafe-src/` and runs the generator there with tsx. It never
edits FloCafe and never runs git in `FLOCAFE_DIR`.

## Build

```bash
bash seed/build.sh
```

Builds `bench/data/flo-1y.db` (git-ignored) and
`bench/results/seed-summary.json`. Runs under a systemd scope with
`MemoryMax=2G`, `MemorySwapMax=0` and `node --max-old-space-size=1536`.
Memory stays flat (one transaction per day, cached prepared statements, GC and
event-loop tick each day). Set `SEED_DAYS=30` for a quick partial build.

## Check

```bash
bash seed/check.sh
```

Checks schema version against FloCafe's current target, `integrity_check`,
FloCafe's schema health report, deterministic row counts and revenue across two
builds, then starts FloCafe's HTTP server on a copy of the DB (no window) and
compares `/api/orders`, `/api/reports/summary` and `/api/reports/sales` with SQL
sums on two dates.

## Staff and PINs

All five staff have a bcrypt PIN in `users.pin_hash`. Owner and manager can
approve discounts and refunds; the other roles are cashier, server and chef.

| Role | Name | Email | PIN |
|---|---|---|---|
| owner | Maya Thompson | owner@demo.local | 4321 |
| manager | Daniel Ruiz | manager@demo.local | 2468 |
| cashier | Sofia Chen | cashier@demo.local | 1357 |
| server | Liam Patel | server@demo.local | 8642 |
| chef | Noah Kim | chef@demo.local | 9753 |

The owner password for `POST /api/auth/login` is `bench-pass-123` (also set for
the other staff accounts).

## Profile

- 365 days, 2025-12-16 to 2026-12-15, timezone UTC, USD, country US.
- About 150 orders/day (weekdays 138, weekends 180, mild seasonal wave).
- 10 categories, 120 products, 72 variants, 4 addon groups, 13 addons.
- 15 tables in 2 areas (Main, Patio), 800 customers, one custom payment method
  (`Meal Voucher`), one community US tax pack (7.5%) with taxed service and
  packaging charges.
- Payment mix: cash 45%, card 45%, Meal Voucher 10%; ~8% discounted orders,
  ~5% split checks (dine-in, two guest bills), ~3% cancelled orders, ~2% refunds,
  ~75% receipts printed.

Exact row counts, revenue, DB size, build time and peak RSS are in
`bench/results/seed-summary.json`; the method and table list are in
`docs/seed.md`.
