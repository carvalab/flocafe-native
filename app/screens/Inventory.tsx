import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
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

const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";
const chip = "rounded-full bg-zinc-100 px-3 py-1 text-sm text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300";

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
    <View testID="inventory-screen" class="flex-1 gap-3">
      <If when={error() !== ""}>
        <ErrorBanner testID="inventory-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="inventory-status" class="text-base text-zinc-500">
          {status()}
        </Text>
      </If>

      <If when={mode() === "list"}>
        <View class="flex-row flex-wrap items-center justify-end gap-2">
          <Button
            testID="inventory-advanced"
            text={advanced() ? "Hide advanced" : "Advanced"}
            variant="secondary"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={() => {
              advanced.set(!advanced());
              if (!advanced() && csvOut() === "") doExport();
            }}
          />
          <Button testID="inventory-add" text="Add supply" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={startNew} />
        </View>

        <If when={advanced()}>
          <View class="max-w-2xl gap-2 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800">
            <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Supplies CSV</Text>
            <Button testID="inventory-export" text="Export supplies CSV" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={doExport} />
            <Input multiline={true} class={field} testID="inventory-csv-out" value={csvOut()} onChange={({ value }: any) => csvOut.set(value)} />
            <Text class="text-base text-zinc-500">Import (columns: name, base_unit, opening_stock, low_stock_threshold, is_active)</Text>
            <Input multiline={true} class={field} testID="inventory-csv-in" value={csvIn()} onChange={({ value }: any) => csvIn.set(value)} />
            <View class="flex-row flex-wrap items-center gap-2">
              <Button testID="inventory-template" text="Use template" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => csvIn.set(suppliesTemplate(currentUserID()))} />
              <Button testID="inventory-import-preview" text="Preview import" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => doImport(true)} />
              <Button testID="inventory-import-apply" text="Import" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => doImport(false)} />
            </View>
            <If when={importNote() !== ""}>
              <Text testID="inventory-import-note" class="text-base text-zinc-600 dark:text-zinc-300">{importNote()}</Text>
            </If>
          </View>
        </If>

        <Scroll class="flex-1">
          <View class="max-w-4xl gap-3 pb-6">
            <If when={supplies().length === 0}>
              <Text testID="inventory-empty" class="text-base text-zinc-500">
                No supplies yet. Add one to track stock.
              </Text>
            </If>
            <Each of={supplies()} key={(s: any) => s.id}>
              {(s: any) => (
                <View
                  role="button"
                  testID={"supply-row-" + s().id}
                  accessibilityLabel={"Edit " + s().name}
                  onPress={() => startEdit(s())}
                  class="min-h-16 flex-row items-center justify-between gap-3 rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                >
                  <View class="flex-1 gap-1">
                    <Text class="text-lg text-zinc-900 dark:text-zinc-100">{s().name}</Text>
                    <Text class="text-sm text-zinc-500">{stockText(s())}</Text>
                  </View>
                  <If when={!s().active}>
                    <Text class={chip}>Hidden</Text>
                  </If>
                </View>
              )}
            </Each>
            <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Recent movements</Text>
            <If when={movements().length === 0}>
              <Text testID="inventory-no-movements" class="text-base text-zinc-500">
                No stock movements yet.
              </Text>
            </If>
            <Each of={movements()} key={(m: any) => String(m.id)}>
              {(m: any) => (
                <View testID={"movement-row-" + String(m().id)} class="min-h-12 flex-row items-center justify-between gap-3 rounded-lg border border-zinc-200 px-4 py-2 dark:border-zinc-800">
                  <View class="flex-1 gap-1">
                    <Text class="text-base text-zinc-900 dark:text-zinc-100">
                      {m().supplyName} · {m().movementType}
                    </Text>
                    <Text class="text-sm text-zinc-500">
                      {m().reason ? m().reason + " · " : ""}
                      {String(m().createdAt).slice(0, 16)}
                    </Text>
                  </View>
                  <Text class="text-base text-zinc-700 dark:text-zinc-300">
                    {String(m().quantityDelta)} → {String(m().stockAfter)} {m().unit}
                  </Text>
                </View>
              )}
            </Each>
          </View>
        </Scroll>
      </If>

      <If when={mode() === "supply"}>
        <View class="max-w-2xl flex-1 gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
            {sID() === "" ? "New supply" : "Edit supply"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Name</Text>
                <Input class={field} testID="inventory-name" value={sName()} onChange={({ value }: any) => sName.set(value)} />
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Unit</Text>
                <Select style={{ height: 48, fontSize: 16 } as any} testID="inventory-unit" options={units} value={sUnit()} onChange={({ value }: any) => sUnit.set(value)} />
              </View>
              <If when={sID() === ""}>
                <View class="gap-1">
                  <Text class="text-base text-zinc-500">Opening stock</Text>
                  <Input class={field} testID="inventory-opening" value={sOpening()} onChange={({ value }: any) => sOpening.set(value)} />
                </View>
              </If>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Low stock threshold</Text>
                <Input class={field} testID="inventory-threshold" value={sThreshold()} onChange={({ value }: any) => sThreshold.set(value)} />
              </View>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Unit cost (per base unit)</Text>
                <Input class={field} testID="inventory-cost" value={sCost()} onChange={({ value }: any) => sCost.set(value)} />
              </View>
              <View
                role="button"
                testID="inventory-active"
                accessibilityLabel="Toggle supply visibility"
                onPress={() => sActive.set(!sActive())}
                class="min-h-11 justify-center self-start rounded-full bg-zinc-100 px-4 py-3 active:opacity-70 dark:bg-zinc-800"
              >
                <Text class="text-base text-zinc-700 dark:text-zinc-200">
                  {sActive() ? "Active" : "Archived (hidden)"}
                </Text>
              </View>
            </View>
          </Scroll>
          <View class="flex-row flex-wrap items-center gap-2">
            <If when={sID() !== ""}>
              <Button testID="inventory-movement" text="Stock movement" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={startMovement} />
              <Button testID="inventory-delete" text="Archive" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={remove} />
            </If>
            <Button testID="inventory-cancel" text="Cancel" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => mode.set("list")} />
            <Button testID="inventory-save" text="Save supply" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={save} />
          </View>
        </View>
      </If>

      <If when={mode() === "movement"}>
        <View class="max-w-2xl flex-1 gap-3 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Stock movement</Text>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Type</Text>
            <Select style={{ height: 48, fontSize: 16 } as any} testID="inventory-move-type" options={moveTypes} value={mType()} onChange={({ value }: any) => mType.set(value)} />
          </View>
          <View class="flex-row gap-3">
            <View class="flex-1 gap-1">
              <Text class="text-base text-zinc-500">Quantity</Text>
              <Input class={field} testID="inventory-move-qty" value={mQty()} onChange={({ value }: any) => mQty.set(value)} />
            </View>
            <View class="flex-1 gap-1">
              <Text class="text-base text-zinc-500">Unit</Text>
              <Select style={{ height: 48, fontSize: 16 } as any} testID="inventory-move-unit" options={units} value={mUnit()} onChange={({ value }: any) => mUnit.set(value)} />
            </View>
          </View>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Reason (required for adjustment and waste)</Text>
            <Input class={field} testID="inventory-move-reason" value={mReason()} onChange={({ value }: any) => mReason.set(value)} />
          </View>
          <View class="flex-row flex-wrap items-center gap-2">
            <Button testID="inventory-move-cancel" text="Cancel" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => mode.set("list")} />
            <Button testID="inventory-move-save" text="Record movement" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={submitMovement} />
          </View>
        </View>
      </If>
    </View>
  );
}
