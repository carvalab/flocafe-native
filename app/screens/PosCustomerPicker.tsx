import { Text, View } from "nsgo";
import { money } from "../ui/money";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";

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
        <View class={props.narrow ? "flex-1" : "w-64"}>
          <Field
            label="Customer"
            testID="pos-customer-search"
            value={props.query}
            placeholder="Find customer"
            onChange={({ value }: any) => props.onSearch(value)}
          />
        </View>
        <If when={props.selected !== null}>
          <Text testID="pos-customer-selected" class={"text-base font-medium " + look.text.primary}>
            {props.selected?.name}
          </Text>
          <Text testID="pos-customer-points" class={"text-base " + look.text.secondary}>
            {props.selected?.walletBalance ?? 0} pts ({money(props.selected?.walletBalance ?? 0)})
          </Text>
          <Button
            variant="secondary"
            testID="pos-customer-clear"
            accessibilityLabel="Remove customer"
            onPress={() => props.onClear()}
          >
            Remove
          </Button>
        </If>
      </View>
      <If when={props.selected === null && props.customers.length > 0}>
        <View class="flex-row flex-wrap gap-2">
          <Each of={props.customers} key={(c: any) => c.id}>
            {(c: any) => (
              <Chip
                testID={"pos-customer-" + c().id}
                accessibilityLabel={"Select " + c().name}
                onPress={() => props.onSelect(c())}
              >
                <View class="gap-0.5">
                  <Text class={"text-base " + look.text.primary}>{c().name}</Text>
                  <Text class={"text-sm " + look.text.secondary}>{c().walletBalance ?? 0} pts</Text>
                </View>
              </Chip>
            )}
          </Each>
        </View>
      </If>
    </View>
  );
}
