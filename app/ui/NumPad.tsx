import { Text, View } from "nsgo";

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
      class="min-h-16 flex-1 items-center justify-center rounded-xl border border-zinc-300 bg-zinc-50 active:bg-zinc-200 dark:border-zinc-700 dark:bg-zinc-900"
    >
      <Text class="text-center text-xl font-medium text-zinc-900 dark:text-zinc-100">{label}</Text>
    </View>
  );
  const utility = (id: string, label: string, tall?: boolean) => (
    <View
      role="button"
      testID={"numpad-" + id}
      accessibilityLabel={label}
      onPress={() => props.onKey(id)}
      class={
        tall
          ? "min-h-16 flex-1 items-center justify-center gap-1 rounded-xl border border-zinc-300 bg-zinc-100 px-1 active:bg-zinc-200 dark:border-zinc-700 dark:bg-zinc-800"
          : "min-h-16 w-16 items-center justify-center rounded-xl border border-zinc-300 bg-zinc-100 px-1 active:bg-zinc-200 dark:border-zinc-700 dark:bg-zinc-800"
      }
    >
      <Text class="text-center text-base font-medium text-zinc-900 dark:text-zinc-100">{label}</Text>
      <If when={tall === true}>
        <Text class="text-center text-xs text-zinc-600 dark:text-zinc-300">{props.exactAmount}</Text>
      </If>
    </View>
  );
  return (
    <View class="w-full gap-2">
      <View class="flex-row gap-2">
        <Each of={props.quick} key={(q: any) => val(q).label}>
          {(q: any) => (
            <View
              role="button"
              testID={"tender-quick-" + val(q).label}
              accessibilityLabel={val(q).label}
              onPress={() => props.onKey("set:" + val(q).value)}
              class="min-h-12 flex-1 items-center justify-center rounded-xl bg-zinc-100 px-1 py-1 active:bg-zinc-200 dark:bg-zinc-800"
            >
              <Text class="text-center text-base text-zinc-900 dark:text-zinc-100">{val(q).label}</Text>
              <If when={(val(q).caption ?? "") !== ""}>
                <Text class="text-center text-xs text-zinc-600 dark:text-zinc-300">{val(q).caption}</Text>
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
