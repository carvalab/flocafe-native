# 30-minute memory soak: FloCafe Electron vs the NSGo MVP

Measures how the memory of each app changes over a 30-minute scripted shift on
the same 1-year FloCafe database, hidden on Xvfb, one app at a time. The
question from the owner: does Electron grow towards 2 GB while the native MVP
stays flat? The numbers below are what the harness measured; the chart is
generated from the same CSV files.

![Total PSS over the 30-minute shift](img/soak.svg)

## Reproduce

```bash
# one app at a time, each under MemoryMax=3G
bash bench/soak/run.sh mvp 30 <repo>/bench/data/flo-1y.db
bash bench/soak/run.sh electron 30 <repo>/bench/data/flo-1y.db
python3 bench/soak/chart.py --db-label flo-1y
```

`bench/soak/run.sh <electron|mvp> <minutes> <db>` copies the DB, starts the
app hidden on a fresh Xvfb display under `systemd-run --user --scope -p
MemoryMax=3G -p MemorySwapMax=0`, drives the shift, samples memory every 30 s
and writes:

- `bench/results/soak-<app>-<db-label>.csv`: samples.
- `bench/results/soak-<app>-<db-label>.json`: loops, errors, DB, `free -m`,
  DB-copy adjustments, `capped`.
- `bench/results/soak-summary.json` and `docs/img/soak.svg`: from
  `bench/soak/chart.py`.

## Method

### Scripted shift (the same business steps in both apps)

Sign in once at start, then loop until the time ends:

1. open table 1 through the POS table picker;
2. sell 3 to 5 items: 3 + (loop % 3) units of the first product card that adds
   directly to the cart;
3. pay cash;
4. open Order history;
5. open Dashboard;
6. back to POS.

- **Electron driver**: `bench/soak/drive-electron.mjs`, over CDP with
  Playwright `connectOverCDP` and DOM clicks on a 10 ms poll, like
  `bench/electron/flow.mjs`. Sign-in is `bench/electron/probe.mjs`: owner
  login through `/api/auth/login`, token in `localStorage`, navigate to
  `/pos/`. Pay: Place Order, Cash, wait for "Payment recorded!", Done.
- **MVP driver**: `bench/soak/drive-mvp.py`, over `go tool nsgo mcp` (the
  automation-enabled dev build, the same means as `bench/mvp/flow-dev.py`;
  the release binary has no automation agent). Sign-in is the owner's PIN
  keypad (PIN 1234 is set on the DB copy). Pay: Pay, Cash, tendered 100000,
  Complete payment.
- Loops and errors are counted by the driver. An error is an exception in the
  shift (a missing or late screen); after 3 consecutive errors the driver
  stops. Each driver writes its loop count and error samples after every loop.

### Hidden, capped, sampled

- **Hidden**: Xvfb 1280x1024x24 without a window manager, a fresh display per
  run. Electron: `FLO_E2E_HIDDEN_WINDOW=1`, `--ozone-platform=x11`,
  `WAYLAND_DISPLAY` unset (without it Electron picked the local Wayland
  session). MVP: `GDK_BACKEND=x11`. Nothing appears on the owner's screen.
