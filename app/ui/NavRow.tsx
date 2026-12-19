import { colorScheme, Text, View } from "nsgo";
import { Icon } from "nsgo/ui";
import { look } from "./look";
import { kitFocus } from "./Button";
import { currentAccent } from "./accent";

type Props = {
  testID?: string;
  icon?: string;
  label: string;
  selected?: boolean;
  // compact is the icon-only row of the closed sidebar rail.
  compact?: boolean;
  onPress?: () => void;
};

// One row of the navigation sidebar: icon and label, or the icon alone in
// the rail. It owns its per-OS look (rest, hover, selected, focus), the
// 44 px target, its accessible name and the Windows selected accent pill
// (WinUI NavigationView: 3 x 16 px, accent, rounded, at the row's left).
export function NavRow(props: Props) {
  // A function, not a copy: the props are live, so the highlight follows the selection.
  const on = () => props.selected === true;
  const compact = () => props.compact === true;
  return (
    <View
      role="button"
      accessible={true}
      testID={props.testID}
      accessibilityLabel={props.label}
      accessibilityState={{ selected: on() }}
      onPress={props.onPress}
      class={(on() ? look.sidebarRowActive : look.sidebarRow) + (compact() ? " w-11 justify-center" : "")}
      focusStyle={kitFocus(look.os, colorScheme() === "dark")}
    >
      <If when={on() && look.sidebarSelection !== ""}>
        <View testID={props.testID ? props.testID + "-pill" : undefined} class={look.sidebarSelection} />
      </If>
      <If when={props.icon !== undefined}>
        <Icon name={props.icon} size={compact() ? 20 : 18} color={currentAccent().icon} />
      </If>
      {/* The label stays in the normal text colour, selected or not
          (nsgo ui/sidebar.go:313-323). */}
      <If when={!compact()}>
        <Text class={"text-base " + look.text.primary}>{props.label}</Text>
      </If>
    </View>
  );
}
