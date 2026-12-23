# NSGo TSX component kit (slice C0)

Kit for the component rule in `docs/spec/ux-polish.md` (owner decision
2026-12-18). Screens pass content and intent; each component in `app/ui/`
owns its look on macOS, Windows and Linux, its 44 px minimum target, its
focus ring, its accessible name and its AA contrast. No screen moves in
this slice.

## Survey (raw material: `app/screens/*.tsx` at base 14a074a)

42 screen files, read with `rg`:

| Raw pattern | Count | Files |
|---|---:|---:|
| `role="button"` hand-made buttons/rows/chips | 300 | 40 |
| raw text inputs (`<Input>` from `nsgo/base`) | 105 | 26 |
| OS checks (`platform.os`, `look.os`, `platform.select`, `lookFor(`) | 0 | 0 |
| `Sheet` (from `nsgo/ui`) usages | 4 | 3 (Cash 1, Orders 2, PosDiscountSheet 1) |
| dialog cards inside a sheet (`<DialogIn>` with `look.sheet`) | 4 | 3 |
| standalone dialog card (`<DialogIn>` with `look.dialog`) | 1 | 1 (ProductOptionsSheet) |
| page title (`role="header"`) | 10 | 10 |

Note: the brief names `<TextInput`; this repo's raw input is `<Input>`
from `nsgo/base`, so the guard counts that (`app/raw_controls_test.go`).

Shapes of the 300 hand-made `role="button"` tags (a tag whose class comes
from a screen helper is counted by the shape the helper draws):

| Shape | Count | Examples |
|---|---:|---|
| filled primary (`look.button.primary`) | 49 direct, 52 token uses | Save, Pay, New product |
| filled secondary (`look.button.secondary`) | 88 direct, 93 token uses | Back, Edit, Cancel |
| destructive (`look.button.destructive`) | 7 | Delete, Refund, Archive |
| chip / segmented filter (`look.chip.on` / `off`) | 37 direct, ~50 with `chipClass`/`stepper` helpers | range presets, category chips, discount `%`/`Amt` |
| list row / plain / link (`look.row`, `linkRow`, `action`) | 79 | customer row, settings nav, "Back to settings" |
| other rows, switches, option rows and cards | 27-51 | switch rows, product cards, steppers |

Raw input attributes seen: `class`, `testID`, `value`, `onChange`,
`placeholder`, `keyboardType`, `accessibilityLabel`, `multiline`.
`testID` and `onChange={({ value }) => ...}` are on nearly every use, so
they stay in the component API.

## Components and props

Every component keeps `testID`, `accessibilityLabel`, `onPress` and
`children` where screens pass them, so a move is mechanical. Names fall
back to the component's text (`accessible={true}`) when no label prop is
given.

### `Button` (`app/ui/Button.tsx`)

```tsx
<Button variant="primary" testID="save" accessibilityLabel="Save" onPress={save}>Save</Button>
```

| Prop | Type | Notes |
|---|---|---|
| `variant` | `"primary" \| "secondary" \| "destructive" \| "plain" \| "link"` | default `secondary` |
| `testID`, `accessibilityLabel`, `onPress`, `onFocus` | as screens pass today | label falls back to `children` text; `onFocus` passes through to the view |
| `disabled` | `boolean` | uses `look.button.disabled`; drops `onPress` and keeps its name and `accessibilityState.disabled` |
| `expanded` | `boolean` | sets `accessibilityState.expanded` for a sheet/disclosure trigger |
| `children` | string or node | strings are wrapped in the component's own `Text`; nodes pass through |

Min target: `min-h-11 min-w-11` (44 px). Focus ring: `kitFocus` outline
(OS accent, 2 px, 2 px offset). Look: `look.button.*` per OS. The label
text colour comes from the variant token, so the macOS dark destructive
fill keeps its dark text.

### `Chip` (`app/ui/Chip.tsx`)

