# UX audit (slice B of docs/spec/ux-polish.md)

Docs only: no app code changes here. Evidence read on 2026-12-18 from:

- Gallery PNGs: GitHub artifacts `gallery-linux`, `gallery-macos`, `gallery-windows` of CI run
  50389200387 (sha `5eb2939`, all three OS). The newer run 50391799241 (sha `5228aae`) uploaded
  only `gallery-windows` and `gallery-linux`, and `iterations.json` reports `changed: 0` against
  the same 178 screens, so the three-OS run is used. Screens viewed as JPEG at 900 px.
  File names below use the shorthand `<Screen>@1366-dense` for
  `gallery-linux/linux/linux/light/<Screen>@1366x768-100-dense.png`; `App.jpg` is
  `.../light/App.png` (the shell).
- Reference apps: `refs-macos/macos/dark/{Finder,SystemSettings}.png`,
  `refs-windows/windows/dark/Settings.png`, `refs-linux/linux/light/AdwaitaDemo.png`.
  `https://carvalab.github.io/flocafe-native/50391799241/compare.html` answers 200; its images
  are the same `refs-*` files, which were read directly.
- Gates: `docs/ux/layout-probe.md` (394 known A2 failures), `docs/ux/a11y.md` (221 known A4
  accessibility failures, 83 known contrast failures), `docs/ux/perf.md`, `docs/ux/tasks.md`,
  `docs/usage.md` (1,031 active installs; % active below is `installs / 1,031`).
- Code: `app/` at branch `mvp-analysis` base `2e9d89c`.
- Guidelines read at source: Apple HIG markdown (`developer.apple.com/design/human-interface-guidelines/<page>.md`),
  Fluent 2 on Microsoft Learn (`learn.microsoft.com/en-us/windows/apps/design/...`),
  GNOME HIG (`developer.gnome.org/hig/...`). Section names are cited in the checklists below.

Severity scale (Nielsen): 0 not a problem, 1 cosmetic, 2 minor, 3 major, 4 catastrophe.
Priority of a gap = severity x % of active installs of the screen's route.

## Shared guideline checklists

Each screen's per-OS block gives P (pass) or F (fail) for items 1 to 10 in order; the cited
section of any failed item is in these three tables.

### macOS (Apple HIG), items M1-M10

| # | Check | Cited section (URL) |
|---|---|---|
| M1 | Window toolbar sits in the frame at the top of the window; the screen name is in it | Toolbars, "Platform considerations > macOS" (`.../toolbars`) |
| M2 | Sidebar row height and text follow the sidebar size; it auto-collapses when the window narrows | Sidebars, "Platform considerations > macOS" (`.../sidebars`) |
| M3 | No critical information or actions at the bottom of a sidebar | Sidebars, "Platform considerations > macOS" |
| M4 | Toolbar title inline with controls, at toolbar text size | Toolbars, "Titles" and "macOS"; Typography, "macOS built-in text styles" (`.../typography`) |
| M5 | A push button that opens another view carries a trailing ellipsis; one default push button per view | Buttons, "Buttons > macOS > Push buttons" (`.../buttons`) |
| M6 | System font, sentence-style labels, no all-caps | Typography, "Using system fonts" |
| M7 | System accent colour and dynamic system colours for selection and sidebar icons | Color, "macOS > App accent colors" (`.../color`) |
| M8 | Semantic colours that adapt to Dark Mode; text keeps legible contrast | Dark Mode, "Dark Mode colors" and "Text" (`.../dark-mode`) |
| M9 | No controls or critical information at the bottom of a window | Layout, "Platform considerations > macOS" (`.../layout`) |
| M10 | Translucent sidebar and toolbar over a system material; opaque fallback when the material is absent | Materials, "Standard materials" and "macOS" (`.../materials`) |

### Windows (Fluent 2), items W1-W10

| # | Check | Cited section (URL) |
|---|---|---|
| W1 | Mica as the base layer with a content layer above it; Mica shows in the title bar | Mica, "When to use Mica" and "App layering with Mica" (`.../style/mica`) |
| W2 | Left navigation pane adapts Left / LeftCompact / LeftMinimal (1008 px, 641 px); content margins 24 px | NavigationView, "display modes" and "margins" (`.../controls/navigationview`) |
| W3 | Pane items: icon and label, a clear selected state, footer items for the bottom of the pane | NavigationView, "pane, header and content areas" |
| W4 | Titles in Semibold, regular weight for text, no bold or italic for emphasis | Typography, "Use regular weight for most text, use Semibold for titles" (`.../style/typography`) |
| W5 | One spacing scale; 24 px content margins when the pane is expanded | Content layout and spacing, "Spacing and gutters" (`.../style/spacing`); NavigationView margins |
| W6 | Command buttons avoid a narrow width: minimum 120 px for short text | Buttons, Fluent 2 button guidance (`.../controls/buttons`) |
| W7 | Accent colour used sparingly; sufficient contrast in light and dark | Color, "Accent color" and "Contrast" (`.../style/color`) |
| W8 | Never apply a backdrop material to a UI element; it lives behind the layers | Mica, "Don't apply backdrop material to a UI element" |
| W9 | High contrast mode: the user's background colour replaces Mica, controls stay usable | Mica, "High Contrast mode" |
| W10 | Sentence casing for all UI text, including titles | Typography, "Use sentence casing for all UI text, including titles" |

### GNOME HIG and libadwaita, items G1-G10

| # | Check | Cited section (URL) |
|---|---|---|
| G1 | Header bar: window heading in the centre, controls left, menus right, blank drag space | Patterns > Containers > Header Bars (`patterns/containers/header-bars.html`) |
| G2 | Header bar content updates with the view; header bar buttons have no visible background or border | Header Bars, "Guidelines" and "Button Style" |
| G3 | Sidebar list ordered by usefulness; header bar controls that affect the list sit above it | Patterns > Navigation > Sidebars, "Guidelines" (`patterns/nav/sidebars.html`) |
| G4 | Related rows grouped in one boxed list with a heading; a row has at most two controls | Patterns > Containers > Boxed Lists, "Guidelines" (`patterns/containers/boxed-lists.html`) |
| G5 | Suggested style for the affirmative action, destructive style for a damaging action, one suggested per view | Patterns > Controls > Buttons, "Suggested & Destructive Actions" (`patterns/controls/buttons.html`) |
| G6 | Few sizes and weights; standard styles (body, heading, caption, title), no hard-coded sizes | Guidelines > Typography, "Weights" and "Standard Font Styles" (`guidelines/typography.html`) |
| G7 | Light and dark style; follow the system-wide style by default | Guidelines > UI Styling, "Light and Dark UI Styles" (`guidelines/ui-styling.html`) |
| G8 | Primary window size suits its content: avoid large amounts of blank space | Patterns > Containers > Windows, "Primary Windows" (`patterns/containers/windows.html`) |
| G9 | No stacked secondary windows; a dialog is one layer over its parent | Windows, "Secondary Windows"; Patterns > Feedback > Dialogs (`patterns/feedback/dialogs.html`) |
| G10 | Every action possible with the keyboard, focus visible; click targets large enough for low pointer accuracy | Guidelines > Keyboard; Guidelines > Pointer & Touch, "General Guidelines" (`guidelines/keyboard.html`, `guidelines/pointer-touch.html`) |

## Common failures (shell and shared tokens)

Every screen renders inside these; they are not repeated in each screen block.

- **Shell (App.tsx)**: sidebar 240 px, rail 64 px below 1200 px, rows `min-h-11` (44 px) with an
  accent-coloured icon (`app/App.tsx:62,66,153,178-232`); screen title `text-base font-semibold`
  in the header (`app/App.tsx:155-168`); "Sign out" at the bottom of the sidebar footer
  (`app/App.tsx:236-259`); nav order POS, Tables, Orders, Products, Customers, Staff, Inventory,
  Expenses, Dashboard, Cash, Settings (`app/App.tsx:31-43`). Window material: macOS
  `WindowMaterialSidebar`, Windows `WindowMaterialMica`, Linux `WindowMaterialSidebar`
  (`app/main.go:120-129`).
