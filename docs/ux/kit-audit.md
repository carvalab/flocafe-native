# Kit audit: adopt, wrap or keep against `nsgo/ui` (2026-12-19)

Question: our house kit in `app/ui/` (1262 lines, `look.ts` 451) rebuilds parts
that `nsgo/ui` may already give. For each kit part, which is better: adopt
upstream, wrap it thinly, or keep our own? This audit answers with data.

Sources read at their source in this repo's dependency versions:
- `github.com/nsgo-dev/nsgo` v0.7.0, read locally at `/tmp/nsgo-src`
  (commit `79fd848b`): `nsgo-src/ui/button.go`,
  `nsgo-src/ui/listrow.go`, `nsgo-src/ui/switch.go`, `nsgo-src/ui/field.go`,
  `nsgo-src/ui/sheet.go`, `nsgo-src/core/theme.go`,
  `nsgo-src/core/systemaccent.go`.
  Upstream repo: <https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/button.go>
- `github.com/nsgo-dev/nsgo-tsx` v0.2.0 (`/tmp/ntsx`, commit `6898e313`):
  `nsgo-tsx/pkg/ui/ui.go` registers the Go components for TSX.
- Our kit: `app/ui/*.tsx`, `app/ui/look.ts`, `app/ui/accent.ts`.
- No app code changed. One spike test added: `app/zz_kit_audit_spike_test.go`.

## 0. The mapping exists (owner rule: find it first)

`nsgo-tsx` registers these upstream Go components for TSX in
`/tmp/ntsx/pkg/ui/ui.go:208-296`, so they are reachable from TSX today:
`Button` (:208), `ToggleButton` (:217), `Badge` (:208), `Switch` (:215),
`Sheet` (:211), `Field` and `Input` (:258), `ListRow` (:296),
`Sidebar`/`SidebarButton`/`SidebarShell` (:243, :244, :290),
`NavHeader` (:210), `NumberInput` (:219), `AlertDialog` (:233).
TSX prop names are the Go field names in camelCase (`text`, not `children`;
`onChange` receives `{ checked }`; `Button` has `text`, `label`, `icon`,
`variant`, `size`, `disabled`, `onPress`, `testID`).
This is a partial port: `Button` now takes `text`/`label`, not children, so a
move needs a wrapper, not a rename.

One correction to the brief: `app/main.go` sets no theme today. No Go file in
`app/` calls `ParseTheme` or `SetTheme` (`rg -n 'SetTheme|ParseTheme' app
--glob '*.go'` prints nothing). FloCafe runs on NSGo's `DefaultTheme` plus
`setColorScheme` from `app/ui/theme.ts:5`, and reads `token("accent")` /
`token("focus")` in TSX. A per-OS theme would be new code: build it with
`core.ParseTheme` (`nsgo-src/core/theme.go:271`) from a YAML string chosen by
`runtime.GOOS`, then call `Scope.SetTheme` at the root.

## 1. Raw data (commands and outputs)

### 1a. Usage in `app/screens/*.tsx` (42 files) and `app/App.tsx`

Command:
```sh
for c in Button Chip Field ListRow NavRow Sheet NumPad PageHeader ErrorBanner; do
  echo "$c $(rg -o "<$c\\b" app/screens/*.tsx app/App.tsx | wc -l) ($(rg -l "<$c\\b" app/screens/*.tsx app/App.tsx | wc -l) files)"
done
```
| Kit part | JSX uses | Files |
|---|---:|---:|
| `Button` | 140 | 20 |
| `Field` | 73 | 17 |
| `Chip` | 48 | 17 |
| `ErrorBanner` | 34 | 32 |
| `PageHeader` | 19 | 17 |
| `ListRow` | 13 | 10 |
| `Sheet` | 5 | 4 |
| `NavRow` | 4 | 1 (`App.tsx`) |
| `NumPad` | 1 | 1 (`Pos.tsx`) |

