# UI architecture

Status: accepted for one pilot screen (`app/screens/PaymentMethodsSection.tsx`), 2026-12-23.
Other screens move when someone changes them.

## Decision

Four layers. A layer reads only the ones above it in this table.

| Layer | Holds | Where | Held by |
|---|---|---|---|
| Theme | colours, corner radius, per OS, light and dark | `app/nsgo_theme.go` | `TestNsgoThemeMatchesLook` |
| Look | what a theme cannot carry: per-OS shapes, shadows, type sizes, motion | `app/ui/look.ts` | `app/look_tokens_test.go` |
| Kit | controls and blocks: look, 44 px target, focus ring, accessible name | `app/ui/*.tsx` | `app/ui_kit_contract_test.go` |
| Screen | content, data, actions, layout classes, theme colours by name | `app/screens/*.tsx` | `TestRawControls`, `TestScreenLookReadsNeverGrow`, `TestNoTSXWarnings` |

So in a screen:

```tsx
<Section title="Split checks" status={status()}>
  <Text>Primary text needs no colour</Text>
  <Text class="text-sm text-text-secondary">Theme colours are class names</Text>
  <Button variant="primary" onPress={save}>Save</Button>
</Section>
```

## Why

Screens read `look.*` 938 times before this. 536 of those were the primary and
secondary text colours: the theme's job, done by hand on each line. NSGo already does
it: text inherits the theme's text colour (`core/commit.go`, `resolveNode`) and palette roles are
classes (nsgo `docs/public/en/styles.md`, "Classes").

`look.ts` sets the theme when it loads (`applyTheme`). Before, only `app/main.go` and
`app/kds_web.go` did, so tests and gallery screenshots drew NSGo's default colours.

A misspelt colour class fails `TestNoTSXWarnings`: NSGo logs "unknown class".

A `look.*` token can carry its own `dark:text-…`, which wins in dark mode. To recolour text
that uses one, name both: `look.chip.off + " text-text-secondary dark:text-text-secondary"`.

## Name a new theme colour

Add it to `nsgoPaletteSpec` for each OS and scheme, and check it in
`TestNsgoThemeMatchesLook`. Do not take `secondary`, `muted`, `accent` or another
shadcn/ui name: NSGo has them as fills (`core/theme.go:280`), so `text-secondary` would be
almost invisible text without our theme. That is why ours is `text-secondary` as a
colour and `text-text-secondary` as a class, like NSGo's own `text-text-muted`.

## Not chosen

- **Copy an nsgo-dev app.** Each has its own structure and they write UI in Go. spruce has
  a kit, and its pages still read the palette 83 times: a kit with no test does not hold.
- **A `Txt` component per text role.** The theme class does it with no new part to learn.
- **Move every control at once.** Text colours moved in one step: a script changed them and
  every gallery text kept its colour. Buttons and fields change what people see, so they go
  screen by screen. The ceiling makes it go one way.

## Pilot result

| | Before | After |
|---|---:|---:|
| Lines in the screen | 258 | 170 |
| `look.*` reads | 33 | 2 |
| Controls made by hand | 10 | 0 |
| Known accessibility failures | 3 | 0 |

`Section` adds 31 lines, once. Checked in a real Linux window, light and dark. Not
checked: macOS and Windows windows (CI captures them).
