# How to make a beautiful native view

Read this before any UI change. Nobody will remind you: the owner expects the polished
native result on every task, on macOS, Windows and Linux, in light and dark.

The numbers live in `docs/ux/os-tokens.md`, each with its source line (WinUI, libadwaita,
Apple HIG) and the value measured on the OS's own apps in CI. This page says how to use them.

## Where the look lives

- All of it is in the kit: `app/ui/look.ts` tokens and the components in `app/ui/`.
- A screen passes content and intent (`variant="primary"`). It never checks the OS,
  never sets colours, radii, borders or shadows on kit parts.
- Fix a look problem once in the kit; every screen gets it. If a screen needs a look the
  kit has not got, add it to the kit with a test.
- Layout is shared by all OSes (staff switch machines). Native feel comes from the parts:
  material, layers, edges, type, states and motion. Do not move layout to look native.

## What makes a view feel native

These are the details people feel without being able to name them.

1. **Material first.** The window shows the system material: macOS vibrancy in the
   sidebar and title bar, Windows 11 Mica behind the window, Adwaita's sidebar colour on
   Linux. Content sits on opaque layers above it. Never paint an opaque grey where the
   material should show.
2. **Layers, not boxes.** Window, sidebar, content, card, floating (sheet, popover,
   toast): each one step apart in tone. Depth comes from tone plus a hairline. Real
   shadows are only for floating layers. A flat white card with a grey 1 px border looks
   like a web form; use the OS's card fill and stroke from `os-tokens.md`.
3. **Hairlines.** Separators and strokes are thin and low-alpha (about 6 to 10 % black
   in light, 8 to 14 % white in dark), never solid grey lines.
4. **The OS's own edge.** Windows controls have a stroke whose bottom edge is a little
   darker (the Fluent elevation border). macOS controls have a hairline and a soft
   shadow. Adwaita buttons are flat tinted fills with no border.
5. **Radii are concentric.** An inner radius equals the outer radius minus the padding.
   Use each OS's own radius for controls and cards (`os-tokens.md`), never one value
   for all.
6. **Type does the hierarchy.** System font at the OS's base size. At most 4 sizes per
   screen; use weight and colour (primary, secondary, tertiary text) before size. Money
   uses tabular figures and is right-aligned. A long name wraps to 2 lines, then ends
   with an ellipsis.
7. **Colour is quiet.** Neutral surfaces. The accent marks only the one primary action,
   the selection and focus. One primary button per view.
8. **Every state.** Rest, hover, pressed, selected, focus and disabled, for every part.
   Hover is a faint tint; pressed is one step darker; focus is the OS's own ring (Windows
   2 px outer plus 1 px inner, Adwaita 2 px accent at 50 %, macOS accent ring); disabled
   lowers opacity and keeps the shape.
9. **Motion is short.** 150 to 250 ms, ease-out, only on state changes and sheets. Honour
   reduced motion.
10. **Icons match the text.** One stroke family, sized to the text, in the text colour
    (accent only when selected).
11. **The window is full.** Grids grow columns with the window. No blank band while items
    wait below the fold. No text outside its card.
12. **Real data.** Judge a view with the dense 1-year data, never with one row.

## Per OS

- **macOS.** Unified title bar: traffic lights sit in the sidebar's top row. Translucent
  sidebar. Selected sidebar row in the accent with white text. 13 pt body. Mode switches
  look like segmented controls, not big pills. Grouped forms are inset rows with
  hairlines. Sheets come from the window's top.
- **Windows 11.** Mica window, content layer with an 8 px corner where it meets the pane.
  Controls 4 px radius with the elevation stroke, cards 8 px with the card stroke. 14 px
  body (Segoe UI Variable). The navigation pane marks the selected item with a short
  accent bar. Title bar 32 px with the system caption buttons.
- **Linux (GNOME).** Header bar with the title centred and flat buttons. Adwaita sidebar
  colour. Boxed lists: rows in a 12 px card, split by hairlines. Buttons 9 px radius, a
  tinted neutral fill, the accent only on the suggested action. Adwaita's own blue fails
  4.5:1 with white text, so the kit uses the nearest AA shade.

## Rules that win over a source value

- Contrast: 4.5:1 for text (3:1 for large text). If a source colour fails, use the nearest
  shade that passes, and write why in a one-line comment.
- Touch: the tap area stays 44 px. A control may look smaller only if its tap area does not.
- No change of a testID, visible text, tap count or money-safety step.

## How to check your work

1. Render it: the gallery (`app/zz-gallery*.test.tsx`) on Linux here; macOS and Windows
   on CI's real runners. Look at light and dark, at 1366x768 and 1440x900, with dense
   data.
2. Compare it with the OS's own apps: the reference shots (`refs-*`) and the specimen sheet
   on Pages, part by part at 2x. The distance number per pair may only go down.
3. Check every state of each part you touched, not only rest.
4. The gates must pass: token, layout probe, a11y, contrast and raw-control guard. They
   run with the tests in `app/` (`go test ./...` and `go tool nsgo test`).
5. A flaw you see in passing is part of the job: fix it, or write it in your report.

## Mistakes we already made

- CI captures without the window material and with an inactive window (grey traffic
  lights): the app looked flat and dead. Check the capture shows what users see.
- Category chips as big bordered pills that wrap to 3 rows on macOS.
- Flat white cards with grey borders on every OS.
- A kitchen board with 2 columns and a blank third of the window; card text running past
  the card edge.
- One radius and one blue for all three OSes.
