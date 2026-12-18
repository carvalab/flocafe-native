import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import { deleteCounter, getCounters, saveCounter, setMultiCounter } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const roles = [
  { value: "ordering", label: "Ordering" },
  { value: "payment", label: "Payment" },
  { value: "combined", label: "Ordering and payment" },
];

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";
const actionLink =
  "min-h-11 justify-center rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800";

export function CountersSettingsTab() {
  const enabled = signal(false);
  const counters = signal<any[]>([]);
  const editingID = signal("");
  const editingSort = signal(0);
  const name = signal("");
  const role = signal("ordering");
  const active = signal(true);
  const formOpen = signal(false);
  const status = signal("");
  const error = signal("");

  const apply = (st: any) => {
    enabled.set(Boolean(st.enabled));
    counters.set(st.counters || []);
  };

  try {
    apply(getCounters(currentUserID()));
  } catch (e: any) {
    error.set(errorText(e));
  }

  const run = (fn: () => any, note: string) => {
    try {
      error.set("");
      status.set("");
      apply(fn());
      status.set(note);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const openAdd = () => {
    editingID.set("");
    editingSort.set(counters().length * 10);
    name.set("");
    role.set("ordering");
    active.set(true);
    formOpen.set(true);
  };

  const openEdit = (c: any) => {
    editingID.set(c.id);
    editingSort.set(c.sortOrder || 0);
    name.set(c.name);
    role.set(c.role);
    active.set(Boolean(c.isActive));
    formOpen.set(true);
  };

  const saveForm = () => {
    run(
      () =>
        saveCounter(currentUserID(), {
          id: editingID(),
          name: name(),
          role: role(),
          isActive: active(),
          sortOrder: editingSort(),
        }),
      "Saved",
    );
    if (error() === "") formOpen.set(false);
  };

  return (
    <View testID="counters-section" class="gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="counters-error" text={error()} />
      </If>
      <View class={card}>
        <View class="flex-row items-center justify-between gap-3">
          <View class="flex-1 gap-1">
            <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Named counters</Text>
            <Text class="text-base text-zinc-500">Separate ordering and payment counters on one store.</Text>
          </View>
          <If when={status() !== ""}>
            <Text testID="counters-status" class="text-base text-zinc-500">{status()}</Text>
          </If>
          <View
            role="button"
            testID="counters-enabled"
            accessibilityLabel="Named counters"
            onPress={() => run(() => setMultiCounter(currentUserID(), !enabled()), "Saved")}
            class="min-h-12 justify-center rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800"
          >
            <Text testID="counters-enabled-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
              {enabled() ? "On" : "Off"}
            </Text>
          </View>
        </View>
      </View>

      <If when={enabled()}>
        <View class={card}>
          <View class="flex-row items-center justify-between">
            <Text class="text-lg font-semibold text-zinc-900 dark:text-zinc-100">Counters</Text>
            <Button
              testID="counters-add"
              text="Add counter"
              variant="secondary"
              style={{ height: 44 }}
              textStyle={{ fontSize: 15 } as any}
              onPress={openAdd}
            />
          </View>
          <If when={counters().length === 0}>
            <Text testID="counters-empty" class="text-base text-zinc-500">No counters yet.</Text>
          </If>
          <Each of={counters()} key={(c: any) => c.id}>
            {(c: any) => (
              <View class="flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 dark:border-zinc-800">
                <View class="flex-1 gap-1">
                  <Text class="text-base text-zinc-900 dark:text-zinc-100">{c().name}</Text>
                  <Text class="text-sm text-zinc-500">
                    {c().role === "combined" ? "Ordering and payment" : c().role === "payment" ? "Payment" : "Ordering"}
                    {" · "}
                    {c().isActive ? "Active" : "Inactive"}
                  </Text>
                </View>
                <View
                  role="button"
                  testID={"counter-edit-" + c().id}
                  accessibilityLabel={"Edit " + c().name}
                  onPress={() => openEdit(c())}
                  class={actionLink}
                >
                  <Text class="text-base text-zinc-700 dark:text-zinc-200">Edit</Text>
                </View>
                <View
                  role="button"
                  testID={"counter-delete-" + c().id}
                  accessibilityLabel={"Delete " + c().name}
                  onPress={() => run(() => deleteCounter(currentUserID(), c().id), "Deleted")}
                  class={actionLink}
                >
                  <Text class="text-base text-red-600">Delete</Text>
                </View>
              </View>
            )}
          </Each>

          <If when={formOpen()}>
            <View class="gap-2 border-t border-zinc-200 pt-3 dark:border-zinc-800">
              <Text class="text-base text-zinc-500">Counter name</Text>
              <Input
                class={field}
                testID="counter-name"
                value={name()}
                onChange={({ value }: any) => name.set(value)}
              />
              <Text class="text-base text-zinc-500">Role</Text>
              <Select
                style={{ height: 48, fontSize: 16 } as any}
                testID="counter-role"
                options={roles}
                value={role()}
                onChange={({ value }: any) => role.set(value)}
              />
              <View
                role="button"
                testID="counter-active"
                accessibilityLabel="Counter active"
                onPress={() => active.set(!active())}
                class="min-h-12 flex-row items-center justify-between"
              >
                <Text class="text-base text-zinc-900 dark:text-zinc-100">Active</Text>
                <Text testID="counter-active-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
                  {active() ? "On" : "Off"}
                </Text>
              </View>
              <View class="flex-row justify-end gap-3">
                <Button
                  testID="counter-cancel"
                  text="Cancel"
                  variant="secondary"
                  style={{ height: 44 }}
                  textStyle={{ fontSize: 15 } as any}
                  onPress={() => formOpen.set(false)}
                />
                <Button
                  testID="counter-save"
                  text="Save"
                  variant="primary"
                  style={{ height: 44 }}
                  textStyle={{ fontSize: 15 } as any}
                  onPress={saveForm}
                />
              </View>
            </View>
          </If>
        </View>
      </If>
    </View>
  );
}
