import { Text, View } from "nsgo";
import { money } from "../ui/money";
import { look } from "../ui/look";

// The paid screen of the POS, split out of Pos.tsx to keep it under 1000 lines.
export function PosPaid(props: { result: any; paidMethod: string; decimals: number; onNew: () => void }) {
  return (
    <View class="max-w-xl flex-1 gap-6">
      <Text role="header" class={"text-4xl font-semibold " + look.text.primary}>Paid</Text>
      <View class={"gap-3 p-6 " + look.card}>
        <Text class={"text-lg " + look.text.secondary}>Bill {props.result?.billNumber}</Text>
        <Text testID="paid-total" class={"text-4xl font-semibold " + look.text.primary}>
          {money(props.result?.total ?? 0, props.decimals)}
        </Text>
        <View class="flex-row justify-between">
          <Text class={"text-base " + look.text.secondary}>Payment</Text>
          <Text testID="paid-method" class={"text-lg " + look.text.primary}>{props.paidMethod}</Text>
        </View>
        <If when={props.paidMethod === "Cash"}>
          <View class="flex-row justify-between">
            <Text class={"text-base " + look.text.secondary}>Cash received</Text>
            <Text class={"text-lg " + look.text.primary}>{money(props.result?.tendered ?? 0, props.decimals)}</Text>
          </View>
          <View class="flex-row justify-between">
            <Text class={"text-base " + look.text.secondary}>Change</Text>
            <Text testID="paid-change" class={"text-base " + look.text.primary}>{money(props.result?.change ?? 0, props.decimals)}</Text>
          </View>
        </If>
        <If when={(props.result?.loyaltyPointsEarned ?? 0) > 0}>
          <Text testID="paid-points" class={"text-base font-medium " + look.text.primary}>
            Payment recorded! {props.result?.loyaltyPointsEarned} loyalty points credited.
          </Text>
        </If>
        <View class="flex-row justify-between">
          <Text class={"text-base " + look.text.secondary}>Ticket</Text>
          <Text testID="ticket-path" class={"text-sm " + look.text.secondary}>{props.result?.ticketPath}</Text>
        </View>
        <If when={(props.result?.ticketBytes ?? 0) > 0}>
          <Text class={"text-sm " + look.text.muted}>{props.result?.ticketBytes} bytes written</Text>
        </If>
      </View>
      <View
        role="button"
        testID="new-order"
        accessibilityLabel="New order"
        onPress={props.onNew}
        class={look.button.primary + " min-h-12 py-3"}
      >
        <Text class={"text-lg font-medium " + look.text.onAccent}>New order</Text>
      </View>
    </View>
  );
}
