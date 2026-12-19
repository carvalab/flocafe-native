# Specimen sheet and the material / key-window findings (slice D5)

Measuring tool for `docs/spec/ux-polish.md` D5, following `docs/ux/native-look.md`
("How to check your work", steps 2 and 3). This slice changes no kit look.

## What exists now

- `app/specimen.ts`: the parts and states table, with the crop size (points) of
  each part.
- `app/zz-specimen.tsx`: renders one kit part of `app/ui/` in one state, on the
  page colour, inside a window the test sizes to the part's crop plus
  `SPECIMEN_MARGIN` (24 px) on each side.
- `app/zz-gallery-specimen.test.tsx`: renders every part in every state the
  `nsgo/test` API can drive (rest, hover, focus, selected, disabled), light
  and dark, and saves `<os>/<scheme>/specimen-<part>-<state>.png`. Its name
  starts with `zz-gallery`, so the gallery CI jobs run it.
- `scripts/refs/gtk-controls.c`, `scripts/refs/macos-controls.swift`,
  `scripts/refs/win-controls/` (WPF on .NET 9 with the Fluent theme): the OS's
  own controls for the same parts and states, saved as
  `refs/<os>/<scheme>/native-<part>-<state>.png` by the `refs-*` jobs. CI only;
  not part of the app.
- `scripts/gallery-site.py`: writes `<id>/specimen.html`, each pair side by
  side at 2x with one mean deltaE. It crops the centre of our specimen window
  back to the part's crop size (same 24 px margin rule the native samples
  use), so no window corner or edge is in a crop. A native crop that is one
  flat colour (every pixel within deltaE 2 of the first) is listed in
  `missing` as "blank native crop" and gives no number.

## Distance number: mean CIE76 deltaE

One number per pair: the mean CIE76 deltaE (Euclidean distance in CIELAB, D65)
between our crop and the native crop, both resized to the same 2x size. Chosen
over SSIM because it is one absolute colour distance per pixel: a tint,
hairline or shadow shift counts directly, and there is no window size or
luminance-only term to pick. `specimen.json` carries `dE` per pair and
`total_dE` for the run; a later slice may only lower it.

2x rule: the smaller crop of a pair is the 1x size, so both scale to twice it.
A 2x macOS capture next to a 1x Linux one needs no scaling.

## States

Driven by the API: rest, hover (`app.hover`), focus (`app.keyboard.press("Tab")`),
selected and disabled (component props). Not drivable: pressed. `nsgo/test`
v0.2.0 (`pkg/tsxtest/tsxtest.go:807-872`) has no press-down step; `press()`
releases before the next step, so no screenshot sees the `active:` styles.
`hover:` styles depend on the `look.ts` work in flight; until then hover
crops match rest.

## Finding 1: the captures have no window material

`app/main.go:104` starts the real app with `nsgo.WindowMaterial(windowMaterial())`;
`windowMaterial` (`app/main.go:114-125`) gives sidebar vibrancy on macOS,
Mica on Windows and sidebar translucency on Linux. `nsgo.WindowMaterial`
sets `o.platform.Material` (`nsgo.go:206-213` in `nsgo-dev/nsgo` v0.7.0).

The test app never goes through that `nsgo.Run` call. `open()` in nsgo-tsx
v0.2.0 starts the app with `nsgotest.Start` (`pkg/tsxtest/tsxtest.go:438`),
and its options (`tsxtest.go:287-445`) have no material:
`storage`, `width`/`height`, `colorScheme`, `locale`, `reducedMotion`,
`increaseContrast`, `speech`, `camera`, `platform`, `safeArea`, `host`,
`clock`, `clipboard`, `updater`, `network`.

- `nsgotest.Option` (`nsgo/nsgotest/nsgotest.go:65-263`) has no material option.
- `testhost.Options` (`nsgo/internal/testhost/testhost.go:41-101`) has no
  `Material` field.
- The platform test hosts open the window without it:
  `internal/platform/macos/testhost.go:66` (`Options{Title: "NSGo test", Width,
  Height, Perf}`) and `:180` (`engine.WindowOptions{Title, Width, Height}`),
  `internal/platform/linux/testhost.go:62`, and
  `internal/platform/windows/testhost.go:44`. `Material` exists on the
  platform options (`internal/platform/macos/macos.go:62-64`, copied at
  `app.go:47`, `:90`, `:164`), so the test window gets
  `WindowMaterialNone`.

