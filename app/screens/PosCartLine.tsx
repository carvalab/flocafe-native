import { Text, View } from "nsgo";

// One row of the POS cart, as FloCafe lists an item: name and add-ons, then
// minus, quantity and plus (frontend/src/components/pos/CartPanel.tsx:1094-1120).
export function PosCartLine(props: {
  item: any;
  name: string;
  onChangeQty: (key: string, delta: number) => void;
}) {
  const item = () => props.item;
  return (
    <View class="flex-row items-center justify-between">
      <View class="flex-1">
        <Text class="text-base text-zinc-900 dark:text-zinc-100">
          {props.name}{item().variantName ? " (" + item().variantName + ")" : ""}
        </Text>
        <Each of={item().addons || []} key={(a: any) => a.id}>
          {(a: any) => (
            <Text class="text-sm text-zinc-500">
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
          class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
        >
          <Text class="text-2xl">−</Text>
        </View>
        <Text testID={"qty-" + item().key} class="w-8 text-center text-lg">{item().quantity}</Text>
        <View
          role="button"
          testID={"plus-" + item().key}
          accessibilityLabel="Increase quantity"
          onPress={() => props.onChangeQty(item().key, 1)}
          class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
        >
          <Text class="text-2xl">+</Text>
        </View>
      </View>
    </View>
  );
}
