# Go state machine libraries (checked 2026-12-16)

Rule: a direct dependency needs a real (not bot) commit after 2026-08-16, pure Go,
`CGO_ENABLED=0`. Sources: `gh api repos/<repo>` and `/commits`, `go.mod` on the
default branch, and a probe that built the same bill machine with each library.

| Library | Stars | Last real commit | Deps | Fit |
|---|---:|---|---|---|
| `looplab/fsm` v1.0.4 | 3,435 | 2026-08-20 (passes by 4 days) | none | flat FSM; `Can` ignores guards |
| `arisros/fate` v0.14.1 | 10 | 2026-11-09 | none (root module) | statecharts, XState v5 / SCXML semantics, effects as data |
| `qmuntal/stateless` | 1,406 | 2026-02-10 | none | **fails the rule** (10 months) |
| `qor/transition` | 435 | only bot updates | gorm, mysql | **fails** (bot commits only, DB deps) |
| `pancsta/asyncmachine-go` | 201 | 2026-12-16 | very heavy (chromedp, arrow, ssh) | different model (many states active at once) |
| `tmc/sc` | 22 | 2026-12-14 | CEL, starlark, grpc | research tool, not a runtime library |
| `klarlabs-studio/statekit` | 2 | 2026-10-29 (security) | bubbletea, prometheus, otel | 1 author, heavy deps |

## Probe results (bill: unpaid → partial → paid → refunded)

- **fate**: builds with `CGO_ENABLED=0`. A machine restores from a plain DB status
  (`partial`) plus context (`Total`, `Paid`). `Can` runs guards: `Pay{0}` is false,
  `Pay{60}` is true. `Assign` changes context as a pure function. Mermaid and JSON
  graph export exist (`render.Mermaid`, `render.GraphJSON`).
  Gaps: an event the state does not accept returns `nil` and does nothing (XState
  semantics), and `Can` returns a bool with no reasons. 8,077 lines, 44 test files.
- **looplab/fsm**: builds with `CGO_ENABLED=0`. A refused event returns an error.
  Guards live in `before_<event>` callbacks with `e.Cancel(err)`, so `Can` says
  `true` for `pay_full` with amount 0. No typed context. Its Mermaid output starts at
  the current state, not the initial one.
- Neither has v6 `snapshot.check(event)` with reasons. A thin house layer adds it.

## Decision (owner, 2026-12-16)

`looplab/fsm` v1.0.4 behind a thin house package `app/machine`. It is the most
used library, and it has no deps. Neither library is XState v6: `fate` follows v5
(silent drops, no `check` reasons), and `looplab/fsm` is a flat FSM. The wrapper
adds the v6 shape:
- `Check(state, ctx, event) []Reason`: runs the guards, which `looplab` `Can` skips;
- `Apply(...)` returns `(next, effects, error)`: effects as data, a refused event is an error;
- typed context next to the FSM (looplab only passes `Args`);
- `Export` from the transition table, starting at the initial state.

## Earlier recommendation (not taken)

`fate` behind a thin house package `app/machine` (about 150 lines):
- `Check(state, ctx, event) []Reason`: guards return an error, so the reason is kept;
- `Apply(...)` returns `(next, effects, error)`; a refused event is an error, never a silent no-op;
- restore from FloCafe columns, effects as data for the runner, `Export` via `render`.

Main risk: `fate` has 1 author, 10 stars and is 6 months old. The library has no
deps and an MIT license, and only `app/machine` imports it. If it is abandoned, we
vendor it or swap to `looplab/fsm` in that one package.