`selected?: boolean`, `testID?`, `accessibilityLabel?`, `onPress?`,
`onFocus?`, `disabled?`, `children?`. Uses `look.chip.on` / `off`, sets
`accessibilityState.selected`, 44 px target, focus ring, label from text.
`disabled` drops `onPress` and keeps its name and disabled state.

### `Field` (`app/ui/Field.tsx`)

`label: string` (required, visible and the accessible name), `testID?`,
`accessibilityLabel?`, `value?`, `placeholder?`,
`onChange?: ({ value }) => void`, `keyboardType?`, `multiline?`,
`autoFocus?`, `onFocus?`, `disabled?`. Renders the label above and the `Input` below
with its own `min-h-11` (44 px), border, placeholder colour and focus
ring on macOS and Linux. Windows uses the WinUI TextBox focus look: 1 px
side borders and a 2 px accent bottom border (no ring, `look.input`).
The border is `look.input`'s token. `look.ts` has no placeholder
token yet, so the placeholder uses `look.text.secondary`'s colour
(comment in the file).

### `ListRow` (`app/ui/ListRow.tsx`)

`testID?`, `accessibilityLabel?`, `onPress?`, `onFocus?`, `selected?`,
`disabled?`, `children?`. Full-width pressable row (`look.row`, `look.accent.soft`
when selected), `min-h-11` (44 px), focus ring, label from its text.
`disabled` drops `onPress` and keeps its name and disabled state. Covers
the 79 list-row / plain / link tags and the settings nav rows.

### `Sheet` (`app/ui/Sheet.tsx`)

