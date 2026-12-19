import { colorScheme, Text, View } from "nsgo";
import { look } from "./look";
import { kitFocus } from "./Button";

type Quick = { label: string; value: string; caption?: string };
const val = (q: any): Quick => (typeof q === "function" ? q() : q);

// Touch number pad, the same shape as FloCafe's: digits, 00, dot, backspace, clear and an exact due key.
export function NumPad(props: { onKey: (key: string) => void; quick: Quick[]; exactLabel: string; exactAmount: string; allowDecimal?: boolean }) {
  const digit = (id: string, label: string) => (
    <View
      role="button"
      testID={"numpad-" + id}
      accessibilityLabel={label}
      onPress={() => props.onKey(id)}
      focusStyle={kitFocus(look.os, colorScheme() === "dark")}
      class={"min-h-16 flex-1 px-1 " + look.button.secondary}
    >
      <Text class={"text-center text-xl font-medium " + look.text.primary}>{label}</Text>
    </View>
  );
  const utility = (id: string, label: string, tall?: boolean) => (
    <View
      role="button"
      testID={"numpad-" + id}
      accessibilityLabel={label}
      onPress={() => props.onKey(id)}
      focusStyle={kitFocus(look.os, colorScheme() === "dark")}
      class={
        tall
          ? "min-h-16 flex-1 gap-1 px-1 " + look.button.secondary
          : "min-h-16 w-16 px-1 " + look.button.secondary
      }
    >
      <Text class={"text-center text-base font-medium " + look.text.primary}>{label}</Text>
      <If when={tall === true}>
        <Text class={"text-center text-xs " + look.text.secondary}>{props.exactAmount}</Text>
      </If>
    </View>
  );
  return (
    <View class="w-full gap-2">
      <View class="flex-row flex-wrap gap-2">
        <Each of={props.quick} key={(q: any) => val(q).label}>
          {(q: any) => (
            <View
              role="button"
              testID={"tender-quick-" + val(q).label}
              accessibilityLabel={val(q).label}
              onPress={() => props.onKey("set:" + val(q).value)}
              focusStyle={kitFocus(look.os, colorScheme() === "dark")}
              class={look.chip.off + " min-h-12 flex-auto px-2 py-1"}
            >
              <Text class={"text-center text-base " + look.text.primary}>{val(q).label}</Text>
              <If when={(val(q).caption ?? "") !== ""}>
                <Text class={"text-center text-xs " + look.text.secondary}>{val(q).caption}</Text>
              </If>
            </View>
          )}
        </Each>
      </View>
      <View class="flex-row gap-2">
        <View class="flex-1 gap-2">
          <View class="flex-row gap-2">
            {digit("7", "7")}
            {digit("8", "8")}
            {digit("9", "9")}
          </View>
          <View class="flex-row gap-2">
            {digit("4", "4")}
            {digit("5", "5")}
            {digit("6", "6")}
          </View>
          <View class="flex-row gap-2">
            {digit("1", "1")}
            {digit("2", "2")}
            {digit("3", "3")}
          </View>
          <View class="flex-row gap-2">
            {digit("00", "00")}
            {digit("0", "0")}
            {props.allowDecimal === false ? <View class="flex-1" /> : digit(".", ".")}
          </View>
        </View>
        <View class="w-16 gap-2">
          {utility("back", "⌫")}
          {utility("clear", "Clear")}
          {utility("exact", props.exactLabel, true)}
        </View>
      </View>
    </View>
  );
}
