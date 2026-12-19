import { Scroll, signal, Text, View } from "nsgo";
import { Select } from "nsgo/ui";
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
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { PageHeader } from "../ui/PageHeader";

const statusLabels: Record<string, string> = {
  available: "Available",
  occupied: "Occupied",
  reserved: "Reserved",
  cleaning: "Cleaning",
  held: "Held",
};

const statusOptions = ["available", "occupied", "reserved", "cleaning", "held"].map((v) => ({
  value: v,
  label: statusLabels[v],
}));

const card = "gap-2 px-4 py-3 " + look.card;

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

  const renderActions = (t: any) => (
    <View class="gap-2">
      <View class="flex-row flex-wrap items-center gap-2">
        <Button
          variant="secondary"
          testID={"table-open-" + t.id}
          onPress={() => openTableInPOS(t)}
        >{t.activeOrder ? "View order" : "Open in POS"}</Button>
        <If when={canMove && t.activeOrder && t.status === "occupied"}>
          <Button variant="secondary" testID={"table-move-" + t.id} onPress={() => startMove(t)}>Move order</Button>
        </If>
        <If when={canManage && (t.status === "occupied" || t.status === "reserved" || t.status === "cleaning")}>
          <Button variant="secondary" testID={"table-available-" + t.id} onPress={() => changeStatus(t, "available")}>Mark available</Button>
        </If>
        <If when={canManage}>
          <Button variant="secondary" testID={"table-edit-" + t.id} onPress={() => startEdit(t)}>Edit</Button>
          <Button
            variant="secondary"
            testID={"table-archive-" + t.id}
            onPress={() => toggleArchive(t)}
          >{t.active ? "Archive" : "Reactivate"}</Button>
        </If>
      </View>
      <If when={canManage && t.active}>
        <View class="flex-row items-center gap-2">
          <Text class={"text-sm " + look.text.secondary}>Status</Text>
          <View class="w-40">
            <Select
              style={{ height: 44, fontSize: 14 } as any}
              testID={"table-status-" + t.id}
              accessibilityLabel={"Status for table " + t.number}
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
      <View class={"gap-1 p-2 " + look.card}>
        <View class="flex-row flex-wrap items-center justify-between gap-2">
          <Text class={"text-sm font-semibold " + look.text.primary}>
            #{t.activeOrder.orderNumber}
          </Text>
          <Text class={"text-sm font-semibold " + look.text.primary}>
            {money(Number(t.activeOrder.total || 0))}
          </Text>
        </View>
        <Text class={"text-xs " + look.text.secondary}>{t.activeOrder.status}</Text>
        <Each of={(t.activeOrder.items || []).slice(0, 3)} key={(it: any) => String(it.id)}>
          {(it: any) => (
            <View class="flex-row items-center justify-between gap-2">
              <Text class={"flex-1 line-clamp-2 text-xs " + look.text.primary}>{it().productName}</Text>
              <Text class={"text-xs " + look.text.secondary}>×{it().quantity}</Text>
            </View>
          )}
        </Each>
        <If when={(t.activeOrder.items || []).length > 3}>
          <Text class={"text-xs " + look.text.secondary}>+{(t.activeOrder.items || []).length - 3} more</Text>
        </If>
      </View>
    </If>
  );

  return (
    <View testID="tables-screen" class="flex-1 gap-4">
      <PageHeader>Tables</PageHeader>
      <If when={error() !== ""}>
        <ErrorBanner testID="tables-error" text={error()} />
      </If>
      <If when={status() !== ""}>
        <Text testID="tables-status" class={"text-base " + look.text.secondary}>{status()}</Text>
      </If>

      <If when={mode() === "list"}>
        <View class="flex-1 gap-3">
          <View class="flex-row flex-wrap items-center gap-2">
            <Chip testID="tables-view-list" selected={view() === "list"} onPress={() => view.set("list")}>List</Chip>
            <Chip testID="tables-view-floor" selected={view() === "floor"} onPress={() => view.set("floor")}>Floor</Chip>
            <View class="flex-1" />
            <If when={canManage}>
              <Button variant="primary" testID="tables-add" onPress={startNew}>Add table</Button>
            </If>
          </View>

          <View class="flex-row flex-wrap items-center gap-2">
            <Chip
              testID="tables-floor-all"
              selected={activeFloor() === "all"}
              onPress={() => floorFilter.set("all")}
            >{"All floors (" + tables().length + ")"}</Chip>
            <Each of={floors()} key={(f: string) => f}>
              {(f: any) => (
                <Chip
                  testID={"tables-floor-" + f()}
                  selected={activeFloor() === f()}
                  onPress={() => floorFilter.set(f())}
                >{f() + " (" + tables().filter((t: any) => floorOf(t) === f()).length + ")"}</Chip>
              )}
            </Each>
            <If when={unassignedCount() > 0}>
              <Chip
                testID="tables-floor-unassigned"
                selected={activeFloor() === "__unassigned__"}
                onPress={() => floorFilter.set("__unassigned__")}
              >{"Unassigned (" + unassignedCount() + ")"}</Chip>
            </If>
          </View>

          <If when={moving() !== null}>
            <View testID="tables-move-form" class={"max-w-xl gap-3 p-4 " + look.card}>
              <Text class={"text-lg font-medium " + look.text.primary}>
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
                <Button variant="primary" testID="tables-move-confirm" onPress={confirmMove}>Move order</Button>
                <Button variant="secondary" testID="tables-move-cancel" onPress={() => moving.set(null)}>Cancel</Button>
              </View>
            </View>
          </If>

          <If when={shownTables().length === 0}>
            <Text testID="tables-empty" class={"text-base " + look.text.secondary}>No tables yet.</Text>
          </If>

          <Scroll class="flex-1">
            <View class={view() === "floor" ? "grid grid-cols-1 gap-3 pb-6 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4 xl:grid-cols-5 2xl:grid-cols-6" : "gap-3 pb-6"}>
              <Each of={shownTables()} key={(t: any) => t.id}>
                {(t: any) => (
                  <View
                    testID={"table-card-" + t().id}
                    class={view() === "floor" ? card : card + " max-w-3xl"}
                  >
                    <View class="flex-row flex-wrap items-center gap-2">
                      <Text class={"text-lg font-semibold " + look.text.primary}>
                        Table {t().number}
                      </Text>
                      <Text class={"text-sm " + look.text.secondary}>· {t().capacity} seats</Text>
                      <If when={floorOf(t()) !== "" || String(t().section || "") !== ""}>
                        <Text class={"shrink line-clamp-2 text-xs " + look.text.secondary}>
                          {[floorOf(t()), String(t().section || "")].filter(Boolean).join(" · ")}
                        </Text>
                      </If>
                      <If when={!t().active}>
                        <Text class={"text-xs " + look.text.muted}>Archived</Text>
                      </If>
                    </View>
                    {view() === "list" ? renderOrder(t()) : null}
                    {view() === "floor" ? renderOrder(t()) : null}
                    {view() === "list" ? renderActions(t()) : null}
                    <If when={view() === "floor"}>
                      <Button
                        variant="secondary"
                        testID={"table-floor-open-" + t().id}
                        onPress={() => openTableInPOS(t())}
                      >{t().activeOrder ? "View order" : "Open in POS"}</Button>
                    </If>
                  </View>
                )}
              </Each>
            </View>
          </Scroll>
        </View>
      </If>

      <If when={mode() === "form"}>
        <View class={"max-w-xl flex-1 gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {tID() === "" ? "Add table" : "Edit table"}
          </Text>
          <Field label="Name" testID="table-form-name" value={tName()} onChange={({ value }: any) => tName.set(value)} />
          <Field
            label="Capacity"
            testID="table-form-capacity"
            value={tCapacity()}
            keyboardType="number-pad"
            onChange={({ value }: any) => tCapacity.set(value)}
          />
          <Field
            label="Floor"
            testID="table-form-floor"
            value={tFloor()}
            placeholder="Ground"
            onChange={({ value }: any) => tFloor.set(value)}
          />
          <Field label="Section" testID="table-form-section" value={tSection()} onChange={({ value }: any) => tSection.set(value)} />
          <View class="flex-row gap-2 pt-2">
            <Button
              variant="secondary"
              testID="table-form-cancel"
              onPress={() => {
                error.set("");
                mode.set("list");
              }}
            >Cancel</Button>
            <Button variant="primary" testID="table-form-save" onPress={submit}>{tID() === "" ? "Add table" : "Save table"}</Button>
          </View>
        </View>
      </If>
    </View>
  );
}