- **A4 focus-ring, 171 of 221 known a11y failures, 43 screens**: no pressable built from
  `look.button.*`, `look.chip.*`, `look.row`, `look.sidebarRow*` or `look.pill.*` has a focus
  style. `app/ui/look.ts:102` (`press = "active:opacity-90"`) and the token blocks at
  `app/ui/look.ts:113-155` (macOS), `188-230` (Windows), `263-308` (Linux) carry `active:` but no
  `focus:` form; only `look.input` has `focus:border-*` (`look.ts:125,200,275`).
- **A4 contrast, 83 known pairs** (all from token values, not from screens): macOS 40, Linux 26,
  Windows 17. Groups: `text.danger` 18, `text.muted` 13, `input border` 12, `dot.warning` 12,
  `button.disabled` 11, `dot.success` 8, `accent.text` 3, `button.destructive` 2,
  `pill.neutral` 2, `accent.on` on `accent.fill` 1 (windows dark, white on `#60cdff`, 1.80:1),
  `pill.danger` 1. Source lines: `app/ui/look.ts:118-173` (macOS), `193-248` (Windows),
  `268-326` (Linux).
- **A4 `input-label`, 20 known**: every `Input` without `accessibilityLabel`. Two causes:
  a visible label text as a sibling, not linked (`app/screens/Settings.tsx:300-318` 4 fields,
  `app/screens/Cash.tsx:203-209`, Expenses From/To), and placeholder-only fields
  (`app/screens/Orders.tsx:304-309` `orders-search`, Staff, Customers, Waiter, PosCustomerPicker,
  `app/screens/PosDiscountFields.tsx:45-51` `pos-discount-value`,
  `app/screens/PosDiscountSheet.tsx:41-50` reason and PIN).
- **A4 `label`, 27 known and `role`, 1 known**: pressables drawn as `<View role="button">`
  without `accessibilityLabel` (`app/screens/KitchenCore.tsx:143-174`, `app/screens/Role.tsx`,
  `app/screens/Split.tsx`) and `Select` controls without a name
  (`app/screens/Orders.tsx` `orders-status`, `orders-table`; Expenses filters;
  `app/screens/PosWorkflowSettingsTab.tsx`; `app/screens/AppearanceSettingsTab.tsx`). The one
  `role` failure is the full-window pressable backdrop of the discount sheet
  (`app/screens/PosDiscountSheet.tsx:19-52`, nsgo/ui `Sheet`).
- **G10 touch size**: 14 cells `pos-discount-pct` 36 px wide (`app/screens/PosDiscountFields.tsx:27-35`)
  and 300 cells `table-status-*` 40 px tall (`app/screens/Tables.tsx:271-282`).
- **Missing page title**: `role="header"` exists only in Login, Role, Waiter, Cash, Tables,
  Payment, PosPaid, Split, PosTablePicker, KitchenCore and the shell title
  (`rg 'role="header"' app`). Orders, OrderDetail, Dashboard, Products, Inventory, Expenses,
  Staff, Customers, Settings and every settings tab have no page heading.
- **Hard-coded type sizes**: every screen sets Tailwind sizes inline (`text-base`, `text-2xl`,
  `text-3xl`, `text-4xl`); the largest titles are 30 to 36 px on cashier screens (G6 fail
  everywhere, W4/M6 pass because weights are semibold and case is sentence case).

## Screens

Order: the 6 tasks of `docs/ux/tasks.md` first, then the rest by `docs/usage.md` rank. Each
block: Nielsen heuristics (sev 0-4, one line of evidence), per-OS verdicts, A2/A4 failures of
that screen grouped by cause.

### S1 Login (`/auth/login/`, 96.3%, task entrance; `Login@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Staff rows show name and role, no selected state before the PIN panel appears; PIN shows dots and "Enter PIN" (`Login.tsx:112`). |
| 2 | Match system / real world | 0 | "Choose a staff member.", role shown as a word ("owner", "server"). |
| 3 | User control and freedom | 0 | PIN panel has "Back" (`pin-cancel`, `Login.tsx:97-104`) and "Clear". |
| 4 | Consistency and standards | 1 | Role text is lower-case raw value; every other screen capitalises labels. |
| 5 | Error prevention | 0 | PIN is a digit pad, no free text. |
| 6 | Recognition not recall | 0 | Staff list shows every name and role; no hidden state. |
| 7 | Flexibility and efficiency | 1 | Two taps before the pad (staff, PIN); no keyboard digit entry shown. |
| 8 | Aesthetic and minimalist design | 1 | 36 px "FloCafe" over a 320 px card in a 1366 px window; acceptable for a greeter. |
| 9 | Error recovery | 1 | Error text path exists (`Login.tsx:60-64`, `error.set`); wrong-PIN message not visible in this cell. |
| 10 | Help and documentation | 1 | No hint for "forgot PIN"; `/auth/recover/` is 13.2% of installs in `docs/usage.md`. |

- macOS: `P P F P P P F F P P` (M3, M7, M8).
- Windows: `P P P P P F F F F P` (W6, W7, W8, W9).
- GNOME: `P F F P P F P P P F` (G2, G3, G6, G10).
- A2/A4: 2 focus-ring (`pin-user-*`, same token cause as Common); no layout probe failure.

### S2 Pos (`/pos/`, 92.0%, tasks 1-3; `Pos@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Cart subtotal, tax, charges and total are always visible; "Table 1" is centred at 30 px with no `role="header"` (`Pos.tsx:644`). |
| 2 | Match system / real world | 0 | "Subtotal", "Tax", "Charges", "Total", "Hold order", "Send to kitchen", "Pay". |
| 3 | User control and freedom | 1 | Per-line minus and plus, plus "Hold order" (`Pos.tsx:609-611`); no single "empty cart" action is visible. |
| 4 | Consistency and standards | 2 | Category chips are pills (`look.chip`, `look.ts:127,202,277`); the discount `%`/`Amt` chips override the radius with `rounded-lg` (`PosDiscountFields.tsx:31,40`). |
| 5 | Error prevention | 2 | Discount value field has no label, only placeholder "0" (`PosDiscountFields.tsx:45-51`); `%` vs `Amt` is a separate tap. |
| 6 | Recognition rather than recall | 2 | 12 category chips wrap to 3 rows and take the top third of the grid; every product card repeats the category name under the dish name ("Homestyle"). |
| 7 | Flexibility and efficiency | 3 | 4 product columns; 3 rows visible at 1024x768 and 1366x768 with 28 seeded products. |
| 8 | Aesthetic and minimalist design | 2 | The repeated category subline under every dish adds noise; the discount block is always open. |
| 9 | Error recovery | 2 | With an empty cart "Pay" switches to `look.button.disabled` (`Pos.tsx:822-830`); no message explains why. |
| 10 | Help and documentation | 0 | None needed on the till screen. |

- macOS: `P P F P P P F F P P` (M3, M7, M8).
- Windows: `P P P P P P F F F P` (W7, W8, W9).
- GNOME: `F F F P P F P P P F` (G1, G2, G3, G6, G10).
- A2/A4: 10 known probe cells `pressable-under-44 pos-discount-pct` (one cause: `PosDiscountFields.tsx:27-35`);
  1 a11y focus-ring (`table-1`); Common applies. The payment state is S3.

