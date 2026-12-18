import { Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { money } from "../ui/money";

type Props = {
  type: string;
  value: string;
  hasValue: boolean;
  approval: boolean;
  pinEmpty: boolean;
  discount: number;
  decimals: number;
  onType: (type: string) => void;
  onValue: (raw: string) => void;
  onOpen: () => void;
};

// The cart's Discount block. The reason and approval PIN open in a sheet so the
// cart keeps its height.
export function PosDiscountFields(props: Props) {
  return (
    <View class="mt-2 gap-2 border-t border-zinc-200 pt-3 dark:border-zinc-800">
      <Text class="text-base text-zinc-500">Discount</Text>
      <View class="flex-row items-center gap-2">
        <View class="flex-row gap-1">
          <View
            role="button"
            testID="pos-discount-pct"
            accessibilityLabel="Percentage discount"
            onPress={() => props.onType("percentage")}
            class={props.type === "percentage" ? "rounded-lg bg-zinc-900 px-3 py-2 dark:bg-zinc-100" : "rounded-lg bg-zinc-100 px-3 py-2 dark:bg-zinc-800"}
          >
            <Text class={props.type === "percentage" ? "text-base text-white dark:text-zinc-900" : "text-base"}>%</Text>
          </View>
          <View
            role="button"
            testID="pos-discount-amt"
            accessibilityLabel="Amount discount"
            onPress={() => props.onType("amount")}
            class={props.type === "amount" ? "rounded-lg bg-zinc-900 px-3 py-2 dark:bg-zinc-100" : "rounded-lg bg-zinc-100 px-3 py-2 dark:bg-zinc-800"}
          >
            <Text class={props.type === "amount" ? "text-base text-white dark:text-zinc-900" : "text-base"}>Amt</Text>
          </View>
        </View>
        <Input
          testID="pos-discount-value"
          value={props.value}
          keyboardType="decimal-pad"
          placeholder="0"
          class="flex-1 rounded-lg bg-zinc-100 px-3 py-2 text-base dark:bg-zinc-800"
          onChange={({ value }: any) => props.onValue(value)}
        />
        <If when={props.hasValue}>
          <View
            role="button"
            testID="pos-discount-details"
            accessibilityLabel="Discount reason and approval"
            onPress={props.onOpen}
            class="justify-center rounded-lg bg-zinc-100 px-3 py-2 active:bg-zinc-200 dark:bg-zinc-800"
          >
            <Text class="text-base text-zinc-700 dark:text-zinc-200">
              {props.approval && props.pinEmpty ? "PIN" : "Note"}
            </Text>
          </View>
        </If>
      </View>
      <If when={props.discount > 0}>
        <View class="flex-row justify-between">
          <Text class="text-base text-zinc-500">Discount applied</Text>
          <Text testID="pos-discount-total" class="text-base">{money(props.discount, props.decimals)}</Text>
        </View>
      </If>
    </View>
  );
}
