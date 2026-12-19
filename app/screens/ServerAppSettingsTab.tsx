import { signal, Text, View } from "nsgo";
import { Image } from "nsgo/ui";
import { Button } from "../ui/Button";
import { getServerApp, revokeServerAppDevice, saveServerApp } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const card = "gap-4 p-5 " + look.card;
const row = "min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row;

// Server app tab, ported from FloCafe's ServerAppSettingsTab.tsx and
// SecureNetworkCard.tsx. It wires the hub: on or off, the hub addresses and
// QR codes, and the paired devices with revoke.
export function ServerAppSettingsTab() {
  const enabled = signal(true);
  const billPrinting = signal(false);
  const hubRunning = signal(false);
  const info = signal<any>({ ips_data: [] });
  const devices = signal<any[]>([]);
  const fingerprint = signal("");
  const status = signal("");
  const error = signal("");

  const apply = (v: any) => {
    enabled.set(Boolean(v.enabled));
    billPrinting.set(Boolean(v.billPrinting));
    hubRunning.set(Boolean(v.hubRunning));
    info.set(v.info || { ips_data: [] });
    devices.set(Array.isArray(v.devices) ? v.devices : []);
    fingerprint.set(v.fingerprint || "");
  };

  const load = () => {
    try {
      error.set("");
      apply(getServerApp(currentUserID()));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };
  load();

  const save = (next: any) => {
    try {
      error.set("");
      status.set("");
      apply(saveServerApp(currentUserID(), next));
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const refresh = () => {
    try {
      error.set("");
      apply(getServerApp(currentUserID()));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const revoke = (id: string) => {
    try {
      error.set("");
      status.set("");
      apply(revokeServerAppDevice(currentUserID(), id));
      status.set("Device revoked");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const revokeAll = () => {
    try {
      error.set("");
      status.set("");
      let last: any = null;
      for (const d of devices()) {
        last = revokeServerAppDevice(currentUserID(), d.id);
      }
      if (last) apply(last);
      status.set("All devices revoked");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="server-app-section" class="max-w-2xl gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="server-app-error" text={error()} />
      </If>

      <View class={card}>
        <Text class={"text-xl font-semibold " + look.text.primary}>Server app</Text>
        <Text class={"text-sm " + look.text.secondary}>Let service staff open a mobile order pad for tableside ordering.</Text>
        <View class={look.separator} />
        <View
          role="button"
          testID="server-app-enabled"
          accessibilityLabel="Server app"
          onPress={() => save({ enabled: !enabled(), billPrinting: billPrinting() })}
          class={row}
        >
          <Text class={"flex-1 text-base " + look.text.primary}>Server app</Text>
          <Text testID="server-app-enabled-state" class={"text-base font-medium " + (enabled() ? look.accent.text : look.text.muted)}>
            {enabled() ? "On" : "Off"}
          </Text>
        </View>
        <If when={status() !== ""}>
          <Text testID="server-app-status" class={"text-sm " + look.accent.text}>{status()}</Text>
        </If>
      </View>

      <If when={!enabled()}>
        <Text testID="server-app-hidden-hint" class={"text-sm italic " + look.text.muted}>
          Pairing is hidden while the Server App is disabled.
        </Text>
      </If>

      <If when={enabled()}>
        <View class={card}>
          <View
            role="button"
            testID="server-app-bill-printing"
            accessibilityLabel="Server bill printing"
            onPress={() => save({ enabled: enabled(), billPrinting: !billPrinting() })}
            class={"min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row}
          >
            <View class="flex-1 gap-1">
              <Text class={"text-base " + look.text.primary}>Server bill printing</Text>
              <Text class={"text-sm " + look.text.secondary}>Let staff print a customer bill from the tableside terminal.</Text>
            </View>
            <Text testID="server-app-bill-printing-state" class={"text-base font-medium " + (billPrinting() ? look.accent.text : look.text.muted)}>
              {billPrinting() ? "On" : "Off"}
            </Text>
          </View>
        </View>

        <View class={card}>
          <View class="flex-row items-start justify-between gap-3">
            <View class="min-w-0 flex-1 gap-1">
              <Text class={"text-base font-semibold " + look.text.primary}>Tableside ordering</Text>
              <Text class={"text-sm " + look.text.secondary}>Pair servers' phones or tablets on your local network.</Text>
            </View>
            <Button variant="secondary" testID="server-app-refresh" accessibilityLabel="Refresh URLs" onPress={refresh}>
              Refresh URLs
            </Button>
          </View>
          <If when={!hubRunning()}>
            <Text testID="server-app-hub-off" class={"text-sm " + look.text.secondary}>The hub is not running.</Text>
          </If>
          <Each of={info().ips || []} key={(entry: any) => entry.ip}>
            {(entry: any) => (
              <View class={"items-center gap-2 p-3 " + look.well}>
                <Text class={"text-xs font-semibold " + look.text.muted}>
                  {String(entry().ip).startsWith("100.") ? "VPN / Mesh Network" : "Local Network"}
                </Text>
                <If when={entry().qrDataUrl !== ""}>
                  <Image
                    testID={"server-app-ip-qr-" + entry().ip}
                    source={entry().qrDataUrl}
                    resizeMode="contain"
                    style={{ width: 160, height: 160 }}
                    accessibilityLabel={"QR code for " + entry().url}
                  />
                </If>
                <Text testID={"server-app-ip-url-" + entry().ip} class={"text-sm font-mono text-wrap " + look.text.secondary}>
                  {entry().url}
                </Text>
              </View>
            )}
          </Each>
          <If when={info().mdnsUrl}>
            <Text class={"text-xs font-semibold " + look.text.muted}>Apple Devices (mDNS)</Text>
            <Text testID="server-app-mdns-url" class={"text-sm font-mono text-wrap " + look.text.secondary}>
              {info().mdnsUrl}
            </Text>
          </If>
        </View>

        <View class={card}>
          <View class="flex-row items-center justify-between gap-3">
            <Text class={"text-base font-semibold " + look.text.primary}>Paired devices</Text>
            <If when={devices().length > 0}>
              <View
                role="button"
                testID="server-app-revoke-all"
                accessibilityLabel="Revoke all"
                onPress={revokeAll}
                class={"min-h-12 px-4 " + look.button.secondary}
              >
                <Text class={"text-base " + look.text.primary}>Revoke all</Text>
              </View>
            </If>
          </View>
          <If when={devices().length === 0}>
            <Text testID="server-app-devices-empty" class={"text-sm " + look.text.secondary}>No paired devices.</Text>
          </If>
          <Each of={devices()} key={(d: any) => d.id}>
            {(d: any) => (
              <View testID={"server-app-device-" + d().id} class={"flex-row items-center justify-between gap-3 py-3 " + look.row}>
                <View class="min-w-0 flex-1">
                  <Text class={"text-base font-medium " + look.text.primary}>
                    {(d().device || "Device") + " · " + d().role}
                  </Text>
                  <Text class={"text-sm " + look.text.secondary}>{d().userName}</Text>
                </View>
                <View
                  role="button"
                  testID={"server-app-revoke-" + d().id}
                  accessibilityLabel="Revoke"
                  onPress={() => revoke(d().id)}
                  class={"min-h-12 px-4 " + look.button.secondary}
                >
                  <Text class={"text-base " + look.text.primary}>Revoke</Text>
                </View>
              </View>
            )}
          </Each>
        </View>

        <View class={card}>
          <Text class={"text-base font-semibold " + look.text.primary}>Secure network</Text>
          <Text class={"text-sm " + look.text.secondary}>
            The hub uses HTTPS with its own key. Devices pin the key at first connect.
          </Text>
          <Text class={"text-xs " + look.text.muted}>Hub key fingerprint (SHA-256)</Text>
          <Text testID="server-app-fingerprint" class={"text-sm font-mono text-wrap " + look.text.secondary}>
            {fingerprint()}
          </Text>
        </View>
      </If>
    </View>
  );
}
