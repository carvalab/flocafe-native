# UI motion pass on the POS app (MVP), NSGo v0.7.0 / nsgo-tsx v0.2.0

Date: 2026-12-18. Branch `pocket/v162-ui-pass-nsgo-v0-7-0-81f614`, base `1beecc3` (`8a2f9dd` for the file cap check).
Each change is kept because it brings the screen closer to FloCafe (file:line) or
removes a layout defect. Rule from `docs/intent/ui-motion.md`: never add a tap or
a wait; every motion turns off under reduce motion.

## 1. POS Pay button cut off at 1280x800 (E2E-REPORT.md polish item)

- **What changed.** `app/screens/Pos.tsx`: the customer picker and category chips
  moved into the product column, and the cart panel is now a full-height column
  whose rows scroll inside it (`List` `testID="cart-lines"`), so Subtotal, Tax,
  Charges, Total, Hold order, Send to kitchen and Pay stay in the window. The
  cart row moved to `app/screens/PosCartLine.tsx` so `Pos.tsx` stays under the
  1000-line cap (976 lines).
- **Why kept.** FloCafe's cart column runs the full height and its rows scroll
  (`frontend/src/components/pos/CartPanel.tsx:931-938`), with the totals and
  checkout below them.
- **Test.** `app/pos-layout.test.tsx`: five cart lines at 1280x800 and 1024x768,
  then `app.press("id:pay")` and the Payment screen must show. RED before the
  change: both sizes failed with `nothing pressable under "id:pay"` and the dump
  placed `id=pay` at y=639 inside a cart panel taller than the window. GREEN
  after: both sizes pass.
- **Before image.** `/tmp/evidence/v162-ui/00-ref-pos-cart-before-mvp-1280x800.png`
  (the existing `e2e-daily/03-pos-cart-mvp.png`, one line, old layout, the cart
  column starting below the category row) next to
  `/tmp/evidence/v162-ui/00-ref-pos-cart-flocafe.png` (FloCafe, cart column full
  height, rows scrolling, Hold + Place order pinned at the bottom).

## 2. Cart list follows a newly added line

- **What changed.** The cart rows are a `List` with `alignment="bottom"` and
  `keyExtractor`, so the list rests at its end and keeps following as lines are
  added; the new line shows without a manual scroll.
- **Why kept.** NSGo v0.7.0 list follow (`core/list.go:64-80`); FloCafe's cart
  scroll area keeps its newest item in view (`CartPanel.tsx:931-938`).
  **Limit:** nsgo-tsx v0.2.0 exposes `alignment` and
  `maintainVisibleContentPosition` but not `core.List.AnimateFollowEnd`
  (`/tmp/ntsx/pkg/tsx/elements.go:281-346`), so the follow is immediate, not
  animated. Nothing to turn off under reduce motion here.
- **Test.** `app/pos-layout.test.tsx` passes with five lines, and
  `app/app.test.tsx` "hold order saves the cart..." still finds the first row
  after a resume (it failed while the row list was 20 pt tall; the full-height
  column fixed that).

## 3. Dialog panels fade and zoom in over 200 ms

- **What changed.** `app/ui/motion.tsx` adds `DialogIn`: a `View` whose style is
  bound to `createMotion({ initial: { opacity: 0, scale: 0.95 }, enter: {
  keyframes: { opacity: [0, 1], scale: [0.95, 1] } }, duration: 200, easing:
  Easing.out(Easing.cubic) })`. `PosDiscountSheet`, `ProductOptionsSheet`,
  `Cash`'s drawer-movement sheet and `Orders`' cancel and refund sheets mount
  their panel inside `<If when={open}>` so the motion is created and played on
  every open.
- **Why kept.** FloCafe's dialog content fades in and zooms from 95% over
  200 ms (`frontend/src/components/ui/dialog.tsx:58`). NSGo lands a `Motion` at
  once when reduce motion is on (`core/motion.go` `Motion.Play`), and its own
  sheet slide-in already turns off under reduce motion
  (`base/internal/sheet/sheet.go` `reduced()`).
- **Test.** `app/ui-motion.test.tsx`: with `reducedMotion: true` and a manual
  clock that never advances, the discount sheet is pressable, takes text and
  closes at once; the same flow with reduce motion off still works when the
  clock runs 500 ms.
- **Limit of that test.** `nsgo/test` has no readout of animated values
  (`/tmp/ntsx/pkg/types/test.d.ts`: `shows`, `value`, `texts`, `count`,
  `spanStyle`), so the test proves the sheet is usable under reduce motion, not
  the absence of the style binding itself. The absence comes from the engine:
  `core.Motion.Play` reads `Env.ReduceMotion` (`core/motion.go`) and
  `tsx/animated.go:992` adds `ignoreReduceMotion`; neither preset sets it.

