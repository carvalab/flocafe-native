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

### The component rule (owner decision, 2026-12-18)

The audit's ~700 failures come from ~300 hand-made `<View role="button">` and raw inputs in
40 screens; `app/ui` had no shared Button, Chip or Field. So the fix is a small house kit:

- C0 kit: `app/ui/` NSGo TSX components (Go UI only where TSX cannot), only those the audit needs (Button, Chip, Field, ListRow,
  Sheet, PageHeader). Each one owns its per-OS look (macOS, Windows, Linux) on `look.ts`
  tokens, a 44 px target, a focus ring, an accessible name and AA contrast. Screens pass
  content and intent (`variant="primary"`), never OS checks or style classes for these parts.
- C0 tests: one test per component with nsgo-ui `pkg/contract` (keyboard, focus, roles over
  `nsgotest`) plus our probe, a11y and contrast gates. nsgo-ui is used for tests only:
  it has no release, is Go only and headless (checked 2026-12-18, commit `a496b4a`).
- C0 guard: a test fails when a screen adds a hand-made control the kit covers; the
  current ones sit in a known list that only shrinks.
- C1+: screens move onto the kit, most-used first, after wave 1 merges. No change of a
  testID, visible text, tap count or money-safety step.
- Proof for later work: one sample screen built only from the kit passes every gate with
  no extra code.
- Draft (not sent) to nsgo-ui upstream: TSX support for its components, in `docs/upstream/`.

## Done when

All A gates pass in CI, the gap list is empty or each open item says why it cannot be done
here (real glass/Mica, touch hardware), every task is <= FloCafe in steps and predicted time,
and the raw-control known list is empty.
