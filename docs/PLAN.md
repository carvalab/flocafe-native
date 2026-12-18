# FloCafe → NSGo migration cost MVP

Goal: measure what moving FloCafe to NSGo (nsgo-tsx or plain nsgo) costs, and what can be cut, with evidence.

## Inputs (pinned)

| Repo | Path | Commit |
|---|---|---|
| FloCafe | FLOCAFE_DIR | c71c7e10 (upstream/main) |
| nsgo | nsgo | 49c80423e (upstream/main) |
| nsgo-tsx | nsgo-tsx | e93ac99 (upstream/main) |

PostHog: `posthog-cli api call execute-sql '{"query":"..."}'` (HogQL). ~95% of active installs are `platform=win32`.

## Decisions (owner, 2025-12-16)

- Platforms: Windows, Linux, macOS (desktop, same reach as Electron today).
- DB proof: a copy of the local dev `FloCafe's flo.db` (never the original).
- Depth: analysis + thin build with golden tests + estimate from real hours.
- Hard cap: 4 hours total run.
- UI stack: NSGo TSX (owner decided; its performance is close to plain NSGo). No plain NSGo UI is built.
- Only Linux hardware here: Windows/macOS are cross-build checks only, marked so.

## Steps

1. Usage: HogQL on raw events, last 90 days, rank features by distinct installs and volume; map events to code. → `docs/usage.md`
2. Contract: FloCafe schema, routes, IPC, screens, native pieces, size per feature (`scc`). → `docs/contract.md`
3. Capabilities: what nsgo / nsgo-tsx can do today, from tests, examples, changelog, `api-stability.yaml`. → `docs/capabilities.md`
4. Bench: current FloCafe Electron + Next.js vs the MVP nsgo-tsx app (step 6), same machine, same flo.db copy, same flow. Electron baseline and a shared harness first (`bench/measure.sh`), MVP measured after step 6. → `bench/`, `docs/bench.md`
5. Gap matrix (lead): MVP feature × needed API × status (native / plugin / workaround / missing). → `docs/gap-matrix.md`
6. Thin build, started from the nsgo-tsx initializer: `nsgo init -template github.com/nsgo-dev/nsgo-tsx#mixed` (TSX UI that imports Go functions and classes; `go.mod` pinned to the local nsgo and nsgo-tsx checkouts with `replace`). All UI in TSX. Device and OS work (ESC/POS printer, SQLite, files, LAN) in Go, through NSGo capabilities or registered Go modules (`tsx.RegisterFunctions` / `RegisterClass`). Where FloCafe's code organization is weak, the MVP improves it (pure money and tax module with tests, thin UI, one Go module per capability) and lists each improvement in the report. Flow: open table → add items → pay → print ticket (ESC/POS bytes), reads a flo.db copy, golden tests equal FloCafe totals and tax to the cent. Hours tracked. → `app/`
7. Report: three-point estimate from the thin-build hours, cut list with usage, blockers, checked / not checked. → `docs/REPORT.md`

## Rules

- Never edit FloCafe, nsgo or nsgo-tsx; read only. Work only in this repo.
- Git: prefix with `GIT_EDITOR=true`, never `-i`, never push.
