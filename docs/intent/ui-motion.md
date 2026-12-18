# UI motion pass: what the new versions give, and what FloCafe does

Written 2026-12-18 by the lead, as input for the UI pass after the v162 wave.

## What changed in the libraries

- nsgo-tsx v0.1.0 → v0.2.0: 7 commits, no UI change. It only requires NSGo 0.7.0 (`bce9d44`) and fixes docs and one test (`git log v0.1.0..v0.2.0`).
- NSGo v0.7.0 (CHANGELOG.md, 0.7.0 section) adds, among others:
  - `core.ScreenShared` transitions with `View.MatchID`, and page transition callbacks;
  - `core.List.AnimateFollowEnd` (a list that follows new rows: the POS cart);
  - offscreen `core.Scroll` row culling and lazy `Each` rows (long lists: orders, products);
  - bottom `Sheet` and compact `Dialog` lifted above the keyboard;
  - accent roles derived from `Env.AccentColor`;
  - `RequestAnimationFrame` and touch responder leak fixes.
- What TSX exposes today (`pkg/types/index.d.ts` at v0.2.0): `Animated` (`timing`, values, `interpolate`), `ScreenTransition`, `ShaderTransition`, nav `animation: "slide" | "fade" | "none"`, and `reduceMotion` (line 207).
- The MVP uses none of them: 0 matches for transition or animation in `app/screens` and `app/ui`.

## What FloCafe does (frontend/src, *.tsx)

- 249 `transition-colors` (press and hover colour), 99 `animate-spin` (loading), 35 `transition-all`, 23 `transition-transform`.
- Dialogs, drawers, tooltips and the customer search fade and zoom in (`animate-in`, 15) and out (8), in 200 to 300 ms.
- `prefers-reduced-motion` is respected (`app/globals.css:625`, `TourHost.tsx:161`).

## Rule for the pass

Keep a change only if it brings the MVP closer to FloCafe, or measurably smoother; never one that adds a tap or a wait.
- Candidates: sheet and dialog fade and scale (about 200 ms), the cart following a new item, a loading spinner where FloCafe has one, row culling on long lists.
- Each one turns off when `reduceMotion()` is true.
- Proof: before and after screenshots, frame times on the 1-year DB lists, and a TSX test with reduce motion on.
