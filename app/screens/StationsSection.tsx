import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Select } from "nsgo/ui";
import {
  listStations,
  listStationPrinters,
  saveStation,
  deleteStation,
  setStationUsers,
} from "app/stations";
import { listStaff } from "app/staff";
import { getKOTLanguage, saveKOTLanguage, listKOTLanguages } from "app/settings";
import { listCatalog } from "app/catalog";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const field = look.input + " min-h-11 py-3";
const action = look.row + " min-h-11 justify-center self-start px-3";

function parseCategories(raw: any): string[] {
  if (Array.isArray(raw)) return raw.map(String);
  return [];
}

export function StationsSection() {
  const stations = signal<any[]>([]);
  const printers = signal<any[]>([]);
  const categories = signal<any[]>([]);
  const staff = signal<any[]>([]);
  const kotLanguage = signal("inherit");
  const languages = signal<any[]>([]);
  const formOpen = signal(false);
  const editingID = signal("");
  const editingSort = signal(0);
  const name = signal("");
  const printerID = signal("");
  const categoryIDs = signal<string[]>([]);
  const chefIDs = signal<string[]>([]);
  const deleteID = signal("");
  const error = signal("");
  const status = signal("");

  const load = () => {
    stations.set(listStations(currentUserID()));
    printers.set(listStationPrinters(currentUserID()));
    const catalog = listCatalog(currentUserID());
    categories.set(catalog.categories || []);
    staff.set(listStaff(currentUserID()));
    kotLanguage.set(getKOTLanguage(currentUserID()));
    languages.set(listKOTLanguages(currentUserID()));
  };

  try {
    load();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const chefs = () => staff().filter((m: any) => m.role === "chef" && m.active);

  const assignedChefNames = (s: any) =>
    (s.users || []).filter((u: any) => u.role === "chef").map((u: any) => u.name);

  const categoryName = (id: string) => {
    const found = categories().find((c: any) => c.id === id);
    return found ? found.name : id;
  };

  const claimedBy = (categoryIDValue: string, stationID: string) => {
    const owner = stations().find(
      (s: any) => s.id !== stationID && parseCategories(s.categoryIDs).includes(categoryIDValue),
    );
    return owner ? owner.name : "";
  };

  const stationSubtitle = (s: any) => {
    const ids = parseCategories(s.categoryIDs);
    const cats =
      ids.length === 0 ? "All categories" : ids.map(categoryName).join(", ");
    const printer = printers().find((p: any) => p.id === s.printerID);
    return cats + " · " + (printer ? printer.name : "Default printer");
  };

  const openAdd = () => {
    error.set("");
    status.set("");
    editingID.set("");
    editingSort.set(0);
    name.set("");
    printerID.set("");
    categoryIDs.set([]);
    chefIDs.set([]);
    formOpen.set(true);
  };

  const openEdit = (s: any) => {
    error.set("");
    status.set("");
    editingID.set(s.id);
    editingSort.set(Number(s.sortOrder) || 0);
    name.set(s.name);
    printerID.set(s.printerID || "");
    categoryIDs.set(parseCategories(s.categoryIDs));
    chefIDs.set(
      (s.users || []).filter((u: any) => u.role === "chef").map((u: any) => u.id),
    );
    deleteID.set("");
    formOpen.set(true);
  };

  const toggleCategory = (id: string) => {
    const set = new Set(categoryIDs());
    if (set.has(id)) set.delete(id);
    else set.add(id);
    categoryIDs.set(Array.from(set));
  };

  const toggleChef = (id: string) => {
    const set = new Set(chefIDs());
    if (set.has(id)) set.delete(id);
    else set.add(id);
    chefIDs.set(Array.from(set));
  };

  const saveForm = () => {
    try {
      error.set("");
      status.set("");
      const saved = saveStation(currentUserID(), {
        id: editingID(),
        name: name(),
        description: "",
        categoryIDs: categoryIDs(),
        printerID: printerID(),
        sortOrder: editingSort(),
        isActive: true,
      });
      setStationUsers(currentUserID(), saved.id || editingID(), chefIDs());
      formOpen.set(false);
      load();
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const remove = (id: string) => {
    try {
      error.set("");
      status.set("");
      deleteStation(currentUserID(), id);
      deleteID.set("");
      load();
      status.set("Deleted");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const changeLanguage = (value: string) => {
    try {
      error.set("");
      status.set("");
      const saved = saveKOTLanguage(currentUserID(), value);
      kotLanguage.set(saved || "inherit");
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const languageOptions = () => {
    const list = [{ value: "inherit", label: "Business language" }];
    for (const lang of languages()) list.push({ value: lang.code, label: lang.name });
    return list;
  };

  return (
    <View testID="stations-section" class={"gap-4 p-5 " + look.card}>
      <View class="flex-row items-center justify-between gap-3">
        <Text class={"text-xl font-semibold " + look.text.primary}>Kitchen stations</Text>
        <If when={status() !== ""}>
          <Text testID="stations-status" class={"text-sm " + look.text.secondary}>
            {status()}
          </Text>
        </If>
      </View>
      <Text class={"text-sm " + look.text.secondary}>
        Kitchen tickets split by station. Each station prints on its own printer.
      </Text>

      <If when={error() !== ""}>
        <ErrorBanner testID="stations-error" text={error()} />
      </If>

      <View class="gap-1">
        <Text class={"text-sm font-medium " + look.text.secondary}>Kitchen ticket language</Text>
        <Select
          style={{ height: 44, fontSize: 16 } as any}
          testID="kot-language"
          options={languageOptions()}
          value={kotLanguage()}
          onChange={({ value }: any) => changeLanguage(value)}
        />
      </View>

      <View class="gap-3">
        <View class={look.separator} />
        <View class="flex-row items-center justify-between gap-3">
          <Text class={"text-sm font-medium " + look.text.secondary}>Stations</Text>
          <View role="button" testID="station-add" accessibilityLabel="Add station" onPress={openAdd} class={look.button.secondary}>
            <Text class={"text-base font-medium " + look.text.primary}>Add station</Text>
          </View>
        </View>
      </View>

      <If when={stations().length === 0}>
        <Text testID="stations-empty" class={"text-base " + look.text.secondary}>
          No stations yet. All kitchen tickets print on the default printer.
        </Text>
      </If>

      <View class="gap-3">
        <Each of={stations()} key={(s: any) => String(s.id)}>
          {(s: any) => (
            <View class={"gap-3 p-4 " + look.card}>
              <View class="flex-row items-center justify-between gap-3">
                <View class="flex-1 gap-1">
                  <Text class={"text-base font-medium " + look.text.primary}>{s().name}</Text>
                  <Text class={"text-sm " + look.text.secondary}>{stationSubtitle(s())}</Text>
                  <If when={assignedChefNames(s()).length > 0}>
                    <Text testID={"station-chefs-" + s().id} class={"text-sm " + look.text.secondary}>
                      {"Chefs: " + assignedChefNames(s()).join(", ")}
                    </Text>
                  </If>
                </View>
                <View class="flex-row items-center gap-2">
                  <View
                    role="button"
                    testID={"station-edit-" + s().id}
                    accessibilityLabel={"Edit " + s().name}
                    onPress={() => openEdit(s())}
                    class={action}
                  >
                    <Text class={"text-base font-medium " + look.accent.text}>Edit</Text>
                  </View>
                  <View
                    role="button"
                    testID={"station-delete-" + s().id}
                    accessibilityLabel="Delete"
                    onPress={() => {
                      error.set("");
                      status.set("");
                      deleteID.set(s().id);
                      formOpen.set(false);
                    }}
                    class={look.button.destructive}
                  >
                    <Text class={"text-base font-medium " + look.text.onAccent}>Delete</Text>
                  </View>
                </View>
              </View>
              <If when={deleteID() === s().id}>
                <View class={"flex-row items-center justify-between gap-3 rounded-lg border p-3 " + look.danger.soft + " " + look.danger.border}>
                  <Text class={"text-base " + look.text.primary}>Delete {s().name}?</Text>
                  <View class="flex-row gap-2">
                    <View role="button" testID="station-delete-cancel" accessibilityLabel="Cancel" onPress={() => deleteID.set("")} class={look.button.secondary}>
                      <Text class={"text-base font-medium " + look.text.primary}>Cancel</Text>
                    </View>
                    <View role="button" testID="station-delete-confirm" accessibilityLabel="Delete" onPress={() => remove(s().id)} class={look.button.destructive}>
                      <Text class={"text-base font-medium " + look.text.onAccent}>Delete</Text>
                    </View>
                  </View>
                </View>
              </If>
            </View>
          )}
        </Each>
      </View>

      <If when={formOpen()}>
        <View class={"gap-3 p-4 " + look.card}>
          <Text class={"text-base font-semibold " + look.text.primary}>
            {editingID() === "" ? "New station" : "Edit station"}
          </Text>
          <View class="gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>Station name</Text>
            <Input
              class={field}
              testID="station-name"
              value={name()}
              placeholder="e.g. Grill, Bar"
              onChange={({ value }: any) => name.set(value)}
            />
          </View>
          <View class="gap-1">
            <Text class={"text-sm font-medium " + look.text.secondary}>Station printer</Text>
            <Select
              style={{ height: 44, fontSize: 16 } as any}
              testID="station-printer"
              options={[
                { value: "", label: "Default printer" },
                ...printers().map((p: any) => ({
                  value: p.id,
                  label: p.name + " · " + p.connection,
                })),
              ]}
              value={printerID()}
              onChange={({ value }: any) => printerID.set(value)}
            />
          </View>
          <View class="gap-2">
            <Text class={"text-sm font-medium " + look.text.secondary}>Categories</Text>
            <Text class={"text-sm " + look.text.muted}>
              Leave all off to catch every item not sent to another station.
            </Text>
            <View class="flex-row flex-wrap gap-2">
              <Each of={categories()} key={(c: any) => String(c.id)}>
                {(c: any) => (
                  <View
                    role="button"
                    testID={"station-category-" + c().id}
                    accessibilityLabel={"Route " + c().name}
                    onPress={() => toggleCategory(c().id)}
                    class={categoryIDs().includes(c().id) ? look.chip.on : look.chip.off}
                  >
                    <Text class={"text-base font-medium " + (categoryIDs().includes(c().id) ? look.text.onAccent : look.text.primary)}>
                      {c().name}
                      {claimedBy(c().id, editingID()) !== ""
                        ? " · " + claimedBy(c().id, editingID())
                        : ""}
                    </Text>
                  </View>
                )}
              </Each>
            </View>
          </View>
          <View class="gap-2">
            <Text class={"text-sm font-medium " + look.text.secondary}>Chefs</Text>
            <Text class={"text-sm " + look.text.muted}>
              Chefs see this station's items on the kitchen display.
            </Text>
            <If when={chefs().length === 0}>
              <Text testID="station-no-chefs" class={"text-base " + look.text.secondary}>
                No active chef accounts yet. Add a chef under Staff first.
              </Text>
            </If>
            <View class="flex-row flex-wrap gap-2">
              <Each of={chefs()} key={(m: any) => String(m.id)}>
                {(m: any) => (
                  <View
                    role="button"
                    testID={"station-chef-" + m().id}
                    accessibilityLabel={"Assign " + m().name}
                    onPress={() => toggleChef(m().id)}
                    class={chefIDs().includes(m().id) ? look.chip.on : look.chip.off}
                  >
                    <Text class={"text-base font-medium " + (chefIDs().includes(m().id) ? look.text.onAccent : look.text.primary)}>
                      {m().name}
                    </Text>
                  </View>
                )}
              </Each>
            </View>
          </View>
          <View class="flex-row justify-end gap-2">
            <View role="button" testID="station-cancel" accessibilityLabel="Cancel" onPress={() => formOpen.set(false)} class={look.button.secondary}>
              <Text class={"text-base font-medium " + look.text.primary}>Cancel</Text>
            </View>
            <View role="button" testID="station-save" accessibilityLabel="Save station" onPress={saveForm} class={look.button.primary}>
              <Text class={"text-base font-medium " + look.text.onAccent}>Save station</Text>
            </View>
          </View>
        </View>
      </If>
    </View>
  );
}
