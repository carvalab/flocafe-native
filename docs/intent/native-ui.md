# Intent: native UI per platform

Confirmed by the owner on 2026-12-18 (interview, explicit "yes, plus dark mode").

- Outcome: each OS gets its own native look on every screen.
  macOS: glass sidebar and unified title bar, like Apple's own apps (Notes, Finder).
  Windows 11: Mica and Fluent controls, like Windows Settings.
  Linux: clean, Adwaita-like, blur where the compositor allows it.
  More detail everywhere: depth, spacing, type, icons. Light and dark follow the system.
- Feel: it must feel instant. A press answers in the same frame, motion is about
  150 ms, no screen opens blank. Reduce motion is respected.
- User: FloCafe cashiers and owners; the FloCafe maintainers who see the pitch.
- Success: CI screenshots every screen on macOS, Windows and Linux, light and dark,
  in one gallery the owner judges. Tap counts and money-safety steps equal FloCafe.
  Frame times do not get worse.
- Constraint: nsgo v0.7.0 and nsgo-tsx v0.2.0. No Go logic change; all tests green.
  Runs in parallel with the publish work.
- Out of scope: new features, money logic, the database, Android.