Imports from `nsgo/ui` and `nsgo/base` in screens (23 `nsgo/ui` import lines
in 23 screen files plus `App.tsx` `SidebarShell`):
- `Select` 17, `Button` 12, `Image` 5, `Spinner` 1, `Button`+`Select` shared
  in many settings tabs; `nsgo/base` `Input` in 9 files.
- **The 12 `Button` imports from `nsgo/ui` are unused**: `rg -o '<Button\b'
  $A` on those 12 files prints 0. `app/App.tsx:2` uses `SidebarShell`.
- Direct JSX uses of upstream imports: `Select` 7, `Input` 4, `Spinner` 1.

Colour literals in `class` strings: `rg -o 'class=[^>]*#[0-9a-fA-F]{6}'
app/screens/*.tsx app/App.tsx | wc -l` prints **1**
(`app/screens/PaymentMethodsSection.tsx:183`, a border token). Screens read
`look.*` instead.

`look.*` reads per screen: **1046** total. Top: `DataSettingsTab` 88,
`Settings` 64, `TaxSection` 52, `StationsSection` 47, `Orders` 47, `Expenses`
38, `App.tsx` 8. Top tokens: `look.text.secondary` 300, `look.text.primary`
275, `look.card` 98, `look.separator` 50, `look.text.muted` 45.

Raw controls (`docs/ux/raw-controls.md`, `app/raw_controls_test.go`):
- `role="button"` 109 in 17 files; raw `<Input` 32 in 9 files; OS checks 0.
- `raw-controls.md` has 17 table rows; 4 rows lost their file names in the
  base (lines start with ` 17 | 11 | 0`), so the doc's table is partly
  malformed. The guard computes from `screens/*.tsx`, not from those rows.
- `docs/ux/kit.md` baseline was 300 `role="button"`, 105 raw inputs. The kit
  removed 191 buttons and 73 inputs so far.

### 1b. Churn (2026-11-01 to base, `app/ui`)

Command: `git log --numstat --since=2026-11-01 -- app/ui | awk ...`
| File | + | - | Commits |
|---|---:|---:|---:|
| `app/ui/look.ts` | 571 | 120 | 15 |
| `app/ui/Button.tsx` | 148 | 45 | 10 |
| `app/ui/NumPad.tsx` | 135 | 46 | — |
| `app/ui/accent.ts` | 132 | 0 | — |
| `app/ui/money.ts` | 121 | 22 | — |
| `app/ui/NavRow.tsx` | 54 | 6 | — |
| `app/ui/Sheet.tsx` | 51 | 0 | — |
| `app/ui/Field.tsx` | 51 | 7 | — |
| `app/ui/Chip.tsx` | 44 | 4 | — |
| `app/ui/ListRow.tsx` | 41 | 2 | — |

Most churn is colour and look tuning in `look.ts` and `Button.tsx`. Screens
change 4-10x more than kit parts (e.g. `Pos.tsx` +1636, `Orders.tsx` +1521).

### 1c. Kit part vs closest `nsgo/ui` component

