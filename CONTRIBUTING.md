# Contributing

These rules apply to everyone who changes this repo: people and coding agents alike.
CI checks them, so a pull request that breaks one does not pass.

## UI: use the shared components

Order of choice (`docs/ux/kit-audit.md` section 3 and its Decision):

1. Use an `nsgo/ui` component directly if it gives the OS look, 44 px target,
   focus ring, accessible name and AA contrast. Set the look with the nsgo `Theme`
   (one per OS, set from Go) and `ui.SetAdapt`.
2. If upstream is close but misses one of those, wrap it thinly in `app/ui/` and
   add the missing part in the wrapper.
3. Only if no upstream component fits, write our own part in `app/ui/`.
4. Before adding or wrapping, cite the upstream file and line in the PR
   (`docs/ux/kit-audit.md` row). A "not possible" claim without the source line is
   rejected.
5. Never import `Button` from `nsgo/ui` in a screen; use `app/ui/Button`.

Every screen is built from the components in `app/ui/`: Button, Chip, Field, ListRow,
Sheet, PageHeader, NumPad and ErrorBanner.

- The components are NSGo TSX (`.tsx` files). Write all UI you can in TSX. A Go (NSGo)
  UI component is only for an extreme case TSX cannot do; write the reason in the PR.

- A component owns its look on each platform (macOS, Windows, Linux), its 44 px touch
  target, its focus ring, its accessible name and its colour contrast.
- A screen passes content and intent, for example `<Button variant="primary">`.
  It does not check the OS and does not set style classes on these parts.
- Do not hand-make a control in a screen (`<View role="button">`, a raw text input).
- The kit has no component for what you need? Add one to `app/ui/` with its test first,
  then use it. The per-platform look goes in the component, never at the place it is used.

Why: the UX audit (`docs/ux/audit.md`) found about 700 layout, accessibility and contrast
failures. Most came from ~300 hand-made buttons copied across 40 screens. A fix in one
component fixes every screen that uses it, and a new screen is right from the start.

How CI holds the rule: a guard test fails when a screen adds a hand-made control. The
controls that exist today are on its known list, and that list may only get shorter.
The plan and the gates are in `docs/spec/ux-polish.md`.

## Native look

Every UI change ends at the polished native result on macOS, Windows and Linux, light and
dark, without being asked. How: `docs/ux/native-look.md`. The values and their sources:
`docs/ux/os-tokens.md`.

## Other rules

- UI is NSGo TSX; Go UI only in extreme cases. Logic is Go (pure Go, `CGO_ENABLED=0`).
- The database stays FloCafe-compatible. FloCafe's own code is the reference for behavior.
- No change may add a tap to a task or drop a money-safety step (`docs/ux/tasks.md`,
  `python3 scripts/klm.py --check`).
- Files stay under 1000 lines.
- Run the tests in `app/` (`go test ./...` and `go tool nsgo test`) before you open a PR.
