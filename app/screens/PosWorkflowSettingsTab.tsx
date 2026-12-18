import { signal, Text, View } from "nsgo";
import { Select } from "nsgo/ui";
import { getPosWorkflow, savePosWorkflow } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const fieldLabel = "text-sm font-medium " + look.text.secondary;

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

const card = "gap-4 p-5 " + look.card;
const row = "min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row;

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
    <View testID="pos-workflow-section" class="max-w-2xl gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="pos-workflow-error" text={error()} />
      </If>
      <View class={card}>
        <View class="flex-row items-center justify-between">
          <Text class={"text-xl font-semibold " + look.text.primary}>POS workflow</Text>
          <If when={status() !== ""}>
            <Text testID="pos-workflow-status" class={"text-base " + look.text.secondary}>{status()}</Text>
          </If>
        </View>
        <View class="gap-2">
          <Text class={fieldLabel}>Lock the screen after</Text>
          <Select
            style={{ height: 48, fontSize: 16 } as any}
            testID="pos-auto-lock"
            options={autoLockOptions}
            value={autoLock()}
            onChange={({ value }: any) => save({ ...current(), autoLockMinutes: value })}
          />
        </View>
        <View class={look.separator} />
        <View
          role="button"
          testID="pos-scheduled-orders"
          accessibilityLabel="Scheduled orders"
          onPress={() => save({ ...current(), scheduledOrdersEnabled: !scheduled() })}
          class={row}
        >
          <View class="flex-1 gap-1">
            <Text class={"text-base " + look.text.primary}>Scheduled orders</Text>
            <Text class={"text-sm " + look.text.secondary}>Take orders for a later time.</Text>
          </View>
          <Text testID="pos-scheduled-orders-state" class={"text-base font-medium " + (scheduled() ? look.accent.text : look.text.muted)}>
            {scheduled() ? "On" : "Off"}
          </Text>
        </View>
      </View>

      <View class={card}>
        <Text class={"text-base font-semibold " + look.text.primary}>Refunds</Text>
        <Text class={"text-sm " + look.text.secondary}>The owner can always refund. Staff need a manager inside the window.</Text>
        <View class={look.separator} />
        <View
          role="button"
          testID="pos-refund-manager"
          accessibilityLabel="Manager refunds"
          onPress={() => save({ ...current(), refundManagerEnabled: !refundManager() })}
          class={row}
        >
          <View class="flex-1 gap-1">
            <Text class={"text-base " + look.text.primary}>Manager refunds</Text>
            <Text class={"text-sm " + look.text.secondary}>A manager approves a staff refund.</Text>
          </View>
          <Text testID="pos-refund-manager-state" class={"text-base font-medium " + (refundManager() ? look.accent.text : look.text.muted)}>
            {refundManager() ? "On" : "Off"}
          </Text>
        </View>
        <View class="gap-2">
          <Text class={fieldLabel}>Refund window</Text>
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
