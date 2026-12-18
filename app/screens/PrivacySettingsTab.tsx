import { signal, Text, View } from "nsgo";
import { getPrivacy, savePrivacy } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const levels = [
  { value: "full", label: "Full", hint: "Link usage to your store account." },
  { value: "anonymous", label: "Anonymous", hint: "Send usage under a random install id only." },
  { value: "off", label: "Off", hint: "Send no usage data." },
];

const card = "gap-4 p-5 " + look.card;
const optOn = "gap-1 px-4 py-3 " + look.row + " " + look.card + " " + look.accent.border + " " + look.accent.soft;
const optOff = "gap-1 px-4 py-3 " + look.row + " " + look.card;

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
    <View testID="privacy-section" class="max-w-2xl gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="privacy-error" text={error()} />
      </If>
      <View class={card}>
        <View class="flex-row items-center justify-between">
          <Text class={"text-xl font-semibold " + look.text.primary}>Usage sharing</Text>
          <If when={status() !== ""}>
            <Text testID="privacy-status" class={"text-base " + look.text.secondary}>{status()}</Text>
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
                class={level() === l().value ? optOn : optOff}
              >
                <Text class={"text-base font-medium " + look.text.primary}>{l().label}</Text>
                <Text class={"text-sm " + look.text.secondary}>{l().hint}</Text>
              </View>
            )}
          </Each>
        </View>
        <View class={look.separator} />
        <View
          role="button"
          testID="privacy-diagnostics"
          accessibilityLabel="Store diagnostics"
          onPress={() => save({ analyticsLevel: level(), diagnosticsConsent: !diagnostics() })}
          class={"min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row}
        >
          <View class="flex-1 gap-1">
            <Text class={"text-base " + look.text.primary}>Store diagnostics</Text>
            <Text class={"text-sm " + look.text.secondary}>Send crash reports so support can fix faults.</Text>
          </View>
          <Text testID="privacy-diagnostics-state" class={"text-base font-medium " + (diagnostics() ? look.accent.text : look.text.muted)}>
            {diagnostics() ? "On" : "Off"}
          </Text>
        </View>
      </View>
    </View>
  );
}
