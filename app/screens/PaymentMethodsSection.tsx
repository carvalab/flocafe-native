import { signal, Text, View } from "nsgo";
import { deletePaymentMethod, listPaymentMethods, savePaymentMethod } from "app/payments";
import { setSplitChecksEnabled, splitChecksEnabled } from "app/settings";
import { currentUserID } from "../ui/session";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { Field } from "../ui/Field";
import { look } from "../ui/look";
import { Section } from "../ui/Section";

export function PaymentMethodsSection() {
  const methods = signal<any[]>([]);
  const newName = signal("");
  const editingID = signal(0);
  const editName = signal("");
  const editActive = signal(true);
  const error = signal("");
  const status = signal("");
  const splitChecks = signal(false);

  // Runs one action: its refusal shows in the banner, done in the title row.
  const run = (action: () => void, done = "") => {
    try {
      error.set("");
      status.set("");
      action();
      status.set(done);
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const load = () => {
    methods.set(listPaymentMethods(currentUserID()));
    splitChecks.set(Boolean(splitChecksEnabled(currentUserID())));
  };

  const save = (id: number, name: string, active: boolean, sortOrder = 0) => {
    savePaymentMethod(currentUserID(), { id, name, active, sortOrder });
    load();
  };

  run(load);

  const toggleSplitChecks = () =>
    run(() => {
      setSplitChecksEnabled(currentUserID(), !splitChecks());
      splitChecks.set(!splitChecks());
    }, "Saved");

  const startEdit = (m: any) =>
    run(() => {
      editingID.set(m.id);
      editName.set(m.name);
      editActive.set(Boolean(m.active));
    });

  const remove = (m: any) =>
    run(() => {
      deletePaymentMethod(currentUserID(), m.id);
      load();
    }, "Deleted");

  const add = () =>
    run(() => {
      save(0, newName(), true);
      newName.set("");
    }, "Added");

  const saveEdit = (m: any) =>
    run(() => {
      save(m.id, editName(), editActive(), m.sortOrder);
      editingID.set(0);
    }, "Saved");

  const toggle = (m: any) => run(() => save(m.id, m.name, !m.active, m.sortOrder));

  return (
    <View testID="payment-methods-section" class="max-w-2xl">
      <Section
        title="Payment methods"
        detail="Custom methods appear with Cash and Card in the payment step."
        status={status()}
        statusTestID="payment-status"
      >
        <If when={error() !== ""}>
          <ErrorBanner testID="payment-error" text={error()} />
        </If>

        <View class={"flex-row items-center justify-between gap-3 px-4 py-3 " + look.well}>
          <View class="flex-1 gap-1">
            <Text class="text-base">Split checks</Text>
            <Text class="text-sm text-text-secondary">Divide a bill into guest checks by item.</Text>
          </View>
          <Chip
            testID="split-checks-toggle"
            stateTestID="split-checks-state"
            accessibilityLabel="Toggle split checks"
            selected={splitChecks()}
            onPress={toggleSplitChecks}
          >
            {splitChecks() ? "Enabled" : "Hidden"}
          </Chip>
        </View>

        <View class="flex-row items-end gap-2">
          <View class="flex-1">
            <Field
              label="New method"
              testID="payment-new-name"
              value={newName()}
              placeholder="e.g. UPI, Voucher"
              onChange={({ value }) => newName.set(value)}
            />
          </View>
          <Button testID="payment-add" onPress={add}>Add method</Button>
        </View>

        <If when={methods().length === 0}>
          <Text testID="payment-empty" class="text-sm text-text-secondary">No custom payment methods yet.</Text>
        </If>

        <View class="gap-2">
          <Each of={methods()} key={(m: any) => String(m.id)}>
            {(m: any) => (
              <View class="gap-2 rounded-lg border border-border px-4 py-3">
                <View class="flex-row items-center justify-between">
                  <View class="flex-1 gap-1">
                    <Text class="text-lg">{m().name}</Text>
                    <Text class="text-xs text-text-muted">
                      {m().active ? "Enabled" : "Hidden"}
                      {m().usageCount > 0 ? " · " + String(m().usageCount) + " payments" : ""}
                    </Text>
                  </View>
                  <View class="flex-row items-center gap-1">
                    <Button variant="plain" testID={"payment-edit-" + m().id} accessibilityLabel={"Edit " + m().name} onPress={() => startEdit(m())}>Edit</Button>
                    <Button variant="plain" testID={"payment-toggle-" + m().id} accessibilityLabel={"Toggle " + m().name} onPress={() => toggle(m())}>
                      {m().active ? "Hide" : "Show"}
                    </Button>
                    <Button variant="destructive" testID={"payment-delete-" + m().id} onPress={() => remove(m())}>Delete</Button>
                  </View>
                </View>
                <If when={editingID() === m().id}>
                  <View class={"gap-2 p-3 " + look.well}>
                    <Field label="Name" testID="payment-edit-name" value={editName()} onChange={({ value }) => editName.set(value)} />
                    <View class="flex-row items-center justify-between">
                      <Chip
                        testID="payment-edit-visible"
                        accessibilityLabel="Toggle method availability"
                        selected={editActive()}
                        onPress={() => editActive.set(!editActive())}
                      >
                        {editActive() ? "Enabled" : "Hidden"}
                      </Chip>
                      <View class="flex-row gap-2">
                        <Button testID="payment-cancel" onPress={() => editingID.set(0)}>Cancel</Button>
                        <Button variant="primary" testID="payment-save" onPress={() => saveEdit(m())}>Save</Button>
                      </View>
                    </View>
                  </View>
                </If>
              </View>
            )}
          </Each>
        </View>
      </Section>
    </View>
  );
}
