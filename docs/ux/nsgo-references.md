# How the best NSGo desktop apps look native
Research notes for our TSX kit (`app/ui/`). Every claim names its file and line at the
commit I read. Anything I did not read at the source is marked **Not checked**.

What I read: [nsgo](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4) `79fd848b`
(core, `ui/`, `desktop/`, `internal/platform/*`), [nsgo-tsx](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5) `6898e313`
(TSX types and `nsgo/ui` bindings), and five Go-UI apps:
[govault](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be) `be7421c8` (383 stars),
[nsgo-scenra](https://github.com/nsgo-dev/nsgo-scenra/blob/01192dd81b1af98654e277668eaeeba5209d5a47) `01192dd8`,
[nsgo-hando](https://github.com/nsgo-dev/nsgo-hando/blob/9eba629b20b17006d2cc42d5e2ec4c189601f19d) `9eba629b`,
[nsgo-onegit](https://github.com/nsgo-dev/nsgo-onegit/blob/0cf5a4f66e9edbfc39bbbb17c402f784b974af53) `0cf5a4f6`,
[jimo](https://github.com/nsgo-dev/jimo/blob/d3c70f97ee99c24e1c1e89d56cf1c04aa9d1faa6) `d3c70f97`.
I did not run any of these apps. Visual notes come from the README screenshots.

## What the screenshots show
- [govault light](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/docs/screenshots/vault-light.png) / [dark](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/docs/screenshots/vault-dark.png): three opaque panes, 52 pt top bar with the traffic lights inside the sidebar band, 28 pt sidebar rows at 13 px, selected content row filled blue with white text, hairlines. No vibrancy or Mica.
- [scenra](https://github.com/nsgo-dev/nsgo-scenra/blob/01192dd81b1af98654e277668eaeeba5209d5a47/.github/screenshots/en/app-light.png): hidden title bar with the traffic lights in the top row; sidebar and right inspector float as rounded cards (inset shell); selected sidebar row is a soft grey tint.
- [hando macOS](https://github.com/nsgo-dev/nsgo-hando/blob/9eba629b20b17006d2cc42d5e2ec4c189601f19d/assets/screenshots/macos-en.png): traffic lights in the sidebar header with the toggle beside them, muted section captions, 32 pt rows, selected row on a quiet tint with an accent icon, white cards with a hairline and 12 pt radius, mint accent. Opaque window.
- [onegit](https://github.com/nsgo-dev/nsgo-onegit/blob/0cf5a4f66e9edbfc39bbbb17c402f784b974af53/docs/images/screenshot.jpg): hidden title bar with a custom toolbar, 13 px sidebar rows, selected row on a soft grey tint; asks for `WindowMaterialSidebar`.
- [jimo](https://github.com/nsgo-dev/jimo/blob/d3c70f97ee99c24e1c1e89d56cf1c04aa9d1faa6/apps/web/public/writing.png): clean light layout, no platform chrome tricks.
The pattern: the most polished apps get nativeness from a hidden title bar, the platform material or a quiet opaque surface, a shared sidebar and type scale, and the OS's own switch. None paints fake per-OS chrome.

## Techniques

### 1. System accent colour, with AA text on it
- **Screen:** accent of buttons, selection, focus and caret follows the user's OS accent
  in light and dark and on live changes; text on it flips between white and dark ink.
- **Where:** [core/systemaccent.go#L7-L34](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/systemaccent.go#L7-L34)
  (`withSystemAccent` / `applySystemAccent` derive `Accent`, hover/pressed, `AccentText`,
  `Selection`, `Focus`, `accentFill` from one colour);
  [core/systemaccent.go#L36-L44](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/systemaccent.go#L36-L44)
  (`accentTextColor`: `#1f1f1f` above WCAG luminance 0.36, else white);
  [core/theme.go#L546-L563](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/theme.go#L546-L563)
  (`systemDefaultTheme` applies it when the app sets no theme);
  [core/env.go#L723-L726](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/env.go#L723-L726)
  (`AccentColor` is 0 where the platform reports none).
  Platforms: macOS `controlAccentColor`, 0 on Multicolor
  ([accent.go#L18-L33](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/macos/accent.go#L18-L33));
  Windows registry `AccentColorMenu` / `DWM\AccentColor`, followed live
  ([env.go#L691-L705](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/windows/env.go#L691-L705),
  [env.go#L637](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/windows/env.go#L637));
  Linux portal `accent-color` with GNOME 47+ GSettings fallback
  ([accent.go#L12-L24](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/linux/accent.go#L12-L24)).
  Apps that call `SetTheme` keep their own accent: govault `#175ddc`
  ([theme.go#L19-L26](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/theme.go#L19-L26)),
  hando teal ([theme.go#L7-L36](https://github.com/nsgo-dev/nsgo-hando/blob/9eba629b20b17006d2cc42d5e2ec4c189601f19d/theme.go#L7-L36)).
- **TSX today (a):** `token("accentFill")`, `token("accentText")`, `token("accent")`,
  `token("focus")`, `token("selection")`
  ([index.d.ts#L218-L221](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/types/index.d.ts#L218-L221),
  [services.go#L721-L738](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/tsx/services.go#L721-L738),
  [declarations.go#L108-L141](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/tsx/declarations.go#L108-L141)).
  Tailwind role classes `bg-accent-fill`, `text-accent`, `text-on-accent` read the same
  palette (gallery [Terminal.tsx#L83](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/examples/gallery/demos/Terminal.tsx#L83)).
  FloCafe sets no theme (`app/nsgo.yaml`), so the palette already carries the system
  accent. That `token()` re-runs on a palette change is a code reading; **Not checked**.
- **Kit change:** `app/ui/look.ts` hardcodes `#0064e1` / `#0067c0` / `#1c71d8` in
  `accent.*`, `button.primary`, `chip.on`, `sidebarRowActive`. Use `bg-accent-fill` /
  `text-on-accent` / `text-accent` and `token("focus")`, keeping the per-OS shades as
  fallback when the platform reports no accent. Fixed white labels on accented buttons
  also fail AA on light accents; the palette flips ink by luminance. **Cost: M.**

### 2. Window material and translucency
- **Screen:** macOS vibrancy in sidebar/title bar, Windows 11 Mica behind the window,
  Linux translucent material on composited GTK; opaque chrome where none shows.
- **Where:** [desktop/desktop.go#L157-L191](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/desktop/desktop.go#L157-L191)
  (`SetWindowMaterial`, `ShowsMaterial`), [nsgo.go#L206-L213](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/nsgo.go#L206-L213)
  (`WindowMaterial` at launch), names at
  [desktop/desktop.go#L88-L108](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/desktop/desktop.go#L88-L108).
  macOS `NSVisualEffectView` with AppKit material codes
  ([material.go#L31-L70](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/macos/material.go#L31-L70));
  Windows `DWMWA_SYSTEMBACKDROP_TYPE` (Mica 2, Acrylic 3, Mica Alt 4) only on Windows 11
  22H2 build 22621+
  ([material.go#L16-L31](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/windows/material.go#L16-L31),
  [material.go#L74-L76](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/windows/material.go#L74-L76));
  Linux per-window GTK CSS provider while the display composites
  ([material.go#L7-L15](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/linux/material.go#L7-L15),
  [material.go#L40-L50](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/linux/material.go#L40-L50)).
  Chrome leaves it showing: `Chrome` returns colour 0 while `ShowsMaterial` is true, else
  the inset colour
  ([ui/shell.go#L33-L39](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/shell.go#L33-L39));
  `PlainShell` does the same for the page
  ([ui/plainshell.go#L12-L39](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/plainshell.go#L12-L39)).
  onegit passes `WindowMaterialSidebar`
  ([main.go#L35-L36](https://github.com/nsgo-dev/nsgo-onegit/blob/0cf5a4f66e9edbfc39bbbb17c402f784b974af53/apps/onegit/main.go#L35-L36));
  the NSGo gallery does too
  ([main.go#L30](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/examples/gallery/main.go#L30)).
  govault ([main.go#L14](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/main.go#L14)),
  scenra ([main.go#L48-L49](https://github.com/nsgo-dev/nsgo-scenra/blob/01192dd81b1af98654e277668eaeeba5209d5a47/cmd/scenra/main.go#L48-L49))
  and hando ([main.go#L12-L15](https://github.com/nsgo-dev/nsgo-hando/blob/9eba629b20b17006d2cc42d5e2ec4c189601f19d/main.go#L12-L15))
  pass none and stay opaque.
- **TSX today:** (b) through the app's Go code. The launch option is Go-only and already
  set in `app/main.go#L112-L127` (Sidebar on darwin/linux, Mica on windows). The TSX
  `nsgo/desktop` module has no material call
  ([platform.go#L25-L50](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/tsx/platform.go#L25-L50)).
  Wrap `desktop.ShowsMaterial` with `fn.RegisterLocal` (`app/internal/fn/fn.go#L80`) and
  import it from TSX. `SidebarShell` already hides the title bar and uses `ui.Chrome`
  ([ui/sidebarshell.go#L110](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebarshell.go#L110)).
- **Kit change:** `app/App.tsx#L160-L175` and `#L190` paint `look.sidebar` and
  `look.titleBar` (`bg-[#f2f2f2]/92 backdrop-blur-2xl`) inside the shell, over the OS
  material. Add `showsMaterial()` to the Go bridge; add `look.chrome` that is
  `bg-transparent` with no CSS blur while it is true. **Cost: M** (small Go wrapper, one
  token, App.tsx).

### 3. Title bar, traffic lights and drag regions
- **Screen:** system title bar hidden so the app's bar fills the top; it drags the
  window, keeps content clear of traffic lights / caption buttons, and the system centres
  its controls in the bar's height.
- **Where:** [nsgo.go#L178-L183](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/nsgo.go#L178-L183)
  (`WindowTitleBar`), [desktop/desktop.go#L140-L155](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/desktop/desktop.go#L140-L155)
  (`SetTitleBar`, `TitleBar` insets, `SetWindowControls`);
  shell header 48 pt and `ShellHeaderHeight` = max(48, system bar)
  ([ui/shell.go#L12-L24](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/shell.go#L12-L24)).
  scenra: 40 pt header, hidden on every desktop
  ([header.go#L15-L38](https://github.com/nsgo-dev/nsgo-scenra/blob/01192dd81b1af98654e277668eaeeba5209d5a47/scenraview/header.go#L15-L38),
  [main.go#L181-L184](https://github.com/nsgo-dev/nsgo-scenra/blob/01192dd81b1af98654e277668eaeeba5209d5a47/cmd/scenra/main.go#L181-L184)).
  govault: 52 pt, hidden on macOS only
  ([mainview.go#L16-L19](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/mainview.go#L16-L19)),
  with a 52 pt drag strip at the top of sidebar and toolbar
  ([theme.go#L110-L113](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/theme.go#L110-L113),
  [vault.go#L190-L193](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/vault.go#L190-L193)).
- **TSX today (a):** `Window.setTitleBar("hidden", height)` and `titleBar` (`height`,
  `left`, `right`)
  ([desktop.d.ts#L13-L55](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/types/desktop.d.ts#L13-L55));
  `<TitleBar>` drags and pads itself clear of the controls
  ([base.d.ts#L27-L36](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/types/base.d.ts#L27-L36),
  [desktop.go#L165-L211](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/tsx/desktop.go#L165-L211)).
  `SidebarShell` already calls `SetTitleBar(Hidden, 48)`.
- **Kit change:** keep `SidebarShell` as the one title bar; use `titleBar().right` for
  header actions near the caption buttons. `look.ts` `titleBarHeight` (44/32/47) is
  unused by the shell (48 comes from `ShellHeaderHeight`): delete it. **Cost: S.**

### 4. Sidebar: width, rows, selection, icons
- **Screen:** one navigation column with a drag handle, toggle in the header, 32 pt rows,
  quiet selected tint instead of a coloured block.
- **Where:** `SidebarShell` default width 240 pt (min 160, drag to resize, double-click to
  reset), inset card variant with 5 pt margin and 10 pt radius
  ([ui/sidebarshell.go#L82-L106](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebarshell.go#L82-L106)).
  `Sidebar` rows: 32 pt, 8 pt radius, 8 pt gap
  ([ui/sidebar.go#L110](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebar.go#L110),
  [ui/sidebar.go#L313-L323](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebar.go#L313-L323)):
  selected fill is the text colour at 10 %, focus ring 2 pt at offset -2, icon tint is
  the accent
  ([ui/sidebar.go#L27-L28](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebar.go#L27-L28)).
  Same rule for `SidebarButton`
  ([ui/sidebarbutton.go#L53-L78](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebarbutton.go#L53-L78)).
  hando builds its sidebar from `ui.SidebarShell` + `ui.Sidebar`
  ([ui.go#L45-L46](https://github.com/nsgo-dev/nsgo-hando/blob/9eba629b20b17006d2cc42d5e2ec4c189601f19d/ui.go#L45-L46));
  govault uses 224 pt and 28 pt rows with `bg-gv-sel` at 7.5 %
  ([model.go#L145](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/model.go#L145),
  [vault.go#L525-L587](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/vault.go#L525-L587)).
  In the screenshots, hando, scenra and onegit all use a quiet tint, not an accent fill.
- **TSX today (a):** `<SidebarShell>` and `<Sidebar>` from `nsgo/ui`
  ([ui.go#L243-L246](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/ui/ui.go#L243-L246)),
  used in the gallery
  ([App.tsx#L51-L70](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/examples/gallery/App.tsx#L51-L70))
  and already in FloCafe `app/App.tsx#L141-L150`.
- **Kit change:** `look.ts` sets `sidebarWidth` 210 / 320 / 280 and `sidebarRowActive` to
  a full accent fill on macOS. Move to 240 pt default and a 10 % text tint, accent on the
  icon only (via `token("accent")`). Desktop rows at 32 pt, touch stays `min-h-11`.
  **Cost: M.**

### 5. Controls the OS draws: Switch
- **Screen:** on Apple platforms the toggle is a real `NSSwitch` / `UISwitch` with the
  system size, motion and accent; Windows and Linux keep NSGo's drawn capsule.
- **Where:** [core/systemswitch.go#L5-L45](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/systemswitch.go#L5-L45)
  (macOS, iOS except watch, Android Material 3; simulated web shows nothing);
  [internal/platform/macos/switch.go#L12-L14](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/macos/switch.go#L12-L14)
  (the `NSSwitch`);
  [ui/adapt.go#L21-L23](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/adapt.go#L21-L23),
  [#L52-L77](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/adapt.go#L52-L77),
  [#L91-L106](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/adapt.go#L91-L106)
  (`Adapt.System`: off by default, auto = Apple, on = everywhere);
  [ui/switch.go#L6-L38](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/switch.go#L6-L38)
  (system switch or own 40x20 / 30x16 / 48x24 capsule).
  hando sets it app-wide: `ui.SetAdapt(cx, ui.Adapt{Touch: TouchAuto, Compact:
  CompactAuto, System: SystemOn})`
  ([app.go#L188-L191](https://github.com/nsgo-dev/nsgo-hando/blob/9eba629b20b17006d2cc42d5e2ec4c189601f19d/app.go#L188-L191)).
  govault uses `ui.Switch` in 16 settings rows, default `SystemOff`, e.g.
  [usernamegen.go#L97](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/usernamegen.go#L97).
- **TSX today (a):** `setAdapt({ system: "auto" | "on", touch, compact })` and `adaptOf()`
  ([ui.go#L266](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/ui/ui.go#L266),
  enum [ui.go#L149](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/ui/ui.go#L149)),
  plus `<Switch>` from `nsgo/ui`
  ([ui.go#L215](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/ui/ui.go#L215)).
- **Kit change:** add `app/ui/Switch.tsx` wrapping `nsgo/ui`'s Switch, and
  `setAdapt({ system: "auto" })` once in `App.tsx`. Keep our track/knob colours for
  Windows and Linux, where the drawn capsule stays. **Cost: S.**

### 6. Focus ring
- **Screen:** keyboard focus draws a 2 pt ring, outside a filled button (offset +2),
  inside a row (offset -2).
- **Where:** `ui.FocusRing` = `OutlineWidth: 2`, `OutlineColor: Info()`, caller's offset
  ([ui/theme.go#L350-L354](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/theme.go#L350-L354));
  sidebar rows pass -2
  ([ui/sidebar.go#L321](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebar.go#L321)).
  Default `Info` is `#0891b2` light / `#64d2ff` dark
  ([core/theme.go#L204-L220](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/theme.go#L204-L220));
  the system accent does not change it.
- **TSX today (a):** `focusStyle={{ outlineWidth, outlineColor, outlineOffset }}` on any
  View, already used by `kitFocus` (`app/ui/Button.tsx#L15-L19`); palette `token("focus")`
  is also available.
- **Kit change:** `kitFocus` reads `token("focus")` when set, else the per-OS values from
  `look.ts`. Offsets already match. **Cost: S.**

### 7. Hover and pressed
- **Screen:** hover is a 5 % text-colour tint, pressed deeper, selected 10 %.
- **Where:** `ui.Hovered` = `Alpha(Text, 0.05)`
  ([ui/theme.go#L346-L348](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/theme.go#L346-L348));
  palette `SurfaceHover` 8 % text, `SurfacePressed` 14 %
  ([core/theme.go#L182-L190](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/theme.go#L182-L190));
  `SidebarButtonField` 6 % at rest, 10 % on hover
  ([ui/sidebarbutton.go#L72-L76](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebarbutton.go#L72-L76)).
  Windows and Linux hover comes from NSGo's tracker
  ([hover.go#L1-L8](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/hover/hover.go#L1-L8)).
- **TSX today (a):** Tailwind state classes (`hover:bg-black/5`, `active:...`). FloCafe
  uses `active:` only; no `hover:` in the kit. **Not checked** on Windows/Linux.
- **Kit change:** add `hover:` tints (5 to 8 % text) to `look.button.*`, `look.row` and
  `look.sidebarRow`. **Cost: S.**

### 8. Scroll bars
- **Screen:** thin overlay scroll bars that show while scrolling, hovered or dragged;
  macOS gets AppKit-style overlay indicators and rubber-banding.
- **Where:** `Thickness` 6 pt, `Inset` 3 pt, `MinLength` 24 pt, `Grab` 12 pt
  ([scrollbar.go#L17-L23](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/scrollbar/scrollbar.go#L17-L23)),
  shown while moving, hovered or dragged
  ([scrollbar.go#L1-L9](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/scrollbar/scrollbar.go#L1-L9));
  macOS indicator and fade
  ([scroll.go#L259-L262](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/internal/platform/macos/scroll.go#L259-L262)).
- **TSX today (a):** `ScrollView` and `Scrollbar` from `nsgo/ui`
  ([ui.go#L249](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/ui/ui.go#L249),
  [ui.go#L290](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/ui/ui.go#L290)).
  FloCafe uses neither today (no `ScrollView` in `app/**/*.tsx`). **Not checked** how
  FloCafe scroll bars look now.
- **Kit change:** where a screen needs a visible scroll region, use `ScrollView` so the
  OS overlay bar is used. No token. **Cost: S.**

### 9. Typography
- **Screen:** one scale on every OS: 12/16 caption, 13/18 body, 13/18 medium label, 15/20 semibold title, 20/26 semibold heading, 12/18 mono.
- **Where:** [ui/style.go#L108-L114](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/style.go#L108-L114); the system font is the platform default, the default theme sets no family ([core/theme.go#L175-L220](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/theme.go#L175-L220)). govault sets `Mono` to SF Mono and `Radius = 8` ([theme.go#L23-L26](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/theme.go#L23-L26)).
- **TSX today (a):** Tailwind text classes; `fontScale` is readable ([index.d.ts#L194](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/types/index.d.ts#L194)).
- **Kit change:** keep our per-OS body sizes (13 / 14 / 11 pt, from `os-tokens.md`) but align the steps above body with NSGo's scale (our Windows title is 28 px against NSGo's 20 pt heading). **Cost: S.**

### 10. Dark mode
- **Screen:** light, dark or system, live; each colour role has both values. `DefaultTheme` light and dark palettes ([core/theme.go#L175-L220](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/theme.go#L175-L220)), `Env.Dark()` ([core/env.go#L723-L726](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/env.go#L723-L726)). govault stores light / dark / system and calls `SetAppearance` ([i18n.go#L51-L68](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/i18n.go#L51-L68), [settings.go#L431-L443](https://github.com/txchen/govault/blob/be7421c846873713676079cbbaac94f636ced1be/cmd/govault/ui/settings.go#L431-L443)); jimo forces light with `nsgo.Appearance(core.AppearanceLight)` ([main.go#L29](https://github.com/nsgo-dev/jimo/blob/d3c70f97ee99c24e1c1e89d56cf1c04aa9d1faa6/apps/desktop/main.go#L29)).
- **TSX today (a):** `colorScheme()` and `setColorScheme("light" | "dark" | "system")` ([index.d.ts#L192-L193](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/types/index.d.ts#L192-L193), [env.go#L20-L30](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/tsx/env.go#L20-L30)). FloCafe has `applyTheme` in `app/ui/theme.ts`.
- **Kit change:** item 1 covers it: `dark:` classes in `look.ts` cannot follow the system accent, palette classes do. **Cost: S.**

### 11. Density and adapt
- **Screen:** touch sizes only on touch devices, bottom sheets only in narrow windows, one flag picks the platform's own controls.
- **Where:** [ui/adapt.go#L7-L61](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/adapt.go#L7-L61) (`Adapt.Touch`, `Adapt.Compact`, `Adapt.System`), switch at `CompactWidth = 600` ([ui/adapt.go#L64-L77](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/adapt.go#L64-L77)). hando sets all three at the root ([app.go#L190](https://github.com/nsgo-dev/nsgo-hando/blob/9eba629b20b17006d2cc42d5e2ec4c189601f19d/app.go#L190)) and turns compact off for one menu ([settings.go#L155-L162](https://github.com/nsgo-dev/nsgo-hando/blob/9eba629b20b17006d2cc42d5e2ec4c189601f19d/settings.go#L155-L162)).
- **TSX today (a):** `setAdapt` / `adaptOf` ([ui.go#L266](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/ui/ui.go#L266)).
- **Kit change:** our kit uses `min-h-11` on every control on every OS, right for a POS touch screen but large under a mouse. Use `adaptOf().touch` to drop desktop controls to 32 pt while the tap area stays 44 pt. **Cost: M.**

## Top 8 changes for our kit, gain per cost first
1. **Paint no background over the window material.** `showsMaterial()` (Go bridge to
   `desktop.ShowsMaterial`) drives `app/App.tsx#L160-L190`: sidebar and title bar become
   transparent with no CSS blur when vibrancy or Mica shows, current fill as fallback.
   [ui/shell.go#L33-L39](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/shell.go#L33-L39),
   [desktop/desktop.go#L157-L191](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/desktop/desktop.go#L157-L191). M.
2. **Let the accent follow the system.** Replace fixed accent fills in `look.ts` with
   `bg-accent-fill`, `text-on-accent`, `text-accent`; AA holds on light accents.
   [core/systemaccent.go#L19-L44](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/systemaccent.go#L19-L44),
   [index.d.ts#L218-L221](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/types/index.d.ts#L218-L221). M.
3. **Quiet selected sidebar row, 240 pt wide.** Text tint at 10 %, accent on the icon
   only; drop the blue filled row on macOS.
   [ui/sidebar.go#L313-L323](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebar.go#L313-L323),
   [ui/sidebarshell.go#L105-L106](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebarshell.go#L105-L106). S.
4. **Native switch on Apple platforms.** Wrap `nsgo/ui` `Switch` in `app/ui/Switch.tsx`
   and call `setAdapt({ system: "auto" })` once.
   [core/systemswitch.go#L5-L45](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/systemswitch.go#L5-L45),
   [ui.go#L149](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/ui/ui.go#L149). S.
5. **Hover states.** Add `hover:` tints (5 to 8 % text) to buttons, rows, sidebar rows.
   [ui/theme.go#L346-L348](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/theme.go#L346-L348),
   [core/theme.go#L182-L190](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/core/theme.go#L182-L190). S.
6. **Focus ring from the palette.** `kitFocus` reads `token("focus")` when set, else the
   per-OS value; rows -2, buttons +2.
   [ui/theme.go#L350-L354](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/theme.go#L350-L354),
   [ui/sidebar.go#L321](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebar.go#L321). S.
7. **Desktop density.** `adaptOf().touch` drops desktop buttons and rows to 32 pt, tap
   area stays 44 pt on touch.
   [ui/adapt.go#L7-L23](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/adapt.go#L7-L23),
   [ui/sidebar.go#L110](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/sidebar.go#L110). M.
8. **Header clears the window controls.** Read `titleBar()` (`left`, `right`) for header
   actions; drop the unused `titleBarHeight` numbers.
   [desktop.d.ts#L13-L15](https://github.com/nsgo-dev/nsgo-tsx/blob/6898e313426d99d87dfa5845698c49e40a0b88e5/pkg/types/desktop.d.ts#L13-L15),
   [ui/shell.go#L44-L60](https://github.com/nsgo-dev/nsgo/blob/79fd848b9186e02fed5d485c0dfa1da4a83e7ee4/ui/shell.go#L44-L60). S.

## Not checked
- I did not run NSGo, the reference apps, or FloCafe; no screenshot was captured here. My reading that `token()` re-renders on a live accent change is from the code and the comment at `services.go#L721-L724`, not a run.
- Windows Mica on a real Windows 11 build, Linux translucency on a composited display, TSX hover on Windows and Linux, and FloCafe scroll bars were not checked in a running app; their gates and sizes above are code reads.
