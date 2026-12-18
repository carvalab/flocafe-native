# Desktop app benchmark: FloCafe Electron baseline and NSGo TSX MVP

The same `bench/measure.sh` and machine measure the Electron app and the NSGo
TSX MVP in `app/`, each on a fresh copy of `FloCafe's flo.db`.

## Machine

| | |
|---|---|
| OS | Linux, kernel 7.3.6-15-omarchy |
| CPU | AMD Ryzen 5 5600H with Radeon Graphics, 12 threads |
| RAM | 13.5 GiB |
| Node | v26.13.0 |

## What was measured

- App: FloCafe `c71c7e10` (upstream/main), production build (`npm ci`, `npm run build:frontend`, `npm run build`), Electron 45.6.1.
- Build was made in a separate detached checkout, not in `FLOCAFE_DIR`.
- Data: `bench/data/flo.db`, a copy of `FloCafe's flo.db` (source never touched). Each run gets a fresh copy in a throwaway `userData` dir. The copy has `owner@demo.local` password reset with bcrypt so the probe can log in.
- Window: hidden (`FLO_E2E_HIDDEN_WINDOW=1`), no window on the owner's screen. Network probes off: `FLO_E2E_SKIP_OPTIONAL_NETWORK=1`, `FLO_MATRIX_OFFLINE=1`.
- Runs: 7 cold starts per metric; table shows median and min-max.
- Readiness: the app's hidden Electron window rendered `/pos/` with `pos-product-grid` and `cart-shell` visible. Probe logs in via `/api/auth/login` with the copy's owner, sets the session in `localStorage`, navigates to `/pos/`.
- Cold start: spawn time to the probe's ready timestamp (ms).
- Memory: sum of `Pss` from `/proc/<pid>/smaps_rollup` over the whole process tree, at ready and 10 s after ready; process count of that tree.
- Idle CPU: `/proc/<pid>/stat` utime+stime of the process tree over 30 s after the 10 s settle, as percent of one core. Wakeups: voluntary + nonvoluntary context switches of the tree over the same 30 s.
- Flow: on the same run, after idle: open table through the POS table picker, click the first product 10 times, Place Order, Cash, Confirm Payment, wait for "Payment recorded!". Hidden windows throttle Playwright actionability checks, so the flow sends DOM clicks and polls on a 10 ms timer; times are app handler + render + API time.
- Install size: sum of file bytes for the folder that would ship (dist, frontend/out, assets, package.json, production `node_modules`, Electron runtime) and, separately, `electron-builder --linux dir` output.

## Results (7 runs, median and min-max)

| Metric | Median | Min - Max |
|---|---:|---:|
| Cold start to ready (ms) | 1765 | 1695 - 1991 |
| PSS at ready (kB) | 486634 | 483588 - 488881 |
| PSS 10 s after ready (kB) | 517915 | 514873 - 521012 |
| Process count at ready / 10 s | 6 / 6 | 6 / 6 |
| Idle CPU over 30 s (% of one core) | 4.23 | 4.17 - 4.27 |
| Wakeups over 30 s (ctx switches) | 1966 | 1930 - 2049 |
| Wakeups per second | 65.53 | 64.32 - 68.30 |
| PSS after flow (kB) | 477127 | 474492 - 479622 |
| Process count after flow | 6 | 6 - 6 |

PSS values are kB (1024-byte) from `/proc`. 486634 kB is about 475 MiB.

### Flow steps (ms)

| Step | Median | Min - Max |
|---|---:|---:|
| Open table | 14 | 14 - 14 |
| Add 10 items | 53 | 51 - 70 |
| Pay (open modal + Cash + confirm) | 460 | 433 - 476 |
| of which open checkout modal | 19 | 18 - 22 |
| of which select Cash / wait for preview | 311 | 304 - 313 |
| of which confirm payment to recorded | 129 | 103 - 145 |
| Flow total (connect included) | 612 | 585 - 627 |

### Install size

| Part | MB |
|---|---:|
| dist | 14.49 |
| frontend/out | 19.26 |
| assets | 0.24 |
| package.json | 0.09 |
| production node_modules | 159.44 |
| Electron 45.6.1 runtime | 274.43 |
| **Shipping folder total** | **467.94** |

`electron-builder --linux dir --publish never`: built `release/linux-unpacked` in 6.0 s, **369.01 MB** (flocafe binary 224.54 MB, resources 94.66 MB, locales 7.64 MB). Status and breakdown: `bench/results/electron-install-size.json`.