### S3 PosPay (payment state of `/pos/`, 92.0%, tasks 1-3; `PosPay@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 2 | "Amount due ₹3,606.00" is large and clear, but the quick-tender labels collide at top right: `₹3,650.00₹3,700.00₹4,000.00` run together (`NumPad.tsx:50-66`). |
| 2 | Match system / real world | 1 | "Cash received", "Change", "Complete payment · ₹3,606.00". |
| 3 | User control and freedom | 1 | "Back to order" row exists (`Pos.tsx:919-927`); no undo after a payment starts. |
| 4 | Consistency and standards | 2 | Cash and Card are pills; keypad keys are 64 px rounded rects in the same column style; the utility column is 64 px wide and "Clear" is set at 16 px (`NumPad.tsx:28-45`). |
| 5 | Error prevention | 1 | Cash received is prefilled with the exact due (`Pos.tsx:361-389`); change is shown only when received > 0. |
| 6 | Recognition rather than recall | 2 | Four quick tenders have only one caption ("Exact") and read as one number string. |
| 7 | Flexibility and efficiency | 3 | The due column is `max-w-lg` and the pad is `w-80` inside `max-w-4xl` (`Pos.tsx:837-931`): the eye crosses blank space between the amount and the pad. |
| 8 | Aesthetic and minimalist design | 3 | Content ends near x=690 of 1366; the right half of the window is empty. |
| 9 | Error recovery | 2 | No inline error region is visible in this cell; `completePayment` path not exercised in the gallery. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P P F F F P`; GNOME: `F F F P P F P F P F` (G8).
- A2/A4: none of the known lists covers the quick-tender overflow (see G4, a new test is needed);
  Common applies.

### S4 PosPaid (`/pos/` 92.0%, tasks 1-3 end; `PosPaid@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | "Payment recorded! 12 loyalty points credited." |
| 2 | Match system / real world | 2 | The receipt card shows the raw file path `/tmp/ticket.bin` and "120 bytes written" (`PosPaid.tsx:36,39`). |
| 3 | User control and freedom | 1 | Only "New order" (`PosPaid.tsx:37-44`); no route back to the paid order. |
| 4 | Consistency and standards | 2 | "Paid" is 36 px (`text-4xl`, `PosPaid.tsx:9`) where Cash and Tables titles are 30 px (`text-3xl`). |
| 5 | Error prevention | 0 | Nothing to prevent. |
| 6 | Recognition rather than recall | 0 | Bill number, total, method, received and change are labelled. |
| 7 | Flexibility and efficiency | 1 | "New order" is a 400 px full-width primary. |
| 8 | Aesthetic and minimalist design | 2 | A file path and a byte count are developer detail on a cashier screen; 45% of the width is blank. |
| 9 | Error recovery | 0 | No error path. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P P F F F P`; GNOME: `F F F P P F P F P F`.
- A2/A4: 1 focus-ring (`new-order`); Common applies.

### S5 PosTablePicker (`/pos/` 92.0%, task 1 step 1; `PosTablePicker@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 3 | Table 2 is drawn at `opacity-50` (cleaning, `PosTablePicker.tsx:32`) while its caption reads "Available": the gallery passes `tableStatus={() => "Available"}` (`zz-gallery.tsx:185`); in the app the caption is the raw status value (`Pos.tsx:85`), and a tap on a cleaning table returns silently (`Pos.tsx:512`). |
| 2 | Match system / real world | 1 | "4 seats · Available". |
| 3 | User control and freedom | 0 | Grid of all tables. |
| 4 | Consistency and standards | 1 | Status word comes from data in lower case (`Pos.tsx:85`). |
| 5 | Error prevention | 2 | A cleaning table is still a pressable with `role="button"` and no disabled state. |
| 6 | Recognition rather than recall | 2 | Availability is shown by 50% opacity alone; no "Cleaning" word reaches the cashier. |
| 7 | Flexibility and efficiency | 1 | 4 columns wide, 2 columns narrow (`PosTablePicker.tsx:24`). |
| 8 | Aesthetic and minimalist design | 1 | Two cards in a 1366 px window. |
| 9 | Error recovery | 2 | A tap on a cleaning table gives no message (`Pos.tsx:512`). |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P P F F F P`; GNOME: `F F F P P F P F P F`.
- A2/A4: 2 focus-ring (`table-1`, `table-2`); Common applies.

### S6 Discount sheet and fields (`PosDiscountSheet`, `PosDiscountFields`; 92.0% of POS, money safety; `PosDiscountSheet@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Sheet title "Discount details" and a 44 px close button. |
| 2 | Match system / real world | 1 | "Staff meal" as reason, "Manager PIN". |
| 3 | User control and freedom | 1 | Close button and backdrop dismiss; no explicit Cancel or Apply. |
| 4 | Consistency and standards | 2 | A `rounded-2xl` dialog card (`PosDiscountSheet.tsx:27-29`) is drawn inside a bottom `Sheet` and overlaps its top edge: two layers for one task (`PosDiscountSheet@1366-dense`). |
| 5 | Error prevention | 2 | Both fields are placeholder-only with no visible label (`PosDiscountSheet.tsx:41-50`); the PIN field is a plain input. |
| 6 | Recognition rather than recall | 2 | `%` and `Amt` chips are 36 px wide (`PosDiscountFields.tsx:27-35`); the value field shows only "0". |
| 7 | Flexibility and efficiency | 1 | The details button ("PIN"/"Note") appears only when a value exists (`PosDiscountFields.tsx:49`). |
| 8 | Aesthetic and minimalist design | 2 | A 1366 px sheet holds a 512 px dialog. |
| 9 | Error recovery | 1 | No error text path inside the sheet. |
| 10 | Help and documentation | 0 | The manager PIN step is the safety control itself. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P P F F F P`; GNOME: `F F F P P F P F F F` (G9).
- A2: 12 `pressable-overlap` cells (backdrop, sheet, close and dialog card overlap: `PosDiscountSheet.tsx:19-52`),
  4 `pressable-under-44` cells (`PosDiscountFields.tsx:27-35`).
- A4: 5 known (`pos-discount-*` focus-ring 3, input-label 2), 1 `label` + 1 `role` on the backdrop.

### S7 Orders (`/orders/`, 79.9%, task 4; `Orders@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Every row shows time, status word and paid/unpaid. |
| 2 | Match system / real world | 1 | "Table 4 · pending", "paid"; ORD-0042 shows "completed" with no table name. |
| 3 | User control and freedom | 1 | Range presets Today / 7 days / 30 days; search field. |
| 4 | Consistency and standards | 2 | No page title; the range chips sit on the empty title line. Status is grey text here, a pill on Tables and Kitchen. |
| 5 | Error prevention | 0 | Read-only list. |
| 6 | Recognition rather than recall | 2 | Status and Table selects have no accessible name (`Orders.tsx:304-360`). |
| 7 | Flexibility and efficiency | 2 | 7 rows in view; status filter repeats the status already in every row. |
| 8 | Aesthetic and minimalist design | 2 | "paid" and "unpaid" are both grey (`Orders@1366-dense`), so a paid row does not read apart. |
| 9 | Error recovery | 1 | Empty state not shown in this cell. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P P F F F P`; GNOME: `F F F P P F P F P F`.
- A2/A4: 6 known (3 focus-ring `orders-range-*`, `orders-search` input-label, `orders-status` and
  `orders-table` label); Common applies; no probe cell.

### S8 OrderDetail and refund (`OrderDetail@1366-dense`, `/orders/` 79.9%, task 4)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | "Bill INV-0401 · paid", "Paid ₹240.00 / ₹240.00". |
| 2 | Match system / real world | 1 | "1 × Fish Curry Tandoor-Smoked · served", "Reprint ticket". |
| 3 | User control and freedom | 1 | "Back" button; Refund opens the sheet from the detail header (`Orders.tsx:436`). |
| 4 | Consistency and standards | 3 | A date-range control (Today / 7 days / 30 days) is drawn on a single-order card where it changes nothing (`OrderDetail@1366-dense`); the title "ORD-0401" is centred inside the card while every other screen title is left-aligned. |
| 5 | Error prevention | 0 | Refund keeps reason, manager PIN and prefilled amount (`Orders.tsx:755-792`). |
| 6 | Recognition rather than recall | 1 | Item, bill, paid, tax and discount rows are labelled. |
| 7 | Flexibility and efficiency | 2 | Card is 640 px wide in a 1366 px window; 4 taps and 11 keys, equal to FloCafe (`tasks.md`). |
| 8 | Aesthetic and minimalist design | 2 | Dead range control and dead space to the right of the card. |
| 9 | Error recovery | 1 | No error path visible in this cell. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P F F F F P` (W6: "Back", "Refund", "Reprint ticket" under 120 px); GNOME: `F F F P F F P F P F`.
- A2/A4: no own known failure; Common applies. No gallery screenshot of the open refund sheet
  (see Not checked).

