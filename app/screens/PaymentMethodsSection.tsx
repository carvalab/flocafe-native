import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button } from "nsgo/ui";
import { deletePaymentMethod, listPaymentMethods, savePaymentMethod } from "app/payments";
import { setSplitChecksEnabled, splitChecksEnabled } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const fieldLabel = "text-sm font-medium " + look.text.secondary;

const actionLink = "min-h-11 justify-center px-3 py-3 " + look.row;

export function PaymentMethodsSection() {
  const methods = signal<any[]>([]);
  const newName = signal("");
  const editingID = signal(0);
  const editName = signal("");
  const editActive = signal(true);
  const error = signal("");
  const status = signal("");
  const splitChecks = signal(false);

  const load = () => {
    try {
      methods.set(listPaymentMethods(currentUserID()));
      splitChecks.set(Boolean(splitChecksEnabled(currentUserID())));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const toggleSplitChecks = () => {
    try {
      error.set("");
      status.set("");
      setSplitChecksEnabled(currentUserID(), !splitChecks());
      splitChecks.set(!splitChecks());
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  try {
    load();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const add = () => {
    try {
      error.set("");
      status.set("");
      savePaymentMethod(currentUserID(), { id: 0, name: newName(), active: true, sortOrder: 0 });
      newName.set("");
      load();
      status.set("Added");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const startEdit = (m: any) => {
    error.set("");
    status.set("");
    editingID.set(m.id);
    editName.set(m.name);
    editActive.set(Boolean(m.active));
  };

  const saveEdit = (m: any) => {
    try {
      error.set("");
      status.set("");
      savePaymentMethod(currentUserID(), {
        id: m.id,
        name: editName(),
        active: editActive(),
        sortOrder: m.sortOrder ?? 0,
      });
      editingID.set(0);
      load();
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const toggle = (m: any) => {
    try {
      error.set("");
      status.set("");
      savePaymentMethod(currentUserID(), {
        id: m.id,
        name: m.name,
        active: !m.active,
        sortOrder: m.sortOrder ?? 0,
      });
      load();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const remove = (m: any) => {
    try {
      error.set("");
      status.set("");
      deletePaymentMethod(currentUserID(), m.id);
      load();
      status.set("Deleted");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="payment-methods-section" class={"max-w-2xl gap-4 p-5 " + look.card}>
      <View class="flex-row items-center justify-between">
        <Text class={"text-xl font-semibold " + look.text.primary}>Payment methods</Text>
        <If when={status() !== ""}>
          <Text testID="payment-status" class={"text-base " + look.text.secondary}>{status()}</Text>
        </If>
      </View>
      <Text class={"text-sm " + look.text.secondary}>
        Custom methods appear with Cash and Card in the payment step.
      </Text>

      <If when={error() !== ""}>
        <ErrorBanner testID="payment-error" text={error()} />
      </If>

      <View class={"flex-row items-center justify-between gap-3 px-4 py-3 " + look.well}>
        <View class="flex-1 gap-1">
          <Text class={"text-base " + look.text.primary}>Split checks</Text>
          <Text class={"text-sm " + look.text.secondary}>Divide a bill into guest checks by item.</Text>
        </View>
        <View
          role="button"
          testID="split-checks-toggle"
          accessibilityLabel="Toggle split checks"
          onPress={toggleSplitChecks}
          class={"min-h-11 px-4 " + (splitChecks() ? look.chip.on : look.chip.off)}
        >
          <Text testID="split-checks-state" class={"text-base font-medium " + (splitChecks() ? look.text.onAccent : look.text.primary)}>
            {splitChecks() ? "Enabled" : "Hidden"}
          </Text>
        </View>
      </View>

      <View class="flex-row items-end gap-2">
        <View class="flex-1 gap-1">
          <Text class={fieldLabel}>New method</Text>
          <Input
            class={"py-3 " + look.input}
            testID="payment-new-name"
            value={newName()}
            placeholder="e.g. UPI, Voucher"
            onChange={({ value }: any) => newName.set(value)}
          />
        </View>
        <View
          role="button"
          testID="payment-add"
          accessibilityLabel="Add method"
          onPress={add}
          class={"min-h-12 px-4 " + look.button.secondary}
        >
          <Text class={"text-base " + look.text.primary}>Add method</Text>
        </View>
      </View>

      <If when={methods().length === 0}>
        <Text testID="payment-empty" class={"text-sm " + look.text.secondary}>
          No custom payment methods yet.
        </Text>
      </If>

      <View class="gap-2">
        <Each of={methods()} key={(m: any) => String(m.id)}>
          {(m: any) => (
            <View class={"gap-2 rounded-lg border border-[#000000]/10 px-4 py-3 dark:border-[#ffffff]/10"}>
              <View class="flex-row items-center justify-between">
                <View class="flex-1 gap-1">
                  <Text class={"text-lg " + look.text.primary}>{m().name}</Text>
                  <Text class={"text-xs " + look.text.muted}>
                    {m().active ? "Enabled" : "Hidden"}
                    {m().usageCount > 0 ? " · " + String(m().usageCount) + " payments" : ""}
                  </Text>
                </View>
                <View class="flex-row items-center gap-1">
                  <View role="button" testID={"payment-edit-" + m().id} accessibilityLabel={"Edit " + m().name} onPress={() => startEdit(m())} class={actionLink}>
                    <Text class={"text-base " + look.accent.text}>Edit</Text>
                  </View>
                  <View role="button" testID={"payment-toggle-" + m().id} accessibilityLabel={"Toggle " + m().name} onPress={() => toggle(m())} class={actionLink}>
                    <Text class={"text-base " + look.text.secondary}>{m().active ? "Hide" : "Show"}</Text>
                  </View>
                  <View
                    role="button"
                    testID={"payment-delete-" + m().id}
                    accessibilityLabel="Delete"
                    onPress={() => remove(m())}
                    class={"min-h-11 px-4 " + look.button.destructive}
                  >
                    <Text class={"text-base font-medium " + look.text.onAccent}>Delete</Text>
                  </View>
                </View>
              </View>
              <If when={editingID() === m().id}>
                <View class={"gap-2 p-3 " + look.well}>
                  <Input
                    class={"py-3 " + look.input}
                    testID="payment-edit-name"
                    value={editName()}
                    onChange={({ value }: any) => editName.set(value)}
                  />
                  <View class="flex-row items-center justify-between">
                    <View
                      role="button"
                      testID="payment-edit-visible"
                      accessibilityLabel="Toggle method availability"
                      onPress={() => editActive.set(!editActive())}
                      class={"min-h-11 px-4 " + (editActive() ? look.chip.on : look.chip.off)}
                    >
                      <Text class={"text-base font-medium " + (editActive() ? look.text.onAccent : look.text.primary)}>
                        {editActive() ? "Enabled" : "Hidden"}
                      </Text>
                    </View>
                    <View class="flex-row gap-2">
                      <View
                        role="button"
                        testID="payment-cancel"
                        accessibilityLabel="Cancel"
                        onPress={() => editingID.set(0)}
                        class={"min-h-12 px-4 " + look.button.secondary}
                      >
                        <Text class={"text-base " + look.text.primary}>Cancel</Text>
                      </View>
                      <View
                        role="button"
                        testID="payment-save"
                        accessibilityLabel="Save"
                        onPress={() => saveEdit(m())}
                        class={"min-h-12 px-4 " + look.button.primary}
                      >
                        <Text class={"text-base font-medium " + look.text.onAccent}>Save</Text>
                      </View>
                    </View>
                  </View>
                </View>
              </If>
            </View>
          )}
        </Each>
      </View>
    </View>
  );
}