| Kit part | Closest upstream (`nsgo-src/ui/*.go`) | Upstream already has | Our kit adds that upstream lacks | Can `Theme` carry it? |
|---|---|---|---|---|
| `Button` (103) | `nsgo-src/ui/button.go:34`, Render :78, `ButtonHeight` :75 | 6 variants (primary, secondary, outline, ghost, tinted, danger), size, icon, shortcut, busy, disabled, press/focus | per-OS class look + `look.button.label` weight; 44 px always (upstream 28 pt default, 44 only with `Adapt.TouchOn`, `nsgo-src/ui/size.go:32`); AA-guarded accent (`accent.ts:73`, `Button.tsx:26`); filled destructive (upstream danger is a tinted fill, `button.go:137`); `children` API; `expanded` state; `link` variant | Partly: accent, accentText, hover/pressed, radius, border, field colours fit `Palette` (`nsgo-src/core/theme.go:13`) and `ParseTheme` (:271). 44 px fits `ui.SetAdapt(cx, ui.Adapt{Touch: TouchOn})` (`nsgo-src/ui/adapt.go:58`). Per-OS label weight, Windows inner focus ring (2 px + 1 px, `Button.tsx:37`) and filled destructive have no theme role |
| `Chip` (40) | `nsgo-src/ui/togglebutton.go:14`, Render :27 | selected/off look, accent when on, focus ring, disabled, label | `selected` semantics (`accessibilityState.selected`), 44 px always (upstream 28), `chip.on`/`chip.off` per-OS radii (pill on macOS, 4 px Windows, 9 px Linux), AA fill | Colours and radius: yes. Pill vs rounded per OS = one radius per theme, so yes per OS theme; 44 px via Adapt.Touch |
| `Field` (44) | `nsgo-src/ui/field.go:13`, Render :16; label row `nsgo-src/ui/formfield.go:11` | native field look, placeholder, selection, focus; `FormField` adds a title and row layout | visible label above input, accessible name from label, 44 px min height, per-OS border/radius, placeholder mapping | Colours and radius: yes. Field padding/heights and label-above layout are not theme roles; `FormField` is row layout (label left) |
| `ListRow` (39) | `nsgo-src/ui/listrow.go:26`, Render :73 | 1-2 lines, leading icon slot, trailing, subtitle, selected, dimmed, disabled, focus ring (-2), accessible label | 44 px min height, arbitrary `children`, `look.accent.soft` selected tint, per-OS hover | Colours: partially. Selected fill is hardcoded `Alpha(colors.Text(), 0.1)` at `listrow.go:237` — not a theme role |
| `NavRow` (48) | `nsgo-src/ui/sidebar.go:96` (`Sidebar`), row look :313-323; `nsgo-src/ui/sidebarbutton.go:23` | sidebar rows 32 pt, selected 10 % text fill, focus ring, icon accent, resizable `SidebarShell` | Windows selected accent pill (`look.ts:44`), compact rail mode, 44 px min, label from prop | Colours: yes. Accent pill geometry and compact rail: no |
| `Sheet` (51) | `nsgo-src/ui/sheet.go:11`, Render :28 | bottom sheet, `Label`, backdrop `Black(0.4)`, safe area, swipe close, drag handle | non-pressable backdrop, `role="dialog"` + accessible name, close button with 44 px target, Escape, no pressable overlap | No. These are structure and a11y, not colours |
| `NumPad` (89) | none; nearest `nsgo-src/ui/numberinput.go:19` (a spinner, not a pad) | — | POS keypad layout, quick amounts, exact-due key | No |
| `PageHeader` (23) | `nsgo-src/ui/navheader.go:41` (`RoleHeader` at :71) | nav bar title with back/search/actions | plain page title with `accessibilityLevel={1}`, 24/22/28 px per-OS scale | Font sizes per role: no (`Tokens` stores lengths by name only, `theme.go:142`) |
| `ErrorBanner` (25) | nearest `nsgo-src/ui/badge.go:38` (capsule, not a banner) | danger colour role | `role="alert"`, `errorText` mapping of Go refusal codes, full-width box | Colours: yes. Structure: no |
| `look.ts` (451) | `nsgo-src/core/theme.go:13` `Palette`, :142 `Theme`, :271 `ParseTheme`; `nsgo-src/ui/theme.go:14` `Colors` | colour roles per light/dark, radius, fonts, tokens map | class strings (Tailwind), shadows, glass/backdrop, motion durations, per-OS type ramp, accent/focus AA guards | Colours + radius + fonts: **yes**. Class strings, shadow/glass, motion, type ramp: no |
| `accent.ts` (132) | `nsgo-src/core/systemaccent.go:19` (`applySystemAccent`), :39 (`accentTextColor`) | live system accent, hover/pressed derived, ink flips at luminance 0.36 | 4.5:1 AA test on white text and on page/card before applying (`accent.ts:107-119`) | No; upstream does not enforce AA. Kept as a guard, accent source already `token("accent")` |

