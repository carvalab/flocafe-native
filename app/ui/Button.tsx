import { colorScheme, Text, token, View } from "nsgo";
import { look, lookFor, type LookTokens } from "./look";
import { systemAccent } from "app/chrome";
import { colorClass, contrast, currentAccent, hexOf, parseColor } from "./accent";

type Variant = "primary" | "secondary" | "destructive" | "plain" | "link";

type Props = {
  variant?: Variant;
  testID?: string;
  accessibilityLabel?: string;
  onPress?: () => void;
  onFocus?: () => void;
  disabled?: boolean;
  expanded?: boolean;
  children?: any;
};

// focusRingFor resolves the kit focus ring: the theme's focus colour
// (token("focus"), nsgo core/theme.go Palette.Focus) when it is set and its
// opaque hue clears 3:1 on page and card (WCAG 2.2 non-text), else the
// per-OS look.focusRing value. The palette fades the focus colour, and D0
// noted the faded accent fails 3:1 on page, so the hue is used opaque.
// Windows keeps the WinUI 1 px inner ring in the page colour
// (FocusVisualPrimaryThickness 2, FocusVisualSecondaryThickness 1); the
// nsgo-tsx focusStyle has one outline, so that inner ring is a 1 px box
// shadow just under the outline.
export function focusRingFor(os: string, dark: boolean, themeFocus: string | undefined, t: LookTokens = lookFor(os)) {
  const r = t.focusRing;
  const scheme = dark ? "dark" : "light";
  let color = dark ? r.dark : r.light;
  const focus = parseColor(themeFocus);
  if (focus) {
    const page = colorClass(t.page, scheme, "bg-");
    const card = colorClass(t.card, scheme, "bg-");
    if (page && card && contrast(focus, page) >= 3 && contrast(focus, card) >= 3) color = hexOf(focus);
  }
  const s: Record<string, any> = { outlineWidth: r.width, outlineColor: color, outlineOffset: r.offset };
  if (r.innerLight !== "") s.boxShadow = [{ spread: 1, color: dark ? r.innerDark : r.innerLight }];
  return s;
}

export function kitFocus(os: string, dark: boolean) {
  // The palette focus is derived from the OS accent only when the OS reports one
  // (nsgo core/systemaccent.go); else it is nsgo's default blue, not the OS ring.
  return focusRingFor(os, dark, systemAccent() !== "" ? (token("focus") as string | undefined) : undefined);
}

const variantClasses: Record<string, string> = {
  secondary: look.button.secondary,
  destructive: look.button.destructive,
  plain: look.button.plain,
  link: "min-h-11 self-start items-center justify-center px-1 py-2 active:opacity-70",
};

function buttonClass(variant: string, disabled: boolean) {
  if (disabled) return look.button.disabled + " min-w-11";
  if (variant === "primary") return currentAccent().primary + " min-w-11";
  return (variantClasses[variant] || look.button.secondary) + " min-w-11";
}

// tokenTextClasses reads the text colour a look.ts button token sets, so a
// dark fill (macOS destructive) keeps its dark:text-black label.
function tokenTextClasses(classes: string) {
  return classes
    .split(/\s+/)
    .filter((u) => /^(dark:)?text-(white|black|\[#[0-9a-fA-F]{6}\])$/.test(u))
    .join(" ");
}

function buttonTextClass(variant: string, disabled: boolean) {
  const weight = look.button.label;
  if (disabled) return look.type.body + " " + weight + " " + tokenTextClasses(look.button.disabled);
  if (variant === "link") return look.type.body + " " + weight + " underline " + currentAccent().text;
  if (variant === "primary") return look.type.body + " " + weight + " " + tokenTextClasses(currentAccent().primary);
  if (variant === "destructive") return look.type.body + " " + weight + " " + tokenTextClasses(look.button.destructive);
  return look.type.body + " " + weight + " " + look.text.primary;
}

// The shared button: variant selects the per-OS look, the button owns the
// 44 px target, its focus ring, its accessible name (failed back to its
// text) and its AA colours. Screens pass content and intent only.
export function Button(props: Props) {
  const variant = () => props.variant || "secondary";
  return (
    <View
      role="button"
      accessible={true}
      testID={props.testID}
      accessibilityLabel={props.accessibilityLabel}
      accessibilityState={
        props.expanded === undefined
          ? props.disabled === undefined
            ? undefined
            : { disabled: props.disabled === true }
          : { expanded: props.expanded === true, disabled: props.disabled === true }
      }
      onPress={props.disabled === true ? undefined : props.onPress}
      onFocus={props.onFocus}
      class={buttonClass(variant(), props.disabled === true)}
      focusStyle={kitFocus(look.os, colorScheme() === "dark")}
    >
      {typeof props.children === "string" ? (
        <Text class={buttonTextClass(variant(), props.disabled === true)}>{props.children}</Text>
      ) : props.children}
    </View>
  );
}
