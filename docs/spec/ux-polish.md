# UX polish: evidence, audit, fix everything found

Owner decisions (2026-12-18):
- Platform rule: native chrome, one layout. Each OS gets its own title bar, window material,
  system font and control look; the content layout of every screen is the same on all OSes,
  so staff can switch machines.
- Judges: no people. Only measurable gates decide.
- Scope: fix every gap the audit finds, in thin slices, most-used tasks first.
- Reference screenshots of each OS's own apps are public on the Pages site.

Constraints (unchanged): NSGo TSX for UI, Go for logic, nsgo v0.7.0 and nsgo-tsx v0.2.0,
pure Go (`CGO_ENABLED=0`), Mac-like and simple, rare options under "Advanced", no more taps
than FloCafe, every money-safety step kept, FloCafe-compatible DB, files under 1000 lines.

## Phase A: evidence (parallel)

| Slice | Output | Gate |
|---|---|---|
| A1 tasks + KLM | `docs/ux/tasks.md`: top 5 tasks from `docs/usage.md`; FloCafe and MVP step lists per task; `scripts/klm.py` predicted time (K 0.28 s, P/tap 1.1 s touch, M 1.35 s, R system wait measured). | `klm.py --check` exits 0 only when every MVP task <= FloCafe in steps and predicted time. |
| A2 gallery matrix | zz-gallery renders sizes 1024x768, 1366x768, 1920x1080; text scale 100/125/150 % where nsgo supports it; states dense (1-year DB copy), empty, error, long text; and the in-task states (cart with 12 lines, payment, split, kitchen with 20 tickets). | Every screen in every cell renders; a layout probe test fails on clipped text, overlap or a control outside the window. |
| A3 references | CI job that screenshots each OS's own reference apps at the same sizes (macOS System Settings/Finder, Windows Settings, GNOME libadwaita demo) and a Pages side-by-side page. | Pages shows reference next to ours per OS. |
| A4 a11y + perf gates | accessibility tree audit test (every pressable has role+label, focus order follows reading order, focus ring visible), contrast of every token pair, `nsgo test -fps` on real interactions with the 1-year DB. | Tests fail on any missing label, wrong order, pair < 4.5:1 (3:1 large), frame p95 above the current baseline. |

## Phase B: audit

`docs/ux/audit.md`: per screen in the top-5 tasks, then the rest by `docs/usage.md` rank:
Nielsen heuristics (0-4 severity), per-OS guideline checklist (Apple HIG macOS, Fluent 2,
GNOME HIG), A2 matrix failures, A4 failures. One numbered gap list, ordered by
severity x usage.

## Phase C: fix

Thin slices from the gap list, each with a test or gate that failed before and passes after.

## Done when

All A gates pass in CI, the gap list is empty or each open item says why it cannot be done
here (real glass/Mica, touch hardware), and every task is <= FloCafe in steps and predicted time.
