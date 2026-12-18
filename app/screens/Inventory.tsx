import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Select } from "nsgo/ui";
import {
  deleteSupply,
  exportSuppliesCSV,
  importSupplies,
  listMovements,
  listSupplies,
  recordMovement,
  saveSupply,
  suppliesTemplate,
} from "app/inventory";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const units = [
  { value: "each", label: "each" },
  { value: "g", label: "g" },
  { value: "kg", label: "kg" },
  { value: "ml", label: "ml" },
  { value: "l", label: "l" },
];

const moveTypes = [
  { value: "receive", label: "Receive" },
  { value: "count", label: "Count (set stock)" },
  { value: "adjustment", label: "Adjustment (+/-)" },
  { value: "waste", label: "Waste" },
];

const pill = look.chip.off + " min-h-0 px-2.5 py-0.5 text-xs " + look.text.secondary;
const field = look.input + " min-h-11 py-3";
const row = look.row + " min-h-16 gap-1 px-4 py-3 rounded-none";

function num(v: string): number {
  const n = Number(String(v).trim());
  return Number.isFinite(n) ? n : 0;
}

export function Inventory() {
  const supplies = signal<any[]>([]);
  const movements = signal<any[]>([]);
  const error = signal("");
  const status = signal("");
  const mode = signal<"list" | "supply" | "movement">("list");

  const sID = signal("");
  const sName = signal("");
  const sUnit = signal("each");
  const sOpening = signal("0");
  const sThreshold = signal("");
  const sCost = signal("");
  const sActive = signal(true);

  const mType = signal("receive");
  const mQty = signal("");
  const mUnit = signal("each");
  const mReason = signal("");

  const advanced = signal(false);
  const csvOut = signal("");
  const csvIn = signal("");
  const importToken = signal("");
  const importNote = signal("");

  const load = () => {
    try {
      error.set("");
      supplies.set(listSupplies(currentUserID(), { includeInactive: true, search: "", lowStockOnly: false }) || []);
      movements.set(listMovements(currentUserID(), { supplyID: "", type: "", search: "", beforeID: 0, perPage: 20 })?.movements || []);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  try {
    load();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const startNew = () => {
    error.set("");
    status.set("");
    sID.set("");
    sName.set("");
    sUnit.set("each");
    sOpening.set("0");
    sThreshold.set("");
    sCost.set("");
    sActive.set(true);
    mode.set("supply");
  };

  const startEdit = (s: any) => {
    error.set("");
    status.set("");
    sID.set(s.id);
    sName.set(s.name);
    sUnit.set(s.baseUnit);
    sOpening.set("0");
    sThreshold.set(s.lowStockThreshold === null || s.lowStockThreshold === undefined ? "" : String(s.lowStockThreshold));
    sCost.set(s.unitCost === null || s.unitCost === undefined ? "" : String(s.unitCost));
    sActive.set(Boolean(s.active));
    mode.set("supply");
  };

  const save = () => {
    try {
      error.set("");
      status.set("");
      saveSupply(currentUserID(), {
        id: sID(),
        name: sName(),
        baseUnit: sUnit(),
        openingStock: num(sOpening()),
        lowStockThreshold: sThreshold().trim() === "" ? null : num(sThreshold()),
        unitCost: sCost().trim() === "" ? null : num(sCost()),
        active: sActive(),
      });
      load();
      mode.set("list");
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const remove = () => {
    try {
      error.set("");
      status.set("");
      deleteSupply(currentUserID(), sID());
      load();
      mode.set("list");
      status.set("Archived");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const startMovement = () => {
    const s = supplies().find((x: any) => x.id === sID());
    error.set("");
    status.set("");
    mType.set("receive");
    mQty.set("");
    mUnit.set(s?.baseUnit || "each");
    mReason.set("");
    mode.set("movement");
  };

  const submitMovement = () => {
    try {
      error.set("");
      status.set("");
      recordMovement(currentUserID(), {
        supplyID: sID(),
        type: mType(),
        quantity: num(mQty()),
        unit: mUnit(),
        reason: mReason(),
      });
      load();
      mode.set("list");
      status.set("Movement recorded");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const doExport = () => {
    try {
      error.set("");
      csvOut.set(exportSuppliesCSV(currentUserID()));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const doImport = (dryRun: boolean) => {
    try {
      error.set("");
      status.set("");
      const res: any = importSupplies(currentUserID(), csvIn(), dryRun, importToken());
      if (dryRun) {
        importToken.set(res.reviewToken || "");
        importNote.set(
          "Creates " + String((res.toCreate || []).length) + ", skips " +
            String((res.skippedExisting || []).length) + ", errors " + String((res.errors || []).length),
        );
      } else {
        importToken.set("");
        importNote.set("Imported " + String(res.created || 0));
        csvIn.set("");
        load();
      }
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const stockText = (s: any) =>
    String(s.stockQuantity) + " " + s.baseUnit + (s.isLowStock ? " · low" : "");

  return (
    <View testID="inventory-screen" class="flex-1 gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="inventory-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="inventory-status" class={"text-sm " + look.text.secondary}>
          {status()}
        </Text>
      </If>

      <If when={mode() === "list"}>
        <View class="flex-row flex-wrap items-center justify-end gap-2">
          <View
            role="button"
            testID="inventory-advanced"
            accessibilityLabel={advanced() ? "Hide advanced" : "Advanced"}
            onPress={() => {
              advanced.set(!advanced());
              if (!advanced() && csvOut() === "") doExport();
            }}
            class={look.button.secondary}
          >
            <Text class={"text-base font-medium " + look.text.primary}>{advanced() ? "Hide advanced" : "Advanced"}</Text>
          </View>
          <View role="button" testID="inventory-add" accessibilityLabel="Add supply" onPress={startNew} class={look.button.primary}>
            <Text class={"text-base font-medium " + look.text.onAccent}>Add supply</Text>
          </View>
        </View>

        <If when={advanced()}>
          <View class={"max-w-2xl gap-3 p-4 " + look.card}>
            <Text class={"text-base font-semibold " + look.text.primary}>Supplies CSV</Text>
            <View role="button" testID="inventory-export" accessibilityLabel="Export supplies CSV" onPress={doExport} class={look.button.secondary}>
              <Text class={"text-base font-medium " + look.text.primary}>Export supplies CSV</Text>
            </View>
            <Input
              multiline={true}
              class={field + " min-h-28"}
              testID="inventory-csv-out"
              value={csvOut()}
              onChange={({ value }: any) => csvOut.set(value)}
            />
            <Text class={"text-sm " + look.text.secondary}>
              Import (columns: name, base_unit, opening_stock, low_stock_threshold, is_active)
            </Text>
            <Input
              multiline={true}
              class={field + " min-h-28"}
              testID="inventory-csv-in"
              value={csvIn()}
              onChange={({ value }: any) => csvIn.set(value)}
            />
            <View class="flex-row flex-wrap items-center gap-2">
              <View
                role="button"
                testID="inventory-template"
                accessibilityLabel="Use template"
                onPress={() => csvIn.set(suppliesTemplate(currentUserID()))}
                class={look.button.secondary}
              >
                <Text class={"text-base font-medium " + look.text.primary}>Use template</Text>
              </View>
              <View
                role="button"
                testID="inventory-import-preview"
                accessibilityLabel="Preview import"
                onPress={() => doImport(true)}
                class={look.button.secondary}
              >
                <Text class={"text-base font-medium " + look.text.primary}>Preview import</Text>
              </View>
              <View
                role="button"
                testID="inventory-import-apply"
                accessibilityLabel="Import"
                onPress={() => doImport(false)}
                class={look.button.primary}
              >
                <Text class={"text-base font-medium " + look.text.onAccent}>Import</Text>
              </View>
            </View>
            <If when={importNote() !== ""}>
              <Text testID="inventory-import-note" class={"text-sm " + look.text.secondary}>{importNote()}</Text>
            </If>
          </View>
        </If>

        <Scroll class="flex-1">
          <View class="max-w-4xl gap-4 pb-6">
            <If when={supplies().length === 0}>
              <Text testID="inventory-empty" class={"text-base " + look.text.secondary}>
                No supplies yet. Add one to track stock.
              </Text>
            </If>
            <If when={supplies().length > 0}>
            <View class={"overflow-hidden " + look.card}>
              <Each of={supplies()} key={(s: any) => s.id}>
                {(s: any, i: any) => (
                  <View>
                    <If when={i() > 0}>
                      <View class={"mx-4 " + look.separator} />
                    </If>
                    <View
                      role="button"
                      testID={"supply-row-" + s().id}
                      accessibilityLabel={"Edit " + s().name}
                      onPress={() => startEdit(s())}
                      class={row + " flex-row items-center justify-between gap-3"}
                    >
                      <View class="flex-1 gap-1">
                        <Text class={"text-base font-medium " + look.text.primary}>{s().name}</Text>
                        <Text class={"text-sm tabular-nums " + look.text.secondary}>{stockText(s())}</Text>
                      </View>
                      <If when={!s().active}>
                        <Text class={pill}>Hidden</Text>
                      </If>
                    </View>
                  </View>
                )}
              </Each>
            </View>
            </If>
            <Text class={"text-base font-semibold " + look.text.primary}>Recent movements</Text>
            <If when={movements().length === 0}>
              <Text testID="inventory-no-movements" class={"text-base " + look.text.secondary}>
                No stock movements yet.
              </Text>
            </If>
            <If when={movements().length > 0}>
            <View class={"overflow-hidden " + look.card}>
              <Each of={movements()} key={(m: any) => String(m.id)}>
                {(m: any, i: any) => (
                  <View>
                    <If when={i() > 0}>
                      <View class={"mx-4 " + look.separator} />
                    </If>
                    <View testID={"movement-row-" + String(m().id)} class="flex-row items-center justify-between gap-3 px-4 py-3">
                      <View class="flex-1 gap-1">
                        <Text class={"text-base " + look.text.primary}>
                          {m().supplyName} · {m().movementType}
                        </Text>
                        <Text class={"text-sm " + look.text.secondary}>
                          {m().reason ? m().reason + " · " : ""}
                          {String(m().createdAt).slice(0, 16)}
                        </Text>
                      </View>
                      <Text class={"text-sm tabular-nums " + look.text.secondary}>
                        {String(m().quantityDelta)} → {String(m().stockAfter)} {m().unit}
                      </Text>
                    </View>
                  </View>
                )}
              </Each>
            </View>
            </If>
          </View>
        </Scroll>
      </If>

      <If when={mode() === "supply"}>
        <View class={"max-w-2xl flex-1 gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {sID() === "" ? "New supply" : "Edit supply"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Name</Text>
                <Input class={field} testID="inventory-name" value={sName()} onChange={({ value }: any) => sName.set(value)} />
              </View>
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Unit</Text>
                <Select style={{ height: 44, fontSize: 16 } as any} testID="inventory-unit" options={units} value={sUnit()} onChange={({ value }: any) => sUnit.set(value)} />
              </View>
              <If when={sID() === ""}>
                <View class="gap-1">
                  <Text class={"text-sm font-medium " + look.text.secondary}>Opening stock</Text>
                  <Input class={field} testID="inventory-opening" value={sOpening()} onChange={({ value }: any) => sOpening.set(value)} />
                </View>
              </If>
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Low stock threshold</Text>
                <Input class={field} testID="inventory-threshold" value={sThreshold()} onChange={({ value }: any) => sThreshold.set(value)} />
              </View>
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Unit cost (per base unit)</Text>
                <Input class={field} testID="inventory-cost" value={sCost()} onChange={({ value }: any) => sCost.set(value)} />
              </View>
              <View
                role="button"
                testID="inventory-active"
                accessibilityLabel="Toggle supply visibility"
                onPress={() => sActive.set(!sActive())}
                class={(sActive() ? look.chip.on : look.chip.off) + " self-start"}
              >
                <Text class={"text-base font-medium " + (sActive() ? look.text.onAccent : look.text.primary)}>
                  {sActive() ? "Active" : "Archived (hidden)"}
                </Text>
              </View>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2">
            <If when={sID() !== ""}>
              <View role="button" testID="inventory-movement" accessibilityLabel="Stock movement" onPress={startMovement} class={look.button.secondary}>
                <Text class={"text-base font-medium " + look.text.primary}>Stock movement</Text>
              </View>
              <View role="button" testID="inventory-delete" accessibilityLabel="Archive" onPress={remove} class={look.button.secondary}>
                <Text class={"text-base font-medium " + look.text.primary}>Archive</Text>
              </View>
            </If>
            <View role="button" testID="inventory-cancel" accessibilityLabel="Cancel" onPress={() => mode.set("list")} class={look.button.secondary}>
              <Text class={"text-base font-medium " + look.text.primary}>Cancel</Text>
            </View>
            <View role="button" testID="inventory-save" accessibilityLabel="Save supply" onPress={save} class={look.button.primary}>
              <Text class={"text-base font-medium " + look.text.onAccent}>Save supply</Text>
            </View>
          </View>
        </View>
      </If>

      <If when={mode() === "movement"}>
        <View class={"max-w-2xl flex-1 gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>Stock movement</Text>
          <View class="gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>Type</Text>
            <Select style={{ height: 44, fontSize: 16 } as any} testID="inventory-move-type" options={moveTypes} value={mType()} onChange={({ value }: any) => mType.set(value)} />
          </View>
          <View class="flex-row gap-3">
            <View class="flex-1 gap-1">
              <Text class={"text-sm font-medium " + look.text.secondary}>Quantity</Text>
              <Input class={field} testID="inventory-move-qty" value={mQty()} onChange={({ value }: any) => mQty.set(value)} />
            </View>
            <View class="flex-1 gap-1">
              <Text class={"text-sm font-medium " + look.text.secondary}>Unit</Text>
              <Select style={{ height: 44, fontSize: 16 } as any} testID="inventory-move-unit" options={units} value={mUnit()} onChange={({ value }: any) => mUnit.set(value)} />
            </View>
          </View>
          <View class="gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>Reason (required for adjustment and waste)</Text>
            <Input class={field} testID="inventory-move-reason" value={mReason()} onChange={({ value }: any) => mReason.set(value)} />
          </View>
          <View class="flex-row flex-wrap items-center gap-2">
            <View role="button" testID="inventory-move-cancel" accessibilityLabel="Cancel" onPress={() => mode.set("list")} class={look.button.secondary}>
              <Text class={"text-base font-medium " + look.text.primary}>Cancel</Text>
            </View>
            <View role="button" testID="inventory-move-save" accessibilityLabel="Record movement" onPress={submitMovement} class={look.button.primary}>
              <Text class={"text-base font-medium " + look.text.onAccent}>Record movement</Text>
            </View>
          </View>
        </View>
      </If>
    </View>
  );
}
