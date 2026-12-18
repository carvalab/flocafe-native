import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button } from "nsgo/ui";
import { deletePaymentMethod, listPaymentMethods, savePaymentMethod } from "app/payments";
import { setSplitChecksEnabled, splitChecksEnabled } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const actionLink =
  "min-h-11 justify-center rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800";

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
    <View testID="payment-methods-section" class="gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800">
      <View class="flex-row items-center justify-between">
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Payment methods</Text>
        <If when={status() !== ""}>
          <Text testID="payment-status" class="text-base text-zinc-500">{status()}</Text>
        </If>
      </View>
      <Text class="text-base text-zinc-500">
        Custom methods appear with Cash and Card in the payment step.
      </Text>

      <If when={error() !== ""}>
        <ErrorBanner testID="payment-error" text={error()} />
      </If>

      <View class="flex-row items-center justify-between rounded-xl border border-zinc-200 px-4 py-3 dark:border-zinc-800">
        <View class="flex-1 gap-1">
          <Text class="text-base text-zinc-900 dark:text-zinc-100">Split checks</Text>
          <Text class="text-sm text-zinc-500">Divide a bill into guest checks by item.</Text>
        </View>
        <View
          role="button"
          testID="split-checks-toggle"
          accessibilityLabel="Toggle split checks"
          onPress={toggleSplitChecks}
          class={
            splitChecks()
              ? "min-h-11 justify-center rounded-full bg-zinc-900 px-4 py-3 active:opacity-80 dark:bg-zinc-100"
              : "min-h-11 justify-center rounded-full bg-zinc-100 px-4 py-3 active:opacity-80 dark:bg-zinc-800"
          }
        >
          <Text testID="split-checks-state" class={splitChecks() ? "text-base text-white dark:text-zinc-900" : "text-base text-zinc-700 dark:text-zinc-200"}>
            {splitChecks() ? "Enabled" : "Hidden"}
          </Text>
        </View>
      </View>

      <View class="flex-row items-end gap-2">
        <View class="flex-1 gap-1">
          <Text class="text-base text-zinc-500">New method</Text>
          <Input
            class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
            testID="payment-new-name"
            value={newName()}
            placeholder="e.g. UPI, Voucher"
            onChange={({ value }: any) => newName.set(value)}
          />
        </View>
        <Button testID="payment-add" text="Add method" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={add} />
      </View>

      <If when={methods().length === 0}>
        <Text testID="payment-empty" class="text-base text-zinc-500">
          No custom payment methods yet.
        </Text>
      </If>

      <View class="gap-2">
        <Each of={methods()} key={(m: any) => String(m.id)}>
          {(m: any) => (
            <View class="gap-2 rounded-xl border border-zinc-200 px-4 py-3 dark:border-zinc-800">
              <View class="flex-row items-center justify-between">
                <View class="flex-1 gap-1">
                  <Text class="text-lg text-zinc-900 dark:text-zinc-100">{m().name}</Text>
                  <Text class="text-xs text-zinc-500">
                    {m().active ? "Enabled" : "Hidden"}
                    {m().usageCount > 0 ? " · " + String(m().usageCount) + " payments" : ""}
                  </Text>
                </View>
                <View class="flex-row items-center gap-1">
                  <View role="button" testID={"payment-edit-" + m().id} accessibilityLabel={"Edit " + m().name} onPress={() => startEdit(m())} class={actionLink}>
                    <Text class="text-base text-zinc-600 dark:text-zinc-300">Edit</Text>
                  </View>
                  <View role="button" testID={"payment-toggle-" + m().id} accessibilityLabel={"Toggle " + m().name} onPress={() => toggle(m())} class={actionLink}>
                    <Text class="text-base text-zinc-600 dark:text-zinc-300">{m().active ? "Hide" : "Show"}</Text>
                  </View>
                  <Button
                    testID={"payment-delete-" + m().id}
                    text="Delete"
                    variant="danger"
                    style={{ height: 44 }}
                    textStyle={{ fontSize: 16 } as any}
                    onPress={() => remove(m())}
                  />
                </View>
              </View>
              <If when={editingID() === m().id}>
                <View class="gap-2 rounded-lg bg-zinc-50 p-2 dark:bg-zinc-900">
                  <Input
                    class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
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
                      class="min-h-11 justify-center rounded-full bg-zinc-100 px-4 py-3 active:opacity-70 dark:bg-zinc-800"
                    >
                      <Text class="text-base text-zinc-700 dark:text-zinc-200">
                        {editActive() ? "Enabled" : "Hidden"}
                      </Text>
                    </View>
                    <View class="flex-row gap-2">
                      <Button testID="payment-cancel" text="Cancel" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => editingID.set(0)} />
                      <Button testID="payment-save" text="Save" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => saveEdit(m())} />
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
