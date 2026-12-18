import { Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { money } from "../ui/money";
import { look } from "../ui/look";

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
          class={(props.narrow ? "flex-1 " : "w-64 ") + look.input}
          onChange={({ value }: any) => props.onSearch(value)}
        />
        <If when={props.selected !== null}>
          <Text testID="pos-customer-selected" class={"text-base font-medium " + look.text.primary}>
            {props.selected?.name}
          </Text>
          <Text testID="pos-customer-points" class={"text-base " + look.text.secondary}>
            {props.selected?.walletBalance ?? 0} pts ({money(props.selected?.walletBalance ?? 0)})
          </Text>
          <View
            role="button"
            testID="pos-customer-clear"
            accessibilityLabel="Remove customer"
            onPress={() => props.onClear()}
            class={"min-h-11 justify-center px-4 py-2 " + look.button.secondary}
          >
            <Text class={"text-base " + look.text.primary}>Remove</Text>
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
                class={look.chip.off + " items-start justify-center gap-0.5 rounded-lg"}
              >
                <Text class={"text-base " + look.text.primary}>{c().name}</Text>
                <Text class={"text-sm " + look.text.secondary}>{c().walletBalance ?? 0} pts</Text>
              </View>
            )}
          </Each>
        </View>
      </If>
    </View>
  );
}
