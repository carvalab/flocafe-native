import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import {
  createTable,
  deactivateTable,
  listTables as listTableRows,
  moveTableOrder,
  reactivateTable,
  setTableStatus,
  updateTable,
} from "app/tables";
import { allowed } from "app/perm";
import { currentUserID } from "../ui/session";
import { money, refreshMoneyFormat } from "../ui/money";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { openTableInPOS } from "../ui/navigation";

const statusLabels: Record<string, string> = {
  available: "Available",
  occupied: "Occupied",
  reserved: "Reserved",
  cleaning: "Cleaning",
  held: "Held",
};

const statusDots: Record<string, string> = {
  available: "bg-emerald-500",
  occupied: "bg-red-500",
  reserved: "bg-amber-500",
  cleaning: "bg-zinc-500",
  held: "bg-sky-500",
};

const statusChips: Record<string, string> = {
  available: "bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-200",
  occupied: "bg-red-100 text-red-800 dark:bg-red-950 dark:text-red-200",
  reserved: "bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-200",
  cleaning: "bg-zinc-200 text-zinc-700 dark:bg-zinc-800 dark:text-zinc-200",
  held: "bg-sky-100 text-sky-800 dark:bg-sky-950 dark:text-sky-200",
};

const statusOptions = ["available", "occupied", "reserved", "cleaning", "held"].map((v) => ({
  value: v,
  label: statusLabels[v],
}));

const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";
const card =
  "gap-2 rounded-2xl border border-zinc-200 px-4 py-3 dark:border-zinc-800";

function statusLabel(s: string) {
  return statusLabels[s] || s;
}

