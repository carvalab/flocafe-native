import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import { deleteCounter, getCounters, saveCounter, setMultiCounter } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const switchRow = "min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row;

const fieldLabel = "text-sm font-medium " + look.text.secondary;

const roles = [
  { value: "ordering", label: "Ordering" },
  { value: "payment", label: "Payment" },
  { value: "combined", label: "Ordering and payment" },
];

const card = "gap-4 p-5 " + look.card;
const field = "py-3 " + look.input;
const actionLink = "min-h-11 justify-center px-3 py-3 " + look.row;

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
    <View testID="counters-section" class="max-w-2xl gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="counters-error" text={error()} />
      </If>
      <View class={card}>
        <View class="flex-row items-center justify-between gap-3">
          <View class="flex-1 gap-1">
            <Text class={"text-xl font-semibold " + look.text.primary}>Named counters</Text>
            <Text class={"text-sm " + look.text.secondary}>Separate ordering and payment counters on one store.</Text>
          </View>
          <If when={status() !== ""}>
            <Text testID="counters-status" class={"text-base " + look.text.secondary}>{status()}</Text>
          </If>
          <View
            role="button"
            testID="counters-enabled"
            accessibilityLabel="Named counters"
            onPress={() => run(() => setMultiCounter(currentUserID(), !enabled()), "Saved")}
            class={"min-h-11 px-4 " + (enabled() ? look.chip.on : look.chip.off)}
          >
            <Text testID="counters-enabled-state" class={"text-base font-medium " + (enabled() ? look.text.onAccent : look.text.primary)}>
              {enabled() ? "On" : "Off"}
            </Text>
          </View>
        </View>
      </View>

      <If when={enabled()}>
        <View class={card}>
          <View class="flex-row items-center justify-between">
            <Text class={"text-base font-semibold " + look.text.primary}>Counters</Text>
            <View
              role="button"
              testID="counters-add"
              accessibilityLabel="Add counter"
              onPress={openAdd}
              class={"min-h-12 px-4 " + look.button.secondary}
            >
              <Text class={"text-base " + look.text.primary}>Add counter</Text>
            </View>
          </View>
          <If when={counters().length === 0}>
            <Text testID="counters-empty" class={"text-base " + look.text.secondary}>No counters yet.</Text>
          </If>
          <Each of={counters()} key={(c: any) => c.id}>
            {(c: any) => (
              <View class={switchRow}>
                <View class="flex-1 gap-1">
                  <Text class={"text-base " + look.text.primary}>{c().name}</Text>
                  <Text class={"text-sm " + look.text.secondary}>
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
                  <Text class={"text-base " + look.accent.text}>Edit</Text>
                </View>
                <View
                  role="button"
                  testID={"counter-delete-" + c().id}
                  accessibilityLabel={"Delete " + c().name}
                  onPress={() => run(() => deleteCounter(currentUserID(), c().id), "Deleted")}
                  class={actionLink}
                >
                  <Text class={"text-base " + look.text.danger}>Delete</Text>
                </View>
              </View>
            )}
          </Each>

          <If when={formOpen()}>
            <View class={look.separator} />
            <View class="gap-2">
              <Text class={fieldLabel}>Counter name</Text>
              <Input
                class={field}
                testID="counter-name"
                value={name()}
                onChange={({ value }: any) => name.set(value)}
              />
              <Text class={fieldLabel}>Role</Text>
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
                class={switchRow}
              >
                <Text class={"text-base " + look.text.primary}>Active</Text>
                <Text testID="counter-active-state" class={"text-base font-medium " + (active() ? look.accent.text : look.text.muted)}>
                  {active() ? "On" : "Off"}
                </Text>
              </View>
              <View class="flex-row justify-end gap-3">
                <View
                  role="button"
                  testID="counter-cancel"
                  accessibilityLabel="Cancel"
                  onPress={() => formOpen.set(false)}
                  class={"min-h-12 px-4 " + look.button.secondary}
                >
                  <Text class={"text-base " + look.text.primary}>Cancel</Text>
                </View>
                <View
                  role="button"
                  testID="counter-save"
                  accessibilityLabel="Save"
                  onPress={saveForm}
                  class={"min-h-12 px-4 " + look.button.primary}
                >
                  <Text class={"text-base font-medium " + look.text.onAccent}>Save</Text>
                </View>
              </View>
            </View>
          </If>
        </View>
      </If>
    </View>
  );
}
