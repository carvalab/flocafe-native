import { Text } from "nsgo";
import { look } from "./look";

type Props = {
  testID?: string;
  accessibilityLabel?: string;
  children?: any;
};

// The page's title: one heading per screen, the same ramp on every OS.
export function PageHeader(props: Props) {
  return (
    <Text
      role="header"
      testID={props.testID}
      accessibilityLabel={props.accessibilityLabel}
      accessibilityLevel={1}
      class={"text-2xl font-semibold " + look.text.primary}
    >
      {props.children}
    </Text>
  );
}
