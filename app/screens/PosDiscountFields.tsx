import { Text, View } from "nsgo";
import { money } from "../ui/money";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";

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
      <View class="flex-row items-end gap-2">
        <View class="flex-row gap-1">
          <Chip
            testID="pos-discount-pct"
            accessibilityLabel="Percentage discount"
            selected={props.type === "percentage"}
            onPress={() => props.onType("percentage")}
          >
            %
          </Chip>
          <Chip
            testID="pos-discount-amt"
            accessibilityLabel="Amount discount"
            selected={props.type === "amount"}
            onPress={() => props.onType("amount")}
          >
            Amt
          </Chip>
        </View>
        <View class="flex-1">
          <Field
            label="Discount value"
            testID="pos-discount-value"
            value={props.value}
            keyboardType="decimal-pad"
            placeholder="0"
            onChange={({ value }: any) => props.onValue(value)}
          />
        </View>
        <If when={props.hasValue}>
          <Button
            variant="secondary"
            testID="pos-discount-details"
            accessibilityLabel="Discount reason and approval"
            onPress={props.onOpen}
          >
            {props.approval && props.pinEmpty ? "PIN" : "Note"}
          </Button>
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
