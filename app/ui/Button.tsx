import { colorScheme, Text, View } from "nsgo";
import { look, lookFor } from "./look";

type Variant = "primary" | "secondary" | "destructive" | "plain" | "link";

type Props = {
  variant?: Variant;
  testID?: string;
  accessibilityLabel?: string;
  onPress?: () => void;
  disabled?: boolean;
  expanded?: boolean;
  children?: any;
};

// The focus ring token in look.ts (D0 focus ring row, contrast-gated).
// Windows also draws the WinUI 1 px inner ring in the page colour
// (FocusVisualPrimaryThickness 2, FocusVisualSecondaryThickness 1); the
// nsgo-tsx focusStyle has one outline, so that inner ring is a 1 px box
// shadow just under the outline.
export function kitFocus(os: string, dark: boolean) {
  const r = lookFor(os).focusRing;
  const s: Record<string, any> = { outlineWidth: r.width, outlineColor: dark ? r.dark : r.light, outlineOffset: r.offset };
  if (r.innerLight !== "") s.boxShadow = [{ spread: 1, color: dark ? r.innerDark : r.innerLight }];
  return s;
}

const variantClasses: Record<string, string> = {
  primary: look.button.primary,
  secondary: look.button.secondary,
  destructive: look.button.destructive,
  plain: look.button.plain,
  link: "min-h-11 self-start items-center justify-center px-1 py-2 active:opacity-70",
};

function buttonClass(variant: string, disabled: boolean) {
  if (disabled) return look.button.disabled + " min-w-11";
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
  if (disabled) return look.type.body + " " + tokenTextClasses(look.button.disabled);
  if (variant === "link") return look.type.body + " underline " + look.accent.text;
  if (variant === "primary") return look.type.body + " font-medium " + tokenTextClasses(look.button.primary);
  if (variant === "destructive") return look.type.body + " font-medium " + tokenTextClasses(look.button.destructive);
  return look.type.body + " font-medium " + look.text.primary;
}

// The shared button: variant selects the per-OS look, the button owns the
// 44 px target, its focus ring, its accessible name (failed back to its
// text) and its AA colours. Screens pass content and intent only.
export function Button(props: Props) {
  const variant = props.variant || "secondary";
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
      class={buttonClass(variant, props.disabled === true)}
      focusStyle={kitFocus(look.os, colorScheme() === "dark")}
    >
      {typeof props.children === "string" ? (
        <Text class={buttonTextClass(variant, props.disabled === true)}>{props.children}</Text>
      ) : props.children}
    </View>
  );
}
