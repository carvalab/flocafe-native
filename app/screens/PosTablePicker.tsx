import { Text, View } from "nsgo";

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
      <Text class="text-3xl font-semibold text-zinc-900 dark:text-zinc-100">Tables</Text>
      <Text class="text-lg text-zinc-500">Choose a table to start an order.</Text>
      <If when={props.holdNote !== ""}>
        <Text testID="pos-hold-note" class="text-base text-zinc-600 dark:text-zinc-300">{props.holdNote}</Text>
      </If>
      <View class={props.narrow ? "grid grid-cols-2 gap-3" : "grid grid-cols-4 gap-4"}>
        <Each of={props.tables} key={(t: any) => t.id}>
          {(t: any) => (
            <View
              role="button"
              testID={"table-" + t().number}
              accessibilityLabel={"Table " + t().number}
              onPress={() => props.onTap(t())}
              class={
                t().status === "cleaning"
                  ? "min-h-28 justify-center gap-1 rounded-2xl border border-zinc-200 bg-zinc-50 px-6 py-5 opacity-50 dark:border-zinc-800 dark:bg-zinc-900"
                  : props.heldFor(t().id)
                    ? "min-h-28 justify-center gap-1 rounded-2xl border-2 border-blue-400 bg-blue-50 px-6 py-5 active:bg-blue-100 dark:border-blue-800/40 dark:bg-blue-950/40"
                    : "min-h-28 justify-center gap-1 rounded-2xl border border-zinc-200 px-6 py-5 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
              }
            >
              <Text class="text-2xl font-medium text-zinc-900 dark:text-zinc-100">Table {t().number}</Text>
              <Text class="text-base text-zinc-500">{t().capacity} seats · {props.heldFor(t().id) ? "held" : props.tableStatus(t())}</Text>
              <If when={props.heldFor(t().id) !== undefined}>
                <Text testID={"table-held-" + t().number} class="text-sm font-medium text-blue-600">HELD</Text>
              </If>
              <If when={t().activeOrder !== null && t().activeOrder !== undefined}>
                <Text testID={"table-order-" + t().number} class="text-sm text-zinc-600 dark:text-zinc-300">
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