export function Tables() {
  refreshMoneyFormat();
  const uid = currentUserID();
  const canManage = (() => {
    try {
      return Boolean(allowed(uid, "tables.manage"));
    } catch {
      return false;
    }
  })();
  const canMove = (() => {
    try {
      return Boolean(allowed(uid, "tables.orders.move"));
    } catch {
      return false;
    }
  })();

  const tables = signal<any[]>([]);
  const view = signal<"list" | "floor">("list");
  const floorFilter = signal("all");
  const error = signal("");
  const status = signal("");
  const mode = signal<"list" | "form">("list");
  const tID = signal("");
  const tName = signal("");
  const tCapacity = signal("4");
  const tFloor = signal("");
  const tSection = signal("");
  const moving = signal<any>(null);
  const moveTarget = signal("");

  const load = () => {
    try {
      tables.set(listTableRows(uid));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };
  try {
    load();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const floors = () => {
    const seen: string[] = [];
    for (const t of tables()) {
      const f = String(t.floor || "").trim();
      if (f !== "" && !seen.includes(f)) seen.push(f);
    }
    seen.sort((a, b) => a.localeCompare(b));
    return seen;
  };
  const unassignedCount = () =>
    tables().filter((t: any) => !String(t.floor || "").trim()).length;
  const floorOf = (t: any) => String(t.floor || "").trim();
  const activeFloor = () => {
    const f = floorFilter();
    if (f === "all" || f === "__unassigned__") return f;
    return floors().includes(f) ? f : "all";
  };
  const shownTables = () =>
    activeFloor() === "all"
      ? tables()
      : activeFloor() === "__unassigned__"
        ? tables().filter((t: any) => floorOf(t) === "")
        : tables().filter((t: any) => floorOf(t) === activeFloor());

  const startNew = () => {
    error.set("");
    status.set("");
    tID.set("");
    tName.set("");
    tCapacity.set("4");
    const first = floors()[0] || "";
    tFloor.set(first);
    tSection.set("");
    mode.set("form");
  };
  const startEdit = (t: any) => {
    error.set("");
    status.set("");
    tID.set(t.id);
    tName.set(t.number || "");
    tCapacity.set(String(t.capacity || 4));
    tFloor.set(t.floor || "");
    tSection.set(t.section || "");
    mode.set("form");
  };
  const submit = () => {
    try {
      error.set("");
      status.set("");
      const cap = Number(tCapacity() || "0");
      const input = {
        id: tID(),
        number: tName(),
        name: tName(),
        capacity: cap,
        floor: tFloor(),
        section: tSection(),
      };
      if (tID() === "") createTable(uid, input);
      else updateTable(uid, input);
      load();
      mode.set("list");
      status.set(tID() === "" ? "Table created" : "Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const changeStatus = (t: any, next: string) => {
    if (next === t.status) return;
    try {
      error.set("");
      status.set("");
      setTableStatus(uid, t.id, next, "");
      load();
      status.set("Table " + t.number + " " + statusLabel(next).toLowerCase());
    } catch (e: any) {
      error.set(errorText(e));
      load();
    }
  };

  const toggleArchive = (t: any) => {
    try {
      error.set("");
      status.set("");
      if (t.active) deactivateTable(uid, t.id);
      else reactivateTable(uid, t.id);
      load();
      status.set(t.active ? "Table archived" : "Table reactivated");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const startMove = (t: any) => {
    error.set("");
    status.set("");
    moving.set(t);
    moveTarget.set("");
  };
  const moveTargets = () => {
    const src = moving();
    if (!src) return [];
    return tables().filter(
      (t: any) =>
        t.id !== src.id &&
        t.active &&
        !t.activeOrder &&
        !t.held &&
        t.status !== "held" &&
        t.status !== "reserved",
    );
  };
  const confirmMove = () => {
    try {
      const src = moving();
      if (!src || moveTarget() === "") return;
      moveTableOrder(uid, src.id, moveTarget(), 0);
      moving.set(null);
      moveTarget.set("");
      load();
      status.set("Order moved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const renderStatusBadge = (t: any) => (
    <View class="flex-row items-center gap-1 rounded-full bg-zinc-100 px-2 py-1 dark:bg-zinc-800">
      <View class={`h-2 w-2 rounded-full ${statusDots[t.status] || "bg-zinc-400"}`} />
      <Text class="text-xs font-medium text-zinc-700 dark:text-zinc-200">{statusLabel(t.status)}</Text>
    </View>
  );

  const renderActions = (t: any) => (
    <View class="gap-2">
      <View class="flex-row flex-wrap items-center gap-2">
        <Button
          testID={"table-open-" + t.id}
          text={t.activeOrder ? "View order" : "Open in POS"}
          variant="secondary"
          style={{ height: 40 }}
          textStyle={{ fontSize: 14 } as any}
          onPress={() => openTableInPOS(t)}
        />
        <If when={canMove && t.activeOrder && t.status === "occupied"}>
          <Button
            testID={"table-move-" + t.id}
            text="Move order"
            variant="secondary"
            style={{ height: 40 }}
            textStyle={{ fontSize: 14 } as any}
            onPress={() => startMove(t)}
          />
        </If>
        <If when={canManage && (t.status === "occupied" || t.status === "reserved" || t.status === "cleaning")}>
          <Button
            testID={"table-available-" + t.id}
            text="Mark available"
            variant="secondary"
            style={{ height: 40 }}
            textStyle={{ fontSize: 14 } as any}
            onPress={() => changeStatus(t, "available")}
          />
        </If>
        <If when={canManage}>
          <Button
            testID={"table-edit-" + t.id}
            text="Edit"
            variant="secondary"
            style={{ height: 40 }}
            textStyle={{ fontSize: 14 } as any}
            onPress={() => startEdit(t)}
          />
          <Button
            testID={"table-archive-" + t.id}
            text={t.active ? "Archive" : "Reactivate"}
            variant="secondary"
            style={{ height: 40 }}
            textStyle={{ fontSize: 14 } as any}
            onPress={() => toggleArchive(t)}
          />
        </If>
      </View>
      <If when={canManage && t.active}>
        <View class="flex-row items-center gap-2">
          <Text class="text-sm text-zinc-500">Status</Text>
          <View class="w-40">
            <Select
              style={{ height: 40, fontSize: 14 } as any}
              testID={"table-status-" + t.id}
              options={statusOptions}
              value={t.status}
              onChange={({ value }: any) => changeStatus(t, value)}
            />
          </View>
        </View>
      </If>
    </View>
  );

  const renderOrder = (t: any) => (
    <If when={t.activeOrder !== null && t.activeOrder !== undefined}>
      <View class="gap-1 rounded-xl bg-zinc-50 p-2 dark:bg-zinc-900">
        <View class="flex-row items-center justify-between">
          <Text class="text-sm font-semibold text-zinc-900 dark:text-zinc-100">
            #{t.activeOrder.orderNumber}
          </Text>
          <Text class="text-sm font-semibold text-zinc-900 dark:text-zinc-100">
            {money(Number(t.activeOrder.total || 0))}
          </Text>
        </View>
        <Text class="text-xs text-zinc-500">{t.activeOrder.status}</Text>
        <Each of={(t.activeOrder.items || []).slice(0, 3)} key={(it: any) => String(it.id)}>
          {(it: any) => (
            <View class="flex-row items-center justify-between">
              <Text class="text-xs text-zinc-700 dark:text-zinc-200">{it().productName}</Text>
              <Text class="text-xs text-zinc-500">×{it().quantity}</Text>
            </View>
          )}
        </Each>
        <If when={(t.activeOrder.items || []).length > 3}>
          <Text class="text-xs text-zinc-500">+{(t.activeOrder.items || []).length - 3} more</Text>
        </If>
      </View>
    </If>
  );

  return (
    <View testID="tables-screen" class="flex-1 gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="tables-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="tables-status" class="text-base text-zinc-500">{status()}</Text>
      </If>

      <If when={mode() === "list"}>
        <View class="flex-1 gap-3">
          <View class="flex-row flex-wrap items-center gap-2">
            <Button
              testID="tables-view-list"
              text="List"
              variant={view() === "list" ? "primary" : "secondary"}
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={() => view.set("list")}
            />
            <Button
              testID="tables-view-floor"
              text="Floor"
              variant={view() === "floor" ? "primary" : "secondary"}
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={() => view.set("floor")}
            />
            <View class="flex-1" />
            <If when={canManage}>
              <Button
                testID="tables-add"
                text="Add table"
                variant="primary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={startNew}
              />
            </If>
          </View>

          <View class="flex-row flex-wrap items-center gap-2">
            <Button
              testID="tables-floor-all"
              text={"All floors (" + tables().length + ")"}
              variant={activeFloor() === "all" ? "primary" : "secondary"}
              style={{ height: 40 }}
              textStyle={{ fontSize: 14 } as any}
              onPress={() => floorFilter.set("all")}
            />
            <Each of={floors()} key={(f: string) => f}>
              {(f: any) => (
                <Button
                  testID={"tables-floor-" + f()}
                  text={f() + " (" + tables().filter((t: any) => floorOf(t) === f()).length + ")"}
                  variant={activeFloor() === f() ? "primary" : "secondary"}
                  style={{ height: 40 }}
                  textStyle={{ fontSize: 14 } as any}
                  onPress={() => floorFilter.set(f())}
                />
              )}
            </Each>
            <If when={unassignedCount() > 0}>
              <Button
                testID="tables-floor-unassigned"
                text={"Unassigned (" + unassignedCount() + ")"}
                variant={activeFloor() === "__unassigned__" ? "primary" : "secondary"}
                style={{ height: 40 }}
                textStyle={{ fontSize: 14 } as any}
                onPress={() => floorFilter.set("__unassigned__")}
              />
            </If>
          </View>

          <If when={moving() !== null}>
            <View testID="tables-move-form" class="max-w-xl gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800">
              <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">
                Move order from table {moving()?.number}
              </Text>
              <Select
                style={{ height: 44, fontSize: 15 } as any}
                testID="tables-move-target"
                options={[
                  { value: "", label: "Choose a table" },
                  ...moveTargets().map((t: any) => ({ value: t.id, label: "Table " + t.number })),
                ]}
                value={moveTarget()}
                onChange={({ value }: any) => moveTarget.set(value)}
              />
              <View class="flex-row gap-2">
                <Button
                  testID="tables-move-confirm"
                  text="Move order"
                  variant="primary"
                  style={{ height: 44 }}
                  textStyle={{ fontSize: 15 } as any}
                  onPress={confirmMove}
                />
                <Button
                  testID="tables-move-cancel"
                  text="Cancel"
                  variant="secondary"
                  style={{ height: 44 }}
                  textStyle={{ fontSize: 15 } as any}
                  onPress={() => moving.set(null)}
                />
              </View>
            </View>
          </If>

          <If when={shownTables().length === 0}>
            <Text testID="tables-empty" class="text-base text-zinc-500">No tables yet.</Text>
          </If>

          <Scroll class="flex-1">
            <View class={view() === "floor" ? "flex-row flex-wrap gap-3 pb-6" : "gap-3 pb-6"}>
              <Each of={shownTables()} key={(t: any) => t.id}>
                {(t: any) => (
                  <View
                    testID={"table-card-" + t().id}
                    class={view() === "floor" ? card + " w-56" : card + " max-w-3xl"}
                  >
                    <View class="flex-row flex-wrap items-center gap-2">
                      <Text class="text-lg font-semibold text-zinc-900 dark:text-zinc-100">
                        Table {t().number}
                      </Text>
                      <Text class="text-sm text-zinc-500">· {t().capacity} seats</Text>
                      <If when={floorOf(t()) !== "" || String(t().section || "") !== ""}>
                        <Text class="text-xs text-zinc-500">
                          {[floorOf(t()), String(t().section || "")].filter(Boolean).join(" · ")}
                        </Text>
                      </If>
                      {renderStatusBadge(t())}
                      <If when={!t().active}>
                        <Text class="text-xs text-zinc-500">Archived</Text>
                      </If>
                    </View>
                    {view() === "list" ? renderOrder(t()) : null}
                    {view() === "floor" ? renderOrder(t()) : null}
                    {view() === "list" ? renderActions(t()) : null}
                    <If when={view() === "floor"}>
                      <Button
                        testID={"table-floor-open-" + t().id}
                        text={t().activeOrder ? "View order" : "Open in POS"}
                        variant="secondary"
                        style={{ height: 40 }}
                        textStyle={{ fontSize: 14 } as any}
                        onPress={() => openTableInPOS(t())}
                      />
                    </If>
                  </View>
                )}
              </Each>
            </View>
          </Scroll>
        </View>
      </If>

      <If when={mode() === "form"}>
        <View class="max-w-xl flex-1 gap-4 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
            {tID() === "" ? "Add table" : "Edit table"}
          </Text>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Name</Text>
            <Input class={field} testID="table-form-name" value={tName()} onChange={({ value }: any) => tName.set(value)} />
          </View>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Capacity</Text>
            <Input
              class={field}
              testID="table-form-capacity"
              value={tCapacity()}
              keyboardType="number-pad"
              onChange={({ value }: any) => tCapacity.set(value)}
            />
          </View>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Floor</Text>
            <Input
              class={field}
              testID="table-form-floor"
              value={tFloor()}
              placeholder="Ground"
              onChange={({ value }: any) => tFloor.set(value)}
            />
          </View>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Section</Text>
            <Input class={field} testID="table-form-section" value={tSection()} onChange={({ value }: any) => tSection.set(value)} />
          </View>
          <View class="flex-row gap-2 pt-2">
            <Button
              testID="table-form-cancel"
              text="Cancel"
              variant="secondary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => {
                error.set("");
                mode.set("list");
              }}
            />
            <Button
              testID="table-form-save"
              text={tID() === "" ? "Add table" : "Save table"}
              variant="primary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={submit}
            />
          </View>
        </View>
      </If>
    </View>
  );
}