This first attempt in the 7-run command waited on a stale lock left by a killed 1.5 s timeout test; after the lock expired, `sizes.mjs` ran in 6 s and wrote the result above.

## MVP (NSGo TSX) results

- App: `app/` at `e3a5519` (NSGo v0.6.1-nightly.20261215.0.20261216011704-1c9ca1f5b325, `nsgo-tsx` local checkout). No app file was changed; no readiness hook was added.
- Build: `nsgo build -target linux_x64 -installers=false` on a scratch copy of `app/` and `printer/`. The copy adds `licenses.unknown: warn` to `nsgo.yaml`, because the local replace module `flocafe-nsgo/printer` has no license text and the build refused it. Binary is stripped: 50,045,191 bytes (47.73 MB).
- Data: fresh copy of `FloCafe's flo.db` per run at `FLO_DB`, empty `FLO_TICKET_DIR` per run. Source DB is never written. HOME and XDG dirs are shared with the session (see below).
- Window: Xvfb 1280x1024x24 with no window manager, `GDK_BACKEND=x11`, software rendering (MESA EGL reports no DRI3 device). Nothing appears on the owner's screen.
- Readiness: `bench/mvp/probe.py` grabs the Xvfb framebuffer and exits 0 when the Tables heading band and the first table row band both carry ink (3199 and 1575 dark pixels on the settled screen). Pillow grab is 13-18 ms, poll sleep 5 ms, so ready has up to about 20 ms probe latency.
- Memory, idle CPU, wakeups: same `/proc` method as the Electron baseline, process tree of the single app process.
- Flow: not measured on the release binary. The release build has no automation agent (`nsgo dev -automation` is dev-only; `-release` with `-automation` is refused). A separate dev-build flow over `nsgo mcp` was measured, see below.

### Side by side (7 runs, median and min-max)

| Metric | Electron | NSGo MVP | Electron / MVP |
|---|---:|---:|---:|
| Cold start to ready (ms) | 1765 (1695 - 1991) | 376 (310 - 399) | 4.7x faster |
| PSS at ready (kB) | 486634 (483588 - 488881) | 188532 (188420 - 189305) | 2.6x less |
| PSS 10 s after ready (kB) | 517915 (514873 - 521012) | 188480 (188284 - 189309) | 2.7x less |
| Process count at ready / 10 s | 6 / 6 | 1 / 1 | 6x fewer |
| Idle CPU over 30 s (% of one core) | 4.23 (4.17 - 4.27) | 0 (0 - 0.03) | at or above 140x less |
| Wakeups over 30 s | 1966 (1930 - 2049) | 0 (0 - 2) | at or above 980x fewer |
| Wakeups per second | 65.53 (64.32 - 68.30) | 0 (0 - 0.07) | not meaningful at zero |
| Flow total (ms) | 612 | not measured on release binary | - |
| PSS after flow (kB) | 477127 (474492 - 479622) | not measured | - |
| Shipping folder (MB) | 467.94 | 47.85 (dist folder) | 9.8x smaller |
| Unpacked Linux folder (MB) | 369.01 (`electron-builder --linux dir`) | 47.73 (release binary, dist folder 47.85) | 7.7x smaller |
| App executable alone (MB) | 224.54 (`flocafe`) | 47.73 (`app`) | 4.7x smaller |

PSS in kB (1024-byte) from `/proc`. The MVP PSS of about 184 MiB includes the GTK 4 and WebKitGTK libraries the binary loads (seen in its strings) and shared GL/X11 libraries.

### Setup differences to keep in mind

- Electron ran in the owner's real session with the window hidden by the app flag (`show: false`). The MVP ran under Xvfb with no window manager and no DRI3 device (software rendering). Cold start, PSS and idle CPU of the MVP include that software renderer; they are not a GPU-hardware measurement.
- Readiness differs: Electron waited for DOM selectors in a hidden renderer; the MVP probe waits for painted pixels in the Xvfb framebuffer. The MVP probe adds up to about 20 ms of grab and poll latency.
- Electron used a fresh throwaway `userData` dir per run; the MVP uses only a fresh DB and ticket dir. A first attempt with a fresh `HOME` and XDG dirs per run cost about 0.4 s extra (717, 689 ms fresh against 316, 320, 301 ms shared), from fontconfig/GTK cache rebuild; the Electron runs did not pay that, so the MVP runs keep the session HOME.
- The Electron baseline built the production Electron app. The MVP ran the `nsgo build` release binary (TSX compiled ahead). A plain `CGO_ENABLED=0 go build -trimpath -ldflags='-s -w'` binary was 53.76 MB and started in 374-382 ms in a smoke probe.

