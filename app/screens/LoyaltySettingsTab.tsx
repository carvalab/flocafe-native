import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button } from "nsgo/ui";
import { applyGlobalRate, getLoyalty, globalRateCandidates, saveLoyalty } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const field = "rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800";

export function LoyaltySettingsTab() {
  const enabled = signal(true);
  const percent = signal("0");
  const candidates = signal(0);
  const status = signal("");
  const error = signal("");

  const apply = (l: any) => {
    enabled.set(Boolean(l.loyaltyEnabled));
    percent.set(String(l.globalCashbackPercent ?? 0));
  };

  const refreshCandidates = () => {
    try {
      candidates.set(Number(globalRateCandidates(currentUserID()) || 0));
    } catch (e: any) {
      candidates.set(0);
    }
  };

  try {
    apply(getLoyalty(currentUserID()));
    refreshCandidates();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const current = () => ({
    loyaltyEnabled: enabled(),
    globalCashbackPercent: Number(percent() || "0"),
  });

  const save = (next: any) => {
    try {
      error.set("");
      status.set("");
      apply(saveLoyalty(currentUserID(), next));
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const applyRate = () => {
    try {
      error.set("");
      status.set("");
      const updated = Number(applyGlobalRate(currentUserID()) || 0);
      refreshCandidates();
      status.set(updated + (updated === 1 ? " product now uses the global rate" : " products now use the global rate"));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="loyalty-section" class="gap-4">
      <View class="flex-row items-center justify-end gap-3">
        <If when={status() !== ""}>
          <Text testID="loyalty-status" class="text-base text-zinc-500">{status()}</Text>
        </If>
        <Button
          testID="loyalty-save"
          text="Save changes"
          variant="primary"
          style={{ height: 48 }}
          textStyle={{ fontSize: 16 } as any}
          onPress={() => save(current())}
        />
      </View>
      <If when={error() !== ""}>
        <ErrorBanner testID="loyalty-error" text={error()} />
      </If>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Loyalty Program</Text>
        <View
          role="button"
          testID="loyalty-enabled"
          accessibilityLabel="Enable loyalty"
          onPress={() => save({ ...current(), loyaltyEnabled: !enabled() })}
          class="min-h-12 flex-row items-center justify-between gap-3 active:bg-zinc-100 dark:active:bg-zinc-900"
        >
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-900 dark:text-zinc-100">Enable loyalty</Text>
            <Text class="text-sm text-zinc-500">
              Customers earn points based on the loyalty earning rate of each item in the cart.
            </Text>
          </View>
          <Text testID="loyalty-enabled-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
            {enabled() ? "On" : "Off"}
          </Text>
        </View>
        <If when={enabled()}>
          <View class="gap-1 border-t border-zinc-200 pt-3 dark:border-zinc-800">
            <Text class="text-base text-zinc-500">Global earning rate</Text>
            <View class="flex-row items-center gap-2">
              <Input
                class={field + " w-28"}
                testID="loyalty-percent"
                value={percent()}
                keyboardType="decimal-pad"
                placeholder="0"
                onChange={({ value }: any) => percent.set(value)}
              />
              <Text class="text-base text-zinc-500">%</Text>
            </View>
            <Text class="text-sm text-zinc-500">
              Default rate applied to products that don't have a custom rate set.
            </Text>
          </View>
        </If>
        <If when={enabled() && candidates() > 0}>
          <View class="gap-2 border-t border-zinc-200 pt-3 dark:border-zinc-800">
            <Text testID="loyalty-candidates-title" class="text-base font-medium text-zinc-900 dark:text-zinc-100">
              Products that currently earn nothing
            </Text>
            <Text class="text-sm text-zinc-500">
              {candidates()} products are set to earn no loyalty, so the global rate won't apply to them. Switch them to the global rate if that wasn't deliberate. Products with a custom rate are not affected.
            </Text>
            <Button
              testID="loyalty-apply"
              text={"Use global rate for these " + candidates() + " products"}
              variant="secondary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={applyRate}
            />
          </View>
        </If>
      </View>
    </View>
  );
}