- **Cap**: every app run is a `systemd-run --user --scope -p MemoryMax=3G -p
  MemorySwapMax=0` scope. Electron's main process moves itself into an
  uncapped `app-flo-desktop-<pid>.scope` (Chromium's systemd integration);
  `run.sh` writes its pid back into the capped scope as soon as it listens on
  its port. The MVP scope holds the mcp/dev tooling and the app.
- **Sampling** (`bench/soak/sample.py`): one sample at app start, then every
  30 s from the sign-in instant, plus one at stop. Per app process: `Pss`,
  `Rss`, `Swap` from `/proc/<pid>/smaps_rollup`; the process count; the
  scope's `memory.current` and `memory.peak` in bytes from the cgroup. For
  Electron the app processes are all processes in the scope; for the MVP they
  are the processes whose executable is `app/.nsgo/dev/linux/app` (the dev
  tooling in the scope is not counted in PSS, only in the scope totals).
- **Summary** (`chart.py`): `start` is the first sample at or after sign-in,
  `5 min` the sample nearest 300 s, `end` the last sample, `peak` the highest
  PSS, `slope` the least-squares slope of PSS against minutes times 10 (MB per
  10 min).

## Setup

- **Machine**: Linux kernel 7.3.6-15-omarchy, AMD Ryzen 5 5600H (12 threads),
  13.5 GiB RAM, 20.2 GiB swap. Other sessions and builds were running on the
  machine during the runs; `free -m` at start and end is in each run JSON.
- **Electron app**: FloCafe at `78635ea7` (app version 3.18.0), production
  build (`npm run build:frontend && npm run build`) in `~/flocafe-bench`, a
  copy of the read-only `FLOCAFE_DIR`; Electron 45.6.1; Node v26.13.0.
- **MVP app**: `app/` at `0a355d6` on this branch; NSGo
  `v0.6.1-nightly.20261215.0.20261216011704-1c9ca1f5b325`, run as
  `go tool nsgo mcp` (dev build, `CGO_ENABLED=0`).
- **DB**: `<repo>/bench/data/flo-1y.db` (read only,
  806.5 MiB, schema v161, 54,857 orders, 2025-12-16 to 2026-12-15). Each run
  copies it with `cp --reflink=auto`; the source is never opened by the apps.
  The data ends yesterday, so "today" views are empty for both apps; the
  Orders and Dashboard screens still open on their default range.
- **Copy adjustments** (on the copy only; recorded in each run JSON under
  `db_adjustment`):
  - Electron: `settings.billing_type` set to `prepaid`. The seed stores
    `postpaid`; the scripted shift pays cash at the point of sale, as FloCafe
    does on the dev DB. With `postpaid`, Place Order creates an unpaid order
    and the prepaid cash modal never opens.
  - MVP: 8 FTS5 triggers dropped (`orders_search`, `customers_search`,
    `audit_log`). The MVP's Go sqlite driver had no fts5 module, so every
    order insert failed with `no such module: fts5`: an app bug. It is fixed
    on `mvp-analysis` in `29d962e` (`store/db.go` now calls
    `sqlite3.AutoExtension(fts5.Register)`); this branch's `app/` is older and
    was not changed. The MVP never queries the FTS index; the FTS tables stay
    in the DB.
  - Electron: `settings.billing_type` set to `prepaid` on the copy, because
    the seed stores `postpaid` and the shift pays cash at the point of sale.
- **MVP screens in this branch**: the Orders and Dashboard routes render the
  `ComingSoon` placeholder (`pocket/mvp-orders-history-dashboard-3d18be` is
  not merged yet). The loop still opens both routes and returns to POS.
- **Flow difference**: Electron pays through the prepaid checkout modal (two
  extra steps); the MVP pays through its single Payment screen.
- **Electron first-run hiccups on the 1-year DB** (handled by the harness):
  the app needs about 22 s to bind its server and create the window (the
  807 MiB integrity check); Chromium's first-run cache clear crashed and
  restarted the network service in some launches, leaving the hidden window
  stuck at `/`. `bench/soak/wait-page.mjs` waits for the page to mount and,
  when it stays at the root URL, navigates it once over raw CDP; `run.sh`
  restarts the app up to 3 times if the page still does not mount.

## Results

Both apps on a copy of `flo-1y.db`, 30 minutes each, 0 errors, not capped.
PSS is the sum of `Pss` over the app's processes (MB, 1 MB = 1024 kB from
`/proc`). The 1-year DB is 807 MiB; both apps start with it copied fresh.

| Metric | MVP (NSGo) | FloCafe Electron |
|---|---:|---:|
| Loops done | 751 | 341 |
| Errors | 0 | 0 |
| Processes at sign-in / at end | 1 / 1 | 7 / 7 |
| App launch to signed in at POS | 5 s | 53 s (807 MiB DB start and page recovery) |
| PSS at sign-in (start) | 240.9 MB | 450.0 MB |
| PSS at 5 min | 253.5 MB | 758.2 MB |
| PSS at 30 min (end) | 275.6 MB | 1034.1 MB |
| Peak PSS | 275.6 MB at 30.0 min | 1075.8 MB at 28.5 min |
| Growth from start to end | +34.7 MB | +584.1 MB |
| Slope, least squares | +9.88 MB / 10 min | +134.10 MB / 10 min |
| Scope `memory.peak` (whole cgroup) | 1532.4 MB | 1804.9 MB |
| 3 GB cap hit | no | no |
| Samples (30 s) | 61 | 62 |
| `free -m` used before / after the run | 6677 / 6731 MB | 6642 / 7548 MB |

What the numbers say:

- **Electron grew.** PSS rose from 450.0 MB at sign-in to 1034.1 MB
  at 30 minutes, peak 1075.8 MB at 28.5 minutes: about
  584.1 MB more in half an hour, a least-squares slope of
  +134.1 MB per 10 minutes. The curve rises with steps (payments and
  page loads) and dips, so the slope is an average, not a constant rate.
- **It did not reach 2 GB in 30 minutes.** Peak PSS was 1075.8 MB. The
  whole cgroup (app processes plus page cache of the 807 MiB DB) peaked at
  1804.9 MB and stayed under the 3 GB cap: no OOM kill, `capped` is false.
  Whether the line keeps rising to 2 GB after 1 or 3 hours is not measured here.
- **The MVP stayed much smaller and almost flat.** PSS went from 240.9 MB to
  275.6 MB in 30 minutes, slope +9.9 MB per 10 minutes,
  with one process the whole time. It is not perfectly flat: it creeps up by
  about 34.7 MB, and the end is also the peak. 30 minutes cannot
  tell a slow leak from caches warming up; several hours would.
- Electron did about 341 loops and the MVP about 751 loops in 30 minutes,
  both with 0 errors. The MVP loop is faster (no browser, less UI per step).
- The MVP scope `memory.peak` (1532.4 MB) is not app memory: the scope held the
  `nsgo` dev tooling and the DB copy's page cache; the app's own PSS is the
  1-process number above. Electron's scope numbers are all app processes plus
  page cache (its `memory.peak` exceeds the PSS sum).

### Runs and timeline (local time, 2026-12-16)

- 20:15:56 → 20:46:54 Electron on `flo-1y.db`: 341 loops, 0 errors. Launch 1;
  53 s from launch to signed in (22 s DB integrity check, hidden page stuck at
  `/` and navigated once by `wait-page.mjs`, probe login).
- 20:47:23 → 21:17:30 MVP on `flo-1y.db`: 751 loops, 0 errors. Launch 1.
- 20:14:48 the MVP was started first in the pair, but its start failed with
  `wait: timeout: nothing matches "id:table-1"` after sign-in and the chain
  went on to Electron; the 30-minute MVP run above is the second start.
- 19:53:04 a previous MVP run was stopped at minute 22: its CSV had no memory
  rows. Cause: the sampler read the scope name from a work-dir file that only
  the Electron branch wrote (added for the Electron launch retries), so the
  MVP sampler looked in a nonexistent scope. Fixed in `a6f97d9` (write the unit
  file in both branches, fall back to `--unit`) and the run restarted at
  20:14:48.



## What this does not prove

- Not a real display session: both apps rendered on Xvfb without a window
  manager. Electron ran on X11 Xvfb, not in the owner's Hyprland/Wayland
  session with GPU acceleration.
- Linux x64 only. Windows and macOS were not run.
- 30 minutes only: no days of uptime, no multi-day data growth, no
  multi-device traffic.
- The MVP was measured on the automation-enabled dev build over `nsgo mcp`,
  not on the release binary.
- The MVP's Orders and Dashboard screens are placeholders in this branch.
- The Electron copy ran with `billing_type=prepaid`; the MVP copy ran without
  the 8 FTS triggers. Both are recorded in the run JSONs.
- PSS is the sum of `Pss` over the app's processes: shared libraries are split
  between processes. The cgroup `memory.current`/`memory.peak` also count page
  cache, and for the MVP the dev tooling in the same scope.
- No heap snapshot or allocation trace: a rising line shows growth during this
  shift, not its cause, and a flat line does not prove the absence of a leak
  in longer use.

## Files

```
bench/soak/run.sh            one app: DB copy, Xvfb, capped scope, driver, sampler, JSON
bench/soak/sample.py         30 s PSS/RSS/swap + cgroup memory sampler (stdlib)
bench/soak/drive-electron.mjs  Electron shift over CDP (DOM clicks, 10 ms polls)
bench/soak/drive-mvp.py      MVP shift over go tool nsgo mcp (imports Mcp from bench/mvp/flow-dev.py)
bench/soak/wait-page.mjs     waits for the Electron window page; recovers a page stuck at "/"
bench/soak/chart.py          summary JSON + SVG chart (stdlib)
bench/results/soak-<app>-<db>.csv   samples
bench/results/soak-<app>-<db>.json  loops, errors, DB info, free -m, adjustments
bench/results/soak-summary.json     start, 5 min, end, peak, slope, loops, errors
docs/img/soak.svg            both apps on one chart, total PSS in MB over minutes
```