### S9 Cash (`Cash@1366-dense`, task 5; `payments` tab 52.4%)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 2 | "Expected cash ₹11,755.00" is shown, but counted minus expected is not computed until the field is typed (`Cash.tsx:229-250`). |
| 2 | Match system / real world | 1 | "Opening float", "Expected cash", "Counted cash", "Drawer movements". |
| 3 | User control and freedom | 1 | No cancel; "Close shift" is one tap after typing. |
| 4 | Consistency and standards | 2 | The card is 480 px wide in 1366 px; the primary action sits at the bottom of the card here, top right on Products and Staff. |
| 5 | Error prevention | 2 | The field placeholder repeats the label and expected value ("Counted cash, expected ₹11,755.00", `Cash.tsx:229-237`) under the label "Counted cash". |
| 6 | Recognition rather than recall | 1 | Opening float and expected cash are above the field. |
| 7 | Flexibility and efficiency | 2 | 2 taps and 4 keys, equal to FloCafe (`tasks.md`). |
| 8 | Aesthetic and minimalist design | 2 | 70% of the window is blank (`Cash@1366-dense`). |
| 9 | Error recovery | 1 | No error path visible in this cell. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P P F F F P`; GNOME: `F F F P P F P F P F`.
- A2/A4: 3 known (2 focus-ring `cash-open`, 1 input-label `cash-opening-float` in the open-shift state); Common applies.

### S10 Dashboard (`/dashboard/`, 81.9%, task 6; `Dashboard@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Range presets Today / 7 days / 30 days; "Sales ₹16,520.00 Gross ₹16,520.00 · Refunds ₹0.00". |
| 2 | Match system / real world | 2 | "Sales by hour" has no vertical scale or value labels: bar height cannot be read (`Dashboard.tsx:108-130`). |
| 3 | User control and freedom | 1 | Three presets only, no custom range. |
| 4 | Consistency and standards | 2 | No page title; the title line holds only the range chips. |
| 5 | Error prevention | 0 | Read-only. |
| 6 | Recognition rather than recall | 2 | "Orders 37 / 14 paid · Tax ₹0.00" mixes orders and bills on one strip. |
| 7 | Flexibility and efficiency | 2 | Three bars before 3h, flat for 20 hours, drawn across the full width. |
| 8 | Aesthetic and minimalist design | 2 | The Payments card and the Top products card end at different heights (`items-start`, `Dashboard.tsx:132`): ragged row. |
| 9 | Error recovery | 1 | No error cell seen for this screen. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P P F F F P`; GNOME: `F F F P P F P P P F`.
- A2/A4: 3 focus-ring (`dash-range-*`); Common applies; no probe cell.

### S11 Settings and its tabs (`/settings/`, 84.7%, highest tab `kds` 68.7%; `Settings@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Active section is a grey filled row ("Store details"); "Save changes" sits top right. |
| 2 | Match system / real world | 1 | Section names match the jobs: "Receipt printer", "Payment methods", "Kitchen stations", "Order numbers". |
| 3 | User control and freedom | 1 | One "Save changes" for the whole panel; no per-field save state. |
| 4 | Consistency and standards | 2 | No page title; the largest text is the card heading "Business" (`Settings.tsx:298`). Labels mix "Kitchen stations" (settings nav) with the tab key `kds` in usage data. |
| 5 | Error prevention | 2 | Field labels are visible text siblings, not names of the inputs (`Settings.tsx:300-318`). |
| 6 | Recognition rather than recall | 1 | 20 sections in one list; no grouping or search. |
| 7 | Flexibility and efficiency | 2 | The nav order (Store details, Tax, Kitchen, Kitchen stations, Receipt printer, Payment methods, WhatsApp, Order numbers, POS workflow, Appearance, ...) puts the busiest tabs (`kds` 68.7%, `receipts-printers` 61.3%, `payments` 52.4%) in the middle and `payments` below WhatsApp. |
| 8 | Aesthetic and minimalist design | 2 | "Save changes" primary floats above the card, outside the panel it saves. |
| 9 | Error recovery | 1 | No error path visible in this cell. |
| 10 | Help and documentation | 1 | No help text for tax or printer fields. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P F F F F P`; GNOME: `F F F P P F P F P F`.
- A2/A4: Settings 26 known (19 focus-ring on `settings-nav-*` and `settings-save`, 4 input-label
  `settings-address/currency/name/phone`, 1 label, 1 tab-order `settings-nav-updates -> settings-save`,
  tab-order cause: save button comes before or after the nav in DOM order, `Settings.tsx:271-292`);
  `ServerAppSettingsTab` 4 probe cells `pressable-outside-window server-app-refresh` at 1366x768
  (`ServerAppSettingsTab.tsx:173-181`, no `Scroll` container, list taller than the window);
  tab focus-ring and label groups: AppearanceSettingsTab 7, TaxSection 5, DataSettingsTab 5,
  PrivacySettingsTab 4, PosWorkflowSettingsTab 4, OrderFlowSettingsTab 4, LoyaltySettingsTab 4,
  DiscountsSettingsTab 4, UpdatesSettingsTab 3, QrMenuSettingsTab 3, MobileAccessSettingsTab 1,
  CountersSettingsTab 1, WhatsAppSection 2 (same two causes as Common).

### S12 Products (`/products/`, 80.9%; `Products@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Active category is a grey row ("All products"); list heading repeats the category name. |
| 2 | Match system / real world | 2 | Every row shows "Country tax default" (`Products@1366-dense`), a setting name under every dish. |
| 3 | User control and freedom | 1 | "New category" at the bottom of the category list; "Edit category" appears only when a category is selected. |
| 4 | Consistency and standards | 2 | No page title; the list heading is 20 px (`text-xl`, `Products.tsx:426`). |
| 5 | Error prevention | 1 | "New product" is the only primary on the screen. |
| 6 | Recognition rather than recall | 1 | Categories and product rows with price are clear. |
| 7 | Flexibility and efficiency | 2 | The list ends near x=810 of 1366; no search field. |
| 8 | Aesthetic and minimalist design | 1 | Rows are 55 px with a repeated subline; the right 40% is empty. |
| 9 | Error recovery | 1 | No error path visible in this cell. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P F F F P P` (M5: "New product" opens the editor without an ellipsis); Windows: `P P P P P P F F F P`; GNOME: `F F F P P F P F P F`.
- A2: 2 `pressable-overlap` cells (`category-row-cat-12` with `category-new`): the category
  `Scroll` and the fixed "New category" button collide at dense (`Products.tsx:403-421`).
- A4: 17 known (13 focus-ring `category-*`, `product-*`, 2 label `appearance-*` are on the
  Appearance tab, the Products ones are focus-ring and 1 tab-order `category-new -> product-new`,
  `Products.tsx:419-433`).

### S13 Inventory (`/inventory/`, 68.8%; `Inventory@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 2 | The dense cell renders the empty state: "No supplies yet. Add one to track stock." with no count of what would be shown. |
| 2 | Match system / real world | 1 | "Supplies", "Recent movements", "stock movements". |
| 3 | User control and freedom | 0 | "Advanced" and "Add supply" at top right. |
| 4 | Consistency and standards | 2 | No page title: the first text is the empty sentence (`Inventory@1366-dense`). |
| 5 | Error prevention | 0 | No data to guard. |
| 6 | Recognition rather than recall | 1 | Two headings and two empty sentences. |
| 7 | Flexibility and efficiency | 2 | "Add supply" is far from the empty block where data will appear. |
| 8 | Aesthetic and minimalist design | 2 | The witness screenshot is the dense (seeded) cell yet shows empty: the seed has no supplies (see Coverage). |
| 9 | Error recovery | 1 | No error cell seen. |
| 10 | Help and documentation | 1 | No hint of what a supply is or how stock counts as one. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P F F F F P`; GNOME: `F F F P P F P F P F`.
- A2/A4: 2 focus-ring (`inventory-add`, `inventory-advanced`); Common applies.

### S14 Expenses (`/expenses/`, 64.6%; `Expenses@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | KPI strip `Total incurred ₹0.00 · Expenses 0 · Due ₹0.00` printed as a true zero. |
| 2 | Match system / real world | 1 | "From", "To", "Category", "Status", "Apply dates". |
| 3 | User control and freedom | 1 | Four filter controls plus "Categories" and "Add expense". |
| 4 | Consistency and standards | 2 | No page title; two date controls ("From", "To") plus three range chips. |
| 5 | Error prevention | 2 | From and To inputs have visible labels above but no accessible name (`Expenses@1366-dense`). |
| 6 | Recognition rather than recall | 1 | Category and Status selects show the active value. |
| 7 | Flexibility and efficiency | 2 | Filters occupy two rows above the KPI strip; the whole right of the window is blank. |
| 8 | Aesthetic and minimalist design | 1 | One strip, one empty sentence, 80% blank. |
| 9 | Error recovery | 1 | "No expenses in this range." is the only empty message. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P F F F P P`; Windows: `P P P P P F F F F P`; GNOME: `F F F P P F P F P F`.
- A2/A4: 10 known (6 focus-ring `expenses-*`, 2 input-label `expenses-from/to`, 2 label
  `expenses-category-filter/status-filter`); Common applies.

### S15 Staff (`/staff/`, 63.4%; `Staff@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Each person shows role at right and pills "Inactive" or "PIN set" + "Active" (`Staff@1366-dense`). |
| 2 | Match system / real world | 1 | Name, email, role, PIN state. |
| 3 | User control and freedom | 1 | "Roles" and "New staff" at top right. |
| 4 | Consistency and standards | 2 | No page title; the search field sits at the top left with no label. |
| 5 | Error prevention | 1 | "Inactive" staff still listed with role. |
| 6 | Recognition rather than recall | 1 | Two pills carry the state of a person ("PIN set", "Active") plus "Inactive". |
| 7 | Flexibility and efficiency | 2 | Rows 88 px, three lines each; 5 people fill 430 px; right 40% blank. |
| 8 | Aesthetic and minimalist design | 1 | Pills and email both grey. |
| 9 | Error recovery | 1 | No error path visible. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P F F F P P`; Windows: `P P P P P F F F F P`; GNOME: `F F F P P F P F P F`.
- A2/A4: 8 known (6 focus-ring `staff-row-*`, `staff-new`, `staff-roles`, 1 input-label `staff-search`, 1 label).

### S16 Customers (`/customers/`, 59.5%; `Customers@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Pills "0 visits" and "₹0.00" on every row. |
| 2 | Match system / real world | 1 | Name, phone, visit count, spend. |
| 3 | User control and freedom | 0 | Search and "New customer". |
| 4 | Consistency and standards | 2 | No page title; search field has no label. |
| 5 | Error prevention | 1 | Phone shown right-aligned in ISO-free local form `+919876543210`. |
| 6 | Recognition rather than recall | 1 | Two pills per row repeat "0 visits ₹0.00" on all three rows. |
| 7 | Flexibility and efficiency | 2 | List ends near x=555 of 1366; no pagination. |
| 8 | Aesthetic and minimalist design | 1 | Three rows in a large blank window. |
| 9 | Error recovery | 1 | No error path visible. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P P F F F P`; GNOME: `F F F P P F P F P F`.
- A2/A4: 5 known (3 focus-ring `customer-row-*`, `customers-new`, 1 input-label `customers-search`).

### S17 Tables (`/tables/`, 46.7%; `Tables@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Status pills "● Available" (green dot) and "● Occupied" (red dot) with the word. |
| 2 | Match system / real world | 1 | "2 seats Ground Floor · Window", order `#ORD-9007` with items and quantities. |
| 3 | User control and freedom | 1 | Each card has Open in POS, Edit, Archive; an occupied table adds View order, Move order, Mark available. |
| 4 | Consistency and standards | 2 | The status is shown twice: a pill in the header and a "Status" select with the same value (`Tables.tsx:240-282`). |
| 5 | Error prevention | 1 | "Archive" on a table with an open order is styled as a plain secondary button. |
| 6 | Recognition rather than recall | 2 | Six buttons on an occupied card; the destructive-adjacent "Archive" is the same weight as "Edit". |
| 7 | Flexibility and efficiency | 2 | Two rows of filter pills (List/Floor; All floors/First/Ground/Rooftop) each with a filled accent pill. |
| 8 | Aesthetic and minimalist design | 2 | Accent fill on the active view switcher and the active floor filter: colour on chrome, not data (`Tables@1366-dense`). |
| 9 | Error recovery | 1 | No error path visible. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P F F F P P`; Windows: `P P P P P F F F F P`; GNOME: `F F F P F F P P P F` (G5).
- A2: 300 `pressable-under-44 table-status-*` cells, all from `Tables.tsx:274` (`style={{ height: 40 }}`).
- A4: 9 focus-ring (`table-edit/open/archive`, `tables-add`, `tables-view-*`, `tables-floor-*`), 1 label (`table-status-*`).

### S18 KitchenCore (`/kds/` device 5.0%; `kds` settings tab 68.7%; `KitchenCore@1366-dense`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Ticket header "4 · ORD-9001" with elapsed "0m"; item pills Pending / Preparing / Ready. |
| 2 | Match system / real world | 1 | "Note: Window seat, no nuts", "Served", "Preparing", "Ready". |
| 3 | User control and freedom | 1 | One action per item state (Preparing, Ready, Served); station chip at top. |
| 4 | Consistency and standards | 2 | Buttons are labelled without an accessible name (`KitchenCore.tsx:143-174`); status pills use `rounded-lg` on a pill token. |
| 5 | Error prevention | 1 | Status advances one step at a time with expected status check. |
| 6 | Recognition rather than recall | 1 | State pill sits beside each dish; next action under it. |
| 7 | Flexibility and efficiency | 2 | Tickets are in a fixed wrap grid with no scroll (`KitchenCore.tsx:316`), so a busy service hides tickets below the window. |
| 8 | Aesthetic and minimalist design | 2 | Two columns of 290 px tickets in 1366 px: 60% of the window blank while tickets stack downward. |
| 9 | Error recovery | 1 | Error text path exists (`KitchenCore.tsx:210-217`). |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P P`; Windows: `P P P P P F F F F P`; GNOME: `F F F P P F P F P F`.
- A2: 4 `pressable-outside-window` (`item-served-3`, `item-ready-8`) and 2 `text-clipped` ("Served")
  at 150% and at 1920 dense, all from the missing `Scroll` at `KitchenCore.tsx:316` and the
  fixed `flex-1` action button (`KitchenCore.tsx:78`).