### MVP flow on the dev build (7 runs, all ok)

`bench/mvp/flow-dev.sh` drives `nsgo dev -automation` through `go tool nsgo mcp` on Xvfb display :82. Times are MCP call round trips; each automation call waits for the app to settle (about 100 ms), so these numbers include automation overhead and are not directly comparable to the Electron CDP flow.

| Step | Electron (ms) | MVP dev build (ms) |
|---|---:|---:|
| Open table | 14 (14 - 14) | 151.12 (147.39 - 165.00) |
| Add 10 items | 53 (51 - 70) | 1120.77 (1119.74 - 1141.21) |
| Pay total | 460 (433 - 476) | 653.84 (643.30 - 664.74) |
| of which open checkout / pay screen | 19 (18 - 22) | 121.82 (121.34 - 136.76) |
| of which cash amount | 311 (304 - 313) | 388.45 (381.82 - 395.03) |
| of which confirm to recorded | 129 (103 - 145) | 140.13 (132.95 - 151.21) |
| Flow total | 612 (585 - 627) | 1926.22 (1912.48 - 1978.35) |

Each MVP dev run recorded one bill, one order and an 841-byte ticket in the run's DB copy and ticket dir.

### MVP sizes and cross builds

| Item | MB | Notes |
|---|---:|---|
| Release binary | 47.73 | `nsgo build -target linux_x64 -installers=false` |
| dist folder | 47.85 | binary, `THIRD_PARTY_NOTICES.txt`, `.desktop` |
| `.deb` | 19.14 | full `nsgo build -target linux_x64` with installers, 14.68 s |
| Arch `.pkg.tar.gz` | 19.14 | same build |
| AppImage | 20.24 | same build, plus 0.20 MB `.zsync` |
| Windows amd64 | 55.46 | `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w'` |
| macOS arm64 | 50.02 | `GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags='-s -w'` |

Cross builds used the plain `go build` fallback, not `nsgo build` packaging, and were not run. Status and errors: `bench/results/mvp-install-size.json`.

## Harness

```
bench/measure.sh <name> -- <start command>   # generic driver
bench/electron/run.sh                        # 7 runs + install sizes, writes bench/results/electron-*.json
bench/electron/prepare.sh                    # per-run hook: copy DB, reset password
bench/electron/launch.sh                     # start command: exec Electron hidden
bench/electron/probe.mjs                     # readiness probe
bench/electron/flow.mjs                      # flow driver
bench/electron/sizes.mjs                     # install size + electron-builder dir

bench/mvp/run.sh                             # 7 runs + sizes, writes bench/results/mvp-*.json
bench/mvp/build.sh                           # nsgo build -target linux_x64 on a scratch copy
bench/mvp/prepare.sh                         # per-run hook: copy DB, ticket dir
bench/mvp/launch.sh                          # start command: exec release binary on Xvfb
bench/mvp/probe.py                           # readiness probe: Xvfb framebuffer bands
bench/mvp/meta.mjs                           # app and build metadata
bench/mvp/sizes.mjs                          # binary, dist, NSGo packages, cross builds
bench/mvp/flow-dev.sh, bench/mvp/flow-dev.py # dev-build flow over nsgo mcp
```

Files:
- `bench/results/electron-baseline.json`: all 7 runs, summary, machine and app metadata.
- `bench/results/electron-install-size.json`: shipping folder breakdown and electron-builder result.
- `bench/results/mvp-baseline.json`: all 7 MVP runs and summary.
- `bench/results/mvp-install-size.json`: MVP sizes, package build and cross builds.
- `bench/results/mvp-dev-flow.json`: 7 dev-build flow runs and summary.

Run it:
```bash
FLO_APP_DIR=$HOME/flocafe-bench bash bench/electron/run.sh
FLO_SRC_DB=$HOME/Work/FloCafe/flo.db bash bench/mvp/run.sh
bash bench/mvp/flow-dev.sh
```
`FLO_APP_DIR` must point at a built FloCafe checkout (`npm ci`, `npm run build:frontend`, `npm run build`). `FLO_SRC_DB` defaults to `FloCafe's flo.db`.

### Probe contract (for NSGo later)

`bench/measure.sh` knows nothing about FloCafe. Every app plugs in through environment variables:

