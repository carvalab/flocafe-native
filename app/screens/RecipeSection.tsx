import { Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Select } from "nsgo/ui";
import { look } from "../ui/look";

const units = [
  { value: "each", label: "each" },
  { value: "g", label: "g" },
  { value: "kg", label: "kg" },
  { value: "ml", label: "ml" },
  { value: "l", label: "l" },
];
const field = look.input + " min-h-11 py-3";

type Props = {
  items: () => any[];
  supplies: () => any[];
  onChange: (items: any[]) => void;
  onSave: () => void;
  onDelete: () => void;
  hasRecipe: () => boolean;
};

// Recipe section of the product edit screen: one ingredient row per supply,
// in FloCafe's shape (main/services/recipes.ts). Stock is taken from supplies.
export function RecipeSection(props: Props) {
  const supplyOptions = (current: string) => {
    const options = props.supplies().map((s: any) => ({
      value: s.id,
      label: s.name + " (" + s.baseUnit + ")",
    }));
    if (current !== "" && !options.some((o: any) => o.value === current)) {
      options.push({ value: current, label: "Missing supply" });
    }
    return options.length > 0 ? options : [{ value: "", label: "No supplies yet" }];
  };
  // Rows are keyed by position so every testID is stable after a reload.
  const rekey = (rows: any[]) => rows.map((it: any, i: number) => ({ ...it, key: "r" + i }));
  const update = (key: string, patch: any) =>
    props.onChange(props.items().map((it: any) => (it.key === key ? { ...it, ...patch } : it)));
  const addRow = () => {
    const first = props.supplies()[0];
    props.onChange(
      rekey([
        ...props.items(),
        { supplyID: first ? first.id : "", quantity: "", unit: first ? first.baseUnit : "g" },
      ]),
    );
  };
  const removeRow = (key: string) => props.onChange(rekey(props.items().filter((it: any) => it.key !== key)));

  return (
    <View testID="recipe-section" class={"gap-3 p-4 " + look.card}>
      <View class="flex-row items-center justify-between gap-2">
        <Text class={"text-base font-semibold " + look.text.primary}>Recipe</Text>
        <View role="button" testID="recipe-add" accessibilityLabel="Add ingredient" onPress={addRow} class={look.button.secondary}>
          <Text class={"text-base font-medium " + look.text.primary}>Add ingredient</Text>
        </View>
      </View>
      <If when={props.items().length === 0}>
        <Text testID="recipe-empty" class={"text-base " + look.text.secondary}>
          No ingredients. A sale takes no supply stock for this product.
        </Text>
      </If>
      <Each of={props.items()} key={(it: any) => it.key}>
        {(it: any) => (
          <View class={"gap-3 p-3 " + look.card}>
            <View class="gap-1">
              <Text class={"text-sm font-medium " + look.text.secondary}>Ingredient</Text>
              <Select
                style={{ height: 44, fontSize: 16 } as any}
                testID={"recipe-supply-" + it().key}
                options={supplyOptions(it().supplyID)}
                value={it().supplyID}
                onChange={({ value }: any) => update(it().key, { supplyID: value })}
              />
            </View>
            <View class="flex-row items-end gap-2">
              <View class="w-32 gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Quantity</Text>
                <Input
                  class={field}
                  testID={"recipe-quantity-" + it().key}
                  value={it().quantity}
                  keyboardType="decimal-pad"
                  onChange={({ value }: any) => update(it().key, { quantity: value })}
                />
              </View>
              <View class="w-32 gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Unit</Text>
                <Select
                  style={{ height: 44, fontSize: 16 } as any}
                  testID={"recipe-unit-" + it().key}
                  options={units}
                  value={it().unit}
                  onChange={({ value }: any) => update(it().key, { unit: value })}
                />
              </View>
            </View>
            <View
              role="button"
              testID={"recipe-remove-" + it().key}
              accessibilityLabel="Remove ingredient"
              onPress={() => removeRow(it().key)}
              class={look.row + " min-h-11 justify-center self-start px-3"}
            >
              <Text class={"text-base " + look.text.danger}>Remove ingredient</Text>
            </View>
          </View>
        )}
      </Each>
      <View class="flex-row flex-wrap items-center gap-2 pt-1">
        <If when={props.hasRecipe()}>
          <View role="button" testID="recipe-delete" accessibilityLabel="Remove recipe" onPress={props.onDelete} class={look.button.secondary}>
            <Text class={"text-base font-medium " + look.text.primary}>Remove recipe</Text>
          </View>
        </If>
        <View role="button" testID="recipe-save" accessibilityLabel="Save recipe" onPress={props.onSave} class={look.button.primary}>
          <Text class={"text-base font-medium " + look.text.onAccent}>Save recipe</Text>
        </View>
      </View>
    </View>
  );
}
