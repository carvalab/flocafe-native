import { Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { money } from "../ui/money";

export function PosCustomerPicker(props: {
  selected: any;
  customers: any[];
  query: string;
  narrow: boolean;
  onSearch: (value: string) => void;
  onSelect: (c: any) => void;
  onClear: () => void;
}) {
  return (
    <View class="gap-2">
      <View class="flex-row flex-wrap items-center gap-2">
        <Input
          testID="pos-customer-search"
          value={props.query}
          placeholder="Find customer"
          class={
            props.narrow
              ? "flex-1 rounded-lg bg-zinc-100 px-4 py-2 text-base dark:bg-zinc-800"
              : "w-64 rounded-lg bg-zinc-100 px-4 py-2 text-base dark:bg-zinc-800"
          }
          onChange={({ value }: any) => props.onSearch(value)}
        />
        <If when={props.selected !== null}>
          <Text testID="pos-customer-selected" class="text-base font-medium text-zinc-900 dark:text-zinc-100">
            {props.selected?.name}
          </Text>
          <Text testID="pos-customer-points" class="text-base text-zinc-600 dark:text-zinc-300">
            {props.selected?.walletBalance ?? 0} pts ({money(props.selected?.walletBalance ?? 0)})
          </Text>
          <View
            role="button"
            testID="pos-customer-clear"
            accessibilityLabel="Remove customer"
            onPress={() => props.onClear()}
            class="min-h-11 justify-center rounded-full bg-zinc-100 px-4 py-2 active:bg-zinc-200 dark:bg-zinc-800"
          >
            <Text class="text-base text-zinc-700 dark:text-zinc-200">Remove</Text>
          </View>
        </If>
      </View>
      <If when={props.selected === null && props.customers.length > 0}>
        <View class="flex-row flex-wrap gap-2">
          <Each of={props.customers} key={(c: any) => c.id}>
            {(c: any) => (
              <View
                role="button"
                testID={"pos-customer-" + c().id}
                accessibilityLabel={"Select " + c().name}
                onPress={() => props.onSelect(c())}
                class="min-h-11 justify-center gap-1 rounded-xl border border-zinc-200 px-4 py-2 active:bg-zinc-100 dark:border-zinc-800"
              >
                <Text class="text-base text-zinc-900 dark:text-zinc-100">{c().name}</Text>
                <Text class="text-sm text-zinc-500">{c().walletBalance ?? 0} pts</Text>
              </View>
            )}
          </Each>
        </View>
      </If>
    </View>
  );
}
