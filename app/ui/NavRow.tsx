import { colorScheme, Text, token, View } from "nsgo";
import { Icon } from "nsgo/ui";
import { look } from "./look";
import { kitFocus } from "./Button";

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
  const on = props.selected === true;
  const compact = props.compact === true;
  return (
    <View
      role="button"
      accessible={true}
      testID={props.testID}
      accessibilityLabel={props.label}
      accessibilityState={{ selected: on }}
      onPress={props.onPress}
      class={(on ? look.sidebarRowActive : look.sidebarRow) + (compact ? " w-11 justify-center" : "")}
      focusStyle={kitFocus(look.os, colorScheme() === "dark")}
    >
      <If when={on && look.sidebarSelection !== ""}>
        <View testID={props.testID ? props.testID + "-pill" : undefined} class={look.sidebarSelection} />
      </If>
      <If when={props.icon !== undefined}>
        <Icon name={props.icon} size={compact ? 20 : 18} color={on && look.os === "macos" ? "#ffffff" : token("accent")} />
      </If>
      {/* The row's own text colour token paints the label, so a selected
          macOS row is white on the accent fill. */}
      <If when={!compact}>
        <Text class="text-base">{props.label}</Text>
      </If>
    </View>
  );
}
