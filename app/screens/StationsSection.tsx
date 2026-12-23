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
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { Field } from "../ui/Field";
import { look } from "../ui/look";

const field = look.input + " min-h-11 py-3";

// The three choices and their words are FloCafe's (RoutingModeCards.tsx).
const modes = [
  { id: "selected", title: "Only what I pick", hint: "Choose categories or single items. The same one can be picked at several stations." },
  { id: "all", title: "Every item", hint: "Prints the full order here, even if another station prints it too." },
  { id: "rest", title: "Everything else", hint: "Prints anything that no other station picked." },
];

const toggled = (ids: string[], id: string) => (ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id]);

export function StationsSection() {
  const stations = signal<any[]>([]);
  const printers = signal<any[]>([]);
  const categories = signal<any[]>([]);
  const products = signal<any[]>([]);
  const staff = signal<any[]>([]);
  const kotLanguage = signal("inherit");
  const languages = signal<any[]>([]);
  const formOpen = signal(false);
  const editingID = signal("");
  const editingSort = signal(0);
  const name = signal("");
  const printerID = signal("");
  const mode = signal("selected");
  const categoryIDs = signal<string[]>([]);
  const productIDs = signal<string[]>([]);
  const itemSearch = signal("");
  const chefIDs = signal<string[]>([]);
  const deleteID = signal("");
  const error = signal("");
  const status = signal("");

  const load = () => {
    stations.set(listStations(currentUserID()));
    printers.set(listStationPrinters(currentUserID()));
    const catalog = listCatalog(currentUserID());
    categories.set(catalog.categories || []);
    products.set(catalog.products || []);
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

  const nameIn = (list: any[], id: string) => {
    const found = list.find((x: any) => x.id === id);
    return found ? found.name : id;
  };

  const alsoAt = (list: "categoryIDs" | "productIDs", id: string) => {
    const others = stations().filter((s: any) => s.id !== editingID() && (s[list] || []).includes(id));
    return others.length === 0 ? "" : " · also at " + others.map((s: any) => s.name).join(", ");
  };

  // Picked items stay in view; the search adds the first matches.
  const itemChoices = () => {
    const q = itemSearch().trim().toLowerCase();
    const found = q === "" ? [] : products().filter((p: any) => p.active && !productIDs().includes(p.id) && p.name.toLowerCase().includes(q));
    return [...productIDs(), ...found.slice(0, 12).map((p: any) => p.id)];
  };

  const stationSubtitle = (s: any) => {
    const picks = [
      ...(s.categoryIDs || []).map((id: string) => nameIn(categories(), id)),
      ...(s.productIDs || []).map((id: string) => nameIn(products(), id)),
    ];
    const what = s.routingMode === "selected" ? picks.join(", ") : modes.find((m) => m.id === s.routingMode)?.title;
    const printer = printers().find((p: any) => p.id === s.printerID);
    return what + " · " + (printer ? printer.name : "Default printer");
  };

  const openAdd = () => {
    error.set("");
    status.set("");
    editingID.set("");
    editingSort.set(0);
    name.set("");
    printerID.set("");
    mode.set("selected");
    categoryIDs.set([]);
    productIDs.set([]);
    itemSearch.set("");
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
    mode.set(s.routingMode);
    categoryIDs.set(s.categoryIDs || []);
    productIDs.set(s.productIDs || []);
    itemSearch.set("");
    chefIDs.set(
      (s.users || []).filter((u: any) => u.role === "chef").map((u: any) => u.id),
    );
    deleteID.set("");
    formOpen.set(true);
  };

  const saveForm = () => {
    try {
      error.set("");
      status.set("");
      const saved = saveStation(currentUserID(), {
        id: editingID(),
        name: name(),
        description: "",
        routingMode: mode(),
        categoryIDs: categoryIDs(),
        productIDs: productIDs(),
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
          <Button variant="secondary" testID="station-add" accessibilityLabel="Add station" onPress={openAdd}>
            Add station
          </Button>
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
                  <Button
                    variant="link"
                    testID={"station-edit-" + s().id}
                    accessibilityLabel={"Edit " + s().name}
                    onPress={() => openEdit(s())}
                  >
                    Edit
                  </Button>
                  <Button
                    variant="destructive"
                    testID={"station-delete-" + s().id}
                    accessibilityLabel="Delete"
                    onPress={() => {
                      error.set("");
                      status.set("");
                      deleteID.set(s().id);
                      formOpen.set(false);
                    }}
                  >
                    Delete
                  </Button>
                </View>
              </View>
              <If when={deleteID() === s().id}>
                <View class={"flex-row items-center justify-between gap-3 rounded-lg border p-3 " + look.danger.soft + " " + look.danger.border}>
                  <Text class={"text-base " + look.text.primary}>Delete {s().name}?</Text>
                  <View class="flex-row gap-2">
                    <Button variant="secondary" testID="station-delete-cancel" accessibilityLabel="Cancel" onPress={() => deleteID.set("")}>
                      Cancel
                    </Button>
                    <Button variant="destructive" testID="station-delete-confirm" accessibilityLabel="Delete" onPress={() => remove(s().id)}>
                      Delete
                    </Button>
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
            <Text class={"text-sm font-medium " + look.text.secondary}>What prints here?</Text>
            <View class="flex-row flex-wrap gap-2">
              <Each of={modes} key={(m: any) => m.id}>
                {(m: any) => (
                  <Chip testID={"station-mode-" + m().id} selected={mode() === m().id} onPress={() => mode.set(m().id)}>
                    {m().title}
                  </Chip>
                )}
              </Each>
            </View>
            <Text class={"text-sm " + look.text.muted}>{modes.find((m) => m.id === mode())?.hint}</Text>
          </View>
          <If when={mode() === "selected"}>
            <View class="gap-2">
              <Text class={"text-sm font-medium " + look.text.secondary}>Categories</Text>
              <View class="flex-row flex-wrap gap-2">
                <Each of={categories()} key={(c: any) => String(c.id)}>
                  {(c: any) => (
                    <Chip
                      testID={"station-category-" + c().id}
                      accessibilityLabel={"Route " + c().name}
                      selected={categoryIDs().includes(c().id)}
                      onPress={() => categoryIDs.set(toggled(categoryIDs(), c().id))}
                    >
                      {c().name + alsoAt("categoryIDs", c().id)}
                    </Chip>
                  )}
                </Each>
              </View>
            </View>
            <View class="gap-2">
              <Field
                label="Single items"
                testID="station-item-search"
                placeholder="Search the menu"
                value={itemSearch()}
                onChange={({ value }) => itemSearch.set(value)}
              />
              <View class="flex-row flex-wrap gap-2">
                <Each of={itemChoices()} key={(id: any) => String(id)}>
                  {(id: any) => (
                    <Chip
                      testID={"station-item-" + id()}
                      accessibilityLabel={"Route " + nameIn(products(), id())}
                      selected={productIDs().includes(id())}
                      onPress={() => productIDs.set(toggled(productIDs(), id()))}
                    >
                      {nameIn(products(), id()) + alsoAt("productIDs", id())}
                    </Chip>
                  )}
                </Each>
              </View>
            </View>
          </If>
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
                  <Chip
                    testID={"station-chef-" + m().id}
                    accessibilityLabel={"Assign " + m().name}
                    selected={chefIDs().includes(m().id)}
                    onPress={() => chefIDs.set(toggled(chefIDs(), m().id))}
                  >
                    {m().name}
                  </Chip>
                )}
              </Each>
            </View>
          </View>
          <View class="flex-row justify-end gap-2">
            <Button variant="secondary" testID="station-cancel" accessibilityLabel="Cancel" onPress={() => formOpen.set(false)}>
              Cancel
            </Button>
            <Button variant="primary" testID="station-save" accessibilityLabel="Save station" onPress={saveForm}>
              Save station
            </Button>
          </View>
        </View>
      </If>
    </View>
  );
}
