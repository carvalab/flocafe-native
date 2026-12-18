import { signal, Text, View } from "nsgo";
import { getPrivacy, savePrivacy } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const levels = [
  { value: "full", label: "Full", hint: "Link usage to your store account." },
  { value: "anonymous", label: "Anonymous", hint: "Send usage under a random install id only." },
  { value: "off", label: "Off", hint: "Send no usage data." },
];

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const chipOn = "min-h-12 justify-center rounded-lg border-2 border-zinc-900 bg-zinc-50 px-4 py-3 dark:border-zinc-100 dark:bg-zinc-900";
const chipOff = "min-h-12 justify-center rounded-lg border-2 border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";

export function PrivacySettingsTab() {
  const level = signal("anonymous");
  const diagnostics = signal(true);
  const status = signal("");
  const error = signal("");

  const apply = (p: any) => {
    level.set(p.analyticsLevel || "off");
    diagnostics.set(p.diagnosticsConsent !== false);
  };

  try {
    apply(getPrivacy(currentUserID()));
  } catch (e: any) {
    error.set(errorText(e));
  }

  const save = (next: any) => {
    try {
      error.set("");
      status.set("");
      apply(savePrivacy(currentUserID(), next));
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="privacy-section" class="gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="privacy-error" text={error()} />
      </If>
      <View class={card}>
        <View class="flex-row items-center justify-between">
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Usage sharing</Text>
          <If when={status() !== ""}>
            <Text testID="privacy-status" class="text-base text-zinc-500">{status()}</Text>
          </If>
        </View>
        <View class="gap-2">
          <Each of={levels} key={(l: any) => l.value}>
            {(l: any) => (
              <View
                role="button"
                testID={"privacy-level-" + l().value}
                accessibilityLabel={"Usage sharing " + l().label}
                onPress={() => save({ analyticsLevel: l().value, diagnosticsConsent: diagnostics() })}
                class={level() === l().value ? chipOn : chipOff}
              >
                <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">{l().label}</Text>
                <Text class="text-sm text-zinc-500">{l().hint}</Text>
              </View>
            )}
          </Each>
        </View>
        <View
          role="button"
          testID="privacy-diagnostics"
          accessibilityLabel="Store diagnostics"
          onPress={() => save({ analyticsLevel: level(), diagnosticsConsent: !diagnostics() })}
          class="min-h-12 flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
        >
          <View class="flex-1 gap-1">
            <Text class="text-base text-zinc-900 dark:text-zinc-100">Store diagnostics</Text>
            <Text class="text-sm text-zinc-500">Send crash reports so support can fix faults.</Text>
          </View>
          <Text testID="privacy-diagnostics-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
            {diagnostics() ? "On" : "Off"}
          </Text>
        </View>
      </View>
    </View>
  );
}
