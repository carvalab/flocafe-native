import { Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Sheet } from "nsgo/ui";
import { DialogIn } from "../ui/motion";
import { look } from "../ui/look";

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
      accessibilityLabel="Discount details"
      open={props.open}
      onClose={props.onClose}
    >
      <If when={props.open}>
        <DialogIn testID="pos-discount-panel" class={"w-full max-w-lg gap-3 self-center p-4 " + look.sheet}>
        <View class="flex-row items-center justify-between">
          <Text class={"text-2xl font-semibold " + look.text.primary}>Discount details</Text>
          <View
            role="button"
            testID="pos-discount-close"
            accessibilityLabel="Close discount details"
            onPress={props.onClose}
            class={"h-11 w-11 items-center justify-center rounded-full " + look.button.secondary}
          >
            <Text class={"text-xl " + look.text.secondary}>×</Text>
          </View>
        </View>
        <Input
          testID="pos-discount-reason"
          value={props.reason}
          placeholder="Reason (optional)"
          class={"py-3 " + look.input}
          onChange={({ value }: any) => props.onChangeReason(value)}
        />
        <If when={props.approval}>
          <Input
            testID="pos-discount-pin"
            value={props.pin}
            placeholder="Manager PIN"
            keyboardType="number-pad"
            class={"py-3 " + look.input}
            onChange={({ value }: any) => props.onChangePin(value)}
          />
        </If>
        </DialogIn>
      </If>
    </Sheet>
  );
}
