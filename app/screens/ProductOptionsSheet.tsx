import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { money, refreshMoneyFormat } from "../ui/money";
import { DialogIn } from "../ui/motion";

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
    <View testID="options-sheet" class="flex-1 items-center justify-center">
      <DialogIn class="w-full max-w-lg gap-4 rounded-2xl border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-950">
        <View class="flex-row items-center justify-between">
          <View class="gap-1">
            <Text class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">{props.product?.name}</Text>
            <Text testID="options-total" class="text-lg font-medium text-zinc-700 dark:text-zinc-200">
              {money(liveTotal(), props.decimals)}
            </Text>
          </View>
          <View
            role="button"
            testID="options-close"
            accessibilityLabel="Close"
            onPress={props.onClose}
            class="h-11 w-11 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
          >
            <Text class="text-xl text-zinc-600 dark:text-zinc-300">×</Text>
          </View>
        </View>

        <Scroll class="max-h-128">
          <View class="gap-4">
            <If when={variants.length > 0}>
              <View class="gap-2">
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Size</Text>
                <View class="flex-row flex-wrap gap-2">
                  <Each of={variants} key={(v: any) => v.id}>
                    {(v: any) => (
                      <View
                        role="button"
                        testID={"option-variant-" + v().id}
                        accessibilityLabel={v().name}
                        accessibilityState={{ selected: variantID() === v().id }}
                        onPress={() => variantID.set(v().id)}
                        class={
                          variantID() === v().id
                            ? "min-h-11 flex-row items-center gap-2 rounded-full bg-zinc-900 px-4 py-2 dark:bg-zinc-100"
                            : "min-h-11 flex-row items-center gap-2 rounded-full bg-zinc-100 px-4 py-2 active:bg-zinc-200 dark:bg-zinc-800"
                        }
                      >
                        <Text class={variantID() === v().id ? "text-base font-medium text-white dark:text-zinc-900" : "text-base text-zinc-800 dark:text-zinc-100"}>
                          {v().name}
                        </Text>
                        <Text class={variantID() === v().id ? "text-sm text-zinc-200 dark:text-zinc-600" : "text-sm text-zinc-500"}>
                          {money(Number(v().price), props.decimals)}
                        </Text>
                      </View>
                    )}
                  </Each>
                </View>
              </View>
            </If>

            <If when={props.withQtyNote === true}>
              <View class="gap-2">
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Quantity</Text>
                <View class="flex-row items-center gap-3">
                  <View
                    role="button"
                    testID="options-qty-minus"
                    accessibilityLabel="Decrease quantity"
                    onPress={() => quantity.set(Math.max(1, quantity() - 1))}
                    class="h-12 w-12 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
                  >
                    <Text class="text-2xl text-zinc-900 dark:text-zinc-100">−</Text>
                  </View>
                  <Text testID="options-qty" class="w-10 text-center text-xl font-semibold text-zinc-900 dark:text-zinc-100">
                    {quantity()}
                  </Text>
                  <View
                    role="button"
                    testID="options-qty-plus"
                    accessibilityLabel="Increase quantity"
                    onPress={() => quantity.set(quantity() + 1)}
                    class="h-12 w-12 items-center justify-center rounded-full bg-zinc-100 active:bg-zinc-200 dark:bg-zinc-800"
                  >
                    <Text class="text-2xl text-zinc-900 dark:text-zinc-100">+</Text>
                  </View>
                </View>
              </View>
              <View class="gap-1">
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Note</Text>
                <Input
                  testID="options-note"
                  value={note()}
                  placeholder="Note for the kitchen"
                  class="min-h-11 rounded-lg border border-zinc-200 bg-white px-3 py-2 text-base text-zinc-900 dark:border-zinc-800 dark:bg-zinc-900 dark:text-zinc-100"
                  onChange={({ value }: any) => note.set(value)}
                />
              </View>
            </If>

            <Each of={groups} key={(g: any) => g.id}>
              {(g: any) => (
                <View class="gap-2">
                  <View class="flex-row items-center justify-between">
                    <View class="flex-row items-center gap-2">
                      <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">{g().name}</Text>
                      <If when={Boolean(g().required)}>
                        <Text testID={"option-required-" + g().id} class="text-sm text-red-600 dark:text-red-400">Required</Text>
                      </If>
                    </View>
                    <If when={maxSelection(g()) > 0}>
                      <Text testID={"option-rule-" + g().id} class="text-sm text-zinc-500">
                        {groupTotal(g()) >= maxSelection(g())
                          ? "Selection complete"
                          : groupTotal(g()) + " of " + maxSelection(g()) + " selected"}
                      </Text>
                    </If>
                  </View>
                  <If when={requiredMin(g()) > 0 && groupTotal(g()) < requiredMin(g())}>
                    <Text testID={"option-min-" + g().id} class="text-sm text-red-600 dark:text-red-400">
                      Select at least {requiredMin(g())}
                    </Text>
                  </If>
                  <Each of={g().addons || []} key={(a: any) => a.id}>
                    {(a: any) =>
                      g().allowMultipleQuantities ? (
                        <View
                          class={
                            addonQty(a().id) > 0
                              ? "min-h-12 flex-row items-center justify-between rounded-xl bg-zinc-900 pl-4 pr-1 dark:bg-zinc-100"
                              : "min-h-12 flex-row items-center justify-between rounded-xl bg-zinc-100 pl-4 pr-1 dark:bg-zinc-800"
                          }
                        >
                          <View
                            role="button"
                            testID={"option-addon-" + a().id}
                            accessibilityLabel={a().name}
                            accessibilityState={{ selected: addonQty(a().id) > 0 }}
                            onPress={() => toggleAddon(g(), a())}
                            class="min-h-12 flex-1 flex-row items-center justify-between py-3 pr-2"
                          >
                            <Text class={addonQty(a().id) > 0 ? "text-base font-medium text-white dark:text-zinc-900" : "text-base text-zinc-800 dark:text-zinc-100"}>
                              {a().name}
                            </Text>
                            <Text class={addonQty(a().id) > 0 ? "text-sm text-zinc-200 dark:text-zinc-600" : "text-sm text-zinc-500"}>
                              {Number(a().price) === 0 ? "Free" : "+" + money(Number(a().price), props.decimals)}
                            </Text>
                          </View>
                          <View class="flex-row items-center gap-1">
                            <View
                              role="button"
                              testID={"option-addon-minus-" + a().id}
                              accessibilityLabel={"Decrease " + a().name}
                              onPress={() => changeAddonQty(g(), a(), -1)}
                              class="h-11 w-11 items-center justify-center rounded-full bg-white active:bg-zinc-200 dark:bg-zinc-900"
                            >
                              <Text class="text-2xl">−</Text>
                            </View>
                            <Text
                              testID={"option-addon-qty-" + a().id}
                              class={addonQty(a().id) > 0 ? "w-6 text-center text-lg text-white dark:text-zinc-900" : "w-6 text-center text-lg"}
                            >
                              {addonQty(a().id)}
                            </Text>
                            <View
                              role="button"
                              testID={"option-addon-plus-" + a().id}
                              accessibilityLabel={"Increase " + a().name}
                              onPress={() => changeAddonQty(g(), a(), 1)}
                              class="h-11 w-11 items-center justify-center rounded-full bg-white active:bg-zinc-200 dark:bg-zinc-900"
                            >
                              <Text class="text-2xl">+</Text>
                            </View>
                          </View>
                        </View>
                      ) : (
                        <View
                          role="button"
                          testID={"option-addon-" + a().id}
                          accessibilityLabel={a().name}
                          accessibilityState={{ selected: addonQty(a().id) > 0 }}
                          onPress={() => toggleAddon(g(), a())}
                          class={
                            addonQty(a().id) > 0
                              ? "min-h-12 flex-row items-center justify-between rounded-xl bg-zinc-900 px-4 py-3 active:opacity-80 dark:bg-zinc-100"
                              : "min-h-12 flex-row items-center justify-between rounded-xl bg-zinc-100 px-4 py-3 active:bg-zinc-200 dark:bg-zinc-800"
                          }
                        >
                          <Text class={addonQty(a().id) > 0 ? "text-base font-medium text-white dark:text-zinc-900" : "text-base text-zinc-800 dark:text-zinc-100"}>
                            {a().name}
                          </Text>
                          <Text class={addonQty(a().id) > 0 ? "text-sm text-zinc-200 dark:text-zinc-600" : "text-sm text-zinc-500"}>
                            {Number(a().price) === 0 ? "Free" : "+" + money(Number(a().price), props.decimals)}
                          </Text>
                        </View>
                      )
                    }
                  </Each>
                </View>
              )}
            </Each>
          </View>
        </Scroll>

        <View
          role="button"
          testID="options-add"
          accessibilityLabel="Add"
          onPress={submit}
          class={
            isValid()
              ? "min-h-12 items-center justify-center rounded-xl bg-zinc-900 py-3 active:opacity-80 dark:bg-zinc-100"
              : "min-h-12 items-center justify-center rounded-xl bg-zinc-200 py-3 dark:bg-zinc-800"
          }
        >
          <Text class={isValid() ? "text-lg font-medium text-white dark:text-zinc-900" : "text-lg text-zinc-500"}>
            Add · {money(liveTotal() * (props.withQtyNote === true ? quantity() : 1), props.decimals)}
          </Text>
        </View>
      </DialogIn>
    </View>
  );
}
