# Agent rules for this repo

Follow `CONTRIBUTING.md`. It is the one source of rules for people and agents.

The rule agents break most: every UI change uses the shared NSGo TSX components in `app/ui/`
(Go UI only in extreme cases TSX cannot do).
The per-platform look lives in the component, never at the place it is used. Never
hand-make `<View role="button">` or a raw input in a screen; add a component with its
test instead.

## Never guess (owner rule)

- Before you write a control or call nsgo, find what exists, in this order:
  the kit in `app/ui/`, then upstream nsgo and nsgo-tsx (`CONTRIBUTING.md`,
  "Order of choice"). nsgo-tsx is a partial port of nsgo's Go API: find the
  TSX mapping in `docs/ux/nsgo-references.md` before you call anything "Go only".
- Every claim about nsgo cites its source file and line, or says "Not checked".
- New screen or settings tab: follow `CONTRIBUTING.md`, "Add a screen or a
  settings tab". The known lists only shrink: fix the screen, never add an entry.
- A doc that made you guess is a bug: fix the doc in the same change.

## Always the polished native version (owner rule, 2026-12-19)

Every task, asked or not, ends at the polished native result: the screen looks at home
on macOS, Windows and Linux, fills its window, and shows real data with no clipped or
empty corners. Do this without being asked, and without extra options, layers or
features. Keep the smallest change that gets there.

- Start from primary sources: each OS's own design guide and toolkit values, and the real
  OS reference screenshots from CI. The FloCafe Electron app is the baseline the native
  app must beat.
- https://flopos.com is the current FloCafe site: a reference for the public page, not a
  template. Show the native app our own best way.
- How to make it beautiful, in detail: `docs/ux/native-look.md`. Read it before any UI
  change; nobody will repeat it to you.
- Look at the rendered result on all three systems, light and dark, before you say done.
- A flaw you see in passing is part of the job: fix it, or write it in the report.
