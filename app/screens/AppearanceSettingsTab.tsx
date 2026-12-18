import { signal, Text, View } from "nsgo";
import { Select } from "nsgo/ui";
import { getAppearance, saveAppearance } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { applyTheme } from "../ui/theme";

const themes = [
  { value: "light", label: "Light" },
  { value: "dark", label: "Dark" },
  { value: "system", label: "System" },
];
const layouts = [
  { value: "split", label: "Split view", hint: "Order list on the left, details on the right." },
  { value: "cards", label: "Cards", hint: "Each order as a card in a grid." },
];
const categorySorts = [
  { value: "saved", label: "Saved order" },
  { value: "name", label: "Name" },
];
const itemSorts = [
  { value: "saved", label: "Saved order" },
  { value: "name", label: "Name" },
  { value: "price_asc", label: "Price, low to high" },
  { value: "price_desc", label: "Price, high to low" },
];

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const chipOn = "flex-1 min-h-12 justify-center rounded-lg border-2 border-zinc-900 bg-zinc-50 px-4 py-3 dark:border-zinc-100 dark:bg-zinc-900";
const chipOff = "flex-1 min-h-12 justify-center rounded-lg border-2 border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";

export function AppearanceSettingsTab() {
  const themeMode = signal("system");
  const ordersLayout = signal("split");
  const posCategorySort = signal("saved");
  const posItemSort = signal("saved");
  const status = signal("");
  const error = signal("");

  const apply = (a: any) => {
    themeMode.set(a.themeMode || "system");
    applyTheme(a.themeMode || "system");
    ordersLayout.set(a.ordersLayout || "split");
    posCategorySort.set(a.posCategorySort || "saved");
    posItemSort.set(a.posItemSort || "saved");
  };

  try {
    apply(getAppearance(currentUserID()));
  } catch (e: any) {
    error.set(errorText(e));
  }

  const save = (next: any) => {
    try {
      error.set("");
      status.set("");
      apply(saveAppearance(currentUserID(), next));
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const current = () => ({
    themeMode: themeMode(),
    ordersLayout: ordersLayout(),
    posCategorySort: posCategorySort(),
    posItemSort: posItemSort(),
  });

  return (
    <View testID="appearance-section" class="gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="appearance-error" text={error()} />
      </If>
      <View class={card}>
        <View class="flex-row items-center justify-between">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Theme</Text>
          <If when={status() !== ""}>
            <Text testID="appearance-status" class="text-base text-zinc-500">{status()}</Text>
          </If>
        </View>
        <View class="flex-row gap-3">
          <Each of={themes} key={(t: any) => t.value}>
            {(t: any) => (
              <View
                role="button"
                testID={"appearance-theme-" + t().value}
                accessibilityLabel={"Theme " + t().label}
                onPress={() => themeMode() !== t().value && save({ ...current(), themeMode: t().value })}
                class={themeMode() === t().value ? chipOn : chipOff}
              >
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">{t().label}</Text>
              </View>
            )}
          </Each>
        </View>
      </View>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Orders screen</Text>
        <View class="gap-3">
          <Each of={layouts} key={(l: any) => l.value}>
            {(l: any) => (
              <View
                role="button"
                testID={"appearance-layout-" + l().value}
                accessibilityLabel={"Orders layout " + l().label}
                onPress={() => ordersLayout() !== l().value && save({ ...current(), ordersLayout: l().value })}
                class={ordersLayout() === l().value ? chipOn : chipOff}
              >
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">{l().label}</Text>
                <Text class="text-sm text-zinc-500">{l().hint}</Text>
              </View>
            )}
          </Each>
        </View>
      </View>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">POS sorting</Text>
        <View class="flex-row gap-3">
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-500">Categories</Text>
            <Select
              style={{ height: 48, fontSize: 16 } as any}
              testID="appearance-category-sort"
              options={categorySorts}
              value={posCategorySort()}
              onChange={({ value }: any) => save({ ...current(), posCategorySort: value })}
            />
          </View>
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-500">Products</Text>
            <Select
              style={{ height: 48, fontSize: 16 } as any}
              testID="appearance-item-sort"
              options={itemSorts}
              value={posItemSort()}
              onChange={({ value }: any) => save({ ...current(), posItemSort: value })}
            />
          </View>
        </View>
      </View>
    </View>
  );
}
