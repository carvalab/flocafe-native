# Draft issue (not sent): nsgo-tsx test API cannot set the window material or make the test window key

Repo: `nsgo-dev/nsgo-tsx` (installed here: v0.2.0), with `nsgo-dev/nsgo` v0.7.0.
Draft only. Do not send it until a person approves it.

## What we see

The FloCafe app runs with `nsgo.WindowMaterial(windowMaterial())` in `app/main.go`
(sidebar vibrancy on macOS, Mica on Windows, translucency on Linux). Under
`nsgo test -target` the captures of the same app have no material: the window
stays opaque, so the sidebar blur and the Mica tint never show in a screenshot.

On the macOS CI run the traffic lights draw grey (inactive window), because the
test app is never the active app.

## Where it comes from (read 2026-12-19)

- `pkg/tsxtest/tsxtest.go:287-445` (`open(entry, options)`): the options are
  `storage`, `width`/`height`, `colorScheme`, `locale`, `reducedMotion`,
  `increaseContrast`, `speech`, `camera`, `platform`, `safeArea`, `host`,
  `clock`, `clipboard`, `updater` and `network`. There is no option for the
  window material or for activating the app. The test starts the app with
  `nsgotest.Start` (`tsxtest.go:438`), so the options of the app's own
  `nsgo.Run(..., nsgo.WindowMaterial(...))` are never applied.
- `nsgo/nsgotest/nsgotest.go:65-263`: the `nsgotest.Option` list has no
  material and no activation option either.
- `nsgo/internal/testhost/testhost.go:41-101`: `testhost.Options` has no
  `Material` field.
- The platform test hosts open the window with that Options struct:
  `internal/platform/macos/testhost.go:66` and `:180`,
  `internal/platform/linux/testhost.go:62`,
  `internal/platform/windows/testhost.go:44`. `Platform Options.Material`
  exists (`internal/platform/macos/macos.go:62-64`, copied at `app.go:47`,
  `:90`, `:164`), but the test host leaves it zero (`WindowMaterialNone`).
- On macOS the test window is ordered in front and made key inside the app
  only (`internal/platform/macos/services.go:798-803`: `orderFrontRegardless`
  then `makeKeyWindow`), without activating the app. AppKit gives a key window
  only to the active app (`internal/platform/macos/testsurface.go:788`: "A
  background app can have no key window"), so the window controls draw in
  their inactive look.
  Activation exists only as the CLI flag `nsgo test -target macos -activate`
  (`cmd/nsgo/test.go:169`, `cmd/nsgo/testtarget.go:133-134` → env
  `NSGO_TEST_ACTIVATE=1`, read at
  `internal/platform/macos/testhost.go:59`), and it runs only when a keyboard
  step readies the keyboard (`testsurface.go:873-898`, called from
  `nsgotest/target.go:947-960`, `steps.go:209`, `:620`). A test that only
  presses controls never activates.

## What we ask for

1. An `open()` option (and a matching `nsgotest.Option` and
   `testhost.Options` field) to set the main window's material, for example
   `material: "sidebar" | "mica" | ...` or a value forwarded to the window the
   app opens, so target screenshots show the material the app ships with.
2. A way to make the test window key on macOS: either an `open()` option
   `activate: true` that activates the app and makes its window key when the
   run has a graphical session, or document that `-activate` also activates
   for screenshots, not only for keyboard steps. A test with no keyboard step
   must be able to capture an active window.
3. While there: a press-and-hold step (`pressDown`/`pressUp`, like
   `nsgotest.App.PressDown`/`PressUp`) in the JS API, so a test can capture the
   pressed state. Today `press()` releases before the next step, so no
   screenshot shows the `active:` styles.

## Workaround we use now

None for the material: the specimen and showcase captures show
`WindowMaterialNone`. The specimen sheet still compares shapes, colours and
layers against each OS's own controls, and the finding is written down in
`docs/ux/specimen-sheet.md`.
