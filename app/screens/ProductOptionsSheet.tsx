import { Scroll, signal, Text, View } from "nsgo";
import { money, refreshMoneyFormat } from "../ui/money";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { ListRow } from "../ui/ListRow";
import { Sheet } from "../ui/Sheet";

export type Selection = {
  variant: any | null;
  addons: { id: string; name: string; price: number; quantity: number }[];
  quantity: number;
  note: string;
};

type Props = {
  product: any;
  options: any;
  decimals: number;
  withQtyNote?: boolean;
  onAdd: (selection: Selection) => void;
  onClose: () => void;
};

// A chosen add-on row: the accent tint and border mark it, the same radius as an unchosen row.
const chosenRow = "min-h-12 flex-row items-center justify-between border px-4 py-1 " + look.accent.soft + " " + look.accent.border + " " + look.radius.control;
const plainRow = "min-h-12 flex-row items-center justify-between px-4 py-1 " + look.row + " " + look.radius.control;

// One simple sheet for a product with variants or add-on groups, in FloCafe's
// order: variants first, then groups with their min/max/required rules, live
// price and Add (frontend/src/components/pos/AddonModal.tsx).
export function ProductOptionsSheet(props: Props) {
  refreshMoneyFormat();
  const variants: any[] = props.options?.variants || [];
  const groups: any[] = props.options?.addonGroups || [];
  const variantID = signal<string>(variants.length > 0 ? variants[0].id : "");
  const selected = signal<Record<string, number>>({});
  const quantity = signal(1);
  const note = signal("");

  const selectedVariant = () => variants.find((v: any) => v.id === variantID()) || null;
  const basePrice = () => Number(selectedVariant()?.price ?? props.product?.price ?? 0);
  const addonQty = (id: string) => selected()[id] || 0;
  const groupTotal = (g: any) => (g.addons || []).reduce((sum: number, a: any) => sum + addonQty(a.id), 0);
  const requiredMin = (g: any) => {
    const min = Number(g.minSelection || 0);
    return g.required ? Math.max(1, min || 1) : min;
  };
  const maxSelection = (g: any) => Number(g.maxSelection || 0);
  const allAddons = () => {
    const out: { id: string; name: string; price: number; quantity: number }[] = [];
    for (const g of groups) {
      for (const a of g.addons || []) {
        const qty = addonQty(a.id);
        if (qty > 0) out.push({ id: a.id, name: a.name, price: Number(a.price || 0), quantity: qty });
      }
    }
    return out;
  };
  const addonTotal = () => allAddons().reduce((sum, a) => sum + a.price * a.quantity, 0);
  const liveTotal = () => basePrice() + addonTotal();
  const groupsSatisfied = () =>
    groups.every((g: any) => {
      const count = groupTotal(g);
      const min = requiredMin(g);
      const max = maxSelection(g);
      if (count < min) return false;
      if (max > 0 && count > max) return false;
      return true;
    });
  const isValid = () =>
    groupsSatisfied() && (variants.length === 0 || Boolean(selectedVariant()));

  const toggleAddon = (g: any, a: any) => {
    const current = selected();
    if ((current[a.id] || 0) > 0) {
      const next = { ...current };
      delete next[a.id];
      selected.set(next);
      return;
    }
    const max = maxSelection(g) || 999;
    if (groupTotal(g) + 1 > max) return;
    if (a.maxQuantity != null && 1 > Number(a.maxQuantity)) return;
    selected.set({ ...current, [a.id]: 1 });
  };

  const changeAddonQty = (g: any, a: any, delta: number) => {
    const current = selected();
    const qty = current[a.id] || 0;
    const next = qty + delta;
    if (next <= 0) {
      const updated = { ...current };
      delete updated[a.id];
      selected.set(updated);
      return;
    }
    if (delta > 0) {
      const max = maxSelection(g) || 999;
      if (groupTotal(g) + delta > max) return;
      if (a.maxQuantity != null && next > Number(a.maxQuantity)) return;
    }
    selected.set({ ...current, [a.id]: next });
  };

  const submit = () => {
    if (!isValid()) return;
    props.onAdd({
      variant: selectedVariant(),
      addons: allAddons(),
      quantity: quantity(),
      note: props.withQtyNote ? note().trim() : "",
    });
  };

  return (
    <Sheet
      open={true}
      onClose={props.onClose}
      title={props.product?.name || ""}
      testID="options-sheet"
      closeTestID="options-close"
    >
      <Text testID="options-total" class={"text-lg font-medium " + look.text.primary}>
        {money(liveTotal(), props.decimals)}
      </Text>

      <Scroll class="max-h-128">
        <View class="gap-4">
          <If when={variants.length > 0}>
            <View class="gap-2">
              <Text class={"text-base font-medium " + look.text.primary}>Size</Text>
              <View class="flex-row flex-wrap gap-2">
                <Each of={variants} key={(v: any) => v.id}>
                  {(v: any) => (
                    <Chip
                      testID={"option-variant-" + v().id}
                      accessibilityLabel={v().name}
                      selected={variantID() === v().id}
                      onPress={() => variantID.set(v().id)}
                    >
                      <View class="flex-row items-center gap-2">
                        <Text class={"text-base " + (variantID() === v().id ? "font-medium " + look.text.onAccent : look.text.primary)}>
                          {v().name}
                        </Text>
                        <Text class={"text-sm " + (variantID() === v().id ? look.text.onAccent : look.text.secondary)}>
                          {money(Number(v().price), props.decimals)}
                        </Text>
                      </View>
                    </Chip>
                  )}
                </Each>
              </View>
            </View>
          </If>

          <If when={props.withQtyNote === true}>
            <View class="gap-2">
              <Text class={"text-base font-medium " + look.text.primary}>Quantity</Text>
              <View class="flex-row items-center gap-3">
                <Chip
                  testID="options-qty-minus"
                  accessibilityLabel="Decrease quantity"
                  onPress={() => quantity.set(Math.max(1, quantity() - 1))}
                >
                  <Text class={"text-2xl " + look.text.primary}>−</Text>
                </Chip>
                <Text testID="options-qty" class={"w-10 text-center text-xl font-semibold " + look.text.primary}>
                  {quantity()}
                </Text>
                <Chip
                  testID="options-qty-plus"
                  accessibilityLabel="Increase quantity"
                  onPress={() => quantity.set(quantity() + 1)}
                >
                  <Text class={"text-2xl " + look.text.primary}>+</Text>
                </Chip>
              </View>
            </View>
            <Field
              label="Note"
              testID="options-note"
              value={note()}
              placeholder="Note for the kitchen"
              onChange={({ value }: any) => note.set(value)}
            />
          </If>

          <Each of={groups} key={(g: any) => g.id}>
            {(g: any) => (
              <View class="gap-2">
                <View class="flex-row items-center justify-between">
                  <View class="flex-row items-center gap-2">
                    <Text class={"text-base font-medium " + look.text.primary}>{g().name}</Text>
                    <If when={Boolean(g().required)}>
                      <Text testID={"option-required-" + g().id} class={"text-sm " + look.text.danger}>Required</Text>
                    </If>
                  </View>
                  <If when={maxSelection(g()) > 0}>
                    <Text testID={"option-rule-" + g().id} class={"text-sm " + look.text.secondary}>
                      {groupTotal(g()) >= maxSelection(g())
                        ? "Selection complete"
                        : groupTotal(g()) + " of " + maxSelection(g()) + " selected"}
                    </Text>
                  </If>
                </View>
                <If when={requiredMin(g()) > 0 && groupTotal(g()) < requiredMin(g())}>
                  <Text testID={"option-min-" + g().id} class={"text-sm " + look.text.danger}>
                    Select at least {requiredMin(g())}
                  </Text>
                </If>
                <Each of={g().addons || []} key={(a: any) => a.id}>
                  {(a: any) =>
                    g().allowMultipleQuantities ? (
                      <View class={addonQty(a().id) > 0 ? "gap-0 " + chosenRow : "gap-0 " + plainRow}>
                        <View class="flex-1">
                          <ListRow
                            testID={"option-addon-" + a().id}
                            accessibilityLabel={a().name}
                            selected={addonQty(a().id) > 0}
                            onPress={() => toggleAddon(g(), a())}
                          >
                            <View class="flex-1 flex-row items-center justify-between">
                              <Text class={"text-base " + look.text.primary}>{a().name}</Text>
                              <Text class={"text-sm " + (addonQty(a().id) > 0 ? look.text.primary : look.text.secondary)}>
                                {Number(a().price) === 0 ? "Free" : "+" + money(Number(a().price), props.decimals)}
                              </Text>
                            </View>
                          </ListRow>
                        </View>
                        <View class="flex-row items-center gap-1">
                          <Chip
                            testID={"option-addon-minus-" + a().id}
                            accessibilityLabel={"Decrease " + a().name}
                            onPress={() => changeAddonQty(g(), a(), -1)}
                          >
                            <Text class={"text-2xl " + look.text.primary}>−</Text>
                          </Chip>
                          <Text testID={"option-addon-qty-" + a().id} class={"w-6 text-center text-lg " + look.text.primary}>
                            {addonQty(a().id)}
                          </Text>
                          <Chip
                            testID={"option-addon-plus-" + a().id}
                            accessibilityLabel={"Increase " + a().name}
                            onPress={() => changeAddonQty(g(), a(), 1)}
                          >
                            <Text class={"text-2xl " + look.text.primary}>+</Text>
                          </Chip>
                        </View>
                      </View>
                    ) : (
                      <ListRow
                        testID={"option-addon-" + a().id}
                        accessibilityLabel={a().name}
                        selected={addonQty(a().id) > 0}
                        onPress={() => toggleAddon(g(), a())}
                      >
                        <View class="flex-1 flex-row items-center justify-between">
                          <Text class={"text-base " + look.text.primary}>{a().name}</Text>
                          <Text class={"text-sm " + (addonQty(a().id) > 0 ? look.text.primary : look.text.secondary)}>
                            {Number(a().price) === 0 ? "Free" : "+" + money(Number(a().price), props.decimals)}
                          </Text>
                        </View>
                      </ListRow>
                    )
                  }
                </Each>
              </View>
            )}
          </Each>
        </View>
      </Scroll>

      <Button
        variant={isValid() ? "primary" : "secondary"}
        testID="options-add"
        accessibilityLabel="Add"
        onPress={submit}
      >
        <Text class={"text-lg " + (isValid() ? "font-medium " + look.text.onAccent : look.text.muted)}>
          Add · {money(liveTotal() * (props.withQtyNote === true ? quantity() : 1), props.decimals)}
        </Text>
      </Button>
    </Sheet>
  );
}
