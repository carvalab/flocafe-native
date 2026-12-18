import { signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button } from "nsgo/ui";
import { applyGlobalRate, getLoyalty, globalRateCandidates, saveLoyalty } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const fieldLabel = "text-sm font-medium " + look.text.secondary;

const card = "gap-4 p-5 " + look.card;
const field = "py-3 " + look.input;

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
    <View testID="loyalty-section" class="max-w-2xl gap-4">
      <View class="flex-row items-center justify-end gap-3">
        <If when={status() !== ""}>
          <Text testID="loyalty-status" class={"text-base " + look.text.secondary}>{status()}</Text>
        </If>
        <View
          role="button"
          testID="loyalty-save"
          accessibilityLabel="Save changes"
          onPress={() => save(current())}
          class={"min-h-12 px-4 " + look.button.primary}
        >
          <Text class={"text-base font-medium " + look.text.onAccent}>Save changes</Text>
        </View>
      </View>
      <If when={error() !== ""}>
        <ErrorBanner testID="loyalty-error" text={error()} />
      </If>

      <View class={card}>
        <Text class={"text-xl font-semibold " + look.text.primary}>Loyalty Program</Text>
        <View
          role="button"
          testID="loyalty-enabled"
          accessibilityLabel="Enable loyalty"
          onPress={() => save({ ...current(), loyaltyEnabled: !enabled() })}
          class={"min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row}
        >
          <View class="flex-1 gap-1">
            <Text class={"text-base " + look.text.primary}>Enable loyalty</Text>
            <Text class={"text-sm " + look.text.secondary}>
              Customers earn points based on the loyalty earning rate of each item in the cart.
            </Text>
          </View>
          <Text testID="loyalty-enabled-state" class={"text-base font-medium " + (enabled() ? look.accent.text : look.text.muted)}>
            {enabled() ? "On" : "Off"}
          </Text>
        </View>
        <If when={enabled()}>
          <View class={look.separator} />
          <View class="gap-2">
            <Text class={fieldLabel}>Global earning rate</Text>
            <View class="flex-row items-center gap-2">
              <Input
                class={field + " w-28"}
                testID="loyalty-percent"
                value={percent()}
                keyboardType="decimal-pad"
                placeholder="0"
                onChange={({ value }: any) => percent.set(value)}
              />
              <Text class={"text-base " + look.text.muted}>%</Text>
            </View>
            <Text class={"text-sm " + look.text.secondary}>
              Default rate applied to products that don't have a custom rate set.
            </Text>
          </View>
        </If>
        <If when={enabled() && candidates() > 0}>
          <View class={look.separator} />
          <View class="gap-2">
            <Text testID="loyalty-candidates-title" class={"text-base font-medium " + look.text.primary}>
              Products that currently earn nothing
            </Text>
            <Text class={"text-sm " + look.text.secondary}>
              {candidates()} products are set to earn no loyalty, so the global rate won't apply to them. Switch them to the global rate if that wasn't deliberate. Products with a custom rate are not affected.
            </Text>
            <View
              role="button"
              testID="loyalty-apply"
              accessibilityLabel={"Use global rate for these " + candidates() + " products"}
              onPress={applyRate}
              class={"min-h-12 self-start px-4 " + look.button.secondary}
            >
              <Text class={"text-base " + look.text.primary}>{"Use global rate for these " + candidates() + " products"}</Text>
            </View>
          </View>
        </If>
      </View>
    </View>
  );
}