Measured contrast (white text on the fill, WCAG 2.2):
upstream default accent `#007aff` = **4.02:1 (fails 4.5)**; ours `#0064e1`
5.37 (macOS), `#0067c0` 5.67 (Windows), `#1c71d8` 4.77 (Linux).
So adopting upstream without our theme value lowers contrast below AA.

## 2. Spike test (local result)

File: `app/zz_kit_audit_spike_test.go`.
- `TestKitAuditSpikeHeadless`: for each OS (macOS, Windows, Linux) and scheme
  (light, dark), builds a `*core.Theme` with `core.ParseTheme` from a YAML
  carrying our `look.ts` values (accent, accentText, hover/pressed, page,
  surface, text, textMuted, border, field, fieldBorder, info/focus, track,
  knob, radius), asserts `Theme.Light.Accent` equals the look.ts value, then
  mounts `nsgo/ui` `Button` primary (`ui.ButtonPrimary`), `ListRow`, `Switch`
  under `ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchOn})` and checks they mount
  with their accessible name and `testID`. Status: **passes**
  (`go test ./ -run TestKitAuditSpikeHeadless`, 6 subtests).
- `TestKitAuditSpikeShots`: on a real target captures upstream
  `Button` (primary and secondary), `ListRow` and `Switch` at the specimen
  sizes (`app/specimen.ts:24-36`, window = crop + 24 px margin), crops the
  centre back to the crop size (same as `scripts/gallery-site.py:261`), saves
  PNGs, and compares each with `refs/linux/<scheme>/native-<part>-<state>.png`
  as mean CIE76 deltaE (same formula as `scripts/gallery-site.py:239`). If
  `KIT_AUDIT_KIT_SHOTS` holds the existing specimen test's screenshots
  (`<dir>/linux/<scheme>/specimen-<part>-<state>.png`), it logs our kit's dE
  next to upstream's.
- **Local Linux pixel run failed to produce usable pixels**: under
  `xvfb-run` + `dbus-run-session` on this machine (Hyprland desktop, no CI
  image), `go tool nsgo test -target linux` captured all-black frames
  (`/tmp/kit-audit-shots/light-button-primary-upstream.png` pixel (2,2) and
  centre = `(0,0,0)`). The same run of `zz-gallery-specimen.test.tsx` failed
  after 2m39s with the screenshot files not copied and GTK a11y registry
  errors. No deltaE number from this run is valid, and none is quoted here.
  The test now fails with "capture is one flat colour" instead of logging a
  fake number.
- **Exact CI steps** (the `gallery-linux` job, `.github/workflows/ci.yml:197`):

```sh
# On the nsgo Linux CI image (ubuntu with GTK 4, libadwaita, xvfb, dbus):
# 1. Native crops (already built by the refs-linux job)
cc -O1 $(pkg-config --cflags libadwaita-1) scripts/refs/gtk-controls.c \
   $(pkg-config --libs libadwaita-1) -o /tmp/gtk-controls
xvfb-run -a env GTK_THEME=Adwaita ADW_DEBUG_COLOR_SCHEME=prefer-light \
  GDK_BACKEND=x11 GSK_RENDERER=cairo /tmp/gtk-controls refs/linux/light
xvfb-run -a env GTK_THEME=Adwaita:dark ADW_DEBUG_COLOR_SCHEME=prefer-dark \
  GDK_BACKEND=x11 GSK_RENDERER=cairo /tmp/gtk-controls refs/linux/dark
# 2. Our kit specimen crops (existing test)
cd app
mkdir -p /tmp/kitshots
xvfb-run -a dbus-run-session -- env NSGO_TEST_SCREENSHOT_DIR=/tmp/kitshots \
  go tool nsgo test -target linux -timeout 15m -run 'TestTSX/zz-gallery-specimen'
# 3. The spike numbers
xvfb-run -a dbus-run-session -- env KIT_AUDIT_REFS="$PWD/../refs" \
  KIT_AUDIT_KIT_SHOTS=/tmp/kitshots \
  go tool nsgo test -target linux -timeout 15m -run TestKitAuditSpikeShots -v
```

