import { colorScheme, Text, View } from "nsgo";
import { look } from "./look";
import { kitFocus } from "./Button";
import { currentAccent } from "./accent";

type Props = {
  selected?: boolean;
  testID?: string;
  // On the chip's text, for a test that reads its state.
  stateTestID?: string;
  accessibilityLabel?: string;
  onPress?: () => void;
  onFocus?: () => void;
  disabled?: boolean;
  children?: any;
};

// A filter or segmented chip: the selected state is its own look on every
// OS, and its accessible name falls back to its text.
export function Chip(props: Props) {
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
        (props.selected === true ? currentAccent().chipOn : look.chip.off) +
        " min-w-11" +
        (props.disabled === true ? " opacity-50" : "")
      }
      focusStyle={kitFocus(look.os, colorScheme() === "dark")}
    >
      {typeof props.children === "string" ? (
        <Text testID={props.stateTestID} class={look.type.body + " " + (props.selected === true ? "font-medium " + currentAccent().on : look.text.primary)}>
          {props.children}
        </Text>
      ) : props.children}
    </View>
  );
}
