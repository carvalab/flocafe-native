import { View } from "nsgo";
import { Field } from "../ui/Field";
import { Sheet } from "../ui/Sheet";

type Props = {
  open: boolean;
  approval: boolean;
  reason: string;
  pin: string;
  onChangeReason: (value: string) => void;
  onChangePin: (value: string) => void;
  onClose: () => void;
};

// FloCafe's POS discount reason and manager approval PIN fields
// (frontend/src/components/pos/PaymentModal.tsx:2941).
export function PosDiscountSheet(props: Props) {
  return (
    <Sheet
      testID="pos-discount-sheet"
      closeTestID="pos-discount-close"
      title="Discount details"
      open={props.open}
      onClose={props.onClose}
    >
      <View testID="pos-discount-panel" class="gap-3">
        <Field
          label="Discount reason"
          testID="pos-discount-reason"
          value={props.reason}
          placeholder="Reason (optional)"
          onChange={({ value }: any) => props.onChangeReason(value)}
        />
        <If when={props.approval}>
          <Field
            label="Manager PIN"
            testID="pos-discount-pin"
            value={props.pin}
            placeholder="Manager PIN"
            keyboardType="number-pad"
            onChange={({ value }: any) => props.onChangePin(value)}
          />
        </If>
      </View>
    </Sheet>
  );
}
