import { signal, Text, View } from "nsgo";
import { Select } from "nsgo/ui";
import { getPosWorkflow, savePosWorkflow } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const autoLockOptions = [
  { value: "0", label: "Off" },
  { value: "1", label: "1 minute" },
  { value: "5", label: "5 minutes" },
  { value: "15", label: "15 minutes" },
  { value: "30", label: "30 minutes" },
];
const refundWindows = [
  { value: "30m", label: "30 minutes" },
  { value: "1h", label: "1 hour" },
  { value: "2h", label: "2 hours" },
  { value: "4h", label: "4 hours" },
  { value: "same_business_day", label: "Same business day" },
];

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const row = "min-h-12 flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";

export function PosWorkflowSettingsTab() {
  const autoLock = signal("0");
  const scheduled = signal(false);
  const refundManager = signal(true);
  const refundWindow = signal("1h");
  const status = signal("");
  const error = signal("");

  const apply = (p: any) => {
    autoLock.set(p.autoLockMinutes || "0");
    scheduled.set(Boolean(p.scheduledOrdersEnabled));
    refundManager.set(p.refundManagerEnabled !== false);
    refundWindow.set(p.refundManagerWindow || "1h");
  };

  try {
    apply(getPosWorkflow(currentUserID()));
  } catch (e: any) {
    error.set(errorText(e));
  }

  const save = (next: any) => {
    try {
      error.set("");
      status.set("");
      apply(savePosWorkflow(currentUserID(), next));
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const current = () => ({
    autoLockMinutes: autoLock(),
    scheduledOrdersEnabled: scheduled(),
    refundManagerEnabled: refundManager(),
    refundManagerWindow: refundWindow(),
  });

  return (
    <View testID="pos-workflow-section" class="gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="pos-workflow-error" text={error()} />
      </If>
      <View class={card}>
        <View class="flex-row items-center justify-between">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">POS workflow</Text>
          <If when={status() !== ""}>
            <Text testID="pos-workflow-status" class="text-base text-zinc-500">{status()}</Text>
          </If>
        </View>
        <View class="gap-1">
          <Text class="text-base text-zinc-500">Lock the screen after</Text>
          <Select
            style={{ height: 48, fontSize: 16 } as any}
            testID="pos-auto-lock"
            options={autoLockOptions}
            value={autoLock()}
            onChange={({ value }: any) => save({ ...current(), autoLockMinutes: value })}
          />
        </View>
        <View
          role="button"
          testID="pos-scheduled-orders"
          accessibilityLabel="Scheduled orders"
          onPress={() => save({ ...current(), scheduledOrdersEnabled: !scheduled() })}
          class={row}
        >
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-900 dark:text-zinc-100">Scheduled orders</Text>
            <Text class="text-sm text-zinc-500">Take orders for a later time.</Text>
          </View>
          <Text testID="pos-scheduled-orders-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
            {scheduled() ? "On" : "Off"}
          </Text>
        </View>
      </View>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Refunds</Text>
        <Text class="text-base text-zinc-500">The owner can always refund. Staff need a manager inside the window.</Text>
        <View
          role="button"
          testID="pos-refund-manager"
          accessibilityLabel="Manager refunds"
          onPress={() => save({ ...current(), refundManagerEnabled: !refundManager() })}
          class={row}
        >
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-900 dark:text-zinc-100">Manager refunds</Text>
            <Text class="text-sm text-zinc-500">A manager approves a staff refund.</Text>
          </View>
          <Text testID="pos-refund-manager-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
            {refundManager() ? "On" : "Off"}
          </Text>
        </View>
        <View class="gap-1">
          <Text class="text-base text-zinc-500">Refund window</Text>
          <Select
            style={{ height: 48, fontSize: 16 } as any}
            testID="pos-refund-window"
            options={refundWindows}
            value={refundWindow()}
            onChange={({ value }: any) => save({ ...current(), refundManagerWindow: value })}
          />
        </View>
      </View>
    </View>
  );
}
