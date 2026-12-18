import { Text, View } from "nsgo";
import { money } from "../ui/money";

// The paid screen of the POS, split out of Pos.tsx to keep it under 1000 lines.
export function PosPaid(props: { result: any; paidMethod: string; decimals: number; onNew: () => void }) {
  return (
    <View class="max-w-xl flex-1 gap-6">
      <Text class="text-4xl font-semibold text-zinc-900 dark:text-zinc-100">Paid</Text>
      <View class="gap-3 rounded-2xl border border-zinc-200 p-6 dark:border-zinc-800">
        <Text class="text-lg text-zinc-500">Bill {props.result?.billNumber}</Text>
        <Text testID="paid-total" class="text-4xl font-semibold text-zinc-900 dark:text-zinc-100">
          {money(props.result?.total ?? 0, props.decimals)}
        </Text>
        <View class="flex-row justify-between">
          <Text class="text-base text-zinc-500">Payment</Text>
          <Text testID="paid-method" class="text-lg">{props.paidMethod}</Text>
        </View>
        <If when={props.paidMethod === "Cash"}>
          <View class="flex-row justify-between">
            <Text class="text-base text-zinc-500">Cash received</Text>
            <Text class="text-lg">{money(props.result?.tendered ?? 0, props.decimals)}</Text>
          </View>
          <View class="flex-row justify-between">
            <Text class="text-base text-zinc-500">Change</Text>
            <Text testID="paid-change" class="text-base">{money(props.result?.change ?? 0, props.decimals)}</Text>
          </View>
        </If>
        <If when={(props.result?.loyaltyPointsEarned ?? 0) > 0}>
          <Text testID="paid-points" class="text-base text-zinc-700 dark:text-zinc-200">
            Payment recorded! {props.result?.loyaltyPointsEarned} loyalty points credited.
          </Text>
        </If>
        <View class="flex-row justify-between">
          <Text class="text-base text-zinc-500">Ticket</Text>
          <Text testID="ticket-path" class="text-sm text-zinc-600">{props.result?.ticketPath}</Text>
        </View>
        <If when={(props.result?.ticketBytes ?? 0) > 0}>
          <Text class="text-sm text-zinc-500">{props.result?.ticketBytes} bytes written</Text>
        </If>
      </View>
      <View
        role="button"
        testID="new-order"
        accessibilityLabel="New order"
        onPress={props.onNew}
        class="min-h-12 items-center justify-center rounded-xl bg-zinc-900 py-3 active:opacity-80 dark:bg-zinc-100"
      >
        <Text class="text-lg font-medium text-white dark:text-zinc-900">New order</Text>
      </View>
    </View>
  );
}