- Not run locally: macOS and Windows crops (no `swiftc`, no Windows);
  the switch has no native crop in `scripts/refs/gtk-controls.c:29-38`, so it
  never gets a dE; our Go resample is bilinear, `gallery-site.py` uses
  LANCZOS (numbers may differ in the second decimal).

## 3. Recommendation matrix

| Part | Decision | Reason (data) | Lines saved | Risk |
|---|---|---|---:|---|
| `Button` | **wrap thinly** (nsgo `Button` + our theme/variant map) | 6 variants + busy/shortcut/disabled/focus already upstream (`nsgo-src/ui/button.go:34`); theme carries our AA fill and radius; touch adapt gives 44 px; wrapper keeps `children`, filled `destructive` and `link` | ~60 (103 -> ~43) | upstream `Style` cannot override the face fill (`button.go:210-227`), so filled destructive needs an upstream issue or our own; `Button` props change (`text`, `label`) at every call site |
| `Chip` | **wrap** nsgo `ToggleButton` (`nsgo-src/ui/togglebutton.go:14`) | same selected/off look, accent and focus; theme carries per-OS colour and radius; Adapt.Touch gives 44 px; wrapper adds `selected` state name and `children` | ~20 (40 -> ~20) | ToggleButton renders `role` toggle, not `button`; screen tests that match `role:button All` need updating; upstream 28 pt unless touch is on globally |
| `Field` | **wrap** nsgo `Field` (`nsgo-src/ui/field.go:13`) | upstream field already draws native well/border/placeholder; wrapper keeps label above, accessible name and 44 px; theme carries colours | ~20 (44 -> ~24) | `FormField` label-left row is not our layout; screens keep label-above |
| `ListRow` | **wrap** only for rows with `Title`/`Subtitle`; keep ours where rows need `children` | selected fill is hardcoded (`listrow.go:237`), so theme cannot carry `look.accent.soft`; upstream has no 44 px min height | ~0-15 | mixture of two row components in screens; `docs/ux/specimen-sheet.md` row crop changes |
| `NavRow` | **wrap** nsgo `SidebarButton`/`Sidebar` | rows, selected fill, focus ring, accent icon already upstream (`sidebar.go:313-323`); keep Windows accent pill as wrapper overlay | ~18 (48 -> ~30) | Windows pill is ours; unless upstream adds it, it stays kit-only |
| `Switch` | **adopt** nsgo `Switch` (`nsgo-src/ui/switch.go`) through the Go seam `app/kit/switch.go` | `setAdapt({ system: "auto" })` gives `NSSwitch` on macOS (`core.SystemSwitch`); the drawn switch takes no TSX `style`, so the seam adds the 44 px target and `ui.FocusRing` (`ui/switch.go:47`: 56x36 hit area, no ring) | n/a (new: replaced 23 On/Off rows) | Go seam follows `ui.Switch` fields; drop it when nsgo-tsx passes `style`/`focusStyle` |
| `Sheet` | **keep** | upstream backdrop is pressable and the panel has no role/name (`docs/ux/kit.md`, `nsgo-src/ui/sheet.go:28`); structure, not theme | 0 | stays our a11y gap: no modal focus trap (`docs/ux/kit.md`) |
| `NumPad` | **keep** | no upstream keypad; nearest is a spinner (`nsgo-src/ui/numberinput.go:19`) | 0 | none new |
| `PageHeader` | **keep** | `NavHeader` is a nav bar; per-OS type ramp is not a theme role (`nsgo-src/core/theme.go:142`) | 0 | none new |
| `Section` | **ours** | nsgo `FormSection` (`nsgo-src/ui/formsection.go:6`) puts a 12 pt muted title above a card of hairline rows: no status slot and no detail line; ours is the titled card 40 blocks in our screens already draw by hand | 40 titles and cards, as screens are touched | none new |
| `ErrorBanner` | **keep** | `role="alert"` + `errorText` Go-code mapping is domain logic; upstream `Badge` is a capsule | 0 | none new |
| `look.ts` | **split**: colours + radius + fonts -> nsgo `Theme` set per OS from Go; keep structural tokens | `ParseTheme` carries every colour role and radius (`theme.go:271`); class strings, shadows, glass, motion have no role | ~110 of 451 | moving colour roles into a theme file adds a runtime theme (no per-OS Go setup exists today); `app/ui/accent.ts` colour parsing must read `token()` instead of look.ts classes |
| `accent.ts` | **keep** the AA guard; source of accent already upstream | upstream `applySystemAccent` flips ink, not 4.5:1 (`systemaccent.go:39`); white on `#007aff` = 4.02 | 0 | none new |
| `motion.tsx` | **keep** | no `nsgo/ui` part; a thin wrapper on NSGo `createMotion` and `reduceMotion` with `look.motion` durations (`app/ui/motion.tsx:11`) | 0 | none new |

