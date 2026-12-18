# Spec: native UI per platform

Intent: docs/intent/native-ui.md.

## What the platform gives us (checked at the tags)
- Window material: Go `nsgo.WindowMaterial(desktop.WindowMaterialSidebar)` and the
  other `desktop.WindowMaterial*` values (nsgo v0.7.0 `desktop/desktop.go:88-101`;
  nsgo-tsx v0.2.0 `examples/gallery/main.go:30` uses it).
- Blur behind a node: style `backdropFilter: "blur(20px) saturate(1.8)"`
  (nsgo-tsx v0.2.0 `pkg/tsx/stylekeys.go:334`, `pkg/types/types.d.ts:146`).
- Per-OS values: `Platform.select({ macos, windows, linux, default })` and
  `Platform.os` (nsgo-tsx v0.2.0 `pkg/tsx/env.go:79`).
- Light/dark: `dark:` classes and `setColorScheme` (app `ui/theme.ts`); FloCafe's
  Appearance setting (light, dark, system) stays the switch, default system.

## Design
1. One token module `app/ui/look.ts`: per OS (macos, windows, linux) the class
   strings and styles for: window/background, sidebar, title bar, card, list row,
   primary/secondary/destructive button, input, chip, sheet/dialog, backdrop,
   toast, separator, radius, shadow, accent, text levels, motion durations.
   Every value has a light and a `dark:` form. Screens use tokens, not raw colors.
2. Frame: window material per OS in `app/main.go` (macOS Sidebar, Windows Mica-like
   material, Linux the material NSGo supports, else none). Sidebar and title bar
   are translucent where the material shows; opaque fallback when it does not.
3. Motion: press feedback in the same frame (active: state, no delay); transitions
   150 ms with `ui/motion.tsx`; reduce motion gives 0 ms. No blank first frame:
   a screen renders its frame before data.
4. Screens: all 42 in `app/screens`, plus `App.tsx`, `Device.tsx`, `Kds.tsx`.
   Layout per OS may differ (for example macOS sidebar list, Windows NavigationView
   style), but every action keeps its tap count and money-safety step.

## Proof
- `app/zz-gallery.test.tsx`: renders every screen in light and dark and saves a
  PNG per screen to `$FLO_GALLERY_DIR/<os>/<scheme>/<screen>.png`. It runs on the
  host OS with `go tool nsgo test -run 'TestTSX/zz-gallery'`.
- CI job `gallery` on ubuntu, macos, windows uploads the PNGs as one artifact
  (added after the repo is public; Linux runs here first).
- Tap counts: the existing flow tests stay green unchanged; a test that changed
  a tap count is a fail.
- Frame time: `go tool nsgo test -target linux -fps -run 'TestTSX/zz-perf'`
  before and after; mean and p95 must not get worse.
- The full check in docs/night-plan.md prints CHECK_OK.

## Slices
- S0 tokens, frame, motion, dialogs, Login, gallery test (first, alone).
- S1 daily: Pos*, Split, PosPaid, Tables, Kitchen*, Waiter, Kds, Role, Device.
- S2 back office: Dashboard, Orders, Products, Customers, Staff, Inventory,
  Expenses, Cash, RecipeSection, StationsSection.
- S3 settings: Settings.tsx and every *SettingsTab / *Section not in S2.
S1 to S3 run in parallel after S0 is merged.
