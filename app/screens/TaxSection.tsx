import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import { getTaxConfig, saveTaxConfig } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const actionLink =
  "min-h-11 justify-center rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800";
const chipOn =
  "min-h-11 justify-center rounded-full border border-zinc-900 bg-zinc-900 px-4 py-2 dark:border-zinc-100 dark:bg-zinc-100";
const chipOff =
  "min-h-11 justify-center rounded-full border border-zinc-200 px-4 py-2 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";
const chipOnText = "text-base text-zinc-50 dark:text-zinc-900";
const chipOffText = "text-base text-zinc-700 dark:text-zinc-200";
const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";
const selectStyle = { height: 44, fontSize: 16 } as any;

const componentTypes = [
  { value: "percent", label: "%" },
  { value: "fixed", label: "Fixed" },
];
const entityTypes = [
  { value: "product", label: "Product" },
  { value: "addon", label: "Add-on" },
];
const chargeTypes = [
  { key: "packaging", label: "Packaging charge" },
  { key: "delivery", label: "Delivery charge" },
  { key: "service_charge", label: "Service charge" },
];

function normalizeGroups(raw: any[]): any[] {
  return (raw || []).map((g: any, gi: number) => {
    const comps = Array.isArray(g.components) && g.components.length > 0
      ? g.components
      : [{ label: "", type: "percent", value: "0" }];
    return {
      ...g,
      id: g.id || "",
      _i: gi,
      components: comps.map((c: any, ci: number) => ({
        label: c.label || "",
        type: c.type === "fixed" ? "fixed" : "percent",
        value: c.value === undefined || c.value === null ? "0" : String(c.value),
        _i: ci,
      })),
    };
  });
}

