import { Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Sheet } from "nsgo/ui";
import { DialogIn } from "../ui/motion";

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
        <DialogIn testID="pos-discount-panel" class="w-full max-w-lg gap-3 self-center pb-2">
        <View class="flex-row items-center justify-between">
          <Text class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">Discount details</Text>
          <View
            role="button"
            testID="pos-discount-close"
            accessibilityLabel="Close discount details"
            onPress={props.onClose}
            class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
          >
            <Text class="text-xl text-zinc-600 dark:text-zinc-300">×</Text>
          </View>
        </View>
        <Input
          testID="pos-discount-reason"
          value={props.reason}
          placeholder="Reason (optional)"
          class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
          onChange={({ value }: any) => props.onChangeReason(value)}
        />
        <If when={props.approval}>
          <Input
            testID="pos-discount-pin"
            value={props.pin}
            placeholder="Manager PIN"
            keyboardType="number-pad"
            class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
            onChange={({ value }: any) => props.onChangePin(value)}
          />
        </If>
        </DialogIn>
      </If>
    </Sheet>
  );
}
