import { signal, Text, View } from "nsgo";
import { Switch as KitSwitch } from "app/kit";
import { look } from "./look";

type Props = {
  label: string;
  detail?: string;
  checked: boolean;
  onChange: (checked: boolean) => void;
  testID?: string;
  stateTestID?: string;
  accessibilityLabel?: string;
  disabled?: boolean;
};

// A settings row with a real switch: the label at the start, nsgo's Switch
// (ui/switch.go, core/systemswitch.go on Apple) at the end. The whole row is
// a 44 px target: the label presses the switch, and the switch itself carries
// the role, checked state and focus ring (app/kit/switch.go).
export function Switch(props: Props) {
  const control = signal<any>(null);
  const off = () => props.disabled === true;
  return (
    <View testID={props.stateTestID} class={"min-h-11 flex-row items-center justify-between gap-3 px-3 py-2 " + look.row}>
      <View labelFor={control()} class="min-h-11 flex-1 justify-center gap-1">
        <Text class={"text-base " + (off() ? look.text.muted : look.text.primary)}>{props.label}</Text>
        {props.detail ? <Text class={"text-sm " + look.text.secondary}>{props.detail}</Text> : null}
      </View>
      <KitSwitch
        ref={(n: any) => control.set(n)}
        testID={props.testID}
        accessibilityLabel={props.accessibilityLabel || props.label}
        checked={props.checked}
        disabled={off()}
        onChange={({ checked }: any) => {
          if (!off()) props.onChange(checked);
        }}
      />
    </View>
  );
}
