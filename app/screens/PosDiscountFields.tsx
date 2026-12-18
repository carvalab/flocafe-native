import { Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { money } from "../ui/money";
import { look } from "../ui/look";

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
    <View class="mt-2 gap-2">
      <View class={look.separator} />
      <Text class={"text-base " + look.text.secondary}>Discount</Text>
      <View class="flex-row items-center gap-2">
        <View class="flex-row gap-1">
          <View
            role="button"
            testID="pos-discount-pct"
            accessibilityLabel="Percentage discount"
            onPress={() => props.onType("percentage")}
            class={"justify-center " + (props.type === "percentage" ? look.chip.on : look.chip.off) + " min-w-11 rounded-lg px-3"}
          >
            <Text class={"text-base " + (props.type === "percentage" ? look.text.onAccent : look.text.primary)}>%</Text>
          </View>
          <View
            role="button"
            testID="pos-discount-amt"
            accessibilityLabel="Amount discount"
            onPress={() => props.onType("amount")}
            class={"justify-center " + (props.type === "amount" ? look.chip.on : look.chip.off) + " rounded-lg px-3"}
          >
            <Text class={"text-base " + (props.type === "amount" ? look.text.onAccent : look.text.primary)}>Amt</Text>
          </View>
        </View>
        <Input
          testID="pos-discount-value"
          value={props.value}
          keyboardType="decimal-pad"
          placeholder="0"
          class={"flex-1 " + look.input}
          onChange={({ value }: any) => props.onValue(value)}
        />
        <If when={props.hasValue}>
          <View
            role="button"
            testID="pos-discount-details"
            accessibilityLabel="Discount reason and approval"
            onPress={props.onOpen}
            class={"min-h-11 justify-center px-3 py-2 " + look.button.secondary}
          >
            <Text class={"text-base " + look.text.primary}>
              {props.approval && props.pinEmpty ? "PIN" : "Note"}
            </Text>
          </View>
        </If>
      </View>
      <If when={props.discount > 0}>
        <View class="flex-row justify-between">
          <Text class={"text-base " + look.text.secondary}>Discount applied</Text>
          <Text testID="pos-discount-total" class={"text-base " + look.text.primary}>{money(props.discount, props.decimals)}</Text>
        </View>
      </If>
    </View>
  );
}