`open: boolean`, `onClose: () => void`, `title: string` (required; shown
and the dialog's accessible name), `testID?`, `closeTestID?`,
`children?`. Renders an `Overlay` with a dimmed, non-pressable backdrop, a
bottom panel with `role="dialog"` and `accessibilityLabel={title}`, a
close `Button` (44x44, focus ring, label `Close <title>`), and Escape
closing through `Overlay` `onCancel`.

Why not `nsgo/ui` `Sheet` or `base.Dialog`: both draw a full-window
pressable backdrop with no role/name and a pressable panel around the
content. With an empty known list that fails our a11y walker (`role`,
`label`) and layout probe (`pressable-overlap`), the same causes as the
audit's G7/G8 entries for `PosDiscountSheet`. The backdrop here is not
pressable; touch users close with the close button (one tap, same as the
existing close buttons) or Escape.

Limit: `Overlay` is not a modal host, so Tab still reaches the screen
behind the open sheet and focus is not moved into or returned from the
panel. That is the reason `nsgo-ui`'s `PatternDialog` cannot be used yet
(see `docs/upstream/nsgo-ui-tsx.md`).

### `PageHeader` (`app/ui/PageHeader.tsx`)

`testID?`, `accessibilityLabel?`, `children?`. One `Text` with
`role="header"`, `accessibilityLevel={1}`, `text-2xl font-semibold` and
`look.text.primary`. Covers the 10 existing titles and gap G12 (9 screens
have none).

### `Section` (`app/ui/Section.tsx`)

`title: string`, `detail?`, `status?`, `statusTestID?`, `testID?`,
`children?`. A titled card: the block a settings tab or a form is made of.
The title is a level 2 heading. `status` ("Saved") shows at the end of the
title row and takes no space while it is empty.

### `Switch` (`app/ui/Switch.tsx`)

`label: string` (required, visible and the accessible name fallback),
`detail?: string` (second line under the label), `checked: boolean`,
`onChange: (checked: boolean) => void`, `testID?`, `stateTestID?` (on the
row view), `accessibilityLabel?`, `disabled?`. A settings row with a real
OS switch (nsgo `Switch` through `app/kit/switch.go`; `docs/ux/kit-audit.md`
row `Switch`), 44 px per row, focus ring, role and checked state on the
switch.

All six components the audit asked for are needed: `Button` (300 raw
buttons), `Chip` (37 chips plus helper chips), `Field` (105 raw inputs),
`ListRow` (79 row/link tags), `Sheet` (4 sheets plus a dialog card),
`PageHeader` (10 titles, G12). No `Select` component is added: screens use
`nsgo/ui` `Select`, not a hand-made control. `Switch` is the kit's On/Off row
and `NavRow` is the sidebar and settings section row.

## Tests and gates

- `app/ui-kit.test.tsx`: every component renders on macOS, Windows and
  Linux, presses, shows its label and keeps its testID; Button is reached
  by Tab and Return; disabled Button, Chip and ListRow keep their name
  and disabled state and never run their action by tap or Tab+Return;
  Sheet opens, labels its dialog and closes on its close button and on
  Escape; the kit's token pairs clear WCAG 2.2 AA
  (4.5:1 text, 3:1 field border and focus ring) on all 3 OSes in light and
  dark with an empty failure list.
- `app/ui_kit_contract_test.go`: mounts `app/zz-kit-sample.tsx` (a screen
  built only from the kit) on macOS, Windows and Linux. Runs
  `contract.CheckFocus` and `contract.CheckPattern(PatternDisclosure)` on
  the sheet trigger/content, then our a11y walker (roles, labels, input
  labels, Tab order, focus-ring style change) and the A2 layout probe
  (text clip/truncation, pressable overlap, outside window, under 44 px,
  plus input height) with EMPTY known lists, closed and with the sheet
  open.
- Min height is checked in the Go walker, not in `ui-kit.test.tsx`:
  `nsgo/test` v0.2.0 has no bounds query. Focus-ring pixels are not
  checked headless; the style change is checked, and the pixel test runs
  on a rendered target.
- `app/raw_controls_test.go`: guard for the rule (see below).

## Guard (`app/raw_controls_test.go`)

Counts per file in `app/screens/*.tsx`: `role="button"`, `<Input`, and OS
checks (`platform.os`, `look.os`, `platform.select`, `lookFor(`). Known
counts are in `docs/ux/raw-controls.md`. The test fails when:
a file's count goes up; a new file has any; a count goes down and the list
was not lowered (the list only shrinks). It reads the list with `\r`
removed for Windows checkouts, and prints the fix: use `Button`, `Chip`,
`ListRow`, `Field`, `Sheet` or `PageHeader` from `app/ui/`
(`CONTRIBUTING.md`, this file).

Baseline today: 40 files, 300 `role="button"`, 105 `<Input>`, 0 OS checks.
A temporary fixture file with one raw button failed with
`new screens with hand-made controls ... screens/zz-raw-fixture.tsx: role="button" 1`
and the test returned to green when the fixture was removed.

## nsgo-ui contract

Dependency: `github.com/nsgo-dev/nsgo-ui` first pinned at commit `a496b4a`
(`v0.0.0-20261218115141-a496b4aba5b4`), Go-only and pure Go
(`CGO_ENABLED=0`), imported only from `app/ui_kit_contract_test.go`;
`app/go.mod` has the current versions of all three NSGo modules.

What worked on a TSX app mounted with `nsgotest`:
`contract.CheckFocus` and `contract.CheckPattern(contract.PatternDisclosure, ...)`
for the sheet trigger (role button, expanded state) and content (shown
only while expanded).

What did not fit yet: `contract.PatternDialog` needs a modal dialog that
takes focus, keeps Tab inside, closes on Escape and returns focus to its
trigger. The TSX-available primitives do not give all of that with a
clean accessibility tree: `Overlay` is not modal, and `nsgo/ui` `Sheet` /
`base.Dialog` draw an unlabeled pressable backdrop and a pressable panel
(they fail our walker and probe with an empty known list). So the kit uses
`Overlay` and tests the disclosure pattern; this is the upstream ask in
`docs/upstream/nsgo-ui-tsx.md`.
