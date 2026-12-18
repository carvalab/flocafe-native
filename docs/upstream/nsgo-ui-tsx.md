# Draft: nsgo-ui support for TSX apps

Status: draft, not sent. Send only after the owner says so.
To: https://github.com/nsgo-dev/nsgo-ui (issue)
Why this repo: we build a desktop POS app in NSGo TSX (`nsgo v0.7.0`,
`nsgo-tsx v0.2.0`, pure Go, `CGO_ENABLED=0`) and want to use
`pkg/contract` as a test-only dependency for our component kit.

---

**Title:** Using nsgo-ui components and `pkg/contract` from a TSX app

Hi,

We tried `github.com/nsgo-dev/nsgo-ui` at commit `a496b4a`
(`v0.0.0-20261218115141-a496b4aba5b4`) with NSGo `v0.7.0` and nsgo-tsx
`v0.2.0` in a TSX app. The module builds with `CGO_ENABLED=0` and our
tests import it only from `_test.go` files.

What worked:

- `go get github.com/nsgo-dev/nsgo-ui@a496b4a` and a pure Go build.
- Mounting a TSX entry in `nsgotest.Start` and calling
  `contract.CheckFocus(t, app, "id:...")`.
- `contract.CheckPattern(t, app, contract.PatternDisclosure, ...)` on a
  TSX sheet trigger and its content: the trigger has role button and an
  expanded state, and the content shows only while expanded.

What we could not do, and would like to ask for:

- **A TSX dialog/sheet with an accessible tree.** `contract.PatternDialog`
  expects a dialog that takes focus, keeps Tab inside, closes on Escape
  and returns focus to the trigger. On a TSX app, `nsgo/ui` `Sheet` (a Go
  component) can be used through its TSX face, but its backdrop is a
  full-window pressable with no role or accessible name, and its panel is
  a pressable view that overlaps the controls inside it. Our accessibility
  and layout gates reject both (a pressable must have a role and a name;
  pressables must not overlap). A TSX `Dialog` exists (`nsgo/base`), but
  it has the same backdrop and pressable panel, and neither dialog nor
  sheet moves focus in or returns it to the trigger.
- **A modal TSX primitive.** Building the sheet from `Overlay` gives us a
  named `role="dialog"` panel, Escape through `onCancel` and a labelled
  backdrop we draw ourselves, but `Overlay` is not modal: Tab still reaches
  the screen behind it, and focus is not returned to the trigger on close.
  `PatternDialog` therefore cannot pass. Is there a planned TSX component
  (or props on `Overlay`/`Dialog`) for a modal layer with focus confinement
  and focus return?
- **`contract` on TSX-hosted dialogs.** If TSX apps are expected to build
  dialogs without the Go `nsgo/ui` components, could `pkg/contract` (or a
  short doc note) say how `PatternDialog` / `PatternAlertDialog` should be
  wired for them? Right now the pattern assumes the trigger and modal
  wiring that `nsgo/ui`'s own dialog/sheet provide.

We are not asking for release tags; the commit pin is fine for tests. A
pointer to the recommended TSX approach would be enough.

Thanks.
