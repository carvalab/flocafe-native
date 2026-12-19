import { colorScheme, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { look } from "./look";
import { kitFocus } from "./Button";

type Props = {
  label: string;
  testID?: string;
  accessibilityLabel?: string;
  value?: string;
  placeholder?: string;
  onChange?: (e: { value: string }) => void;
  onFocus?: () => void;
  keyboardType?: "default" | "number-pad" | "decimal-pad" | "numeric" | "numbers-and-punctuation" | "email-address" | "phone-pad" | "url";
  multiline?: boolean;
  autoFocus?: boolean;
  disabled?: boolean;
};

// look.ts has no placeholder token yet: use the secondary text colour for
// the placeholder. The lead moves this line to look.ts later.
const fieldPlaceholder = look.text.secondary.replace(/text-/g, "placeholder:text-");

// The visible label is the field's accessible name: a screen never draws a
// label and a raw input separately.
export function Field(props: Props) {
  return (
    <View class="gap-1">
      <Text class={look.type.body + " font-medium " + look.text.secondary}>{props.label}</Text>
      <Input
        testID={props.testID}
        accessibilityLabel={props.accessibilityLabel || props.label}
        value={props.value}
        placeholder={props.placeholder}
        keyboardType={props.keyboardType}
        multiline={props.multiline}
        autoFocus={props.autoFocus}
        disabled={props.disabled}
        class={"min-h-11 py-3 " + look.input + " " + fieldPlaceholder}
        // WinUI TextBox focus is a 2 px accent bottom border (look.input), not
        // the focus visual ring; the other OSes draw kitFocus.
        focusStyle={look.os === "windows" ? undefined : kitFocus(look.os, colorScheme() === "dark")}
        onChange={props.onChange}
        onFocus={props.onFocus}
      />
    </View>
  );
}
