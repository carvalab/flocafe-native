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
import { look } from "../ui/look";

const card = "gap-4 p-5 " + look.card;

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
    <View testID="qr-menu-section" class="max-w-2xl gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="qr-menu-error" text={error()} />
      </If>
      <View class={card}>
        <Text class={"text-xl font-semibold " + look.text.primary}>QR menu</Text>
        <Text class={"text-sm " + look.text.secondary}>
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
        <Text testID="qr-menu-url" class={"text-base font-mono break-all " + look.text.secondary}>
          {url()}
        </Text>
        <If when={!hubRunning()}>
          <Text testID="qr-menu-hub-off" class={"text-sm " + look.text.secondary}>The hub is not running.</Text>
        </If>
        <View class="flex-row gap-2">
          <View
            role="button"
            testID="qr-menu-download"
            accessibilityLabel="Download QR"
            onPress={() => run(() => downloadQRMenu(currentUserID()), "Saved")}
            class={"min-h-12 px-4 " + look.button.secondary}
          >
            <Text class={"text-base " + look.text.primary}>Download QR</Text>
          </View>
          <View
            role="button"
            testID="qr-menu-print"
            accessibilityLabel="Print card"
            onPress={() => run(() => printQRMenuCard(currentUserID()), "Saved")}
            class={"min-h-12 px-4 " + look.button.secondary}
          >
            <Text class={"text-base " + look.text.primary}>Print card</Text>
          </View>
        </View>
        <If when={status() !== ""}>
          <Text testID="qr-menu-status" class={"text-sm " + look.text.secondary}>{status()}</Text>
        </If>
      </View>

      <View class={card}>
        <Text class={"text-base font-semibold " + look.text.primary}>Hosted menu</Text>
        <Text class={"text-sm " + look.text.secondary}>Publish the menu to the FloCafe cloud so guests can open it from anywhere.</Text>
        <If when={cloud().published}>
          <Text testID="qr-menu-cloud-state" class={"text-base " + look.text.secondary}>
            {(cloud().fileName || "menu.pdf") + (cloud().sharingEnabled ? " · shared" : " · sharing paused")}
          </Text>
          <View class="flex-row gap-2">
            <View
              role="button"
              testID="qr-menu-sharing"
              accessibilityLabel={cloud().sharingEnabled ? "Pause sharing" : "Resume sharing"}
              onPress={toggleSharing}
              class={"min-h-12 self-start px-4 " + look.button.secondary}
            >
              <Text class={"text-base " + look.text.primary}>{cloud().sharingEnabled ? "Pause sharing" : "Resume sharing"}</Text>
            </View>
          </View>
        </If>
        <If when={!cloud().published}>
          <View
            role="button"
            testID="qr-menu-publish"
            accessibilityLabel="Publish menu"
            onPress={publish}
            class={"min-h-12 self-start px-4 " + look.button.primary}
          >
            <Text class={"text-base font-medium " + look.text.onAccent}>Publish menu</Text>
          </View>
        </If>
      </View>
    </View>
  );
}

function buildLocalMenuHtml(): string {
  return "<html><body><h1>Menu</h1></body></html>";
}
