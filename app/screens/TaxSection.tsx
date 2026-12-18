import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import { getTaxConfig, saveTaxConfig } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const actionLink = "min-h-11 justify-center px-3 py-3 " + look.row;
const chipOn = look.chip.on;
const chipOff = look.chip.off;
const chipOnText = "text-base font-medium " + look.text.onAccent;
const chipOffText = "text-base font-medium " + look.text.primary;
const optRow = "min-h-12 flex-row items-center justify-between gap-3 px-4 py-3 " + look.row + " " + look.card;
const linkRow = "min-h-11 justify-center self-start px-3 py-3 " + look.row;
const field = "py-3 " + look.input;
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
    <View testID="tax-section" class={"max-w-2xl gap-4 p-5 " + look.card}>
      <View class="flex-row items-center justify-between gap-2">
        <Text class={"text-xl font-semibold " + look.text.primary}>Tax</Text>
        <View class="flex-row items-center gap-3">
          <If when={status() !== ""}>
            <Text testID="tax-status" class={"text-base " + look.text.secondary}>{status()}</Text>
          </If>
          <View
            role="button"
            testID="tax-save"
            accessibilityLabel="Save tax"
            onPress={() => save(false)}
            class={"min-h-12 px-4 " + look.button.primary}
          >
            <Text class={"text-base font-medium " + look.text.onAccent}>Save tax</Text>
          </View>
        </View>
      </View>
      <Text class={"text-sm " + look.text.secondary}>
        Rates, groups, overrides and inclusive pricing for this store.
      </Text>

      <If when={error() !== ""}>
        <ErrorBanner testID="tax-error" text={error()} />
      </If>
      <If when={confirmReplace()}>
        <View class={"flex-row items-center justify-between gap-3 rounded-lg px-4 py-3 " + look.warning.box}>
          <Text class={"flex-1 text-base " + look.warning.text}>
            An official tax pack is active. Replace it with this manual configuration?
          </Text>
          <View class="flex-row gap-2">
            <View
              role="button"
              testID="tax-replace-cancel"
              accessibilityLabel="Cancel"
              onPress={() => confirmReplace.set(false)}
              class={"min-h-12 px-4 " + look.button.secondary}
            >
              <Text class={"text-base " + look.text.primary}>Cancel</Text>
            </View>
            <View
              role="button"
              testID="tax-replace-confirm"
              accessibilityLabel="Replace"
              onPress={() => save(true)}
              class={"min-h-12 px-4 " + look.button.primary}
            >
              <Text class={"text-base font-medium " + look.text.onAccent}>Replace</Text>
            </View>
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
      <Text testID="tax-mode-hint" class={"text-sm " + look.text.secondary}>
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
              <View testID={"tax-group-" + g()._i} class={"gap-3 p-4 " + look.card}>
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
                      <Text class={"text-base " + look.text.danger}>Remove</Text>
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
                          <Text class={"text-base " + look.text.danger}>×</Text>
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
                  class={linkRow}
                >
                  <Text class={"text-base font-medium " + look.accent.text}>Add rate</Text>
                </View>
              </View>
            )}
          </Each>
          <View
            role="button"
            testID="tax-add-group"
            accessibilityLabel="Add tax group"
            onPress={addGroup}
            class={linkRow}
          >
            <Text class={"text-base font-medium " + look.accent.text}>Add group</Text>
          </View>

          <View
            role="button"
            testID="tax-inclusive-toggle"
            accessibilityLabel="Prices include tax"
            onPress={() => inclusive.set(!inclusive())}
            class={optRow}
          >
            <View class="flex-1 gap-1">
              <Text class={"text-base " + look.text.primary}>Prices include tax</Text>
              <Text class={"text-sm " + look.text.secondary}>On: menu prices are tax inclusive. Off: tax is added at checkout.</Text>
            </View>
            <Text testID="tax-inclusive-state" class={"text-base font-medium " + (inclusive() ? look.accent.text : look.text.muted)}>
              {inclusive() ? "On" : "Off"}
            </Text>
          </View>

          <View class={look.separator} />
          <View class="gap-2">
            <Text class={"text-base font-medium " + look.text.primary}>Default group</Text>
            {[
              { key: "product", label: "New products" },
              { key: "packaging", label: "Packaging charges" },
              { key: "delivery", label: "Delivery charges" },
              { key: "serviceCharge", label: "Service charges" },
            ].map((d: any) => (
              <View class="flex-row items-center gap-2">
                <Text class={"flex-1 text-base " + look.text.secondary}>{d.label}</Text>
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
        <View class={"gap-1 p-3 " + look.well}>
          <Text testID="tax-pack-info" class={"text-base " + look.text.secondary}>
            {packID() ? "Active pack: " + packID() + " v" + packVersion() : "No active tax pack."}
          </Text>
          <Text testID="tax-rounding-info" class={"text-sm " + look.text.secondary}>{rounding()}</Text>
        </View>
      </If>

      <View
        role="button"
        testID="tax-advanced"
        accessibilityLabel="Advanced tax options"
        onPress={() => advanced.set(!advanced())}
        class={linkRow}
      >
        <Text class={"text-base font-medium " + look.accent.text}>
          {advanced() ? "Hide advanced" : "Advanced"}
        </Text>
      </View>

      <If when={advanced()}>
        <View class={"gap-3 p-3 " + look.well}>
          <Text class={"text-base font-medium " + look.text.primary}>Charge categories</Text>
          <Each of={chargeTypes} key={(t: any) => t.key}>
            {(t: any) => (
              <View class="flex-row items-center gap-2">
                <Text class={"flex-1 text-base " + look.text.secondary}>{t().label}</Text>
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

          <Text class={"text-base font-medium " + look.text.primary}>Overrides</Text>
          <Text class={"text-sm " + look.text.secondary}>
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
            <View
              role="button"
              testID="tax-ov-add"
              accessibilityLabel="Add"
              onPress={addOverride}
              class={"min-h-12 px-4 " + look.button.secondary}
            >
              <Text class={"text-base " + look.text.primary}>Add</Text>
            </View>
          </View>
          <If when={overrides().length === 0}>
            <Text testID="tax-overrides-empty" class={"text-base " + look.text.secondary}>No overrides yet.</Text>
          </If>
          <Each of={overrides()} key={(o: any) => o.entityType + "|" + String(o.entityId || "")}>
            {(o: any) => (
              <View class={"flex-row items-center justify-between gap-2 px-3 py-2 " + look.row + " " + look.card}>
                <View class="flex-1">
                  <Text class={"text-base " + look.text.primary}>
                    {(o().entityName || o().entityType) + " → " + categoryLabel(o().categoryId)}
                  </Text>
                  <Text class={"text-xs " + look.text.muted}>{o().entityType}</Text>
                </View>
                <View
                  role="button"
                  testID={"tax-ov-remove-" + o().entityType + "-" + String(o().entityId || "all")}
                  accessibilityLabel="Remove override"
                  onPress={() => removeOverride(o())}
                  class={actionLink}
                >
                  <Text class={"text-base " + look.text.danger}>Remove</Text>
                </View>
              </View>
            )}
          </Each>
          <Text testID="tax-rounding-info" class={"text-sm " + look.text.secondary}>{rounding()}</Text>
          <If when={publisher() !== ""}>
            <Text class={"text-sm " + look.text.secondary}>
              {"Pack: " + packID() + " v" + packVersion() + " (" + publisher() + ")"}
            </Text>
          </If>
        </View>
      </If>
    </View>
  );
}
