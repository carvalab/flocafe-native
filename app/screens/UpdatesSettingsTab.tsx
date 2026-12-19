import { appInfo, effect, signal, Text, View } from "nsgo";
import { Select } from "nsgo/ui";
import {
  capability,
  checkForUpdate,
  setAutomaticChecks,
  setChannel,
  status,
} from "nsgo/updater";
import { getUpdates, saveUpdates } from "app/updates";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";
import { Switch } from "../ui/Switch";

const card = "gap-4 p-5 " + look.card;
const row = "min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row;

export function UpdatesSettingsTab() {
  const autoCheck = signal(true);
  const beta = signal(false);
  const error = signal("");
  const note = signal("");
  const checked = signal(false);

  try {
    const u: any = getUpdates(currentUserID());
    autoCheck.set(u.autoCheck !== false);
    beta.set(Boolean(u.betaChannel));
  } catch (e: any) {
    error.set(errorText(e));
  }

  // Keep NSGo's updater on the same preferences FloCafe saved, even when the
  // tab is opened without pressing Save.
  effect(() => {
    try {
      const u: any = getUpdates(currentUserID());
      setAutomaticChecks(u.autoCheck !== false);
      setChannel(u.betaChannel ? "beta" : null);
    } catch {}
  });

  const updaterState = (): any => {
    checked();
    try {
      return status() || {};
    } catch {
      return {};
    }
  };
  const cap = (): any => {
    try {
      return capability() || {};
    } catch {
      return {};
    }
  };

  const save = (nextAuto: boolean, nextBeta: boolean) => {
    try {
      error.set("");
      note.set("");
      const saved: any = saveUpdates(currentUserID(), {
        autoCheck: nextAuto,
        betaChannel: nextBeta,
      });
      autoCheck.set(saved.autoCheck !== false);
      beta.set(Boolean(saved.betaChannel));
      // Mirror the preference into NSGo's updater so its scheduler and
      // checks use the same setting (nsgo/updater module).
      setAutomaticChecks(saved.autoCheck !== false);
      setChannel(saved.betaChannel ? "beta" : null);
      note.set("Saved");
      checked.set(!checked());
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const checkNow = () => {
    try {
      error.set("");
      note.set("");
      checkForUpdate();
      note.set("Checking for updates");
      checked.set(!checked());
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const statusText = () => {
    const st: any = updaterState();
    if (st.phase === "downloading") return "Downloading update";
    if (st.phase === "installing") return "Installing update";
    if (st.available) return "Update available: " + st.available;
    if (st.lastCheck) return "Up to date";
    return "Not checked yet";
  };

  return (
    <View testID="updates-section" class="max-w-2xl gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="updates-error" text={error()} />
      </If>
      <View class={card}>
        <View class="flex-row items-center justify-between gap-3">
          <View class="flex-1 gap-1">
            <Text class={"text-xl font-semibold " + look.text.primary}>Software updates</Text>
            <Text class={"text-sm " + look.text.secondary}>
              {cap().managed === "store"
                ? "Updates come from " + (cap().store || "the store") + "."
                : "Checks the release feed and installs signed updates on the next start."}
            </Text>
          </View>
          <If when={note() !== ""}>
            <Text testID="updates-note" class={"text-base " + look.accent.text}>{note()}</Text>
          </If>
        </View>
        <Text testID="updates-status-line" class={"text-base font-medium " + look.text.primary}>
          {statusText()}
        </Text>
        <View class="flex-row items-center gap-2">
          <Text class={"text-sm " + look.text.muted}>This copy: {cap().managed || "unavailable"}</Text>
          <Text class={"text-sm " + look.text.muted}>Version</Text>
          <Text testID="updates-version" class={"text-sm " + look.text.secondary}>
            {appInfo().version || "development"}
          </Text>
        </View>
        <View
          role="button"
          testID="updates-check"
          accessibilityLabel="Check for updates"
          onPress={checkNow}
          class={"min-h-12 self-start px-4 " + look.button.secondary}
        >
          <Text class={"text-base " + look.text.primary}>Check for updates</Text>
        </View>
      </View>

      <View class={card}>
        <Switch
          testID="updates-auto-check"
          stateTestID="updates-auto-check-state"
          label="Check for updates automatically"
          detail="Check quietly when the app starts and once a day."
          checked={autoCheck()}
          onChange={(on: boolean) => save(on, beta())}
        />
      </View>

      <View class={card}>
        <Switch
          testID="updates-beta"
          stateTestID="updates-beta-state"
          label="Beta channel"
          detail="Get early releases before they graduate to the stable channel."
          checked={beta()}
          onChange={(on: boolean) => save(autoCheck(), on)}
        />
        <Text class={"text-sm " + look.text.secondary}>
          Beta releases may be less stable. Switch back to stable at any time.
        </Text>
      </View>
    </View>
  );
}