- A4: 8 known (4 focus-ring, 4 label `item-prepare/ready`, `kitchen-sign-out`, `kitchen-station-*`).

### S19 Waiter (`Waiter@1366-dense`, device screen, no route in `docs/usage.md`)

| # | Heuristic | Sev | Evidence |
|---:|---|---:|---|
| 1 | Visibility of system status | 1 | Selected table has an accent-tinted card; footer shows "New items · ₹0.00". |
| 2 | Match system / real world | 1 | "Open · Preparing · ₹421.00", "Pay at the counter", "Send to kitchen". |
| 3 | User control and freedom | 1 | Table list on the left, "Sign out" top right. |
| 4 | Consistency and standards | 2 | Bottom bar repeats the POS flow; the send button is disabled-grey when nothing is added. |
| 5 | Error prevention | 2 | Disabled "Send to kitchen" is grey on grey (`look.button.disabled`, contrast 3.0-4.0:1). |
| 6 | Recognition rather than recall | 1 | Categories and product grid repeat the POS layout. |
| 7 | Flexibility and efficiency | 2 | 12 chips in 3 rows above a 4-column grid on a tablet-size screen. |
| 8 | Aesthetic and minimalist design | 2 | Sticky footer under the scroll, with a full-width button; at 150% rows slide under it. |
| 9 | Error recovery | 1 | `waiter-status` line shows notes. |
| 10 | Help and documentation | 0 | None needed. |

