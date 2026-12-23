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
NavRow, Section, Sheet, PageHeader, NumPad, ErrorBanner and Switch.

Text needs no colour class: it draws in the theme's text colour. For the other colours
name the theme's, as any Tailwind class: `text-text-secondary`, `text-text-muted`,
`text-danger`, `bg-surface`, `border-border`. Do not add a `look.*` read to a screen.
`docs/ux/architecture.md` says which layer holds what.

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

## Add a screen or a settings tab

### A settings tab

A settings tab is a section of `app/screens/Settings.tsx`, not a route
(`docs/intent/usage-25.md`, "Rules for every slice"). Do not add it to `routes`
in `app/App.tsx`.

1. Put the tab in its own file `app/screens/<Name>SettingsTab.tsx`. Copy the
   width from a neighbour: root `class="max-w-2xl gap-4"`, one `Section` per
   card, and give the root its `testID`
   (`app/screens/PaymentMethodsSection.tsx`). Inside Settings a tab has no
   `PageHeader`: the selected section row names it.
2. Mount it in `app/screens/Settings.tsx` with 3 edits: the import line, one
   entry `{ id: "<id>", label: "<label>" }` in the `sections` array, and
   one `<If when={section() === "<id>"}><YourTab /></If>` block in the content
   column. The `sections` array is the nav order beside the 224 px list.
   Place the tab next to its related section.
3. Follow a neighbouring tab for initial values, testIDs (`<tab>-...`) and Save
   behavior: local `signal` state plus a status text, and a Go call only when
   the tab saves data (`app/screens/UpdatesSettingsTab.tsx`,
   `app/screens/PrivacySettingsTab.tsx`).

### Every place the gallery and gates need a screen

The gallery screen lists have one source: `galleryScreenList` in
`app/gallery_screens.go`. The UX tests (`app/zz-gallery.test.tsx`,
`app/a11y.test.tsx`, `app/uxtree_test.go`) and the A2 matrix
(`app/gallery_seed.go`) read it. Name a screen there once:

- Add `{Name: "<Screen>"}`. `TestGalleryScreenListMatchesBranches`
  (`app/gallery_screens_test.go`) fails when a list name has no branch or a
  branch has no list name; `ProbeOverflow` is the only named exception (the
  content-past-window probe fixture, `app/content_past_window_test.go`).
- For a full-window task screen with states and actions, set `Top: n` to its
  rank in the A2 matrix. Use `MatrixOnly: true` only for an extra matrix state
  of a top screen that is not a UX gate screen (for example `PosPay`).
- Then import it and add an `<If when={name === "<Screen>"}>` branch in
  `Screen` of `app/zz-gallery.tsx`. A settings tab renders as
  `<Settings section="<id>" />`, never alone, so the probe measures the real
  frame beside the section list (`app/screens/Settings.tsx`).
- Add a TSX test in `app/<name>.test.tsx` with `nsgo/test` (`open`, `press`,
  `expect`), like `app/updates-tab.test.tsx` and
  `app/settings-tabs.test.tsx` (`docs/intent/usage-25.md`). Run one file from
  `app/` with `go tool nsgo test -run 'TestTSX/<name>.test.tsx'`.
  In a selector, `a >> b` finds `b` strictly inside `a`, never `a` itself
  (nsgo `nsgotest/selector.go`, `within`): check a chip's state with
  `id:<group> >> state:selected`, not `id:<chip> >> state:selected`.
  `app.type` adds to the text already in a field: call `app.clear(<selector>)`
  first to replace it. The whole test API is in nsgo-tsx `pkg/types/test.d.ts`
  (class `App`).

### Kit components

Use the components in `app/ui/` (see `docs/ux/kit.md` for props and tests):
Button, Chip, Field, ListRow, NavRow, Section, Sheet, PageHeader, NumPad,
ErrorBanner and Switch. `Switch` is the On/Off settings row: `label`, `detail`, `checked`,
`onChange`, `testID`, `stateTestID`, `disabled`
(`app/ui/Switch.tsx`, `docs/ux/kit.md`). A screen never checks the OS or sets
the per-OS look (`CONTRIBUTING.md`, `docs/ux/raw-controls.md`).

A component body runs once. Never copy a prop into a plain `const` at the top
(`const on = props.selected`): it keeps its first value, and the look stops
following the state. Read the prop where you use it, or write
`const on = () => props.selected`. `app/live_props_test.go` checks this.

### Known lists

The known lists may only shrink. Fix the screen; do not add an entry to make a
new screen or tab pass.

- `docs/ux/a11y.md` and `a11yKnown` in `app/a11y_gate_test.go`: no env switch;
  edit by hand only to remove entries that no longer fail. A stale entry fails
  `TestA11yGallery` with "fixed: remove it from a11yKnown and docs/ux/a11y.md".
  Keep `Totals:` in `docs/ux/a11y.md` equal to the count.
- `docs/ux/layout-probe.md`: `GALLERY_PROBE_UPDATE=1 go test -run
  TestGalleryLayoutProbe ./...` from `app/` rewrites the list
  (`app/gallery_probe_test.go:10`). Use it only when failures go away; a new
  line is a real flaw to fix. A stale line now fails the probe test.
- `docs/ux/raw-controls.md`: no env switch; edit by hand to lower a count when
  a screen drops a hand-made control (`app/raw_controls_test.go`).
- `look.*` reads in screens: `lookReadsCeiling` in `app/known_lists_test.go`.
  Lower it when a screen drops some.
- Ceilings for all lists are in `app/known_lists_test.go`. Lower a
  ceiling when its list shrinks. Raising one is a review decision, made in the
  pull request.

### Full check

From the repo root, with the FloCafe checkout at `$HOME/Work/FloCafe` (or set
`FLOCAFE_DIR`; `app/scripts/copy-db.sh`) and the 1-year database at
`bench/data/flo-1y.db` (gitignored; build it once with `seed/build.sh`, and in
a git worktree link the main checkout's copy:
`ln -sfn <main checkout>/bench/data bench/data`), run the full check
(`docs/night-plan.md`, "Full check"):

```sh
set -o pipefail; export GOFLAGS=-p=4 FLOCAFE_DIR=${FLOCAFE_DIR:-$HOME/Work/FloCafe}
H="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
sh app/scripts/copy-db.sh >/dev/null && cd app && CGO_ENABLED=0 go vet ./... \
  && $H env CGO_ENABLED=0 go test -count=1 ./... \
  && go tool nsgo check && $H go tool nsgo test \
  && for s in settings-roundtrip catalog-roundtrip staff-customers-roundtrip inventory-expenses-roundtrip pos-actions-roundtrip orders-dashboard-oracle golden-cash-sessions-1y whatsapp-roundtrip tax-roundtrip tables-roundtrip backup-roundtrip pos-sort-roundtrip access-roundtrip loyalty-roundtrip day-diff lan-e2e; do
    $H sh scripts/$s.sh >"/tmp/$$-$s.log" 2>&1 || { echo "$s FAIL"; tail -20 "/tmp/$$-$s.log"; exit 1; }
  done \
  && cd .. && test -z "$(~/.pi/agent/check-file-cap.sh 8a2f9dd)" \
  && test -z "$(gofmt -l app | rg -v '\.nsgo')" \
  && test -z "$(git status --short)" && echo CHECK_OK
```

The check must print `CHECK_OK`.

When a change adds or closes a gap with FloCafe, update its row in the README
"Features" table in the same pull request.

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
