import { signal, Text, View } from "nsgo";
import { Button, Image } from "nsgo/ui";
import { getServerApp, revokeServerAppDevice, saveServerApp } from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const row = "min-h-12 flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";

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
    <View testID="server-app-section" class="gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="server-app-error" text={error()} />
      </If>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Server app</Text>
        <Text class="text-sm text-zinc-500">Let service staff open a mobile order pad for tableside ordering.</Text>
        <View
          role="button"
          testID="server-app-enabled"
          accessibilityLabel="Server app"
          onPress={() => save({ enabled: !enabled(), billPrinting: billPrinting() })}
          class={row}
        >
          <Text class="flex-1 text-base text-zinc-900 dark:text-zinc-100">Server app</Text>
          <Text testID="server-app-enabled-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
            {enabled() ? "On" : "Off"}
          </Text>
        </View>
        <If when={status() !== ""}>
          <Text testID="server-app-status" class="text-sm text-zinc-500">{status()}</Text>
        </If>
      </View>

      <If when={!enabled()}>
        <Text testID="server-app-hidden-hint" class="text-sm text-zinc-500 italic">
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
            class="min-h-12 flex-row items-center justify-between gap-3 active:bg-zinc-100 dark:active:bg-zinc-900"
          >
            <View class="flex-1 gap-1">
              <Text class="text-base text-zinc-900 dark:text-zinc-100">Server bill printing</Text>
              <Text class="text-sm text-zinc-500">Let staff print a customer bill from the tableside terminal.</Text>
            </View>
            <Text testID="server-app-bill-printing-state" class="text-base font-medium text-zinc-600 dark:text-zinc-300">
              {billPrinting() ? "On" : "Off"}
            </Text>
          </View>
        </View>

        <View class={card}>
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Tableside ordering</Text>
          <Text class="text-sm text-zinc-500">Pair servers' phones or tablets on your local network.</Text>
          <If when={!hubRunning()}>
            <Text testID="server-app-hub-off" class="text-sm text-zinc-500">The hub is not running.</Text>
          </If>
          <Each of={info().ips || []} key={(entry: any) => entry.ip}>
            {(entry: any) => (
              <View class="items-center gap-2 rounded-lg bg-zinc-50 p-3 dark:bg-zinc-900">
                <Text class="text-xs font-semibold uppercase tracking-wide text-zinc-500">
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
                <Text testID={"server-app-ip-url-" + entry().ip} class="text-sm font-mono text-zinc-700 break-all dark:text-zinc-300">
                  {entry().url}
                </Text>
              </View>
            )}
          </Each>
          <If when={info().mdnsUrl}>
            <Text class="text-xs font-semibold uppercase tracking-wide text-zinc-500">Apple Devices (mDNS)</Text>
            <Text testID="server-app-mdns-url" class="text-sm font-mono text-zinc-700 break-all dark:text-zinc-300">
              {info().mdnsUrl}
            </Text>
          </If>
          <Button
            testID="server-app-refresh"
            text="Refresh URLs"
            variant="secondary"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={refresh}
          />
        </View>

        <View class={card}>
          <View class="flex-row items-center justify-between gap-3">
            <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Paired devices</Text>
            <If when={devices().length > 0}>
              <Button
                testID="server-app-revoke-all"
                text="Revoke all"
                variant="secondary"
                style={{ height: 44 }}
                textStyle={{ fontSize: 15 } as any}
                onPress={revokeAll}
              />
            </If>
          </View>
          <If when={devices().length === 0}>
            <Text testID="server-app-devices-empty" class="text-sm text-zinc-500">No paired devices.</Text>
          </If>
          <Each of={devices()} key={(d: any) => d.id}>
            {(d: any) => (
              <View testID={"server-app-device-" + d().id} class="flex-row items-center justify-between gap-3 border-t border-zinc-200 pt-3 dark:border-zinc-800">
                <View class="min-w-0 flex-1">
                  <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">
                    {(d().device || "Device") + " · " + d().role}
                  </Text>
                  <Text class="text-sm text-zinc-500">{d().userName}</Text>
                </View>
                <Button
                  testID={"server-app-revoke-" + d().id}
                  text="Revoke"
                  variant="secondary"
                  style={{ height: 44 }}
                  textStyle={{ fontSize: 15 } as any}
                  onPress={() => revoke(d().id)}
                />
              </View>
            )}
          </Each>
        </View>

        <View class={card}>
          <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Secure network</Text>
          <Text class="text-sm text-zinc-500">
            The hub uses HTTPS with its own key. Devices pin the key at first connect.
          </Text>
          <Text class="text-xs text-zinc-500">Hub key fingerprint (SHA-256)</Text>
          <Text testID="server-app-fingerprint" class="text-sm font-mono text-zinc-700 break-all dark:text-zinc-300">
            {fingerprint()}
          </Text>
        </View>
      </If>
    </View>
  );
}