Result: gallery, showcase and specimen captures show an opaque window. Sidebar
blur and Mica tint cannot show in them. D5's "window material visible in
captures" cannot be proven until nsgo-tsx or nsgo adds the option; the draft
issue is `docs/upstream/nsgo-tsx-test-window-material.md` (not sent).

## Finding 2: the macOS capture window is not key (active)

The iOS-style active traffic lights need a key window, and AppKit gives a key
window only to the active app (`internal/platform/macos/testsurface.go:788`:
"A background app can have no key window").

- The test window is shown without activating the app:
  `internal/platform/macos/services.go:798-803` (`orderFrontRegardless`,
  then `makeKeyWindow`, no `activateApp`).
- Activation is an opt-in: `nsgo test -target macos -activate`
  (`cmd/nsgo/test.go:169`; env `NSGO_TEST_ACTIVATE=1` at
  `cmd/nsgo/testtarget.go:133-134`; read at
  `internal/platform/macos/testhost.go:59`).
- Even with `-activate`, activation happens only when a keyboard step readies
  the keyboard: `testSurface.PrepareKeyboard`
  (`testsurface.go:873-898`), called from `nsgotest/target.go:947-960`,
  `steps.go:209` and `steps.go:620`. The gallery job
  (`.github/workflows/ci.yml:163`) runs without `-activate`, and the gallery
  and showcase tests use touch presses, so the app never activates.

Result: the grey traffic lights on the macOS CI shot. Both points are in the
draft issue.

## Native references

- Linux: `scripts/refs/linux.sh` builds `scripts/refs/gtk-controls.c` with
  `cc` and libadwaita (`ci.yml` installs `build-essential`, `pkg-config`,
  `libgtk-4-dev`, `libadwaita-1-dev`). The adwaita demo app has no page that
  shows one control per state, so the sample uses libadwaita's own widgets
  and GTK state flags (`PRELIGHT`, `CHECKED`, focus, insensitive). Rendered
  locally at GTK 4.24.2 / libadwaita 1.10.0, light and dark, 32 crops each.
  Build/run on the CI image (libadwaita 1.5) is not checked yet.
- macOS: `scripts/refs/macos.sh` builds `scripts/refs/macos-controls.swift`
  with `swiftc`. The crop is a ScreenCaptureKit capture of our own window
  (current-process content, no Screen Recording permission), with
  `CGWindowListCreateImage` as the fallback; AppKit's `cacheDisplay` does not
  draw layer-backed controls and gave black crops in run 50432202753. Not run
  locally (`swiftc` is not on this machine).
- Windows: `scripts/refs/windows.ps1` calls the built
  `scripts/refs/win-controls/` app; CI builds it with `dotnet build -c Release`
  on windows-latest (Windows Server 2025 ships the .NET 9 SDK). The Fluent
  theme comes from `Application.ThemeMode`; the primary button uses Fluent's
  `AccentButtonStyle` (the Windows accent). WPF's Fluent TextBox has no
  placeholder, so `field-empty` is an empty box. WinUI 3 Gallery is not
  installed: it is a Store MSIX and its controls cannot be put in one state on
  demand. Not run locally (no Windows).
- Windows `row-selected`: WPF Fluent's ListBoxItem fills a selected row with the
  accent at 40 % (light) or 60 % (dark) (`PresentationFramework.Fluent/Resources/Theme/Light.xaml`,
  `Dark.xaml`, `ListBoxItemSelectedBackgroundThemeBrush`). Windows 11's own apps use WinUI's
  NavigationView: a subtle fill and a 3x16 accent pill, which `NavRow` follows. A high dE on
  that pair is expected; do not chase it.
- Missing native pairs, listed by `specimen.html`: `sheet` on all three OSes
  (no native sample sheet); macOS and Windows `hover` (their toolkit has no
  API to set hover without a real pointer); macOS `row` (a source-list row
  needs the app's data source). `button-*`/`chip-*` hover exists on Linux via
  `GTK_STATE_FLAG_PRELIGHT`.

## Limits of the crops

- `specimen-numpad-key-*` clips the top-left 96x80 of the whole NumPad, so the
  top edge of the key below "7" shows in the crop. It keeps the key complete
  if a platform renders it taller.
- The specimen window holds only one part, so it has no dense real data and
  no 1366x768 or 1440x900 size. The per-screen captures of `zz-gallery` cover
  those.