Plan: start with `Button` and `look.ts` colours (highest churn, highest
lines, 140 uses), then `Chip` and `Field`.

## nsgo/ui allowlist

Screens (`app/screens/*.tsx`) and the app roots (`app/*.tsx`) may import from `nsgo/ui` only these upstream parts, which the per-OS `Theme` and NSGo itself fully style. Every other control comes from `app/ui/`. The guard is `TestNsgoUIImportsAllowlist` in `app/raw_controls_test.go`.

- `Select`
- `Image`
- `Spinner`
- `SidebarShell`

## Decision

ADR for this audit. **Status:** Accepted. **Date:** 2026-12-19.

**Context.** Our kit in `app/ui/` rebuilt controls that `nsgo/ui` may already
give, and the app set no nsgo `Theme`, so every upstream part (`Select`,
`Spinner`, `SidebarShell`, `<TitleBar>`, `Switch`) drew NSGo's default look
beside our `look.ts` kit. Section 3 compares each part at the source; section 2
records the spike test and its limits.

**Decision.**

- **Adopted now:** per-OS Theme (nsgo `Theme`) built from `app/ui/look.ts` in Go and set
  with `Scope.SetTheme` at the root of `app/main.go` and `app/kds_web.go`
  (`app/nsgo_theme.go`; guard `app/nsgo_theme_test.go`); upstream `<TitleBar>`
  from `nsgo/base` (commit `2077532`); upstream `Switch` (a worker is adding it
  now).
- **Deferred:** wrapping `Button`, `Chip` and `Field` until the spike's pixel
  numbers run in CI (`TestKitAuditSpikeShots`, `docs/ux/kit-audit.md` section 2).
  Reason: about 100 lines saved against 140 call sites and changed roles
  (`Button` takes `text`/`label`, not children; `ToggleButton` renders a toggle
  role; `Field` keeps label-above in a wrapper), and the local Linux captures
  were all black, so no deltaE proves the look yet.
- **Kept:** `Sheet`, `NumPad`, `PageHeader`, `ErrorBanner`, `accent.ts`, for the
  reasons in the section 3 matrix.

**Consequences.** The `nsgo/ui` parts on the allowlist follow the per-OS palette
through the theme; every other control stays in `app/ui/`. The `Button`, `Chip`
and `Field` wraps stay open until CI reports their deltaE. The `AGENTS.md` line
is added by the lead, not by this change.

## 4. Rule and guard changes (landed: CONTRIBUTING order of choice and the guards in `app/raw_controls_test.go`; the AGENTS.md line is added by the lead)

