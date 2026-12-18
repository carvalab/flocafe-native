import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import { getDiscounts, saveDiscounts } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const modes = [
  { value: "percentage", label: "Percentage only" },
  { value: "flat", label: "Flat amount only" },
  { value: "both", label: "Percentage and flat amount" },
  { value: "none", label: "No discounts" },
];

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";

export function DiscountsSettingsTab() {
  const mode = signal("percentage");
  const maxPct = signal("25");
  const maxAmount = signal("0");
  const approval = signal(false);
  const status = signal("");
  const error = signal("");

  const apply = (d: any) => {
    mode.set(d.mode || "percentage");
    maxPct.set(String(d.maxPercentage ?? 25));
    maxAmount.set(String(d.maxAmount ?? 0));
    approval.set(Boolean(d.requiresApproval));
  };

  try {
    apply(getDiscounts(currentUserID()));
  } catch (e: any) {
    error.set(errorText(e));
  }

  const current = () => ({
    maxPercentage: Number(maxPct()) || 0,
    maxAmount: Number(maxAmount()) || 0,
    mode: mode(),
    requiresApproval: approval(),
  });

  const save = (next: any) => {
    try {
      error.set("");
      status.set("");
      apply(saveDiscounts(currentUserID(), next));
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="discounts-section" class="gap-4">
      <View class="flex-row items-center justify-end gap-3">
        <If when={status() !== ""}>
          <Text testID="discounts-status" class="text-base text-zinc-500">{status()}</Text>
        </If>
        <Button
          testID="discounts-save"
          text="Save changes"
          variant="primary"
          style={{ height: 48 }}
          textStyle={{ fontSize: 16 } as any}
          onPress={() => save(current())}
        />
      </View>
      <If when={error() !== ""}>
        <ErrorBanner testID="discounts-error" text={error()} />
      </If>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Discount limits</Text>
        <View class="gap-1">
          <Text class="text-base text-zinc-500">Discount type</Text>
          <Select
            style={{ height: 48, fontSize: 16 } as any}
            testID="discounts-mode"
            options={modes}
            value={mode()}
            onChange={({ value }: any) => mode.set(value)}
          />
        </View>
        <If when={mode() === "percentage" || mode() === "both"}>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Maximum percentage</Text>
            <Input
              class={field}
              testID="discounts-max-pct"
              value={maxPct()}
              keyboardType="decimal-pad"
              onChange={({ value }: any) => maxPct.set(value)}
            />
            <Text class="text-sm text-zinc-500">From 1% to 100%.</Text>
          </View>
        </If>
        <If when={mode() === "flat" || mode() === "both"}>
          <View class="gap-1">
            <Text class="text-base text-zinc-500">Maximum amount</Text>
            <Input
              class={field}
              testID="discounts-max-amount"
              value={maxAmount()}
              keyboardType="decimal-pad"
              onChange={({ value }: any) => maxAmount.set(value)}
            />
            <Text class="text-sm text-zinc-500">0 means no limit.</Text>
          </View>
        </If>
        <If when={mode() !== "none"}>
          <View
            role="button"
            testID="discounts-approval"
            accessibilityLabel="Discount needs approval"
            onPress={() => approval.set(!approval())}
            class="min-h-12 flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
          >
            <View class="flex-1 gap-1">
              <Text class="text-base text-zinc-900 dark:text-zinc-100">Discounts need approval</Text>
              <Text class="text-sm text-zinc-500">Staff ask a manager before a discount is applied.</Text>
            </View>
            <Text testID="discounts-approval-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
              {approval() ? "On" : "Off"}
            </Text>
          </View>
        </If>
      </View>
    </View>
  );
}