export function TaxSection() {
  const loaded = signal(false);
  const mode = signal("off");
  const publisher = signal("");
  const packID = signal("");
  const packVersion = signal("");
  const inclusive = signal(false);
  const groups = signal<any[]>([]);
  const defaults = signal<any>({ product: "", packaging: "", delivery: "", serviceCharge: "" });
  const overrides = signal<any[]>([]);
  const products = signal<any[]>([]);
  const addons = signal<any[]>([]);
  const rounding = signal("");
  const advanced = signal(false);
  const confirmReplace = signal(false);
  const ovType = signal("product");
  const ovEntity = signal("");
  const ovCategory = signal("");
  const error = signal("");
  const status = signal("");

  const apply = (c: any) => {
    mode.set(c.mode || "off");
    publisher.set(c.publisher || "");
    packID.set(c.packId || "");
    packVersion.set(c.packVersion || "");
    inclusive.set(Boolean(c.inclusive));
    const nextGroups = normalizeGroups(c.groups || []);
    groups.set(nextGroups);
    const d = c.defaults || {};
    defaults.set({
      product: d.product || (nextGroups[0] ? nextGroups[0].id : ""),
      packaging: d.packaging || (nextGroups[0] ? nextGroups[0].id : ""),
      delivery: d.delivery || (nextGroups[0] ? nextGroups[0].id : ""),
      serviceCharge: d.serviceCharge || (nextGroups[0] ? nextGroups[0].id : ""),
    });
    overrides.set((c.overrides || []).map((o: any) => ({ ...o })));
    products.set(c.products || []);
    addons.set(c.addons || []);
    const tr = c.taxRounding || {};
    const pr = c.payableRounding || {};
    rounding.set(
      "Tax rounding: " + (tr.scope || "line") + ", " + (tr.method || "half_up") + ", " +
        String(tr.decimalPlaces ?? 2) + " decimals. Payable rounding: " + (pr.increment || "0.01") +
        ", " + (pr.method || "half_up") + ".",
    );
    ovCategory.set(nextGroups[0] ? nextGroups[0].id : "");
    confirmReplace.set(false);
    loaded.set(true);
  };

  const load = () => {
    apply(getTaxConfig(currentUserID()));
  };

  try {
    load();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const setGroups = (list: any[]) => groups.set(normalizeGroups(list));

  const changeGroup = (gi: number, patch: any) => {
    setGroups(groups().map((g: any) => (g._i === gi ? { ...g, ...patch } : g)));
  };
  const changeComponent = (gi: number, ci: number, patch: any) => {
    setGroups(
      groups().map((g: any) =>
        g._i !== gi
          ? g
          : {
              ...g,
              components: g.components.map((c: any) => (c._i === ci ? { ...c, ...patch } : c)),
            },
      ),
    );
  };
  const addComponent = (gi: number) => {
    setGroups(
      groups().map((g: any) =>
        g._i !== gi
          ? g
          : { ...g, components: [...g.components, { label: "", type: "percent", value: "0" }] },
      ),
    );
  };
  const removeComponent = (gi: number, ci: number) => {
    setGroups(
      groups().map((g: any) =>
        g._i !== gi || g.components.length <= 1
          ? g
          : { ...g, components: g.components.filter((c: any) => c._i !== ci) },
      ),
    );
  };
  const addGroup = () => {
    const id = "group_" + String(Date.now());
    setGroups([...groups(), { id, label: "", components: [{ label: "", type: "percent", value: "0" }] }]);
  };
  const removeGroup = (gi: number) => {
    if (groups().length <= 1) return;
    setGroups(groups().filter((g: any) => g._i !== gi));
  };
  const setDefault = (key: string, value: string) => {
    defaults.set({ ...defaults(), [key]: value });
  };

  const groupOptions = () =>
    groups().map((g: any, gi: number) => ({
      value: g.id || String(g._i),
      label: g.label || "Group " + String(gi + 1),
    }));

  const categoryLabel = (id: string) => {
    const found = groups().find((g: any) => g.id === id);
    return found ? found.label || id : id;
  };

  const chargeValue = (type: string) => {
    const found = overrides().find((o: any) => o.entityType === type && !o.entityId);
    return found ? found.categoryId : "";
  };
  const setCharge = (type: string, categoryId: string) => {
    const rest = overrides().filter((o: any) => !(o.entityType === type && !o.entityId));
    if (categoryId) rest.push({ entityType: type, entityId: "", categoryId });
    overrides.set(rest);
  };
  const targetOptions = () => {
    const list = ovType() === "product" ? products() : addons();
    return [{ value: "", label: "Choose " + ovType() }, ...list.map((t: any) => ({ value: t.id, label: t.name }))];
  };
  const categoryOptions = () => [{ value: "", label: "Choose category" }, ...groupOptions()];
  const addOverride = () => {
    error.set("");
    status.set("");
    const needsEntity = ovType() === "product" || ovType() === "addon";
    if (!ovCategory() || (needsEntity && !ovEntity())) {
      error.set("Choose a target and a category for the override.");
      return;
    }
    const entityId = needsEntity ? ovEntity() : "";
    const rest = overrides().filter(
      (o: any) => !(o.entityType === ovType() && String(o.entityId || "") === entityId),
    );
    const list = ovType() === "product" ? products() : addons();
    const target = list.find((t: any) => t.id === entityId);
    rest.push({
      entityType: ovType(),
      entityId,
      entityName: needsEntity && target ? target.name : ovType(),
      categoryId: ovCategory(),
    });
    overrides.set(rest);
    ovEntity.set("");
  };
  const removeOverride = (o: any) => {
    overrides.set(
      overrides().filter(
        (x: any) => !(x.entityType === o.entityType && String(x.entityId || "") === String(o.entityId || "")),
      ),
    );
  };

  const save = (replaceOfficial = false) => {
    try {
      error.set("");
      status.set("");
      const payload = {
        mode: mode(),
        inclusive: inclusive(),
        groups: groups().map((g: any) => ({
          id: g.id,
          label: g.label,
          components: g.components.map((c: any) => ({
            label: c.label,
            type: c.type,
            value: c.value,
          })),
        })),
        defaults: defaults(),
        overrides: overrides().map((o: any) => ({
          entityType: o.entityType,
          entityId: o.entityId || "",
          categoryId: o.categoryId,
        })),
        overrideOfficial: replaceOfficial || confirmReplace(),
      };
      const saved = saveTaxConfig(currentUserID(), payload as any);
      apply(saved);
      status.set("Saved");
    } catch (e: any) {
      const text = errorText(e);
      if (text.indexOf("Confirm replacing") >= 0) confirmReplace.set(true);
      error.set(text);
    }
  };

  return (
    <View testID="tax-section" class="gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800">
      <View class="flex-row items-center justify-between gap-2">
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Tax</Text>
        <View class="flex-row items-center gap-3">
          <If when={status() !== ""}>
            <Text testID="tax-status" class="text-base text-zinc-500">{status()}</Text>
          </If>
          <Button
            testID="tax-save"
            text="Save tax"
            variant="primary"
            style={{ height: 44 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={() => save(false)}
          />
        </View>
      </View>
      <Text class="text-base text-zinc-500">
        Rates, groups, overrides and inclusive pricing for this store.
      </Text>

      <If when={error() !== ""}>
        <ErrorBanner testID="tax-error" text={error()} />
      </If>
      <If when={confirmReplace()}>
        <View class="flex-row items-center justify-between gap-3 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 dark:border-amber-800 dark:bg-amber-950">
          <Text class="flex-1 text-base text-amber-800 dark:text-amber-200">
            An official tax pack is active. Replace it with this manual configuration?
          </Text>
          <View class="flex-row gap-2">
            <Button
              testID="tax-replace-cancel"
              text="Cancel"
              variant="secondary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => confirmReplace.set(false)}
            />
            <Button
              testID="tax-replace-confirm"
              text="Replace"
              variant="primary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => save(true)}
            />
          </View>
        </View>
      </If>

      <View class="flex-row flex-wrap gap-2">
        <View
          role="button"
          testID="tax-mode-off"
          accessibilityLabel="Tax off"
          onPress={() => mode.set("off")}
          class={mode() === "off" ? chipOn : chipOff}
        >
          <Text class={mode() === "off" ? chipOnText : chipOffText}>Off</Text>
        </View>
        <View
          role="button"
          testID="tax-mode-official"
          accessibilityLabel="Official tax pack"
          onPress={() => mode.set("official")}
          class={mode() === "official" ? chipOn : chipOff}
        >
          <Text class={mode() === "official" ? chipOnText : chipOffText}>Official</Text>
        </View>
        <View
          role="button"
          testID="tax-mode-manual"
          accessibilityLabel="Manual tax groups"
          onPress={() => mode.set("manual")}
          class={mode() === "manual" ? chipOn : chipOff}
        >
          <Text class={mode() === "manual" ? chipOnText : chipOffText}>Manual</Text>
        </View>
      </View>
      <Text testID="tax-mode-hint" class="text-sm text-zinc-500">
        {mode() === "off"
          ? "Tax is off. Prices have no tax."
          : mode() === "official"
            ? "Use the official country tax pack installed in this database."
            : "Set your own tax groups and rates."}
      </Text>

      <If when={mode() === "manual"}>
        <View class="gap-3">
          <Each of={groups()} key={(g: any) => (g.id || "g") + "-" + String(g._i)}>
            {(g: any) => (
              <View testID={"tax-group-" + g()._i} class="gap-2 rounded-xl border border-zinc-200 p-3 dark:border-zinc-800">
                <View class="flex-row items-center gap-2">
                  <View class="flex-1">
                    <Input
                      class={field}
                      testID={"tax-group-label-" + g()._i}
                      value={g().label}
                      placeholder="Group name"
                      onChange={({ value }: any) => changeGroup(g()._i, { label: value })}
                    />
                  </View>
                  <If when={groups().length > 1}>
                    <View
                      role="button"
                      testID={"tax-group-remove-" + g()._i}
                      accessibilityLabel="Remove tax group"
                      onPress={() => removeGroup(g()._i)}
                      class={actionLink}
                    >
                      <Text class="text-base text-red-600">Remove</Text>
                    </View>
                  </If>
                </View>
                <Each of={g().components} key={(c: any) => "c-" + String(c._i)}>
                  {(c: any) => (
                    <View class="flex-row items-center gap-2">
                      <View class="flex-1">
                        <Input
                          class={field}
                          testID={"tax-comp-label-" + g()._i + "-" + c()._i}
                          value={c().label}
                          placeholder="Rate name"
                          onChange={({ value }: any) => changeComponent(g()._i, c()._i, { label: value })}
                        />
                      </View>
                      <View class="w-28">
                        <Select
                          style={{ height: 44, fontSize: 16, width: 112 } as any}
                          testID={"tax-comp-type-" + g()._i + "-" + c()._i}
                          options={componentTypes}
                          value={c().type}
                          onChange={({ value }: any) => changeComponent(g()._i, c()._i, { type: value })}
                        />
                      </View>
                      <View class="w-24">
                        <Input
                          class={field}
                          testID={"tax-comp-value-" + g()._i + "-" + c()._i}
                          value={c().value}
                          keyboardType="decimal-pad"
                          onChange={({ value }: any) => changeComponent(g()._i, c()._i, { value })}
                        />
                      </View>
                      <If when={g().components.length > 1}>
                        <View
                          role="button"
                          testID={"tax-comp-remove-" + g()._i + "-" + c()._i}
                          accessibilityLabel="Remove rate"
                          onPress={() => removeComponent(g()._i, c()._i)}
                          class={actionLink}
                        >
                          <Text class="text-base text-red-600">×</Text>
                        </View>
                      </If>
                    </View>
                  )}
                </Each>
                <View
                  role="button"
                  testID={"tax-add-component-" + g()._i}
                  accessibilityLabel={"Add rate to " + (g().label || "group")}
                  onPress={() => addComponent(g()._i)}
                  class="min-h-11 justify-center self-start rounded-lg px-2 py-2 active:opacity-60"
                >
                  <Text class="text-base font-medium text-zinc-600 dark:text-zinc-300">Add rate</Text>
                </View>
              </View>
            )}
          </Each>
          <View
            role="button"
            testID="tax-add-group"
            accessibilityLabel="Add tax group"
            onPress={addGroup}
            class="min-h-11 justify-center self-start rounded-lg px-2 py-2 active:opacity-60"
          >
            <Text class="text-base font-medium text-zinc-600 dark:text-zinc-300">Add group</Text>
          </View>

          <View
            role="button"
            testID="tax-inclusive-toggle"
            accessibilityLabel="Prices include tax"
            onPress={() => inclusive.set(!inclusive())}
            class="min-h-12 flex-row items-center justify-between gap-3 rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
          >
            <View class="flex-1 gap-1">
              <Text class="text-base text-zinc-900 dark:text-zinc-100">Prices include tax</Text>
              <Text class="text-sm text-zinc-500">On: menu prices are tax inclusive. Off: tax is added at checkout.</Text>
            </View>
            <Text testID="tax-inclusive-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
              {inclusive() ? "On" : "Off"}
            </Text>
          </View>

          <View class="gap-2 border-t border-zinc-200 pt-3 dark:border-zinc-800">
            <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Default group</Text>
            {[
              { key: "product", label: "New products" },
              { key: "packaging", label: "Packaging charges" },
              { key: "delivery", label: "Delivery charges" },
              { key: "serviceCharge", label: "Service charges" },
            ].map((d: any) => (
              <View class="flex-row items-center gap-2">
                <Text class="flex-1 text-base text-zinc-500">{d.label}</Text>
                <View class="w-48">
                  <Select
                    style={{ height: 44, fontSize: 16, width: 192 } as any}
                    testID={"tax-default-" + d.key}
                    options={groupOptions()}
                    value={defaults()[d.key]}
                    onChange={({ value }: any) => setDefault(d.key, value)}
                  />
                </View>
              </View>
            ))}
          </View>
        </View>
      </If>

      <If when={mode() === "official"}>
        <View class="gap-1 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-900">
          <Text testID="tax-pack-info" class="text-base text-zinc-600 dark:text-zinc-300">
            {packID() ? "Active pack: " + packID() + " v" + packVersion() : "No active tax pack."}
          </Text>
          <Text testID="tax-rounding-info" class="text-sm text-zinc-500">{rounding()}</Text>
        </View>
      </If>

      <View
        role="button"
        testID="tax-advanced"
        accessibilityLabel="Advanced tax options"
        onPress={() => advanced.set(!advanced())}
        class="min-h-11 justify-center self-start rounded-lg px-2 py-3 active:opacity-60"
      >
        <Text class="text-base font-medium text-zinc-600 dark:text-zinc-300">
          {advanced() ? "Hide advanced" : "Advanced"}
        </Text>
      </View>

      <If when={advanced()}>
        <View class="gap-3 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-900">
          <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Charge categories</Text>
          <Each of={chargeTypes} key={(t: any) => t.key}>
            {(t: any) => (
              <View class="flex-row items-center gap-2">
                <Text class="flex-1 text-base text-zinc-500">{t().label}</Text>
                <View class="w-48">
                  <Select
                    style={{ height: 44, fontSize: 16, width: 192 } as any}
                    testID={"tax-charge-" + t().key}
                    options={[{ value: "", label: "Not set" }, ...groupOptions()]}
                    value={chargeValue(t().key)}
                    onChange={({ value }: any) => setCharge(t().key, value)}
                  />
                </View>
              </View>
            )}
          </Each>

          <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Overrides</Text>
          <Text class="text-sm text-zinc-500">
            Use another tax group for one product, add-on or charge.
          </Text>
          <View class="flex-row flex-wrap items-center gap-2">
            <View class="w-32">
              <Select
                style={{ height: 44, fontSize: 16, width: 128 } as any}
                testID="tax-ov-type"
                options={entityTypes}
                value={ovType()}
                onChange={({ value }: any) => {
                  ovType.set(value);
                  ovEntity.set("");
                }}
              />
            </View>
            <View class="w-44">
              <Select
                style={{ height: 44, fontSize: 16, width: 176 } as any}
                testID="tax-ov-target"
                options={targetOptions()}
                value={ovEntity()}
                onChange={({ value }: any) => ovEntity.set(value)}
              />
            </View>
            <View class="w-44">
              <Select
                style={{ height: 44, fontSize: 16, width: 176 } as any}
                testID="tax-ov-category"
                options={categoryOptions()}
                value={ovCategory()}
                onChange={({ value }: any) => ovCategory.set(value)}
              />
            </View>
            <Button
              testID="tax-ov-add"
              text="Add"
              variant="secondary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={addOverride}
            />
          </View>
          <If when={overrides().length === 0}>
            <Text testID="tax-overrides-empty" class="text-base text-zinc-500">No overrides yet.</Text>
          </If>
          <Each of={overrides()} key={(o: any) => o.entityType + "|" + String(o.entityId || "")}>
            {(o: any) => (
              <View class="flex-row items-center justify-between gap-2 rounded-lg border border-zinc-200 px-3 py-2 dark:border-zinc-800">
                <View class="flex-1">
                  <Text class="text-base text-zinc-900 dark:text-zinc-100">
                    {(o().entityName || o().entityType) + " → " + categoryLabel(o().categoryId)}
                  </Text>
                  <Text class="text-xs text-zinc-500">{o().entityType}</Text>
                </View>
                <View
                  role="button"
                  testID={"tax-ov-remove-" + o().entityType + "-" + String(o().entityId || "all")}
                  accessibilityLabel="Remove override"
                  onPress={() => removeOverride(o())}
                  class={actionLink}
                >
                  <Text class="text-base text-red-600">Remove</Text>
                </View>
              </View>
            )}
          </Each>
          <Text testID="tax-rounding-info" class="text-sm text-zinc-500">{rounding()}</Text>
          <If when={publisher() !== ""}>
            <Text class="text-sm text-zinc-500">
              {"Pack: " + packID() + " v" + packVersion() + " (" + publisher() + ")"}
            </Text>
          </If>
        </View>
      </If>
    </View>
  );
}
