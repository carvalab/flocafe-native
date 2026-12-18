import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import { getDiscounts, saveDiscounts } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";
const switchRow = "min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row;

const fieldLabel = "text-sm font-medium " + look.text.secondary;

const modes = [
  { value: "percentage", label: "Percentage only" },
  { value: "flat", label: "Flat amount only" },
  { value: "both", label: "Percentage and flat amount" },
  { value: "none", label: "No discounts" },
];

const card = "gap-4 p-5 " + look.card;
const field = "py-3 " + look.input;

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
    <View testID="discounts-section" class="max-w-2xl gap-4">
      <View class="flex-row items-center justify-end gap-3">
        <If when={status() !== ""}>
          <Text testID="discounts-status" class={"text-base " + look.text.secondary}>{status()}</Text>
        </If>
        <View
          role="button"
          testID="discounts-save"
          accessibilityLabel="Save changes"
          onPress={() => save(current())}
          class={"min-h-12 px-4 " + look.button.primary}
        >
          <Text class={"text-base font-medium " + look.text.onAccent}>Save changes</Text>
        </View>
      </View>
      <If when={error() !== ""}>
        <ErrorBanner testID="discounts-error" text={error()} />
      </If>

      <View class={card}>
        <Text class={"text-xl font-semibold " + look.text.primary}>Discount limits</Text>
        <View class="gap-2">
          <Text class={fieldLabel}>Discount type</Text>
          <Select
            style={{ height: 48, fontSize: 16 } as any}
            testID="discounts-mode"
            options={modes}
            value={mode()}
            onChange={({ value }: any) => mode.set(value)}
          />
        </View>
        <If when={mode() === "percentage" || mode() === "both"}>
          <View class="gap-2">
            <Text class={fieldLabel}>Maximum percentage</Text>
            <Input
              class={field}
              testID="discounts-max-pct"
              value={maxPct()}
              keyboardType="decimal-pad"
              onChange={({ value }: any) => maxPct.set(value)}
            />
            <Text class={"text-sm " + look.text.secondary}>From 1% to 100%.</Text>
          </View>
        </If>
        <If when={mode() === "flat" || mode() === "both"}>
          <View class="gap-2">
            <Text class={fieldLabel}>Maximum amount</Text>
            <Input
              class={field}
              testID="discounts-max-amount"
              value={maxAmount()}
              keyboardType="decimal-pad"
              onChange={({ value }: any) => maxAmount.set(value)}
            />
            <Text class={"text-sm " + look.text.secondary}>0 means no limit.</Text>
          </View>
        </If>
        <If when={mode() !== "none"}>
          <View class={look.separator} />
          <View
            role="button"
            testID="discounts-approval"
            accessibilityLabel="Discount needs approval"
            onPress={() => approval.set(!approval())}
            class={switchRow}
          >
            <View class="flex-1 gap-1">
              <Text class={"text-base " + look.text.primary}>Discounts need approval</Text>
              <Text class={"text-sm " + look.text.secondary}>Staff ask a manager before a discount is applied.</Text>
            </View>
            <Text testID="discounts-approval-state" class={"text-base font-medium " + (approval() ? look.accent.text : look.text.muted)}>
              {approval() ? "On" : "Off"}
            </Text>
          </View>
        </If>
      </View>
    </View>
  );
}
