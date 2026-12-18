import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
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

const actionLink =
  "min-h-11 justify-center rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800";
const chipOn =
  "min-h-11 justify-center rounded-full border border-zinc-900 bg-zinc-900 px-4 py-2 dark:border-zinc-100 dark:bg-zinc-100";
const chipOff =
  "min-h-11 justify-center rounded-full border border-zinc-200 px-4 py-2 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";
const chipOnText = "text-base text-zinc-50 dark:text-zinc-900";
const chipOffText = "text-base text-zinc-700 dark:text-zinc-200";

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
    <View
      testID="stations-section"
      class="gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800"
    >
      <View class="flex-row items-center justify-between">
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Kitchen stations</Text>
        <If when={status() !== ""}>
          <Text testID="stations-status" class="text-base text-zinc-500">
            {status()}
          </Text>
        </If>
      </View>
      <Text class="text-base text-zinc-500">
        Kitchen tickets split by station. Each station prints on its own printer.
      </Text>

      <If when={error() !== ""}>
        <ErrorBanner testID="stations-error" text={error()} />
      </If>

      <View class="gap-1">
        <Text class="text-base text-zinc-500">Kitchen ticket language</Text>
        <Select
          style={{ height: 48, fontSize: 16 } as any}
          testID="kot-language"
          options={languageOptions()}
          value={kotLanguage()}
          onChange={({ value }: any) => changeLanguage(value)}
        />
      </View>

      <View class="flex-row items-center justify-between border-t border-zinc-200 pt-3 dark:border-zinc-800">
        <Text class="text-base text-zinc-500">Stations</Text>
        <Button
          testID="station-add"
          text="Add station"
          variant="secondary"
          style={{ height: 44 }}
          textStyle={{ fontSize: 16 } as any}
          onPress={openAdd}
        />
      </View>

      <If when={stations().length === 0}>
        <Text testID="stations-empty" class="text-base text-zinc-500">
          No stations yet. All kitchen tickets print on the default printer.
        </Text>
      </If>

      <View class="gap-2">
        <Each of={stations()} key={(s: any) => String(s.id)}>
          {(s: any) => (
            <View class="gap-2 rounded-xl border border-zinc-200 px-4 py-3 dark:border-zinc-800">
              <View class="flex-row items-center justify-between">
                <View class="flex-1 gap-1">
                  <Text class="text-lg text-zinc-900 dark:text-zinc-100">{s().name}</Text>
                  <Text class="text-xs text-zinc-500">{stationSubtitle(s())}</Text>
                  <If when={assignedChefNames(s()).length > 0}>
                    <Text testID={"station-chefs-" + s().id} class="text-xs text-zinc-500">
                      {"Chefs: " + assignedChefNames(s()).join(", ")}
                    </Text>
                  </If>
                </View>
                <View class="flex-row items-center gap-1">
                  <View
                    role="button"
                    testID={"station-edit-" + s().id}
                    accessibilityLabel={"Edit " + s().name}
                    onPress={() => openEdit(s())}
                    class={actionLink}
                  >
                    <Text class="text-base text-zinc-600 dark:text-zinc-300">Edit</Text>
                  </View>
                  <Button
                    testID={"station-delete-" + s().id}
                    text="Delete"
                    variant="danger"
                    style={{ height: 44 }}
                    textStyle={{ fontSize: 16 } as any}
                    onPress={() => {
                      error.set("");
                      status.set("");
                      deleteID.set(s().id);
                      formOpen.set(false);
                    }}
                  />
                </View>
              </View>
              <If when={deleteID() === s().id}>
                <View class="flex-row items-center justify-between rounded-lg bg-zinc-50 px-3 py-2 dark:bg-zinc-900">
                  <Text class="text-base text-zinc-700 dark:text-zinc-200">
                    Delete {s().name}?
                  </Text>
                  <View class="flex-row gap-2">
                    <Button
                      testID="station-delete-cancel"
                      text="Cancel"
                      variant="secondary"
                      style={{ height: 44 }}
                      textStyle={{ fontSize: 16 } as any}
                      onPress={() => deleteID.set("")}
                    />
                    <Button
                      testID="station-delete-confirm"
                      text="Delete"
                      variant="danger"
                      style={{ height: 44 }}
                      textStyle={{ fontSize: 16 } as any}
                      onPress={() => remove(s().id)}
                    />
                  </View>
                </View>
              </If>
            </View>
          )}
        </Each>
      </View>

      <If when={formOpen()}>
        <View class="gap-3 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-900">
          <Text class="text-lg font-medium text-zinc-900 dark:text-zinc-100">
            {editingID() === "" ? "New station" : "Edit station"}
          </Text>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Station name</Text>
            <Input
              class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
              testID="station-name"
              value={name()}
              placeholder="e.g. Grill, Bar"
              onChange={({ value }: any) => name.set(value)}
            />
          </View>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Station printer</Text>
            <Select
              style={{ height: 48, fontSize: 16 } as any}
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
            <Text class="text-base text-zinc-500">Categories</Text>
            <Text class="text-sm text-zinc-500">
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
                    class={categoryIDs().includes(c().id) ? chipOn : chipOff}
                  >
                    <Text class={categoryIDs().includes(c().id) ? chipOnText : chipOffText}>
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
            <Text class="text-base text-zinc-500">Chefs</Text>
            <Text class="text-sm text-zinc-500">
              Chefs see this station's items on the kitchen display.
            </Text>
            <If when={chefs().length === 0}>
              <Text testID="station-no-chefs" class="text-base text-zinc-500">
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
                    class={chefIDs().includes(m().id) ? chipOn : chipOff}
                  >
                    <Text class={chefIDs().includes(m().id) ? chipOnText : chipOffText}>
                      {m().name}
                    </Text>
                  </View>
                )}
              </Each>
            </View>
          </View>
          <View class="flex-row justify-end gap-2">
            <Button
              testID="station-cancel"
              text="Cancel"
              variant="secondary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={() => formOpen.set(false)}
            />
            <Button
              testID="station-save"
              text="Save station"
              variant="primary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={saveForm}
            />
          </View>
        </View>
      </If>
    </View>
  );
}
