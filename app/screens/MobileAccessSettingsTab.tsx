import { signal, Text, View } from "nsgo";
import { Button, Image } from "nsgo/ui";
import { getMobileAccess, registerCloud, setCloudSync } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const card = "gap-4 p-5 " + look.card;
const row = "min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row;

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
    <View testID="mobile-access-section" class="max-w-2xl gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="mobile-access-error" text={error()} />
      </If>
      <If when={!canManage()}>
        <View testID="mobile-no-access" class={card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>Mobile access</Text>
          <Text class={"text-sm " + look.text.secondary}>You do not have access to mobile access settings.</Text>
        </View>
      </If>
      <If when={canManage()}>
        <View class={card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>FloAdmin — Cloud services</Text>
          <Text class={"text-sm " + look.text.secondary}>Sales reporting and bill sync to the FloCafe cloud.</Text>
          <If when={cloud().registrationStatus === "unregistered"}>
            <Text testID="mobile-cloud-state" class={"text-base font-medium " + look.text.primary}>Not registered</Text>
            <Text class={"text-sm " + look.text.secondary}>Initialize cloud services to register this store.</Text>
            <View
              role="button"
              testID="mobile-cloud-register"
              accessibilityLabel="Initialize cloud services"
              onPress={register}
              class={"min-h-12 self-start px-4 " + look.button.primary}
            >
              <Text class={"text-base font-medium " + look.text.onAccent}>Initialize cloud services</Text>
            </View>
          </If>
          <If when={cloud().registrationStatus !== "unregistered"}>
            <Text testID="mobile-cloud-state" class={"text-base font-medium " + look.text.primary}>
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
                <Text class={"text-base " + look.text.primary}>Enable bill sync</Text>
                <Text class={"text-sm " + look.text.secondary}>Send closed bills to FloAdmin.</Text>
              </View>
              <Text testID="mobile-cloud-sync-state" class={"text-base font-medium " + (cloud().syncEnabled ? look.accent.text : look.text.muted)}>
                {cloud().syncEnabled ? "On" : "Off"}
              </Text>
            </View>
          </If>
          <If when={status() !== ""}>
            <Text testID="mobile-access-status" class={"text-sm " + look.text.secondary}>{status()}</Text>
          </If>
        </View>

        <View class={card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>Phones on your network</Text>
          <Text class={"text-sm " + look.text.secondary}>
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
          <Text testID="mobile-hub-url" class={"text-base font-mono text-wrap " + look.text.secondary}>
            {hubURL()}
          </Text>
        </View>
      </If>
    </View>
  );
}