- macOS: `P P F P P P F F P F` (M9: primary action at the bottom of the window); Windows: `P P P P P F F F F P`; GNOME: `F F F P P F P P P F`.
- A2: 56 `pressable-overlap` cells between product rows and `waiter-send` (1024, 1366 all scales,
  1920 dense): the footer sits after the `Scroll` (`Waiter.tsx:395-601`) and either the scroll
  does not clip or the probe counts scrolled-out rows (see G13).
- A4: 18 known (16 focus-ring + `waiter-category-*`, `waiter-product-*`, `waiter-send`,
  `waiter-sign-out`, `waiter-table-1`, 1 input-label `waiter-search`, 1 label `waiter-category-*`
  group).

### S20 Peripheral screens (Split, Role, Device, Kds, PosCustomerPicker, PosCartLine, ProductOptionsSheet, PaymentMethodsSection, RecipeSection, StationsSection)

| Heuristic | Screens and evidence |
|---|---|
| 1 Status | Split 2: "Split check" with balance ₹-2.80 shown red; Role 1: role pick cards with no selected state; Device 1: pairing code shown; Kds 1: same as KitchenCore. |
| 2 Real world | Split 1: "Method Cash/Card", "Count"; Role 1: "Choose your role"; PaymentMethodsSection 2: "Split checks" toggle next to custom methods. |
| 3 Freedom | Split 1: `split-back`, `split-more`; ProductOptionsSheet 1: `options-close`. |
| 4 Consistency | Split 2: mode pills and method pills are both accent-filled on selection (`Split@1366-dense`); PosCustomerPicker 1: search only. |
| 5 Prevention | Split 2: `split-count-plus/minus` steppers are 44 px; ProductOptionsSheet 2: add-on rows have no price total preview. |
| 6 Recognition | Role 2: three role cards with icons and no explanation of what each role can do. |
| 7 Efficiency | ProductOptionsSheet 2: variant and add-on lists scroll inside a sheet; add-on add is one tap each. |
| 8 Minimalist | Kds 1: same ticket columns as KitchenCore; PosCartLine 1: one line component, no issue seen. |
| 9 Recovery | RecipeSection 2: remove and save buttons have no accessible name (`recipe-remove-r0`, `recipe-save`). |
| 10 Help | StationsSection 1, PaymentMethodsSection 1: no hint for KOT language or split-check policy. |

- All peripheral screens: macOS `P P F P P P F F P P` (Role: `P P F P P P F F P P`);
  Windows `P P P P P F F F F P`; GNOME `F F F P P F P F P F`.
- A4 known per screen: Split 9 (7 focus-ring, 2 label), Role 6, RecipeSection 6,
  StationsSection 2, PaymentMethodsSection 3, ProductOptionsSheet 4, PosCustomerPicker 2,
  PosCartLine 2, Kds 0, Device 0. Same two causes as Common.

## Gap list

Ordered by severity x % of active installs of the route (`docs/usage.md`; 1,031 installs).
Priority = severity x % active. A gate proves a gap fixed only when its line leaves the known
list of `docs/ux/layout-probe.md` or `docs/ux/a11y.md`, or a named new test fails before and
passes after. Hours are an estimate for the fix and its check.

