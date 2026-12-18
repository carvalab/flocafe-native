# Using the native look tokens

Contract: `docs/spec/native-ui.md` Design 1. Tokens live in `app/ui/look.ts`.
A screen imports `look` and uses its class strings and styles. Do not write
raw `zinc-*`, hex, `bg-white` or `dark:` colors in a screen.

```ts
import { look } from "../ui/look";
```

## What `look` holds

`look` is selected once for the running OS by `platform.select` (`macos`,
`windows`, `linux`, `default`). Each value carries its own light and `dark:`
form, so a screen never branches on the color scheme.

| Token | Use |
| --- | --- |
| `look.window`, `look.page` | Window ground and opaque page behind the content |
| `look.sidebar`, `look.sidebarFallback` | Translucent sidebar body (blurred) and its opaque fallback |
| `look.titleBar`, `look.titleBarFallback` | Translucent title bar and its opaque fallback |
| `look.sidebarRow`, `look.sidebarRowActive` | Sidebar navigation rows, resting and selected |
| `look.card` | Panel surface: radius, border and light/dark ground |
| `look.row` | Pressable row inside a card or list |
| `look.button.primary` / `.secondary` / `.destructive` / `.disabled` | Buttons; each has `active:` press feedback |
| `look.input` | Text field: border, ground, focus border |
| `look.chip.on` / `.off` | Choice chips and segmented options |
| `look.sheet`, `look.dialog` | Bottom sheet panel and centered dialog surface |
| `look.backdrop`, `look.backdropStyle` | Modal scrim class and blur style |
| `look.toast` | Toast surface |
| `look.separator` | One-pixel separator |
| `look.separatorBorder` | Hairline border color for rows drawn from a list (`border-t` + this) |
| `look.well` | Recessed panel inside a card |
| `look.warning.box` / `look.warning.text` | Caution banner ground, edge and text |
| `look.pill.neutral` / `.success` / `.warning` / `.info` / `.danger` | Status pill colors (add shape and padding in the screen) |
| `look.dot.neutral` / `.success` / `.warning` / `.info` / `.danger` | Status dot fills |
| `look.radius.*` | `window`, `card`, `control`, `pill` radius classes |
| `look.shadow.card`, `look.shadow.floating` | Flat card and floating layer shadow |
| `look.accent.*` | Accent text, fill, on-accent text, soft tint and border |
| `look.text.*` | `primary`, `secondary`, `muted`, `onAccent`, `danger`, `success`, `warning` text |
| `look.danger.soft`, `look.danger.border` | Error banner ground and edge |
| `look.motion.fast` / `.duration` / `.slow`, `look.motion.transition` | Durations in ms (150 ms default), easing and hover/state transition class |
| `look.glassStyle`, `look.backdropStyle` | Native blur styles (`backdropFilter`) |

`motion` from `nsgo`'s `app/ui/motion.tsx` gives the shared enter motion
(`DialogIn`) at `look.motion.duration` (150 ms) and 0 ms with reduce motion.
Press feedback is an `active:` state in the token itself: it answers in the
same frame and never waits for a transition.

## Rules for a screen

1. Compose token strings, do not replace them: `"flex-1 " + look.card`.
   Later Tailwind utilities in the string win, so a screen can add spacing or
   size after a token (`"min-h-14 " + look.button.primary`).
2. Use `look.text.primary` for headings and body, `secondary` for supporting
   text, `muted` for hints. Never use a soft grey for the main body on a dark
   or light ground.
3. Pressable things use a token button, chip or row. Do not invent new
   `active:` colors; the token already has the same-frame press state.
4. Dialogs and sheets use `DialogIn` from `ui/motion.tsx` and `look.dialog` /
   `look.sheet` for their surface. The panel mounts inside `<If when={open}>`
   so the enter motion runs on each open and lands at once under reduce
   motion.
5. Keep every `testID`, accessibility label and tap count. Tokens change the
   look, never the flow.
6. Check both schemes: `app/zz-gallery.test.tsx` renders every screen light
   and dark and calls `screenshot("<os>/<scheme>/<screen>")`.

## Examples

### 1. Login card: raw colors to tokens (done in S0)

Before `app/screens/Login.tsx`:

```tsx
<View class="gap-2 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
  <Text class="text-lg text-zinc-500">Choose a staff member.</Text>
  <View class="... rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900">
    <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">{u().name}</Text>
  </View>
</View>
```

After:

```tsx
<View class={"gap-2 p-5 " + look.card}>
  <Text class={"text-lg " + look.text.secondary}>Choose a staff member.</Text>
  <View class={"flex-row items-center justify-between px-4 py-3 " + look.row}>
    <Text class={"text-lg font-medium " + look.text.primary}>{u().name}</Text>
  </View>
</View>
```

### 2. Primary button and input: press state and focus from tokens

Before `app/screens/PosDiscountSheet.tsx`:

```tsx
<Input class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800" />
<View class="min-h-14 items-center justify-center rounded-xl bg-zinc-900 py-4 active:opacity-80 dark:bg-zinc-100" />
```

After:

```tsx
<Input class={"py-3 " + look.input} />
<View class={"min-h-14 py-4 " + (canSignIn() ? look.button.primary : look.button.disabled)} />
```

The `look.input` token carries the focus border for each OS; the button token
carries the accent fill, its `dark:` form and the same-frame press state.

### 3. Dialog and sheet: shared surface and motion

Before `app/screens/ProductOptionsSheet.tsx`:

```tsx
<DialogIn class="w-full max-w-lg gap-4 rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-950">
```

After:

```tsx
<DialogIn class={"w-full max-w-lg gap-4 p-6 " + look.dialog}>
```

Inside a `Sheet`, put `look.sheet` on the inner panel and use `look.text.primary`
for its title and `look.button.secondary` for the round close control
(`PosDiscountSheet.tsx`, `Orders.tsx`, `Cash.tsx`). `DialogIn` animates the
panel over 150 ms and at 0 ms when reduce motion is on.
