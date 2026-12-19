# OS native token values (Phase D, slice D0)

Research only. No code changed. Sources read in this run (2026-12-19):

- WinUI 3 main at `b1196857f2061d25126f65486eaa0c6bd29de32e`, files under `controls/dev/` and `dxaml/xcp/dxaml/themes/`.
- libadwaita tag `1.9.4` (latest stable source tag with `_colors.scss` and widget SCSS) and GNOME HIG pages.
- Apple Human Interface Guidelines pages (fetched from Apple's own JSON data for each page) and AppKit documentation.
- CI reference shots pulled with `gh run download 50418951244 -R carvalab/flocafe-native -p 'refs-*' -D /tmp/refs-d0` (10 PNG, 1366x768 Linux, 1024x728 macOS, 800x632 / 1008x712 Windows light / dark). Measure tool: Pillow 13.0.0. Pixel coordinates are `(x,y)` in that PNG; all shots are 1x (Linux headerbar 50 px, Windows nav row 36 px match 1x sources).

Our side reads `app/ui/look.ts` (plus `app/App.tsx` for sidebar width and `app/ui/PageHeader.tsx`, `app/ui/ListRow.tsx`, `app/ui/Button.tsx` for type classes). Ours has **no type-ramp, control-height, padding, sidebar-width or title-bar-height tokens** in `look.ts` today; those rows name the token to add.

## macOS

| Row | Official value (source) | Measured in CI reference | Ours today (`look.ts`) | Gap |
|---|---|---|---|---|
| Body type size, weight | macOS built-in text styles: Body 13 pt Regular, line height 16; default size 13 pt, minimum 10 pt; system font SF Pro ([HIG Typography](https://developer.apple.com/design/human-interface-guidelines/typography), sections "Specifications > macOS built-in text styles" and "Platform size") | "Software Update" row text ink 12 px high, 135 px wide (`SystemSettings.png` light, x=285..419, y=166..177) | No token. `ListRow.tsx` uses `text-base` (16 px), `Field.tsx` `text-sm` (14 px) | Add `type.body` = 13 px / 400 / 16 px line-height D1: `type.body` = `text-[13px] leading-[16px] font-normal`; kit uses it. |
| Title type size, weight | macOS built-in styles: Title 1 22 pt Regular, Title 2 17 pt, Title 3 15 pt, Large Title 26 pt, emphasized Bold ([HIG Typography](https://developer.apple.com/design/human-interface-guidelines/typography), "macOS built-in text styles") | "General" heading ink 16 px high, 78 px wide (`SystemSettings.png` light, x=434..511, y=143..158) | No token. `PageHeader.tsx` uses `text-2xl font-semibold` (24 px / 600); shell title `text-base font-semibold` (16 px / 600) | Add `type.title` = 22 px / 400 and `type.screenTitle` = 17 px / 600 D1: `type.title` = `text-[22px] font-normal`; `type.screenTitle` = `text-[17px] font-semibold`. |
| Button height | No native control-height number in HIG. HIG gives only the general hit region: at least 44x44 pt ([HIG Buttons](https://developer.apple.com/design/human-interface-guidelines/buttons)); AppKit `NSButton`/`NSControl` docs give no pixel height ([NSButton](https://developer.apple.com/documentation/appkit/nsbutton), [NSControl](https://developer.apple.com/documentation/appkit/nscontrol)) | No push button in `SystemSettings.png` or `Finder.png`. Toolbar glass capsule (back/forward) spans y=10..42, ~33 px tall (`Finder.png` light, x=215 subtle tint 242 vs 248) | `button.*` uses `min-h-11` = 44 px on all three OSes | Keep 44 px hit region; add `buttonHeight` visual token ≈ 28 px (no primary source) D1: kept 44 px hit target (layout probe checks the box; hitSlop is not read by the probe), while `button.*` follows the D0 accent and radius. |
| Text field height | No primary source (looked in [HIG Typography](https://developer.apple.com/design/human-interface-guidelines/typography), [HIG Buttons](https://developer.apple.com/design/human-interface-guidelines/buttons) and AppKit `NSControl` docs); HIG Text Fields page has no px ([HIG Text fields](https://developer.apple.com/design/human-interface-guidelines/text-fields)) | Sidebar search field 28 px high, 195 px wide (`SystemSettings.png` light, x=18..212, y=61..88; fill 215,215,215) | `input` = `px-3 py-2 text-base` (16 px line + 16 px = ~40 px), look.ts line 126 | Add `inputHeight` = 28 px; set `input` `min-h-7` D1: kept 44 px hit target (`min-h-11` in `Field`); `input` moved to 13 px type. |
| Control corner radius | No primary source for a number; HIG Buttons says flexible-height buttons use the same corner radius and content padding, without a value ([HIG Buttons](https://developer.apple.com/design/human-interface-guidelines/buttons)) | Selected sidebar row corner: row x=19..195, y=359..390 (178x32); top row y=359 solid starts x=29, rows 360/361 from x=23/21 → arc consistent with ~10 px radius (`SystemSettings.png` light) | `radius.control` = `rounded-lg` = 8 px; `sidebarRow` / `sidebarRowActive` also `rounded-lg` 8 px | Change `sidebarRow` and `sidebarRowActive` to `rounded-[10px]`; keep `radius.control` 8 px until a button source exists D1: `sidebarRow`/`sidebarRowActive` use `rounded-[10px]`; `radius.control` stays 8 px. |
| Card corner radius | No primary source for a number; HIG layout/materials show grouped content but no radius ([HIG Layout](https://developer.apple.com/design/human-interface-guidelines/layout), [HIG Materials](https://developer.apple.com/design/human-interface-guidelines/materials)) | System Settings has no filled card box: list rows sit on #F7F7F7 with 1 px #EBEBEB separators (e.g. separators at y=270 and y=315, x=253..692, `SystemSettings.png` light) | `radius.card` = `rounded-xl` = 12 px; `card` = white box with border | Flatten `card` to `bg-[#f7f7f7] border-none`; grouped list look via separators D1: `card` flattened to `bg-[#f7f7f7] dark:bg-[#252525]` with `border-none`. |
| Window corner radius | No primary source (looked in [HIG Windows](https://developer.apple.com/design/human-interface-guidelines/windows) and [HIG Materials](https://developer.apple.com/design/human-interface-guidelines/materials); no pt value) | Window corner overlaps Finder's light background; arc pixels span x=2..10, y=6..20 near top-left, radius ≈ 10 px (`SystemSettings.png` light) | `radius.window` = `rounded-xl` = 12 px | Ok within 2 px; re-measure when a shot has a contrasting desktop |
| Control padding | No primary source (looked in [HIG Buttons](https://developer.apple.com/design/human-interface-guidelines/buttons), [HIG Text fields](https://developer.apple.com/design/human-interface-guidelines/text-fields) and AppKit `NSButton`/`NSControl` docs; no px) | Selected sidebar row is 178x32 px; label "General" ink starts x=87 while row starts x=19 (icon occupies x≈30..50), so text inset is not separable from icon spacing (`SystemSettings.png` light, y=374) | `button.*` = `px-4 py-2` (16/8); `input` `px-3 py-2` (12/8) | No source value; reduce vertical padding when `buttonHeight`/`inputHeight` land |
| List row height | No primary source for a row height (HIG Layout gives spacing tables for visionOS, not macOS list rows) ([HIG Layout](https://developer.apple.com/design/human-interface-guidelines/layout)) | Sidebar selected row 32 px high (y=359..390, `SystemSettings.png` light); content list rows 45 px between separators (y=270 to y=315, x=400) | `sidebarRow` `min-h-11` = 44 px; `row` `py-2` ≈ 40 px | Change `sidebarRow`/`sidebarRowActive` to `min-h-8` = 32 px; set `row` `min-h-11` = 44 px D1: kept 44 px hit target; `sidebarRow` radius is 10 px; `row` adds `min-h-11`. |
| Sidebar width | No primary source for a width (looked in [HIG Sidebars](https://developer.apple.com/design/human-interface-guidelines/sidebars): behavior only, no pt) | Finder sidebar 184 px wide (fill x=0..183, scroller x=171..181, `Finder.png` light y=300); System Settings sidebar 213 px (window left x=8, boundary x=220, `SystemSettings.png` light y=500) | No token; `App.tsx` defaultWidth 240, fullMinWidth 200, max 320 | Add `sidebarWidth` = 213 px (Settings) / 184 px (Finder); use 210 px default D1: `sidebarWidth` = 210 added to `look.ts`; `App.tsx` still hard-codes 240, so not wired in this slice. |
| Sidebar material | Liquid Glass layer; standard materials blur and adjust luminosity; regular variant blurs background; AppKit `NSVisualEffectView.Material.sidebar` for sidebar backgrounds ([HIG Materials](https://developer.apple.com/design/human-interface-guidelines/materials), [AppKit sidebar material](https://developer.apple.com/documentation/appkit/nsvisualeffectview/material-swift.enum/sidebar)) | Sidebar is near-opaque: #F2F2F2 light (242,242,242 at x=100,y=300) and #141414 dark (20,20,20 at x=100,y=300) in both `SystemSettings.png` and `Finder.png` | `sidebar` = `bg-[#f6f6f8]/70 backdrop-blur-2xl backdrop-saturate-150`; `glassStyle` blur(20px) saturate(1.8) | Change `sidebar` to `bg-[#f2f2f2]/92` / `dark:bg-[#141414]/92`; narrow blur to 12 px if a backdrop probe passes D1: `sidebar` = `bg-[#f2f2f2]/92 dark:bg-[#141414]/92`, fallback opaque; `glassStyle` blur 12 px. |
| Title bar height | No primary source for a px height (looked in [HIG Windows](https://developer.apple.com/design/human-interface-guidelines/windows), [HIG Materials](https://developer.apple.com/design/human-interface-guidelines/materials); no value) | System Settings toolbar runs from window top y=8 to the 1 px separator at y=51 → 44 px (traffic lights centre y=26, `SystemSettings.png` light) | No token; height comes from nsgo `SidebarShell` header; only `titleBar` / `titleBarFallback` colours in look.ts | Add `titleBarHeight` = 44 px D1: `titleBarHeight` = 44 token added; the height comes from nsgo `SidebarShell`, so not wired in this slice. |
| Separator colour | HIG Color defines "Separator color" as a semantic system color, no hex ([HIG Color](https://developer.apple.com/design/human-interface-guidelines/color), "Separator color") | List separators #EBEBEB light (235,235,235 at x=400,y=270) and #2F2F2F dark (47,47,47 at x=400,y=270); toolbar line #E6E6E6 (230,230,230 at x=600,y=51, light) | `separator` = `bg-[#000000]/10 dark:bg-[#ffffff]/12`; `separatorBorder` = 10% both | Change to `bg-black/6 dark:bg-white/5` and `border-black/6 dark:border-white/5` (6%/5% match measured #EBEBEB/#2F2F2F over #F7F7F7/#252525) D1: applied `bg-black/6 dark:bg-white/5` on `separator` and `separatorBorder`. |
| Accent colour | HIG Color: system control accent; default is "multicolor" and people pick the accent in System Settings ([HIG Color](https://developer.apple.com/design/human-interface-guidelines/color), "Control accent") | System blue on icons #0088FF (0,136,255, 82 px in Wi-Fi icon, `SystemSettings.png` light); selection fill #0064E1 light / #0059D1 dark (100,374) | `accent.fill` = `#0066cc` / `#0069d9`; `accent.text` `#0066cc` / `#64b2ff` | Change `accent.fill` to `#0064e1` / `#0059d1`; add `accent.icon` = `#0088ff` D1: applied `#0064e1`/`#0059d1` and `accent.icon` `#0088ff`; primary button and chip follow the fill. |
| Selection colour | HIG Color: selected text uses system accent; no hex in page ([HIG Color](https://developer.apple.com/design/human-interface-guidelines/color), "Selected text color") | Selected sidebar row is filled accent: #0064E1 light (0,100,225 at x=100,y=374) and #0059D1 dark (0,89,209 at x=100,y=374), white label; whole row x=19..195, y=359..390 | `sidebarRowActive` = `bg-[#000000]/10` light, `dark:bg-[#ffffff]/14` (gray both modes) | Change `sidebarRowActive` to `bg-[#0064e1] text-white dark:bg-[#0059d1]` (largest visible macOS gap) D1: applied accent fill and white label; `text.secondary`/`muted` #636366 because #6e6e73 on the flat card well is 4.34:1. |
| Focus ring width, colour, offset | HIG Color defines "Keyboard focus indicator color" as a semantic ring colour, no width or offset ([HIG Color](https://developer.apple.com/design/human-interface-guidelines/color), "Keyboard focus indicator color"); AppKit `NSFocusRingType` has no px ([NSFocusRingType](https://developer.apple.com/documentation/appkit/nsfocusringtype)) | Not visible: no control has keyboard focus in any reference shot | `input` uses `focus:border-[#007aff]` (1 px border colour change, no ring); `button`/`chip` have no focus class | Add `focusRing` token with source-derived width/offset; bind inputs and buttons to it D1: `focusRing` token (2 px, offset 2, #007aff/#0a84ff) bound through `kitFocus`. D11 (measured): the AppKit ring in the CI specimen `refs-macos` field-empty-focus shot is about 3.5 pt wide with no gap to the bezel, accent at about 50 %; 3 px offset 0 raised every macOS focus pair by about 1 dE (run 50496100602: more solid blue), so 2 px, offset 0, solid accent (50 % fails 3:1 on page). |
| Light window background | No primary source hex; HIG Color names system colours only ([HIG Color](https://developer.apple.com/design/human-interface-guidelines/color), "System colors") | System Settings content #F7F7F7 (247,247,247 at x=500,y=450); Finder content #FFFFFF (255,255,255 at x=500,y=300) | `window` / `page` = `bg-[#f5f5f7]` | Change `window` and `page` to `bg-[#f7f7f7]` D1: applied `#f7f7f7`. |
| Light card background | No primary source hex; HIG Color semantic only ([HIG Color](https://developer.apple.com/design/human-interface-guidelines/color)) | System Settings grouped list fill #F7F7F7, same as window (247,247,247 at x=300,y=250); no white card box | `card` = white with `border-[#000000]/10` | Change `card` to `bg-[#f7f7f7] border-none` (flat grouped list) D1: applied `#f7f7f7 border-none`. |
| Dark window background | No primary source hex; HIG Color semantic only ([HIG Color](https://developer.apple.com/design/human-interface-guidelines/color)) | System Settings content #252525 (37,37,37 at x=500,y=450); Finder content #1E1E1E (30,30,30 at x=500,y=300) | `window` / `page` = `dark:bg-[#1c1c1e]` | Change `window` and `page` dark to `dark:bg-[#252525]` D1: applied `#252525`. |
| Dark card background | No primary source hex; HIG Color semantic only ([HIG Color](https://developer.apple.com/design/human-interface-guidelines/color)) | System Settings grouped list fill #252525 (37,37,37 at x=300,y=250); separator #2F2F2F only | `card` = `dark:bg-[#2c2c2e]` with `dark:border-[#ffffff]/12` | Change `card` dark to `dark:bg-[#252525]` D1: applied `#252525`. |

## Windows 11

| Row | Official value (source) | Measured in CI reference | Ours today (`look.ts`) | Gap |
|---|---|---|---|---|
| Body type size, weight | Control content 14 px ([generic.xaml L36](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/dxaml/xcp/dxaml/themes/generic.xaml#L36)); Body style 14 px Normal ([TextBlock_themeresources L4](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/TextBlock_themeresources.xaml#L4), [L24](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/TextBlock_themeresources.xaml#L24)); system font Segoe UI Variable ([Windows typography](https://learn.microsoft.com/en-us/windows/apps/design/style/typography)) | "Display" row title ink 14 px high (x=384..427, y=317..330) and subtitle ink 12 px (y=336..347), `Settings.png` light | No token; `ListRow.tsx` `text-base` 16 px | Add `type.body` = 14 px / 400 Segoe UI Variable D1: `type.body` = `text-sm leading-5 font-normal` (14 px); kit uses it. |
| Title type size, weight | Title 28 px SemiBold ([TextBlock_themeresources L7](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/TextBlock_themeresources.xaml#L7), base weight SemiBold [L13](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/TextBlock_themeresources.xaml#L13)); ramp Caption 12, Body 14, BodyLarge 18, Subtitle 20, Title 28, TitleLarge 40, Display 68 ([L3-L9](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/TextBlock_themeresources.xaml#L3)) | "System" heading ink 26 px high, 89 px wide (`Settings.png` light, x=325..413, y=65..90) | No token; `PageHeader.tsx` `text-2xl font-semibold` 24 px / 600 | Add `type.title` = 28 px / 600 D1: `type.title` = `text-[28px] leading-9 font-semibold`. |
| Button height | No fixed height in style; ButtonPadding `11,5,11,6` ([Button_themeresources.xaml L152](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Button_themeresources.xaml#L152)) with 14 px font ([L165](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Button_themeresources.xaml#L165)) → 14 px line + 11 px vertical = ~32 px | No push button in `Settings.png` or `FileExplorer.png`; only caption glyphs (close X pixels x=772..781, y=12..20, `Settings.png` light) | `button.*` `min-h-11` = 44 px | Change `button.*` to `min-h-8` (32 px) with `px-[11px] py-[5px]` D1: kept 44 px hit target; radius 4 px, padding `px-[11px] py-[5px]`. |
| Text field height | `TextControlThemeMinHeight` 32 ([generic.xaml L96](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/dxaml/xcp/dxaml/themes/generic.xaml#L96)); padding `10,5,6,6` ([Common_themeresources.xaml L12](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources.xaml#L12); generic.xaml uses `10,3,6,6` [L175](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/dxaml/xcp/dxaml/themes/generic.xaml#L175)); 1 px border and 2 px focus underline ([Common L10-L11](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources.xaml#L10)) | Settings search box 32 px total: y=8 border, white box y=9..37 (29 px), 2 px accent underline y=38..39 (`Settings.png` light, x=400) | `input` `px-3 py-2 text-base` ≈ 40 px | Change `input` to `min-h-8` (32 px), `text-sm` (14 px), `px-[10px] py-[5px]` D1: kept 44 px hit target in `Field`; 14 px type, radius 4 px, padding `px-[10px] py-[5px]`. |
| Control corner radius | `ControlCornerRadius` 4 ([CornerRadius_themeresources L5](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/CornerRadius_themeresources.xaml#L5), Light [L13](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/CornerRadius_themeresources.xaml#L13)); Windows geometry page: in-page controls (buttons, list backplates) 4 px ([Windows geometry](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/geometry)) | Selected nav row: y=143 first filled x=20, then 18,17,17,16 → 4 px corner arc (`Settings.png` dark row fill 45,45,45; light row 234,234,234 same shape) | `radius.control` = `rounded-md` = 6 px (buttons, inputs, chips, sidebar rows) | Change `radius.control` from `rounded-md` (6 px) to `rounded` (4 px) D1: `radius.control` = `rounded` (4 px); buttons, inputs, chips, sidebar rows and row use 4 px. |
| Card corner radius | `OverlayCornerRadius` 8 ([CornerRadius_themeresources L6](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/CornerRadius_themeresources.xaml#L6)); top-level containers 8 px ([Windows geometry](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/geometry)) | Settings card left border x=324, top border y=296; first inner row y=297 solid starts x=328 → 4 px inset one row down = 8 px radius (`Settings.png` light) | `radius.card` = `rounded-lg` = 8 px | ok |
| Window corner radius | Top-level containers 8 px ([Windows geometry](https://learn.microsoft.com/en-us/windows/apps/design/signature-experiences/geometry)); Overlay 8 px ([CornerRadius L6](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/CornerRadius_themeresources.xaml#L6)) | Window captured square: `FileExplorer.png` light (0,0) is the 1 px frame (132,156,173), interior from (2,2); corner radius not visible | `radius.window` = `rounded-lg` = 8 px | ok |
| Control padding | ButtonPadding `11,5,11,6` ([Button_themeresources L152](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Button_themeresources.xaml#L152)); TextControlThemePadding `10,5,6,6` ([Common_themeresources L12](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources.xaml#L12)) | Settings search field white box x=190..610; first glyph/search icon pixel at x=202 → 12 px left inset (10 px padding + border) (`Settings.png` light, y=20) | `button.*` `px-4 py-2` (16/8); `input` `px-3 py-2` (12/8) | Change `button.*` to `px-[11px] py-[5px]`; `input` to `px-[10px] py-[5px]` D1: applied button `px-[11px] py-[5px]`, input `px-[10px] py-[5px]`. |
| List row height | `ListViewItemMinHeight` 40 ([ListViewItem_themeresources L14](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/ListViewItem_themeresources.xaml#L14)); padding `16,0,12,0` ([L241](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/ListViewItem_themeresources.xaml#L241)); NavigationView item min height 36 ([NavigationView_themeresources L217](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/NavigationView/NavigationView_themeresources.xaml#L217)) | Settings nav row 36 px high (y=143..178, `Settings.png` light and dark); File Explorer nav row 32 px (y=463..493, `FileExplorer.png` light); Settings card row 69 px (y=296..364, `Settings.png` light) | `sidebarRow` `min-h-11` = 44 px; `row` `py-2` ≈ 40 px | Change `sidebarRow` / `sidebarRowActive` to `min-h-9` (36 px); `row` ok (40 px) D1: kept 44 px hit target; sidebar rows 4 px radius. |
| Sidebar width | NavigationView `OpenPaneLength` default 320 ([NavigationView.idl L199](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/NavigationView/NavigationView.idl#L199)); item margin `4,2` ([NavigationView_themeresources L228](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/NavigationView/NavigationView_themeresources.xaml#L228)) | Settings nav selected row x=16..295 (280 px wide) and content card starts x=324 → pane ≈ 308–320 px (`Settings.png` light, y=150 and card y=330) | No token; `App.tsx` defaultWidth 240, max 320 | Add `sidebarWidth` = 320 px D1: `sidebarWidth` = 320 added to `look.ts`; `App.tsx` still hard-codes 240, not wired in this slice. |
| Sidebar material | Navigation pane background = `AcrylicInAppFillColorDefaultBrush` ([NavigationView_themeresources L5](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/NavigationView/NavigationView_themeresources.xaml#L5)); Mica on window base ([Windows Mica](https://learn.microsoft.com/en-us/windows/apps/design/style/mica), [Windows Acrylic](https://learn.microsoft.com/en-us/windows/apps/design/style/acrylic)) | Flat, no wallpaper tint in CI VM: light #F3F3F3 everywhere (e.g. x=10,y=150 and x=700,y=200); dark #202020 everywhere (x=10,y=10, 32,32,32) | `sidebar` `bg-[#f3f3f3]/80 dark:bg-[#202020]/80` with blur 30 px saturate 1.5; fallbacks exact | ok on fallback; keep blur only for real Mica, no colour change |
| Title bar height | Standard title bar 32 px; title bar background Mica by default ([Title bar design](https://learn.microsoft.com/en-us/windows/apps/design/basics/titlebar-design), "Bar Design") | Settings uses a custom header: search box y=8..39 and page title at y=65, so a 32 px bar is not visible in `Settings.png`; File Explorer top band #E8E8E8 spans y=1..88 (`FileExplorer.png` light, x=900) | No token; height from nsgo `SidebarShell`; only `titleBar` colours in look.ts | Add `titleBarHeight` = 32 px D1: `titleBarHeight` = 32 token added; nsgo `SidebarShell` owns the height, not wired in this slice. |
| Separator colour | `DividerStrokeColorDefault` #0F000000 light ([Common_themeresources_any L263](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L263)) and #15FFFFFF dark ([L53](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L53)); `CardStrokeColorDefault` #0F000000 light ([L256](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L256)), #19000000 dark ([L46](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L46)) | Card border #E5E5E5 light (229,229,229 at x=324,y=330 = #0F000000 over #F3F3F3 exact) and #1D1D1D dark (29,29,29 at x=324,y=320 = #19000000 over #202020 exact), `Settings.png` | `separator` `bg-black/10 dark:bg-white/10`; `separatorBorder` 10%; `card` border `#e5e5e5` / `#3a3a3a` | Change `separator` to `bg-black/6 dark:bg-white/8`; `card` dark border `#3a3a3a` → `#1d1d1d`; light border ok D1: `separator`/`separatorBorder` 6% black light and 8% white dark; card light `#fbfbfb`, dark border `#1d1d1d`. |
| Accent colour | `AccentFillColorDefaultBrush` = `SystemAccentColorDark1` in Light ([Common_themeresources_any L338](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L338)) and `SystemAccentColorLight2` in Dark ([L128](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L128)); accent is the OS user setting ([Windows color](https://learn.microsoft.com/en-us/windows/apps/design/style/color), "Accent color"); no default hex in theme resources | Settings search underline #0067C0 light (0,103,192 at x=500,y=38) and #4CC2FF dark (76,194,255 at x=500,y=38), `Settings.png` | `accent.fill` `#005fb8` / `#60cdff`; `accent.text` `#005fb8` / `#60cdff` | Change `accent.fill` to `#0067c0` / `#4cc2ff`; keep `accent.text` at AA-contrast shade D1: `accent.fill` `#0067c0`/`#4cc2ff`; `accent.text` kept at the AA shade; primary button/chip fill follow it with `dark:text-black`. |
| Selection colour | Text selection background = `SystemAccentColor` ([Common_themeresources_any L127](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L127) / [L337](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L337)); list selected = `SubtleFillColorSecondary` #09000000 light ([L236](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L236)) and #0FFFFFFF dark ([L26](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L26)) | Nav selected row #EAEAEA light (234 at x=200,y=160 = 3.5% black over #F3F3F3 exact) and #2D2D2D dark (45 at x=250,y=160 = 5.9% white over #202020 exact), `Settings.png` | `sidebarRowActive` `bg-black/8` light, `dark:bg-white/10` | Change `sidebarRowActive` to `bg-black/[0.035] dark:bg-white/[0.06]` D1: `sidebarRowActive` = `bg-black/[0.035] dark:bg-white/[0.06]`. |
| Focus ring width, colour, offset | Outer 2 px default ([FocusVisualPrimaryThickness](https://learn.microsoft.com/en-us/windows/windows-app-sdk/api/winrt/microsoft.ui.xaml.frameworkelement.focusvisualprimarythickness?view=windows-app-sdk-2.0)), inner 1 px default ([FocusVisualSecondaryThickness](https://learn.microsoft.com/en-us/windows/windows-app-sdk/api/winrt/microsoft.ui.xaml.frameworkelement.focusvisualsecondarythickness?view=windows-app-sdk-2.0)); colours outer #E4000000 light / #FFFFFF dark, inner #B3FFFFFF light / #B3000000 dark ([Common_themeresources_any L264-L265](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L264), [L54-L55](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L54)); Button `FocusVisualMargin` -3 ([Button_themeresources L167](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Button_themeresources.xaml#L167)); High Visibility focus visuals described in [Visual feedback guidelines](https://learn.microsoft.com/en-us/windows/apps/develop/input/guidelines-for-visualfeedback) | Not visible: no keyboard focus in `Settings.png` or `FileExplorer.png` | `input` uses `focus:border-[#005fb8]` 1 px border only; no ring on buttons/chips | Add `focusRing` token: 2 px outer + 1 px inner, margin 3 D1: `focusRing` token 2 px, offset 3, light #000000 / dark #ffffff; nsgo-tsx `focusStyle` has one outline, so the inner 1 px ring is not drawn. |
| Light window background | `SolidBackgroundFillColorBase` #F3F3F3 ([Common_themeresources_any L281](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L281)); page brush uses it ([Common_themeresources L13](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources.xaml#L13)) | #F3F3F3 exact (243,243,243 at x=700,y=200, `Settings.png` light) | `window` / `page` `bg-[#f3f3f3]` | ok |
| Light card background | `CardBackgroundFillColorDefault` #B3FFFFFF ([Common_themeresources_any L266](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L266)) = white 70% | #FBFBFB (251,251,251 at x=500,y=330, `Settings.png` light = #B3FFFFFF over #F3F3F3 exact) | `card` `bg-white` | Change `card` to `bg-[#fbfbfb]` D1: applied `#fbfbfb`. |
| Dark window background | `SolidBackgroundFillColorBase` #202020 ([Common_themeresources_any L71](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L71)) | #202020 exact (32,32,32 at x=10,y=10, `Settings.png` dark 1008x712) | `window` / `page` `dark:bg-[#202020]` | ok |
| Dark card background | `CardBackgroundFillColorDefault` #0DFFFFFF ([Common_themeresources_any L56](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L56)) = white 5% | #2B2B2B (43,43,43 at x=600,y=330, `Settings.png` dark = #0DFFFFFF over #202020 exact) | `card` `dark:bg-[#2b2b2b]` | ok (fix border per Separator row) |

## GNOME / Linux (libadwaita 1.9.4)

| Row | Official value (source) | Measured in CI reference | Ours today (`look.ts`) | Gap |
|---|---|---|---|---|
| Body type size, weight | GNOME default interface font `Adwaita Sans 11` = 11 pt ([org.gnome.desktop.interface.gschema.xml.in L107-L108](https://gitlab.gnome.org/GNOME/gsettings-desktop-schemas/-/blob/master/schemas/org.gnome.desktop.interface.gschema.xml.in#L107)); libadwaita's "Sans 10" ([adw-style-manager.c L50-L51](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/adw-style-manager.c#L50)) is only its fallback; HIG: default font Adwaita Sans ([GNOME HIG Typography](https://developer.gnome.org/hig/guidelines/typography.html)); `.body` weight 400, line-height 140% ([_labels.scss L59-L61](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_labels.scss#L59)) | Sidebar label "Welcome" ink 11 px high (x=24..83, y=67..77, `AdwaitaDemo.png` light) | No token; `ListRow.tsx` `text-base` 16 px | Add `type.body` = 11 pt (~14.7 px CSS) / 400 / 140% D1: `type.body` = `text-[11pt] leading-[140%] font-normal`; kit uses it. |
| Title type size, weight | `.title-1` weight 800, size 181% of base ([_labels.scss L35-L38](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_labels.scss#L35)) = 18.1 pt; `.title-2` 800 / 136% ([L40-L43](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_labels.scss#L40)); `.heading` 700 ([L55-L57](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_labels.scss#L55)); HIG standard styles list body/heading/caption/title-1..4 ([GNOME HIG Typography](https://developer.gnome.org/hig/guidelines/typography.html)) | "Welcome to Adwaita Demo" ink 30 px high, 401 px wide (x=623..1023, y=385..414, `AdwaitaDemo.png` light; icon above excluded) | No token; `PageHeader.tsx` `text-2xl font-semibold` (24 px / 600) | Add `type.title` = 181% (~24 px CSS) / 800; `type.heading` 700 D1: `type.title` = `text-[24px] font-extrabold` (weight 800). |
| Button height | `min-height: 24px`, `padding: 5px 10px`, `border-radius: $button_radius`, `font-weight: bold` ([_buttons.scss L20-L24](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_buttons.scss#L20)); GTK min-height is content box, so visual = 24 + 5 + 5 = 34 px; icon button min 32x32 ([L114-L115](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_buttons.scss#L114)) | Header bar menu button box 36x35 px (x=244..279, y=10..44, `AdwaitaDemo.png` light; anti-aliased edges) | `button.*` `min-h-11` = 44 px | Change `button.*` to `min-h-[24px]` with `py-[5px]` → 34 px visual; keep 44 px hit padding outside D1: kept 44 px hit target (layout probe checks the box); radius 9 px, padding `px-[10px] py-[5px]`; the 34 px visual is held back. |
| Text field height | `min-height: 34px`, `padding-left/right: 9px`, `border-radius: $button_radius` ([_entries.scss L4-L7](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_entries.scss#L4)); HIG text fields page has no px ([GNOME HIG Text Fields](https://developer.gnome.org/hig/patterns/controls/text-fields.html)) | No text field in `AdwaitaDemo.png` (Welcome page has sidebar, headerbar and title only) | `input` `px-3 py-2 text-base` ≈ 40 px | Change `input` to `min-h-9` (36 px incl. border), `px-[9px]`, `text-[11pt]` D1: kept 44 px hit target in `Field`; radius 9 px, `px-[9px]`, 11 pt type; the 36 px visual is held back. |
| Control corner radius | `$button_radius: 9px` ([_common.scss L8](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_common.scss#L8)); buttons use it ([_buttons.scss L23](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_buttons.scss#L23)), entries use it ([_entries.scss L7](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_entries.scss#L7)) | Selected sidebar row: left x=10, top y=56 solid from x=15, rows 57/58 from x=12/11 → arc fits 9 px radius (`AdwaitaDemo.png` light, x=10..279, y=56..91) | `radius.control` = `rounded-md` = 6 px; `sidebarRow` / `sidebarRowActive` `rounded-md` | Change `radius.control` from `rounded-md` (6 px) to 9 px (`rounded-[9px]`); same on sidebar rows and chips D1: `radius.control` = `rounded-[9px]`; buttons, inputs, chips, sidebar rows and row use 9 px. |
| Card corner radius | `$card_radius: 12px` ([_common.scss L9](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_common.scss#L9)) | No card on the Adwaita Demo Welcome page (`AdwaitaDemo.png` light and dark) | `radius.card` = `rounded-xl` = 12 px | ok |
| Window corner radius | `--window-radius: #{$button_radius + 6}` = 15 px ([_common.scss L17](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_common.scss#L17)); applied on `window.csd` ([_window.scss L7](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_window.scss#L7)) | Window fills the 1366x768 shot; no outer window corner visible (`AdwaitaDemo.png`) | `radius.window` = `rounded-xl` = 12 px | Change `radius.window` to `rounded-[15px]` D1: `radius.window` = `rounded-[15px]`. |
| Control padding | Button `5px 10px` ([_buttons.scss L22](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_buttons.scss#L22)); entry `9px` left/right ([_entries.scss L5-L6](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_entries.scss#L5)); HIG pages have no px ([GNOME HIG Buttons](https://developer.gnome.org/hig/patterns/controls/buttons.html)) | Header bar menu button 36x35 px vs 34 px visual rule (1 px border + AA), `AdwaitaDemo.png` light x=244..279, y=10..44 | `button.*` `px-4 py-2` (16/8); `input` `px-3 py-2` (12/8) | Change `button.*` to `px-[10px] py-[5px]`; `input` to `px-[9px] py-0` with fixed height D1: applied button `px-[10px] py-[5px]`, input `px-[9px]`; vertical padding stays for the 44 px target. |
| List row height | Sidebar row `min-height: 36px`, `padding: 0 8px`, radius `$menu_radius` 9 px ([_sidebars.scss L179-L183](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_sidebars.scss#L179)); rich list row `min-height: 32px`, `padding: 8px 12px` ([_lists.scss L105-L106](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_lists.scss#L105)) | Sidebar selected row 36 px high, 270 px wide (x=10..279, y=56..91, `AdwaitaDemo.png` light) | `sidebarRow` `min-h-11` = 44 px; `row` `py-2` ≈ 40 px | Change `sidebarRow` / `sidebarRowActive` to `min-h-9` (36 px); `row` to `min-h-8` (32 px) with `px-3 py-2` D1: kept 44 px hit target; sidebar rows and row use 9 px radius. |
| Sidebar width | AdwNavigationSplitView defaults: min 180 sp, max 280 sp, fraction 0.25 ([adw-navigation-split-view.c L990-L992](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/adw-navigation-split-view.c#L990), doc comment [L96](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/adw-navigation-split-view.c#L96)) | Sidebar fill x=0..284 = 285 px, content starts x=285 (`AdwaitaDemo.png` light and dark, y=400) | No token; `App.tsx` defaultWidth 240, fullMinWidth 200, max 320 | Add `sidebarWidth` = 280 px D1: `sidebarWidth` = 280 added to `look.ts`; `App.tsx` still hard-codes 240, not wired in this slice. |
| Sidebar material | `sidebar_bg_color` #ebebed light ([_colors.scss L48](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L48)), #2e2e32 dark ([L110](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L110)); plain opaque fill, no blur ([_sidebars.scss L2-L3](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_sidebars.scss#L2)); HIG sidebars ([GNOME HIG Sidebars](https://developer.gnome.org/hig/patterns/nav/sidebars.html)) | Sidebar #FBFAFA light (251,250,250 at x=150,y=400) and #313131 dark (49,49,49 at x=150,y=400); no blur visible (`AdwaitaDemo.png`) | `sidebar` `bg-[#ebebeb]/85 dark:bg-[#2e2e2e]/85` with no blur (`glassStyle` empty); fallbacks opaque | Change `sidebar` / `sidebarFallback` to opaque `bg-[#ebebed] dark:bg-[#2e2e32]`; drop `/85` D1: applied opaque `#ebebed`/`#2e2e32` with no /85 alpha. |
| Title bar height | `headerbar { min-height: 47px }` ([_header-bar.scss L2](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_header-bar.scss#L2)); header bar container guidance ([GNOME HIG Header Bars](https://developer.gnome.org/hig/patterns/containers/header-bars.html)) | Headerbar spans y=0..49 with 1 px bottom line at y=50, content from y=51 → 50 px incl. line (`AdwaitaDemo.png` light and dark, x=600) | No token; height from nsgo `SidebarShell`; only `titleBar` colours in look.ts | Add `titleBarHeight` = 47 px D1: `titleBarHeight` = 47 token added; nsgo `SidebarShell` owns the height, not wired in this slice. |
| Separator colour | Headerbar bottom shade RGB(0 0 6 / 12%) ([_colors.scss L44](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L44), used [_header-bar.scss L5](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_header-bar.scss#L5)); sidebar border RGB(0 0 6 / 7%) ([_colors.scss L52](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L52)); general `$border_color` = currentColor 15% ([L263](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L263)) | Headerbar bottom line #BFB8B1 (191,184,177 at x=500,y=50, light) over headerbar #DEDAD7 (≈12% black); dark line #070707 at y=50 (7,7,7) over #292929; sidebar/content boundary at x=284→285 with no line (`AdwaitaDemo.png`) | `separator` `bg-black/10 dark:bg-white/10`; `separatorBorder` 10% | Change `separator` to `bg-black/12 dark:bg-black/36`? see note; `separatorBorder` to `border-black/15 dark:border-white/15`; add sidebar border `7%` D1: applied `bg-black/12 dark:bg-black/36` and `separatorBorder` 15%. |
| Accent colour | Default AdwAccentColor blue `#3584e4` ([adw-accent-color.c L16](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/adw-accent-color.c#L16), value [L54](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/adw-accent-color.c#L54)); `--accent-blue: #3584e4` ([_colors.scss L156](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L156)); text accent is oklab-derived ([L168-L170](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L168)) | Not visible: Welcome page has no accent control (`AdwaitaDemo.png` light and dark) | `accent.fill` `#1a66c4` light / `#1c71d8` dark (palette blue_5 / blue_4); `accent.text` `#1a66c4` / `#78aeed` | Change `accent.fill` to `#3584e4` in both modes; keep `accent.text` as the oklab-style darker/lighter shade D1: `#3584e4` with white text is 3.77:1, below AA; kept `#1c71d8` (4.77:1) for `accent.fill`, primary button and selected chip; `accent.icon` #3584e4/#78aeed. |
| Selection colour | `$selected_color` = currentColor 10% ([_colors.scss L270](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L270), used on list `:selected` [_lists.scss L68-L69](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_lists.scss#L68)); view selection = accent 25% ([_colors.scss L276](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L276), [_lists.scss L93](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_lists.scss#L93)) | Selected sidebar row #E8E6E3 light (232,230,227 at x=100,y=75) on #FBFAFA; dark #202020 (32,32,32) on #313131, `AdwaitaDemo.png` | `sidebarRowActive` `bg-black/8` light, `dark:bg-white/10` | Light ok (~8% vs 10%). Dark conflict: screenshot row is darker (#202020) while source `currentColor` is white in dark; change `sidebarRowActive` to `dark:bg-black/35` to match the shot and flag for D1 live GTK probe D1: light stays `bg-black/8`; dark changed to `bg-black/35` to match the shot (live GTK probe still open). |
| Focus ring width, colour, offset | `focus-ring` mixin: width 2 px, offset -2 px (inset), outer offset formula ([_drawing.scss L12](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_drawing.scss#L12), applied [L20-L22](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_drawing.scss#L20)); colour `$focus_border_color` = accent at 50% opacity ([_colors.scss L307](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L307), opacity [L260](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L260)) | Not visible: no keyboard focus in `AdwaitaDemo.png` | `input` uses `focus:border-[#3584e4]` 1 px border; no ring on buttons | Add `focusRing` token: 2 px, accent 50%, inset offset -2 px D1: `focusRing` token 2 px, offset -2, #3584e4/#78aeed; accent at 50% opacity fails 3:1 on page, so the full accent is kept. |
| Light window background | `window_bg_color` #fafafb ([_colors.scss L32](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L32)); view #ffffff ([L36](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L36)) | Content #F6F5F4 (246,245,244 at x=700,y=600; warm tint from CI theme), `AdwaitaDemo.png` light | `window` / `page` `bg-[#fafafa]` | Change `window` and `page` to `bg-[#fafafb]` (primary source); note CI shot tint D1: applied `#fafafb` (CI shot has a warm tint). |
| Light card background | `card_bg_color` #ffffff ([_colors.scss L61](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L61)) | No card on the Adwaita Demo Welcome page (`AdwaitaDemo.png` light) | `card` `bg-white` | ok |
| Dark window background | `window_bg_color` #222226 ([_colors.scss L95](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L95)); view #1d1d20 ([L99](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L99)) | Content #353535 (53,53,53 at x=700,y=600), sidebar #313131 (49,49,49 at x=150,y=400), `AdwaitaDemo.png` dark | `window` / `page` `dark:bg-[#242424]` | Change `window` and `page` dark to `dark:bg-[#222226]` (primary source); CI shot is lighter (#353535) D1: applied `#222226` (CI shot is lighter). |
| Dark card background | `card_bg_color` RGB(255 255 255 / 8%) ([_colors.scss L123](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L123)) → #333337 over #222226 | No card in `AdwaitaDemo.png` dark | `card` `dark:bg-[#303030]` | ok (within 3 levels of source blend) |

### Note on Linux separator row

Measured headerbar bottom line is 12% black ([_colors.scss L44](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L44)); the dark shot line at y=50 is #070707 over #292929, which is darker than 36% black would give (would be ~#1a1a1a). Use `bg-black/12 dark:bg-black/36` only if matching the source; the shot suggests a darker dark line. D1 should read both and keep contrast AA.

## Values with no primary source

- macOS: button height, text field height, control/card/window corner radii, control padding, list row height, sidebar width, title bar height. Looked in HIG Typography, Layout, Buttons, Sidebars, Windows, Materials, Color and AppKit `NSButton` / `NSControl` / `NSFocusRingType` documentation; HIG gives only semantic names and the 44x44 pt hit region. Hex values for accent, selection, separator, window and card backgrounds are likewise not in HIG; they come from measured pixels.
- Windows: fixed button height (derived from ButtonPadding + 14 px font), default accent hex (`SystemAccentColor` is an OS user setting; measured #0067C0 / #4CC2FF), and the Settings pane width (NavigationView default is 320; shot pane measures ~308–320).
- Linux: dark selected-row colour conflicts between source (`currentColor` 10% in dark = lighter) and shot (#202020, darker); accent is not visible in the Welcome shot; card radius/bg has no on-screen card to measure.

## Top 10 changes, biggest visible effect first

1. macOS `sidebarRowActive`: gray `bg-black/10` → accent-filled `bg-[#0064e1] text-white dark:bg-[#0059d1]` (reference selected row is solid blue).
2. Linux `accent.fill`: `#1a66c4` light / `#1c71d8` dark → `#3584e4` both modes (Adwaita default blue_3); fixes primary buttons, chips and links.
3. Windows `radius.control`: `rounded-md` (6 px) → `rounded` (4 px) on buttons, inputs, chips and sidebar rows (WinUI `ControlCornerRadius` 4).
4. All three type ramps: add `type.body` (mac 13 px, Windows 14 px, Linux 11 pt ≈ 14.7 px) and `type.title` (22 / 28 / 24 px); today every screen is `text-base` 16 px and `text-2xl` 24 px.
5. macOS surfaces: `window`/`page` `#f5f5f7`→`#f7f7f7` (dark `#1c1c1e`→`#252525`) and `card` white→flat `#f7f7f7` with 6%/5% separators, matching the flat grouped System Settings list.
6. Windows dark border + separator: `card` dark border `#3a3a3a`→`#1d1d1d`, `card` light `#ffffff`→`#fbfbfb`, `separator`/`separatorBorder` 10%→6% black light and 8% white dark (`CardStroke`/`DividerStroke`).
7. Linux control geometry: `radius.control` 6→9 px, button visual height 44→34 px (`min-h-[24px]` + `py-[5px]`), input to ~36 px with 9 px side padding; matches libadwaita 1.9.4 and measured 35 px header button.
8. Windows accent and selection: `accent.fill` `#005fb8`/`#60cdff`→`#0067c0`/`#4cc2ff`; `sidebarRowActive` 8%/10%→3.5%/6% (`SubtleFillColorSecondary`).
9. Focus rings are missing on all OSes: add a `focusRing` token bound to buttons, chips and inputs (Linux 2 px accent 50% inset offset -2; Windows 2 px outer + 1 px inner, margin 3; macOS accent ring from HIG colour) instead of the current 1 px border colour swap.
10. Sidebars: add `sidebarWidth` (mac 213, Windows 320, Linux 280) and make Linux `sidebar`/`sidebarFallback` opaque `#ebebed`/`#2e2e32` (drop `/85`); today all OSes default to 240 px and Linux sidebar is translucent with no blur.

## D1 committed values

Machine-readable block read by `app/look_tokens_test.go`. Each key names a
token in `app/ui/look.ts`; values are the D0 rows above after the D1 owner
decisions (44 px hit targets kept; contrast gate wins over a source colour).
Numbers allow 1 px, colours allow 2 deltaE.

```json
{
  "macos": {
    "type.body.size": "13px",
    "type.body.leading": "16px",
    "type.body.weight": "400",
    "type.title.size": "22px",
    "type.title.weight": "400",
    "type.screenTitle.size": "17px",
    "type.screenTitle.weight": "600",
    "window.bg.light": "#f7f7f7",
    "window.bg.dark": "#252525",
    "page.bg.light": "#f7f7f7",
    "page.bg.dark": "#252525",
    "card.bg.light": "#f7f7f7",
    "card.bg.dark": "#252525",
    "sidebar.bg.light": "#f2f2f2/92",
    "sidebar.bg.dark": "#141414/92",
    "sidebarFallback.bg.light": "#f2f2f2",
    "sidebarFallback.bg.dark": "#141414",
    "separator.bg.light": "#000000/6",
    "separator.bg.dark": "#ffffff/5",
    "separatorBorder.border.light": "#000000/6",
    "separatorBorder.border.dark": "#ffffff/5",
    "sidebarRow.radius": "10px",
    "sidebarRow.minHeight": "44px",
    "sidebarRowActive.bg.light": "#1d1d1f/10",
    "sidebarRowActive.bg.dark": "#f5f5f7/10",
    "sidebarRowActive.text.light": "#1d1d1f",
    "sidebarRowActive.text.dark": "#f5f5f7",
    "sidebarRowActive.radius": "10px",
    "sidebarRowActive.minHeight": "44px",
    "row.minHeight": "44px",
    "accent.fill.bg.light": "#0064e1",
    "accent.fill.bg.dark": "#0059d1",
    "accent.icon.text.light": "#0088ff",
    "button.primary.bg.light": "#0064e1",
    "button.primary.bg.dark": "#0059d1",
    "button.primary.text.light": "#ffffff",
    "button.primary.text.dark": "#ffffff",
    "chip.on.bg.light": "#0064e1",
    "chip.on.bg.dark": "#0059d1",
    "input.size": "13px",
    "input.leading": "16px",
    "radius.control.radius": "8px",
    "sidebarWidth": "210px",
    "focusRing.width": "2px",
    "focusRing.offset": "0px",
    "focusRing.light": "#007aff",
    "focusRing.dark": "#0a84ff"
  },
  "windows": {
    "type.body.size": "14px",
    "type.body.leading": "20px",
    "type.body.weight": "400",
    "type.title.size": "28px",
    "type.title.weight": "600",
    "radius.control.radius": "4px",
    "sidebarRow.radius": "4px",
    "sidebarRow.minHeight": "44px",
    "sidebarRowActive.bg.light": "#000000/3.5",
    "sidebarRowActive.bg.dark": "#ffffff/6",
    "sidebarRowActive.radius": "4px",
    "sidebarRowActive.minHeight": "44px",
    "card.bg.light": "#fbfbfb",
    "card.bg.dark": "#2b2b2b",
    "card.border.light": "#e5e5e5",
    "card.border.dark": "#1d1d1d",
    "separator.bg.light": "#000000/6",
    "separator.bg.dark": "#ffffff/8",
    "separatorBorder.border.light": "#000000/6",
    "separatorBorder.border.dark": "#ffffff/8",
    "accent.fill.bg.light": "#0067c0",
    "accent.fill.bg.dark": "#4cc2ff",
    "text.onAccent.text.light": "#ffffff",
    "text.onAccent.text.dark": "#000000",
    "button.primary.bg.light": "#0067c0",
    "button.primary.bg.dark": "#4cc2ff",
    "button.primary.text.light": "#ffffff",
    "button.primary.text.dark": "#000000",
    "button.primary.radius": "4px",
    "button.primary.px": "11px",
    "button.primary.py": "5px",
    "button.primary.minHeight": "44px",
    "chip.on.bg.light": "#0067c0",
    "chip.on.bg.dark": "#4cc2ff",
    "chip.on.radius": "4px",
    "input.radius": "4px",
    "input.px": "10px",
    "input.py": "5px",
    "input.size": "14px",
    "input.leading": "20px",
    "sidebarWidth": "320px",
    "focusRing.width": "2px",
    "focusRing.offset": "1px",
    "focusRing.light": "#000000",
    "focusRing.dark": "#ffffff",
    "focusRing.innerLight": "#f3f3f3",
    "focusRing.innerDark": "#202020"
  },
  "linux": {
    "type.body.size": "11pt",
    "type.body.leading": "140%",
    "type.body.weight": "400",
    "type.title.size": "24px",
    "type.title.weight": "800",
    "radius.control.radius": "9px",
    "radius.window.radius": "15px",
    "window.bg.light": "#fafafb",
    "window.bg.dark": "#222226",
    "page.bg.light": "#fafafb",
    "page.bg.dark": "#222226",
    "sidebar.bg.light": "#ebebed",
    "sidebar.bg.dark": "#2e2e32",
    "sidebarFallback.bg.light": "#ebebed",
    "sidebarFallback.bg.dark": "#2e2e32",
    "separator.bg.light": "#000000/12",
    "separator.bg.dark": "#000000/36",
    "separatorBorder.border.light": "#000000/15",
    "separatorBorder.border.dark": "#ffffff/15",
    "sidebarRow.radius": "9px",
    "sidebarRow.minHeight": "44px",
    "sidebarRowActive.bg.light": "#1d1d1d/10",
    "sidebarRowActive.bg.dark": "#ffffff/10",
    "sidebarRowActive.text.light": "#1d1d1d",
    "sidebarRowActive.text.dark": "#ffffff",
    "sidebarRowActive.radius": "9px",
    "sidebarRowActive.minHeight": "44px",
    "accent.fill.bg.light": "#1c71d8",
    "accent.fill.bg.dark": "#1c71d8",
    "button.primary.bg.light": "#1c71d8",
    "button.primary.bg.dark": "#1c71d8",
    "button.primary.text.light": "#ffffff",
    "button.primary.text.dark": "#ffffff",
    "button.primary.radius": "9px",
    "button.primary.px": "10px",
    "button.primary.py": "5px",
    "button.primary.minHeight": "44px",
    "chip.on.bg.light": "#1c71d8",
    "chip.on.bg.dark": "#1c71d8",
    "chip.on.radius": "9px",
    "button.secondary.bg.light": "#1d1d1d/10",
    "button.secondary.bg.dark": "#ffffff/10",
    "chip.off.bg.light": "#1d1d1d/10",
    "chip.off.bg.dark": "#ffffff/10",
    "input.radius": "9px",
    "input.px": "9px",
    "input.size": "11pt",
    "input.leading": "140%",
    "sidebarWidth": "280px",
    "focusRing.width": "2px",
    "focusRing.offset": "-2px",
    "focusRing.light": "#3584e4",
    "focusRing.dark": "#78aeed"
  }
}
```

## D5 hover values

Hover fills of the interactive kit parts, each from the OS toolkit's own
value (D5 step 2). Sources read in this run (2026-12-19):

- WinUI 3 `Common_themeresources_any.xaml` at `b1196857f2061d25126f65486eaa0c6bd29de32e`:
  `ControlFillColorSecondary` #80F9F9F9 light ([L226](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L226))
  and #15FFFFFF dark ([L16](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L16));
  `SubtleFillColorSecondary` #09000000 light ([L236](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L236))
  and #0FFFFFFF dark ([L26](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L26));
  `AccentFillColorSecondaryBrush` is the accent fill at `Opacity="0.9"`
  ([light L339](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L339), [dark L129](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L129)).
- libadwaita 1.9.4: raised button fill `color-mix(in srgb, currentColor 10%, transparent)` and hover 15 % ([_buttons.scss L1-L2](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_buttons.scss#L1-L2));
  flat control and list/sidebar row hover `$hover_color` = currentColor 7 % ([_colors.scss L268](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/_colors.scss#L268), used in [_sidebars.scss L122](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_sidebars.scss#L122) and [_lists.scss L52](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_lists.scss#L52));
  opaque (accent) button hover paints currentColor 10 % (white) over the fill ([_buttons.scss L163](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_buttons.scss#L161)).
- macOS AppKit: push buttons and sidebar rows have no hover change; macOS keeps the rest look.

Linux flat controls (D5 step 2): `button.secondary` and `chip.off` take the
toolkit's flat fill `color-mix(in srgb, currentColor 10%, transparent)`
([_buttons.scss L1](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_buttons.scss#L1))
with no border; `currentColor` is `text.primary` (`#1d1d1d` light, `#ffffff`
dark). Pressed is `$button_active_color`, currentColor 30 % ([_buttons.scss L3](https://gitlab.gnome.org/GNOME/libadwaita/-/blob/1.9.4/src/stylesheet/widgets/_buttons.scss#L3)).
The D1 block carries the rest fill (`button.secondary.bg`, `chip.off.bg`).

Windows focus visual (D5 step 4): the 2 px outer ring is `FocusVisualPrimaryThickness` ([WinUI](https://learn.microsoft.com/en-us/windows/windows-app-sdk/api/winrt/microsoft.ui.xaml.frameworkelement.focusvisualprimarythickness?view=windows-app-sdk-2.0))
in the text primary colour, and the 1 px inner ring is `FocusVisualSecondaryThickness`
([WinUI](https://learn.microsoft.com/en-us/windows/windows-app-sdk/api/winrt/microsoft.ui.xaml.frameworkelement.focusvisualsecondarythickness?view=windows-app-sdk-2.0))
in the page colour (`#f3f3f3` light, `#202020` dark). One outline cannot draw
both rings, so the outer ring sits at offset 1 and the inner ring is a 1 px
box shadow (`focusRing.innerLight`/`innerDark`). The Windows offset in the D1
block moves from 3 to 1 to fit the inner ring.

Rules that win over a source value, as in the D1 block:
- Linux accent-filled parts (primary button, selected chip): libadwaita's white 10 % overlay takes white text to 4.05:1, below AA. The hover darkens the accent fill 10 % instead (`#1966c2`, 5.66:1). The `currentColor` of a Linux row is `text.primary` (`#1d1d1d` light, `#ffffff` dark).
- Windows destructive button: WinUI has no destructive style; it uses the same 0.9 step as `AccentFillColorSecondary` (white text 4.96:1 light, black text 8.70:1 dark).

```json
{
  "windows": {
    "button.primary.hover.light": "#0067c0/90",
    "button.primary.hover.dark": "#4cc2ff/90",
    "button.secondary.hover.light": "#f9f9f9/50",
    "button.secondary.hover.dark": "#ffffff/8",
    "button.destructive.hover.light": "#c42b1c/90",
    "button.destructive.hover.dark": "#ff99a4/90",
    "button.plain.hover.light": "#000000/3.5",
    "button.plain.hover.dark": "#ffffff/6",
    "chip.on.hover.light": "#0067c0/90",
    "chip.on.hover.dark": "#4cc2ff/90",
    "chip.off.hover.light": "#f9f9f9/50",
    "chip.off.hover.dark": "#ffffff/8",
    "row.hover.light": "#000000/3.5",
    "row.hover.dark": "#ffffff/6",
    "sidebarRow.hover.light": "#000000/3.5",
    "sidebarRow.hover.dark": "#ffffff/6"
  },
  "linux": {
    "button.primary.hover.light": "#1966c2",
    "button.primary.hover.dark": "#1966c2",
    "button.secondary.hover.light": "#1d1d1d/15",
    "button.secondary.hover.dark": "#ffffff/15",
    "button.destructive.hover.light": "#ca1820",
    "button.destructive.hover.dark": "#e66f59",
    "button.plain.hover.light": "#1d1d1d/7",
    "button.plain.hover.dark": "#ffffff/7",
    "chip.on.hover.light": "#1966c2",
    "chip.on.hover.dark": "#1966c2",
    "chip.off.hover.light": "#1d1d1d/15",
    "chip.off.hover.dark": "#ffffff/15",
    "row.hover.light": "#1d1d1d/7",
    "row.hover.dark": "#ffffff/7",
    "sidebarRow.hover.light": "#1d1d1d/7",
    "sidebarRow.hover.dark": "#ffffff/7"
  },
  "macos": {}
}
```

## D6 native shell polish

Changes from `docs/ux/nsgo-references.md` (2026-12-19). The D1 block above is
updated where these change a committed token:

- **Selected sidebar row (macOS, Linux).** nsgo `ui/sidebar.go:313-323`:
  selected `Background: Alpha(colors.Text(), 0.1)`, label in the text colour,
  icon tinted accent when not set. macOS `sidebarRowActive` drops the accent
  fill: `#1d1d1f/10` light, `#f5f5f7/10` dark, text `#1d1d1f` / `#f5f5f7`.
  Linux uses `#1d1d1d/10` light and `#ffffff/10` dark (fixes Linux dark, where
  `#000000/35` made the row darker than the sidebar while GNOME makes it
  lighter). Windows keeps `SubtleFillColorSecondary` and the 3 x 16 accent pill.
- **Button label weight.** WinUI 3 `Button` sets `FontWeight Normal`
  (`controls/dev/CommonStyles/Button_themeresources.xaml:164,307` at
  `b1196857`); AppKit `NSButton` uses the system font regular; libadwaita
  `_buttons.scss:24` sets `font-weight: bold`. `look.button.label` is
  `font-normal` on macOS and Windows, `font-bold` on Linux.
- **Windows Field focus.** WinUI 3 `TextBox` draws no focus visual ring: its
  Focused state sets border thickness `1,1,1,2` (`TextControlBorderThemeThicknessFocused`,
  [Common_themeresources.xaml](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources.xaml#L10))
  and `TextControlElevationBorderFocusedBrush` with the accent on the 2 px
  bottom border (`SystemAccentColorDark1` light / `SystemAccentColorLight2`
  dark,
  [TextBox_themeresources.xaml](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/TextBox_themeresources.xaml#L57),
  [L164](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/TextBox_themeresources.xaml#L164)),
  plus fill `ControlFillColorInputActive` (`#FFFFFF` light, `#B31E1E1E` dark
  over page `#202020` -> `#1f1f1f`,
  [Common_themeresources_any.xaml](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L231),
  [L21](https://github.com/microsoft/microsoft-ui-xaml/blob/b1196857f2061d25126f65486eaa0c6bd29de32e/controls/dev/CommonStyles/Common_themeresources_any.xaml#L21)).
  `Field` drops `kitFocus` on Windows; `look.input` carries the bottom line.
- **Focus ring.** `kitFocus` reads `token("focus")` (nsgo
  `core/theme.go` `Palette.Focus`). The palette fades the focus colour
  (`accent.Faded(0.55)` light, `0.8` dark), and the D0 Linux note records that
  a 50 % accent fails 3:1 on page, so the hue is used opaque and only when it
  clears 3:1 on page and card; else `look.focusRing`. Windows keeps the 2 px
  outer ring plus the 1 px page-colour inner ring.
- **System accent.** `accentFor` in `app/ui/accent.ts` reads `token("accent")`
  (nsgo `core/systemaccent.go` `applySystemAccent`). AA guard: the accent fills
  a primary button or selected chip only when white label text on it clears
  4.5:1, and is accent text/icon only when it clears 4.5:1 on page and card;
  else the checked `look.ts` colour stays. Hover follows `applySystemAccent`
  (black 12 % over the accent in light, white 12 % in dark).
- **Window material.** `chromeLook` clears the sidebar and title bar fill and
  CSS blur while `desktop.ShowsMaterial(cx)` is true (nsgo
  `ui/shell.go:33-39` `Chrome()` returns 0 then), via the `app/chrome` bridge.
- **Header and window controls.** App.tsx reads `titleBar()`
  (`nsgo-tsx pkg/types/desktop.d.ts:13-15`) for the header's control-clearance
  padding. The unused `titleBarHeight` tokens (44 / 32 / 47) are dropped:
  nsgo `ui/shell.go:12-24` `ShellHeaderHeight` owns the shell header height.
