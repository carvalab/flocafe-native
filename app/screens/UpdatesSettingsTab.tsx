import { appInfo, effect, signal, Text, View } from "nsgo";
import { Button, Select } from "nsgo/ui";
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

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const row = "min-h-12 flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 dark:border-zinc-800";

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
    <View testID="updates-section" class="gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="updates-error" text={error()} />
      </If>
      <View class={card}>
        <View class="flex-row items-center justify-between gap-3">
          <View class="flex-1 gap-1">
            <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Software updates</Text>
            <Text class="text-base text-zinc-500">
              {cap().managed === "store"
                ? "Updates come from " + (cap().store || "the store") + "."
                : "Checks the release feed and installs signed updates on the next start."}
            </Text>
          </View>
          <If when={note() !== ""}>
            <Text testID="updates-note" class="text-base text-zinc-500">{note()}</Text>
          </If>
        </View>
        <Text testID="updates-status-line" class="text-base text-zinc-700 dark:text-zinc-200">
          {statusText()}
        </Text>
        <View class="flex-row items-center gap-2">
          <Text class="text-sm text-zinc-500">This copy: {cap().managed || "unavailable"}</Text>
          <Text class="text-sm text-zinc-500">Version</Text>
          <Text testID="updates-version" class="text-sm text-zinc-600 dark:text-zinc-300">
            {appInfo().version || "development"}
          </Text>
        </View>
        <Button
          testID="updates-check"
          text="Check for updates"
          variant="secondary"
          style={{ height: 44 }}
          textStyle={{ fontSize: 15 } as any}
          onPress={checkNow}
        />
        {/* The update state comes from NSGo's updater; read it so changes track. */}
        {String(Boolean(updaterState().available))}
      </View>

      <View class={card}>
        <View class={row}>
          <View class="flex-1 gap-1">
            <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Check for updates automatically</Text>
            <Text class="text-sm text-zinc-500">Check quietly when the app starts and once a day.</Text>
          </View>
          <View
            role="button"
            testID="updates-auto-check"
            accessibilityLabel="Check for updates automatically"
            onPress={() => save(!autoCheck(), beta())}
            class="min-h-12 justify-center rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800"
          >
            <Text testID="updates-auto-check-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
              {autoCheck() ? "On" : "Off"}
            </Text>
          </View>
        </View>
      </View>

      <View class={card}>
        <View class={row}>
          <View class="flex-1 gap-1">
            <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">Beta channel</Text>
            <Text class="text-sm text-zinc-500">
              Get early releases before they graduate to the stable channel.
            </Text>
          </View>
          <View
            role="button"
            testID="updates-beta"
            accessibilityLabel="Beta channel"
            onPress={() => save(autoCheck(), !beta())}
            class="min-h-12 justify-center rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800"
          >
            <Text testID="updates-beta-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
              {beta() ? "On" : "Off"}
            </Text>
          </View>
        </View>
        <Text class="text-sm text-zinc-500">
          Beta releases may be less stable. Switch back to stable at any time.
        </Text>
      </View>
    </View>
  );
}