### `CONTRIBUTING.md` (replace "UI: use the shared components")
Add an order of choice before the kit sentence:
1. Use an `nsgo/ui` component directly if it gives the OS look, 44 px target,
   focus ring, accessible name and AA contrast. Set the look with the nsgo
   `Theme` (one per OS, set from Go) and `ui.SetAdapt`.
2. If upstream is close but misses one of those, wrap it thinly in `app/ui/`
   and add the missing part in the wrapper.
3. Only if no upstream component fits, write our own part in `app/ui/`.
4. Before adding or wrapping, cite the upstream file and line in the PR
   (`docs/ux/kit-audit.md` row). A "not possible" claim without the source
   line is rejected.
5. Never import `Button` from `nsgo/ui` in a screen; use `app/ui/Button`.

### `AGENTS.md`
Add one line under the shared components rule: before writing a kit part,
read its row in `docs/ux/kit-audit.md`; adopt or wrap `nsgo/ui` first, and
name the `nsgo-src/ui/*.go` file and line that the wrapper builds on.

### `app/raw_controls_test.go` (CI guard proposals)
1. Fail on a new `import { Button } from "nsgo/ui"` in `app/screens/*.tsx`
   (12 exist today with zero uses; lower that list like raw controls).
2. Add an unused-import check for the other `nsgo/ui` names.
3. Add a kit inventory guard: every `.tsx` in `app/ui/` must have a row in
   the matrix of `docs/ux/kit-audit.md` (part, decision), so a new part cannot
   appear without the adopt/wrap/keep reason.
4. Fix `docs/ux/raw-controls.md` malformed rows or have the guard fail on a
   row without a file name (4 rows now have no file name).

## 5. Cold-contributor test

- **Gets:** `CONTRIBUTING.md` (order of choice), `docs/ux/kit-audit.md`
  matrix, `docs/ux/kit.md` API, `docs/ux/native-look.md`, the specimen sheet
  (`app/specimen.ts`, `app/zz-specimen.tsx`), and the guards (`go test`,
  `go tool nsgo test`).
- **Task:** add a "Settings row" screen with a `PageHeader`, a `Field`, two
  `Chip` filters and a primary `Button`, with one row per OS look left to the
  kit; no OS checks, no raw control, no direct `nsgo/ui` `Button` import.
- **Pass means:** raw-control guard green with empty known list for the new
  file; `ui-kit.test.tsx` contrast passes; `ui_kit_contract_test.go` a11y
  walker and layout probe pass with empty known lists; specimen deltaE for
  each part does not go up; the PR names the upstream component or wrapper
  and its source line. Fail: any `platform.os`/`lookFor(`, any
  `role="button"`/`<Input`, any direct `nsgo/ui` `Button`.

## Not checked

- Local pixel comparison: captures were all black on this machine's xvfb; no
  deltaE number is reported. macOS and Windows native crops and captures were
  not made (no `swiftc`, no Windows). The `switch` pair has no native crop.
- The Go dE helper uses bilinear resampling, not `gallery-site.py`'s LANCZOS.
- The theme YAML in the spike uses the same values for light and dark maps
  (one scheme per render); `ParseTheme` with separate light/dark maps was not
  tested beyond the dark accent value in the headless test.
- I did not run the real app or upstream `nsgo/ui` components visually; the
  headless test proves mount, accessible name and theme parsing, not pixels.
- `Theme.Tokens` font/type mapping was not tested; per-OS type ramps stay in
  `look.ts` as the matrix says.
- `docs/ux/kit.md`'s claim that upstream `Sheet` fails our walker was read,
  not re-run in this audit.
- Upstream URLs point at the commit read in `/tmp/nsgo-src` (`79fd848b`) and
  `/tmp/ntsx` (`6898e313`); the installed modules are nsgo v0.7.0 and
  nsgo-tsx v0.2.0. I did not verify that `79fd848b` equals v0.7.0's tree.
