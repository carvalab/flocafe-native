import { colorScheme, Text, View } from "nsgo";
import { look } from "./look";
import { kitFocus } from "./Button";

type Props = {
  testID?: string;
  accessibilityLabel?: string;
  onPress?: () => void;
  onFocus?: () => void;
  selected?: boolean;
  disabled?: boolean;
  children?: any;
};

// One pressable row of a list or navigation column: full width, 44 px
// minimum, selected state, focus ring and an accessible name that falls
// back to the row's text.
export function ListRow(props: Props) {
  return (
    <View
      role="button"
      accessible={true}
      testID={props.testID}
      accessibilityLabel={props.accessibilityLabel}
      accessibilityState={{ selected: props.selected === true, disabled: props.disabled === true }}
      onPress={props.disabled === true ? undefined : props.onPress}
      onFocus={props.onFocus}
      class={
        "min-h-11 flex-row items-center gap-3 px-3 py-2 " +
        look.row +
        (props.selected === true ? " " + look.accent.soft : "") +
        (props.disabled === true ? " opacity-50" : "")
      }
      focusStyle={kitFocus(look.os, colorScheme() === "dark")}
    >
      {typeof props.children === "string" ? (
        <Text class={look.type.body + " " + look.text.primary}>{props.children}</Text>
      ) : props.children}
    </View>
  );
}