| id | Gap | Screen(s) | Cause (file:line) | Gate | h | sev x % |
|---|---|---|---|---|---|---:|
| G1 | 171 of 221 known controls show no focus ring | 43 screens | `press` has no `focus:` form; `app/ui/look.ts:102,113-155,188-230,263-308` | a11y gate, 171 `focus-ring` lines leave the known list | 3.0 | 3 x 96.3 = 289 |
| G2 | 83 contrast pairs under WCAG AA | all OSes | token colours `app/ui/look.ts:118-173,193-248,268-326` | `app/contrast.test.tsx`, 83 lines leave the known list | 2.5 | 3 x 96.3 = 289 |
| G3 | Quick-tender labels collide on the payment pad (`₹3,650.00₹3,700.00₹4,000.00`) | PosPay | 4 `flex-1` chips in one `flex-row`, no wrap: `app/ui/NumPad.tsx:50-66`, pad `w-80` at `Pos.tsx:930` | new test: each quick label fits inside its pressable box at 1024/1366/125/150 % | 1.5 | 3 x 92.0 = 276 |
| G4 | Cleaning table looks available, tap does nothing, caption is the raw status word | PosTablePicker, Pos | `PosTablePicker.tsx:32` opacity-50; `Pos.tsx:85,512` returns silently; fixture `zz-gallery.tsx:185` always says "Available" | new test: cleaning table shows "Cleaning" and a message on tap; screenshot diff | 1.5 | 3 x 92.0 = 276 |
| G5 | Kitchen tickets have no scroll: controls below the window, "Served" clipped at 150 % and 1920 dense | KitchenCore | fixed wrap grid `app/screens/KitchenCore.tsx:316`; action `flex-1` `:78` | layout probe, 6 lines (`item-served-3`, `item-ready-8`, `Served`) leave the known list | 1.5 | 3 x 68.7 = 206 |
| G6 | 20 inputs have no accessible name (placeholder-only or label not linked) | Settings, Expenses, Cash, Staff, Customers, Waiter, Orders, PosCustomerPicker, PosDiscount*, tabs | `Settings.tsx:300-318`, `Cash.tsx:203-209`, `Orders.tsx:304-309`, `PosDiscountFields.tsx:45-51`, `PosDiscountSheet.tsx:41-50` | a11y gate, 20 `input-label` lines leave the known list | 2.0 | 2 x 92.0 = 184 |
| G7 | 27 pressables and selects have no accessible name; 1 backdrop has no role | KitchenCore, Role, Split, Orders, Expenses, tabs, PosDiscountSheet | `<View role="button">` without `accessibilityLabel` (`KitchenCore.tsx:143-174`); `Select` without name; `Sheet` backdrop `PosDiscountSheet.tsx:19-52` | a11y gate, 27 `label` + 1 `role` lines leave the known list | 2.0 | 2 x 92.0 = 184 |
| G8 | Discount sheet draws a dialog card inside a bottom sheet: 12 overlap cells, two layers for one task | PosDiscountSheet | `Sheet` wrapping `DialogIn` `app/screens/PosDiscountSheet.tsx:19-52` | layout probe, 12 `pressable-overlap` lines leave the known list | 1.5 | 2 x 92.0 = 184 |
| G9 | Discount `%` chip is 36 px wide (14 cells) | Pos, PosDiscountFields | `app/screens/PosDiscountFields.tsx:27-35`, no `min-w-11` | layout probe, 14 `pressable-under-44` lines leave the known list | 0.5 | 2 x 92.0 = 184 |
| G10 | Paid screen shows raw ticket path and byte count | PosPaid | `app/screens/PosPaid.tsx:36,39` | new test: no path or byte count on PosPaid; screenshot diff | 0.5 | 2 x 92.0 = 184 |
| G11 | Content column stops at 40-60 % of the window width (blank right half) | PosPay, PosPaid, PosTablePicker, Cash, OrderDetail, Products, Inventory, Expenses, Staff, Customers, Settings | `Pos.tsx:837` (`max-w-lg` + `w-80` inside `max-w-4xl`), `Cash.tsx:174-250` (480 px card), `PosPaid.tsx:7-45`, `Customers.tsx`, `Staff.tsx`, `Inventory.tsx`, `Expenses.tsx`, `Settings.tsx:294` | new layout probe rule `narrow-canvas` (>60 % blank width outside greeter and dialog screens), then 11 screens pass it | 2.5 | 2 x 92.0 = 184 |
| G12 | No page title on 9 screens (`role="header"` absent) | Orders, OrderDetail, Dashboard, Products, Inventory, Expenses, Staff, Customers, Settings | screen roots without a heading; only 13 `role="header"` calls exist in `app/` | new a11y rule `page-title`: every gallery screen has one header with the screen name | 1.5 | 2 x 84.7 = 169 |
| G13 | Sales-by-hour chart has no scale; three bars fill a 90 % empty plot; two bottom cards end at different heights | Dashboard | `app/screens/Dashboard.tsx:108-130` (no y ticks), `:132` (`items-start`) | new test: chart has a labelled scale; app-walk screenshot shows level card bottoms | 1.5 | 2 x 81.9 = 164 |
| G14 | `New category` overlaps the last category at dense; tab order jumps from nav to product button; every row repeats "Country tax default" | Products | `app/screens/Products.tsx:403-421`, `:419-433`, row subline `:468` | layout probe, 2 `pressable-overlap` lines; a11y `tab-order` line `category-new -> product-new`; screenshot diff | 1.5 | 2 x 80.9 = 162 |
| G15 | Date-range chips shown on a single order where they change nothing; status is grey text, not a pill | OrderDetail, Orders | range row rendered above the detail branch `app/screens/Orders.tsx:276-296` (`detail` branch `:399`); row status text `:362-420` | new test: no range control in the detail view; screenshot diff | 1.0 | 2 x 79.9 = 160 |
| G16 | Dense (seeded) state still prints the empty state; no title; first action not in the empty block | Inventory | empty branch `app/screens/Inventory.tsx:300`; seed in `app/zz-gallery.tsx` | new test: dense cell has at least one supply row; `page-title` rule | 1.0 | 2 x 68.8 = 138 |
| G17 | Two date controls plus three range chips; From/To unlabeled to the reader; narrow strip in a wide window | Expenses | filter row `app/screens/Expenses.tsx:280-327` (labels `:311,:315`), KPI strip below | `narrow-canvas` rule; input-label lines; screenshot diff | 1.0 | 2 x 64.6 = 129 |
| G18 | Expected-minus-counted difference computed only after typing; placeholder repeats the label | Cash | `app/screens/Cash.tsx:224-234` (expected at `:224`, counted label `:229`, placeholder `:234`) | new test: typed count shows over/short; `narrow-canvas` rule | 1.0 | 1 x 52.4 = 52 |
| G19 | Status shown twice (pill and 40 px select); 300 cells under 44 px; accent fill on view switcher and floor filter | Tables | `app/screens/Tables.tsx:240-282` (`height: 40` at `:274`), `:314-340` pills | layout probe, 300 `pressable-under-44` lines; screenshot diff | 1.5 | 2 x 46.7 = 93 |
| G20 | Server app "Refresh URLs" is outside the window at 1366x768 | ServerAppSettingsTab | tab has no `Scroll`: `app/screens/ServerAppSettingsTab.tsx:173-181` | layout probe, 4 `pressable-outside-window` lines leave | 1.0 | 2 x 45.1 = 90 |
| G21 | "Sign out" sits at the bottom of the sidebar (Apple M3); nav order ignores usage (GNOME G3); accent-coloured icons on chrome | shell (all screens) | `app/App.tsx:31-43,178-232,236-259` | new review rule in the walk: user menu in the header bar; order follows `docs/usage.md` | 1.0 | 1 x 96.3 = 96 |
| G22 | Settings nav order puts the busiest tabs (`kds` 68.7 %, `receipts-printers` 61.3 %, `payments` 52.4 %) mid-list; Tab jumps from nav to Save | Settings | `app/screens/Settings.tsx` nav list order and DOM order of `settings-save` `:287-292` | a11y `tab-order` line `settings-nav-updates -> settings-save`; screenshot diff | 1.0 | 1 x 84.7 = 85 |
| G23 | No high-contrast handling (Windows contrast themes, GNOME high contrast) | all | no `forced-colors` or high-contrast path in `app/` | new test on the Windows/Linux targets with the high contrast theme | 1.5 | 1 x 96.3 = 96 |
| G24 | Waiter product rows overlap the sticky footer; primary action at the bottom of the window | Waiter | `app/screens/Waiter.tsx:395-601` | layout probe, 56 `pressable-overlap` lines leave; confirms whether the scroll clips | 1.5 | 2 x 5.0 = 10 |

## Fix slices

Thin slices of about 2 h or less. Slices in the same wave touch no common file. Wave 1 is the
most severe x most used work that fits the no-overlap rule; it runs up to 4 workers at once.

### Wave 1

| Slice | Gaps | Files | Est. |
|---|---|---|---:|
| W1-1 contrast tokens | G2 | `app/ui/look.ts` | 2.0 h |
| W1-2 quick tender fit | G3 | `app/ui/NumPad.tsx` | 1.5 h |
| W1-3 cleaning table state | G4 | `app/screens/Pos.tsx`, `app/screens/PosTablePicker.tsx`, `app/zz-gallery.tsx` | 1.5 h |
| W1-4 discount sheet one layer | G8 | `app/screens/PosDiscountSheet.tsx` | 1.5 h |
| W1-5 discount chip width | G9 | `app/screens/PosDiscountFields.tsx` | 0.5 h |
| W1-6 kitchen ticket scroll | G5 | `app/screens/KitchenCore.tsx` | 1.5 h |
| W1-7 orders title and dead range | G12 (Orders), G15 | `app/screens/Orders.tsx` | 1.5 h |
| W1-8 products list and tab order | G14 | `app/screens/Products.tsx` | 1.5 h |
| W1-9 tables status and under-44 | G19 | `app/screens/Tables.tsx` | 1.5 h |
| W1-10 narrow-canvas probe rule | G11 (rule only) | `app/gallery_probe_test.go` | 1.5 h |

Files in wave 1 (no repeats): `look.ts`, `NumPad.tsx`, `Pos.tsx`, `PosTablePicker.tsx`,
`zz-gallery.tsx`, `PosDiscountSheet.tsx`, `PosDiscountFields.tsx`, `KitchenCore.tsx`,
`Orders.tsx`, `Products.tsx`, `Tables.tsx`, `gallery_probe_test.go`.

### Wave 2 (after wave 1 merges)

