import { colorScheme, Text, View } from "nsgo";
import { look } from "./look";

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

// look.ts has no focus-ring token yet: these are the OS accent values that
// contrast.test.tsx already checks for input focus. The lead moves them to
// look.ts with the focus-ring work.
const rings: Record<string, { light: string; dark: string }> = {
  macos: { light: "#007aff", dark: "#0a84ff" },
  windows: { light: "#005fb8", dark: "#60cdff" },
  linux: { light: "#3584e4", dark: "#78aeed" },
};

export function kitFocus(os: string, dark: boolean) {
  const r = rings[os] || rings.linux;
  return { outlineWidth: 2, outlineColor: dark ? r.dark : r.light, outlineOffset: 2 };
}

const variantClasses: Record<string, string> = {
  primary: look.button.primary,
  secondary: look.button.secondary,
  destructive: look.button.destructive,
  plain: "min-h-11 items-center justify-center rounded-lg px-3 py-2 active:opacity-70",
  link: "min-h-11 items-center justify-center px-1 py-2 active:opacity-70",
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
  if (disabled) return "text-base " + tokenTextClasses(look.button.disabled);
  if (variant === "link") return "text-base underline " + look.accent.text;
  if (variant === "primary") return "text-base font-medium " + tokenTextClasses(look.button.primary);
  if (variant === "destructive") return "text-base font-medium " + tokenTextClasses(look.button.destructive);
  return "text-base font-medium " + look.text.primary;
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
