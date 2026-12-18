import { Text, View } from "nsgo";
import { look } from "../ui/look";

// A card that answers a press in the same frame: the card surface plus the row's press state.
const pressCard = look.card + " " + look.row;

// Human words for the Go table state machine (app/flows/table.go).
const statusLabels: Record<string, string> = {
  available: "Available",
  occupied: "Occupied",
  reserved: "Reserved",
  cleaning: "Cleaning",
  held: "Held",
};

function statusLabel(status: string): string {
  return statusLabels[status] || status;
}

// The table grid of the POS, split out of Pos.tsx to keep it under 1000 lines.
export function PosTablePicker(props: {
  tables: any[];
  holdNote: string;
  narrow: boolean;
  heldFor: (id: string) => any;
  tableStatus: (t: any) => string;
  onTap: (t: any) => void;
}) {
  return (
    <View class="flex-1 gap-6">
      <Text role="header" class={"text-3xl font-semibold " + look.text.primary}>Tables</Text>
      <Text class={"text-lg " + look.text.secondary}>Choose a table to start an order.</Text>
      <If when={props.holdNote !== ""}>
        <Text testID="pos-hold-note" class={"text-base " + look.accent.text}>{props.holdNote}</Text>
      </If>
      <View class={props.narrow ? "grid grid-cols-2 gap-3" : "grid grid-cols-4 gap-4"}>
        <Each of={props.tables} key={(t: any) => t.id}>
          {(t: any) => (
            <View
              role="button"
              testID={"table-" + t().number}
              accessibilityLabel={"Table " + t().number + (t().status === "cleaning" ? ", cleaning" : "")}
              onPress={() => props.onTap(t())}
              class={
                t().status === "cleaning"
                  ? "min-h-28 justify-center gap-1 border px-6 py-5 " + look.well + " " + look.separatorBorder
                  : props.heldFor(t().id)
                    ? "min-h-28 justify-center gap-1 border-2 px-6 py-5 " + look.accent.soft + " " + look.accent.border + " " + look.row
                    : "min-h-28 justify-center gap-1 px-6 py-5 " + pressCard
              }
            >
              <Text class={"text-2xl font-medium " + (t().status === "cleaning" ? look.text.secondary : look.text.primary)}>Table {t().number}</Text>
              <Text class={"text-base " + look.text.secondary}>{t().capacity} seats · {props.heldFor(t().id) ? "held" : statusLabel(props.tableStatus(t()))}</Text>
              <If when={props.heldFor(t().id) !== undefined}>
                <Text testID={"table-held-" + t().number} class={"text-sm font-medium " + look.accent.text}>HELD</Text>
              </If>
              <If when={t().activeOrder !== null && t().activeOrder !== undefined}>
                <Text testID={"table-order-" + t().number} class={"text-sm " + look.text.secondary}>
                  #{t().activeOrder.orderNumber}
                </Text>
              </If>
            </View>
          )}
        </Each>
      </View>
    </View>
  );
}