| Slice | Gaps | Files | Est. |
|---|---|---|---:|
| W2-1 focus ring tokens | G1 | `app/ui/look.ts` | 2.0 h |
| W2-2 input labels (POS part) | G6 | `app/screens/Pos*`, `app/screens/Orders.tsx`, `app/screens/Cash.tsx` | 1.5 h |
| W2-3 input labels (back office and tabs) | G6 | Settings, Expenses, Staff, Customers, Waiter, PosCustomerPicker, loyalty/discounts/orderflow tabs, RecipeSection, PaymentMethodsSection | 2.0 h |
| W2-4 control names and backdrop role | G7 | KitchenCore, Role, Split, Orders, Expenses, AppearanceSettingsTab, RecipeSection, StationsSection, PosWorkflowSettingsTab, DiscountsSettingsTab | 2.0 h |
| W2-5 page titles and narrow layouts (back office) | G11, G12, G16, G17, G18 | Dashboard, Inventory, Expenses, Cash, Staff, Customers, Settings, PosPaid, PosTablePicker | 2.0 h |
| W2-6 paid screen text | G10 | `app/screens/PosPaid.tsx` | 0.5 h |
| W2-7 dashboard chart and cards | G13 | `app/screens/Dashboard.tsx` | 1.5 h |
| W2-8 shell header and nav order | G21 | `app/App.tsx` | 1.0 h |
| W2-9 settings nav order and tab order | G22 | `app/screens/Settings.tsx` | 1.0 h |
| W2-10 server app scroll | G20 | `app/screens/ServerAppSettingsTab.tsx` | 1.0 h |
| W2-11 waiter footer | G24 | `app/screens/Waiter.tsx` | 1.5 h |
| W2-12 high contrast | G23 | `app/ui/theme.ts`, `app/ui/look.ts` | 1.5 h |

## Where each OS wins

Native chrome per OS, one shared content layout (owner rule in `docs/spec/ux-polish.md`).

| Place | macOS (Apple HIG) | Windows (Fluent 2) | Linux (GNOME HIG) | The rule we take |
|---|---|---|---|---|
| Window frame and title bar | Toolbar in the window frame, title inline, traffic lights at left (Toolbars, macOS; `refs-macos/.../Finder.png`) | Custom title bar extended into Mica, window controls at right (Mica, "App layering with Mica"; `refs-windows/.../Settings.png`) | Header bar with centred heading, controls left, menus right (Header Bars, "Guidelines") | `SidebarShell` draws the OS chrome; `variant` per OS (`App.tsx:150`); only the route name moves into it; the content area is identical |
| Window material | Sidebar vibrancy, translucent sidebar and toolbar (Materials, macOS) | Mica base layer with a content layer on top (Mica, "When to use Mica") | Adwaita solid; blur only when the compositor gives it (UI Styling; `look.ts:325`) | Material per OS in `app/main.go:120-129`; translucent sidebar and title bar tokens per OS; content surfaces opaque everywhere |
| Sidebar width and rows | Row height and text follow the sidebar size (Sidebars, macOS); typical 200-240 pt | Left pane, `LeftCompact` under 1008 px, `LeftMinimal` under 641 px (NavigationView) | Sidebar ordered by usefulness (Sidebars, Guidelines) | One shared 240 px width, 64 px rail under 1200 px, 44 px rows (`App.tsx:62,66,153`); order fixed by `docs/usage.md` (G21) |
| Sidebar bottom | Avoid critical actions at the bottom of a sidebar (Sidebars, macOS) | Footer items allowed (`FooterMenuItems`) | No rule | User and "Sign out" move to the title bar right cluster (G21) |
| Primary button | Push button tinted with the system accent, one default per view (Buttons, macOS) | Accent button, min width 120 px for short text (Buttons) | Suggested-action style, one per view (Buttons, Suggested & Destructive Actions) | One filled accent primary per screen (already so); 44 px min height shared; OS radius from `look.radius.control`; no 120 px minimum |
| Button label case | Title case common ("Add to Reading List") | Sentence case for all text (Typography) | Header capitalisation (Buttons) | Sentence case on every OS (Fluent 2 rule also fits the ASD-STE English of the app) |
| Destructive action | Destructive button role in red (Buttons, "Role") | Red accent destructive button | Destructive action style (Buttons) | `look.button.destructive` behind the same money-safety sheet (refund keeps reason, PIN, prefilled amount) |
| Control shape | Rounded rect push button, not a pill (Buttons, macOS) | 4 px radius (Mica / spacing rationale) | 6 px radius, rounded rect | Chips use `look.radius.control`; the pill `rounded-full` chip on macOS and Linux is replaced (G2/G11 tokens) |
| Type ramp | Text styles: Title 2 17, Title 3 15, Body 13 (Typography, macOS built-in text styles) | Ramp: Caption 12, Body 14, Body Strong, Title (Typography, Type ramp) | body, heading, caption, title-1..4 (Typography, Standard Font Styles) | One shared content ramp 12/14/16/20/24/30/36 in tokens; system font per OS; the shell's own title stays native |
| Accent colour | User-set system accent; applies to controls, selection and sidebar icons (Color, macOS App accent colors) | User accent, used sparingly (Color, Accent color) | Adwaita blue accent | Per-OS accent token in `look.ts`; hooking the user's system accent is gap G23-adjacent and listed under Not testable |
| Spacing and canvas | No fixed number; avoid blank space (Layout) | 24 px content margins with an expanded pane (NavigationView margins) | Content-sized windows, avoid blank space (Windows, Primary Windows) | 24 px content padding shared (`App.tsx:70-76`); 4 px scale; no screen may leave more than 60 % of the width blank (G11) |
| Input fields | Bezeled field with label above | Label above, 1 px border, 32 px standard height (Content layout and spacing) | Entry row with label above | Label above the field, 44 px min height, OS border token; every field gets an accessible name (G6) |
| Chips and segmented filters | No pill filter chips in HIG | Accent fill for selected, 4 px radius | Linked toggle buttons (Buttons, Toggle Buttons) | One segmented control per filter row; selected state uses the OS control radius and the accent fill; no accent on nav or view chrome |

## Things that cannot be tested here

- **Real window materials**: macOS vibrancy / Liquid Glass, Windows Mica and Linux blur need a
  compositor. CI screenshots are rendered offscreen, so only the `WindowMaterial` call
  (`app/main.go:120-129`) and the token classes are checked; what the user sees behind the window
  is not.
- **User accent colours** (macOS General > Accent colour, Windows accent): `look.ts` hard-codes
  each OS accent; whether nsgo v0.7.0 exposes the system accent was not checked. A real machine
  must confirm.
- **High contrast themes** (Windows contrast themes, GNOME high contrast): not run.
- **Touch hardware**: 44 px targets are computed rectangles; no real finger input, no 10-inch
  tablet, no POS touchscreen calibration.
- **Real screen readers** (VoiceOver, Narrator, Orca): the a11y gate checks roles, names, order
  and focus-ring pixels only. Whether a name is a good name is judged by a person.
- **Real users and perceived feel**: motion, "feels instant", comprehension of labels; judges are
  gates only (owner decision in `docs/spec/ux-polish.md`).
- **macOS and Windows frame times**: `docs/ux/perf.md` measures Linux only.
- **The open refund sheet, the PIN step of a card payment and error states of most screens**:
  only the gallery cells exist (dense, empty, error, 1024/1366/1920, 100/125/150 %, light/dark).
  This audit viewed the light 1366x768-100-dense cell of each screen plus a few dark cells; the
  other cells were covered through the probe and a11y documents, not by eye.

## Constraints the fixes must keep

- No change of a `testID`, of visible text, of a tap count (`scripts/klm.py --check`) or of a
  money-safety step (reason, manager PIN, prefilled amount, confirmation before money).
- nsgo v0.7.0 and nsgo-tsx v0.2.0; Go for logic, TSX for UI; pure Go.
- Files stay under 1000 lines; `app/screens/Pos.tsx` is at 961 lines, `Orders.tsx` at 806,
  `Products.tsx` at 743: slices that touch them must not grow them past 1000.
- A known failure of a gate counts as fixed only when its line leaves the known list in
  `docs/ux/layout-probe.md` or `docs/ux/a11y.md`.
