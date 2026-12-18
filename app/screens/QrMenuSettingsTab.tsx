import { signal, Text, View } from "nsgo";
import { Button, Image } from "nsgo/ui";
import {
  downloadQRMenu,
  getQRMenu,
  printQRMenuCard,
  publishCloudQRMenu,
  setQRMenuSharing,
} from "app/settings";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const card = "gap-3 rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800";
const btn = "min-h-11 items-center justify-center rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900";

// QR menu tab, ported from FloCafe's QrMenuSettingsTab.tsx. The local part is
// the hub's public read-only menu page and its QR code; the hosted part goes
// through the cloud interface (cloud/cloud.go).
export function QrMenuSettingsTab() {
  const url = signal("");
  const qr = signal("");
  const cloud = signal<any>({});
  const hubRunning = signal(false);
  const status = signal("");
  const error = signal("");

  const load = () => {
    try {
      error.set("");
      const v: any = getQRMenu(currentUserID());
      url.set(v.url || "");
      qr.set(v.qrDataUrl || "");
      cloud.set(v.cloud || {});
      hubRunning.set(Boolean(v.hubRunning));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };
  load();

  const run = (act: () => any, done: string) => {
    try {
      error.set("");
      status.set("");
      const out: any = act();
      status.set(done + (typeof out === "string" ? ": " + out : ""));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const publish = () => {
    try {
      error.set("");
      status.set("");
      const v: any = publishCloudQRMenu(currentUserID(), buildLocalMenuHtml());
      cloud.set(v.cloud || {});
      status.set("Published");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const toggleSharing = () => {
    try {
      error.set("");
      status.set("");
      const v: any = setQRMenuSharing(currentUserID(), !cloud().sharingEnabled);
      cloud.set(v.cloud || {});
      status.set(v.cloud?.sharing_enabled ? "Sharing on" : "Sharing paused");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="qr-menu-section" class="gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="qr-menu-error" text={error()} />
      </If>
      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">QR menu</Text>
        <Text class="text-sm text-zinc-500">
          Guests scan this code or open the link. The page is public and read-only, with menu data only.
        </Text>
        <If when={qr() !== ""}>
          <View class="items-center gap-2 rounded-lg bg-white p-3">
            <Image
              testID="qr-menu-qr"
              source={qr()}
              resizeMode="contain"
              style={{ width: 220, height: 220 }}
              accessibilityLabel="QR menu code"
            />
          </View>
        </If>
        <Text testID="qr-menu-url" class="text-base font-mono text-zinc-700 break-all dark:text-zinc-300">
          {url()}
        </Text>
        <If when={!hubRunning()}>
          <Text testID="qr-menu-hub-off" class="text-sm text-zinc-500">The hub is not running.</Text>
        </If>
        <View class="flex-row gap-2">
          <Button
            testID="qr-menu-download"
            text="Download QR"
            variant="secondary"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={() => run(() => downloadQRMenu(currentUserID()), "Saved")}
          />
          <Button
            testID="qr-menu-print"
            text="Print card"
            variant="secondary"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={() => run(() => printQRMenuCard(currentUserID()), "Saved")}
          />
        </View>
        <If when={status() !== ""}>
          <Text testID="qr-menu-status" class="text-sm text-zinc-500">{status()}</Text>
        </If>
      </View>

      <View class={card}>
        <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">Hosted menu</Text>
        <Text class="text-sm text-zinc-500">Publish the menu to the FloCafe cloud so guests can open it from anywhere.</Text>
        <If when={cloud().published}>
          <Text testID="qr-menu-cloud-state" class="text-base text-zinc-700 dark:text-zinc-300">
            {(cloud().fileName || "menu.pdf") + (cloud().sharingEnabled ? " · shared" : " · sharing paused")}
          </Text>
          <View class="flex-row gap-2">
            <Button
              testID="qr-menu-sharing"
              text={cloud().sharingEnabled ? "Pause sharing" : "Resume sharing"}
              variant="secondary"
              style={{ height: 48 }}
              textStyle={{ fontSize: 16 } as any}
              onPress={toggleSharing}
            />
          </View>
        </If>
        <If when={!cloud().published}>
          <Button
            testID="qr-menu-publish"
            text="Publish menu"
            variant="primary"
            style={{ height: 48 }}
            textStyle={{ fontSize: 16 } as any}
            onPress={publish}
          />
        </If>
      </View>
    </View>
  );
}

function buildLocalMenuHtml(): string {
  return "<html><body><h1>Menu</h1></body></html>";
}