| Variable | Contract |
|---|---|
| `BENCH_PROBE` (required) | Command run once after the app starts. It blocks until ready, exits 0 when ready, nonzero on failure. |
| `BENCH_READY_FILE` | Passed to the probe. Optional: write the ready epoch ms (e.g. `Date.now()`) to this file at the instant readiness holds. If absent, exit time is used. |
| `BENCH_DEADLINE_MS` | Epoch ms deadline for readiness. |
| `BENCH_START_MS` | Epoch ms when the app was spawned. |
| `BENCH_RUN_DIR` | Per-run scratch dir (throwaway profile/data). |
| `BENCH_RUN_INDEX` | 1-based run number. |
| Start command (after `--`) | Must `exec` the app process so the spawned pid is the app root and its process tree is the app. |
| `BENCH_PREPARE` | Optional hook run before each start (copy DB, seed profile). Gets `BENCH_RUN_DIR`. |
| `BENCH_FLOW` | Optional flow command run after idle. Writes JSON `{ "steps": { "<name>": ms }, "total_ms": ms }` to `BENCH_FLOW_OUT`. A failed flow is recorded in the run JSON without failing the memory/idle metrics. |
| `BENCH_RUNS` | Number of runs (default 7). |
| `BENCH_SETTLE_MS` / `BENCH_IDLE_MS` | 10 s settle and 30 s idle defaults. |
| `BENCH_WORK_ROOT` / `BENCH_OUT` | Scratch root and result JSON path. |
| `BENCH_META_FILE` | Optional JSON metadata attached to the result. |

Metrics in the result JSON: `ready_ms`, `pss_ready_kb`, `processes_ready`, `pss_settled_kb`, `processes_settled`, `idle_cpu_pct`, `idle_wakeups`, `idle_wakeups_per_s`, flow steps, `pss_after_flow_kb`.

For NSGo: point `BENCH_PROBE` at an NSGo probe that exits 0 when its window shows the POS/orders screen (same readiness definition), make its start command `exec` the NSGo binary with a fresh profile dir from `BENCH_RUN_DIR`, and reuse `prepare.sh`'s DB-copy idea with its own data path. Reuse the same flow step names where the flow is the same (`open_table_ms`, `add_10_items_ms`, `pay_ms`, `total_ms`).

## What was not measured

- Only Linux x64. Windows and macOS are not measured (no hardware here).
- Readiness is DOM ready in a hidden window. First-paint/compositor cost on a visible window is not measured; hidden windows also skip some drawing.
- Cold start includes the probe's CDP connect, login API call, and client navigation to `/pos/`; it is not a pre-authenticated session.
- Wakeups are context switches from `/proc/<pid>/status`, not per-timer wakeups. Idle CPU on a shared machine includes any Electron background timers (service worker, polling); 4.2% of one core is what the app burned here.
- Flow memory is PSS after the success modal is visible; it was not forced through GC.
- Flow is specific to this FloCafe build/DB: single table, first product, prepaid Cash checkout. Addon/variant paths, discounts, refunds, printing and multi-table flows are not measured.
- Install size is apparent file bytes, not compressed installer size, and not `.deb`/AppImage. Only the unpacked Linux `dir` output was built; AppImage/deb/rpm/snap were not built.
- `/tmp` on this machine rejects writes after about 4 MB (disk quota exceeded), so the separate checkout was made at `~/flocafe-bench` instead of `/tmp/flocafe-bench`. The worktree came from `FLOCAFE_DIR` at `c71c7e10` and was removed after the run; `git -C "$FLOCAFE_DIR" status --short` is empty.

MVP limits:

- Only Linux x64 was measured. Windows amd64 and macOS arm64 were cross-compiled only with plain `go build`; they were not run and no NSGo package was built for them.
- Flow was not measured on the release binary: the release build has no automation agent. The dev-build flow is a separate run and its step times include about 100 ms per automation call for settle.
- MVP cold start and memory were measured under Xvfb without hardware acceleration, not on the owner's real session like the hidden Electron window.
- The MVP probe reads painted pixels, not semantic elements; a wrong screen region or theme would need a new reference ink count. The counts above match the settled screen exactly.
- A fresh `HOME`/XDG per MVP run added about 0.4 s (fontconfig); only the DB and ticket dir are fresh per run. No app-level state outside the DB was observed.
- Cross-build attempts with `nsgo build` for Windows and macOS were not tried; only the plain `go build` fallback was.
- The MVP process count is 1 (threads only), so per-process tree metrics are all from the one process.
