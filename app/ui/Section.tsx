import { Text, View } from "nsgo";
import { look } from "./look";

type Props = {
  title: string;
  // One line under the title that says what the section is for.
  detail?: string;
  // The result of the last action ("Saved"), at the end of the title row.
  status?: string;
  statusTestID?: string;
  testID?: string;
  children?: any;
};

// A titled card: the block a settings tab or a form is made of.
export function Section(props: Props) {
  return (
    <View testID={props.testID} class={"gap-4 p-5 " + look.card}>
      <View class="flex-row items-center justify-between">
        <Text role="header" accessibilityLevel={2} class="text-xl font-semibold">{props.title}</Text>
        <If when={!!props.status}>
          <Text testID={props.statusTestID} class="text-base text-text-secondary">{props.status}</Text>
        </If>
      </View>
      <If when={!!props.detail}>
        <Text class="text-sm text-text-secondary">{props.detail}</Text>
      </If>
      {props.children}
    </View>
  );
}