## 4. Spinner while the WhatsApp pairing QR is made

- **What changed.** `app/screens/WhatsAppSection.tsx` shows `nsgo/ui`'s
  `Spinner` (16 pt) and "Generating QR…" while its existing `busy` signal is
  true and no QR image is there yet.
- **Why kept.** FloCafe shows `<Loader2 className="size-4 animate-spin" />`
  with `qrGenerating` ("Generating QR…") on the same action
  (`frontend/src/app/(dashboard)/whatsapp/page.tsx:959`,
  `lib/i18n/messages/en.json:3793`).
- **Reduce motion.** NSGo's spinner stands still under reduce motion
  (`ui/progressring.go:62`).
- **What was not tested.** Pressing `whatsapp-connect` starts a real WhatsApp
  Web connection in the Go service (`whatsapp/guard.go:47`), and the harness has
  no hook for `SetSenderForTest`, so the busy row was not driven in a test or a
  screenshot. Only the existing `whatsapp.test.tsx` flow was re-run.

## Screenshots (real app, Xvfb, 1280x800, `go tool nsgo dev -automation` + `go tool nsgo mcp`)

Base is `1beecc3` in a second worktree (`/tmp/ui-base`, removed after); both
builds ran `nsgo dev` on Xvfb `:131` with a fresh `flo.db` copy, driven by the
same mcp script (login Demo Owner 1234, Table 1, six cart lines, discount 10%).
Images in `/tmp/evidence/v162-ui/`:

| File | What it shows |
|---|---|
| `01-pos-cart-before-base-1280x800.png` | base, 6 lines: cart column runs off the window; it stops at "Discount" and Pay is not on screen |
| `02-pos-cart-after-1280x800.png` | after, 6 lines: rows scroll in the cart column; Subtotal 1210, Hold order, Send to kitchen and Pay are all in the window |
| `03-discount-sheet-before-base-1280x800.png` | base, discount sheet open |
| `04-discount-sheet-after-1280x800.png` | after, discount sheet open (fade and zoom from 95% settled) |
| `00-ref-pos-cart-before-mvp-1280x800.png`, `00-ref-pos-cart-flocafe.png` | the earlier e2e-daily reference pair |

A defect found by this walk and fixed: `DialogIn` first passed `initial` to
`createMotion`, which sets the values after the enter run has started and so
stopped it; the panel stayed at opacity 0 and the sheet showed an empty white
box (seen in the first after shot). `app/ui/motion.tsx` now relies on the enter
keyframes alone, and shot 04 shows the content.

### 1024x768 native: not captured

`app/main.go` fixes the window at `nsgo.WindowSize(1280, 800)` and
`nsgo.WindowMaximized()`. Xvfb has no window manager, so the window stays
1280x800 on any screen size (mcp `windows` reported 1280x800 on a 1024x768
Xvfb). The 1024x768 proof is the TSX test `app/pos-layout.test.tsx`.

## Frame times: cart adds measured, dialog not measured

Lead run, 2026-12-18, one run per build on Xvfb `:141`, `go tool nsgo test -target linux -fps -run TestTSX/zz-perf`. The test signs in, opens Table 1 and adds 40 products (8 rounds of 5, 120 ms apart). It was a temporary file and was not committed; a copy is in `/tmp/evidence/v162-ui/zz-perf.test.tsx`. The logs are `perf-cart-base.log` (base `1beecc3`) and `perf-cart-after.log`. The values are the last rolling Perf line of each run:

| Build | frame mean | p50 | p95 | p99 | dropped |
|---|---:|---:|---:|---:|---:|
| base `1beecc3` | 1.34 ms | 0.28 ms | 6.26 ms | 38.38 ms | 2% |
| after (UI pass) | 0.06 ms | 0.02 ms | 0.29 ms | 0.30 ms | 0% |

My guess: the cart rows now sit in a `List`, so an add lays out the visible rows only. The base build adds each row to a plain column. There was one run per build, and the machine also ran other jobs. The trend is clear, but the exact numbers are not a benchmark.

Not measured: the dialog open. In the test window the discount field is below the fold on the base build.

## Checks run

- `app/pos-layout.test.tsx`: failed before the change at 1280x800 and 1024x768,
  passes after.
- `app/ui-motion.test.tsx`: passes.
- `go tool nsgo check` and `go tool nsgo test` (286 passed, 0 failed, 1 skipped).
- `~/.pi/agent/check-file-cap.sh 8a2f9dd` prints nothing (`Pos.tsx` 976 lines).
