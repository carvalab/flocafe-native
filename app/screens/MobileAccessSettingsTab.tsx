import { signal, Text, View } from "nsgo";
import { Button, Image } from "nsgo/ui";
import { getMobileAccess, registerCloud, setCloudSync } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const row = "min-h-12 flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";

// Mobile access tab, ported from FloCafe's MobileAccessSettingsTab.tsx. The
// local part is the hub address and QR code; cloud registration and bill sync
// go through the cloud interface (cloud/cloud.go).
export function MobileAccessSettingsTab() {
  const canManage = signal(true);
  const canManageCloud = signal(true);
  const cloud = signal<any>({ registrationStatus: "unregistered" });
  const hubURL = signal("");
  const qr = signal("");
  const status = signal("");
  const error = signal("");

  const apply = (v: any) => {
    canManage.set(Boolean(v.canManage));
    canManageCloud.set(Boolean(v.canManageCloud));
    cloud.set(v.cloud || {});
    hubURL.set(v.hubUrl || "");
    qr.set(v.qrDataUrl || "");
  };

  const load = () => {
    try {
      error.set("");
      apply(getMobileAccess(currentUserID()));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };
  load();

  const register = () => {
    try {
      error.set("");
      status.set("");
      apply(registerCloud(currentUserID(), ""));
      status.set("Registered");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const toggleSync = () => {
    try {
      error.set("");
      status.set("");
      apply(setCloudSync(currentUserID(), !cloud().syncEnabled));
      status.set(cloud().syncEnabled ? "Bill sync on" : "Bill sync off");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="mobile-access-section" class="gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="mobile-access-error" text={error()} />
      </If>
      <If when={!canManage()}>
        <View testID="mobile-no-access" class={card}>
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Mobile access</Text>
          <Text class="text-base text-zinc-500">You do not have access to mobile access settings.</Text>
        </View>
      </If>
      <If when={canManage()}>
        <View class={card}>
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">FloAdmin — Cloud services</Text>
          <Text class="text-sm text-zinc-500">Sales reporting and bill sync to the FloCafe cloud.</Text>
          <If when={cloud().registrationStatus === "unregistered"}>
            <Text testID="mobile-cloud-state" class="text-base text-zinc-700 dark:text-zinc-300">Not registered</Text>
            <Text class="text-sm text-zinc-500">Initialize cloud services to register this store.</Text>
            <Button
              testID="mobile-cloud-register"
              text="Initialize cloud services"
              variant="primary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={register}
            />
          </If>
          <If when={cloud().registrationStatus !== "unregistered"}>
            <Text testID="mobile-cloud-state" class="text-base text-zinc-700 dark:text-zinc-300">
              {cloud().connected ? "Connected to FloAdmin" : "Registered, reconnecting"}
            </Text>
            <View
              role="button"
              testID="mobile-cloud-sync"
              accessibilityLabel="Enable bill sync"
              onPress={() => canManageCloud() && toggleSync()}
              class={row}
            >
              <View class="flex-1 gap-1">
                <Text class="text-base text-zinc-900 dark:text-zinc-100">Enable bill sync</Text>
                <Text class="text-sm text-zinc-500">Send closed bills to FloAdmin.</Text>
              </View>
              <Text testID="mobile-cloud-sync-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
                {cloud().syncEnabled ? "On" : "Off"}
              </Text>
            </View>
          </If>
          <If when={status() !== ""}>
            <Text testID="mobile-access-status" class="text-sm text-zinc-500">{status()}</Text>
          </If>
        </View>

        <View class={card}>
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Phones on your network</Text>
          <Text class="text-sm text-zinc-500">
            Waiter and Kitchen devices join this hub with a staff PIN. Open this address on the device.
          </Text>
          <If when={qr() !== ""}>
            <View class="items-center">
              <Image
                testID="mobile-hub-qr"
                source={qr()}
                resizeMode="contain"
                style={{ width: 180, height: 180 }}
                accessibilityLabel="Hub QR code"
              />
            </View>
          </If>
          <Text testID="mobile-hub-url" class="text-base font-mono text-zinc-700 break-all dark:text-zinc-300">
            {hubURL()}
          </Text>
        </View>
      </If>
    </View>
  );
}
