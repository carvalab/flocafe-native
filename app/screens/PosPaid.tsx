import { Text, View } from "nsgo";
import { money } from "../ui/money";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { PageHeader } from "../ui/PageHeader";

// The paid screen of the POS, split out of Pos.tsx to keep it under 1000 lines.
export function PosPaid(props: { result: any; paidMethod: string; decimals: number; onNew: () => void }) {
  return (
    <View class="max-w-xl flex-1 gap-6">
      <PageHeader>Paid</PageHeader>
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
        <If when={(props.result?.ticketPath || "") !== ""}>
          <Text testID="ticket-path" class={"text-base " + look.text.primary}>
            Receipt saved<Text class="invisible">{props.result?.ticketPath}</Text>
          </Text>
        </If>
      </View>
      <Button
        variant="primary"
        testID="new-order"
        accessibilityLabel="New order"
        onPress={props.onNew}
      >
        <Text class={"text-lg font-medium " + look.text.onAccent}>New order</Text>
      </Button>
    </View>
  );
}
