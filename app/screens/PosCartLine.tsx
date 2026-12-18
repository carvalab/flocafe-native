import { Text, View } from "nsgo";
import { look } from "../ui/look";

// One row of the POS cart, as FloCafe lists an item: name and add-ons, then
// minus, quantity and plus (frontend/src/components/pos/CartPanel.tsx:1094-1120).
export function PosCartLine(props: {
  item: any;
  name: string;
  onChangeQty: (key: string, delta: number) => void;
}) {
  const item = () => props.item;
  return (
    <View class={"flex-row items-center justify-between gap-2 px-2 py-2 " + look.row}>
      <View class="flex-1">
        <Text class={"text-base font-medium " + look.text.primary}>
          {props.name}{item().variantName ? " (" + item().variantName + ")" : ""}
        </Text>
        <Each of={item().addons || []} key={(a: any) => a.id}>
          {(a: any) => (
            <Text class={"text-sm " + look.text.secondary}>
              + {a().name}{a().quantity > 1 ? " x" + a().quantity : ""}
            </Text>
          )}
        </Each>
      </View>
      <View class="flex-row items-center gap-2">
        <View
          role="button"
          testID={"minus-" + item().key}
          accessibilityLabel="Decrease quantity"
          onPress={() => props.onChangeQty(item().key, -1)}
          class={"h-11 w-11 px-0 " + look.chip.off}
        >
          <Text class={"text-2xl " + look.text.primary}>−</Text>
        </View>
        <Text testID={"qty-" + item().key} class={"w-8 text-center text-lg " + look.text.primary}>{item().quantity}</Text>
        <View
          role="button"
          testID={"plus-" + item().key}
          accessibilityLabel="Increase quantity"
          onPress={() => props.onChangeQty(item().key, 1)}
          class={"h-11 w-11 px-0 " + look.chip.off}
        >
          <Text class={"text-2xl " + look.text.primary}>+</Text>
        </View>
      </View>
    </View>
  );
}
