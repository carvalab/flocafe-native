// WhatsApp section in Settings: opt-in with acknowledgement, link a phone by
// QR, disconnect, and the rare group filter under Advanced.
// FloCafe rules: WhatsAppEnableCard.tsx requires the acknowledgement checkbox
// before enable; main/routes/whatsapp.ts:72-79 stores whatsapp_filter_groups.
import { signal, Text, View } from "nsgo";
import { Button, Image, Spinner } from "nsgo/ui";
import {
  cancelPairing,
  connectQR,
  disable,
  disconnect,
  enable,
  getQR,
  getStatus,
  setFilterGroups,
} from "app/whatsapp";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const switchRow = "min-h-11 flex-row items-center justify-between gap-3 px-3 py-2 " + look.row;
const linkRow = "min-h-11 justify-center self-start px-3 py-3 " + look.row;

export function WhatsAppSection() {
  const status = signal<any>({ enabled: false, state: "disconnected", filterGroups: true, hasQr: false });
  const ack = signal(false);
  const advanced = signal(false);
  const qr = signal("");
  const error = signal("");
  const note = signal("");
  const busy = signal(false);

  const load = () => {
    status.set(getStatus(currentUserID()));
  };

  try {
    load();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const stateLabel = () => {
    const s = status();
    if (s.state === "connected") return s.connectedPhone ? "Connected as " + s.connectedPhone : "Connected";
    if (s.state === "waiting_qr") return "Waiting for QR scan";
    if (s.state === "connecting") return "Connecting";
    if (s.state === "cooldown") return "Paused";
    return "Disconnected";
  };

  const poll = () => {
    let count = 0;
    const timer = (globalThis as any).setInterval(() => {
      count += 1;
      try {
        const s = getStatus(currentUserID());
        status.set(s);
        if (s.hasQr) qr.set(getQR(currentUserID()));
        if (s.state === "connected" || s.state === "disconnected" || count > 60) {
          (globalThis as any).clearInterval(timer);
          busy.set(false);
          if (s.state === "connected") note.set("Linked");
        }
      } catch (e: any) {
        (globalThis as any).clearInterval(timer);
        busy.set(false);
        error.set(errorText(e));
      }
    }, 1000);
  };

  const doEnable = () => {
    try {
      error.set("");
      note.set("");
      if (!ack()) {
        error.set("Confirm the acknowledgement first.");
        return;
      }
      enable(currentUserID());
      ack.set(false);
      load();
      note.set("Enabled");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const doConnect = () => {
    try {
      error.set("");
      note.set("");
      qr.set("");
      busy.set(true);
      connectQR(currentUserID());
      poll();
    } catch (e: any) {
      busy.set(false);
      error.set(errorText(e));
    }
  };

  const doCancel = () => {
    try {
      error.set("");
      cancelPairing(currentUserID());
      qr.set("");
      busy.set(false);
      load();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const doDisconnect = () => {
    try {
      error.set("");
      note.set("");
      disconnect(currentUserID());
      qr.set("");
      busy.set(false);
      load();
      note.set("Disconnected");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const doDisable = () => {
    try {
      error.set("");
      note.set("");
      disable(currentUserID());
      qr.set("");
      load();
      note.set("Turned off");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const toggleFilterGroups = () => {
    try {
      error.set("");
      note.set("");
      const next = !status().filterGroups;
      setFilterGroups(currentUserID(), next);
      load();
      note.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="whatsapp-section" class={"max-w-2xl gap-4 p-5 " + look.card}>
      <View class="flex-row items-center justify-between">
        <Text class={"text-xl font-semibold " + look.text.primary}>WhatsApp</Text>
        <If when={note() !== ""}>
          <Text testID="whatsapp-note" class={"text-base " + look.text.secondary}>
            {note()}
          </Text>
        </If>
      </View>
      <If when={error() !== ""}>
        <ErrorBanner testID="whatsapp-error" text={error()} />
      </If>

      <If
        when={!status().enabled}
        else={
          <View class="gap-3">
            <View class="flex-row items-center justify-between gap-3">
              <View class="flex-1 gap-1">
                <Text testID="whatsapp-state" class={"text-base " + look.text.primary}>
                  {stateLabel()}
                </Text>
                <If when={status().lastError}>
                  <Text testID="whatsapp-last-error" class={"text-sm " + look.text.secondary}>
                    {status().lastError}
                  </Text>
                </If>
              </View>
              <View class="flex-row gap-2">
                <If
                  when={status().state !== "connected"}
                  else={
                    <View
                      role="button"
                      testID="whatsapp-disconnect"
                      accessibilityLabel="Disconnect"
                      onPress={doDisconnect}
                      class={"min-h-12 px-4 " + look.button.secondary}
                    >
                      <Text class={"text-base " + look.text.primary}>Disconnect</Text>
                    </View>
                  }
                >
                  <If
                    when={status().state === "waiting_qr" || status().state === "connecting"}
                    else={
                      <View
                        role="button"
                        testID="whatsapp-connect"
                        accessibilityLabel="Connect with QR"
                        onPress={doConnect}
                        class={"min-h-12 px-4 " + look.button.primary}
                      >
                        <Text class={"text-base font-medium " + look.text.onAccent}>Connect with QR</Text>
                      </View>
                    }
                  >
                    <View
                      role="button"
                      testID="whatsapp-cancel"
                      accessibilityLabel="Cancel"
                      onPress={doCancel}
                      class={"min-h-12 px-4 " + look.button.secondary}
                    >
                      <Text class={"text-base " + look.text.primary}>Cancel</Text>
                    </View>
                  </If>
                </If>
              </View>
            </View>
            <If
              when={qr() !== ""}
              else={
                // FloCafe shows a spinner while the pairing QR is made
                // (whatsapp/page.tsx:959); NSGo's Spinner stands still under
                // reduced motion (ui/progressring.go:62).
                <If when={busy()}>
                  <View class="flex-row items-center gap-2">
                    <Spinner size={16} accessibilityLabel="Generating QR" testID="whatsapp-qr-spinner" />
                    <Text testID="whatsapp-qr-busy" class={"text-sm " + look.text.secondary}>
                      Generating QR…
                    </Text>
                  </View>
                </If>
              }
            >
              <View class="items-center gap-2">
                <Image
                  testID="whatsapp-qr"
                  source={qr()}
                  resizeMode="contain"
                  style={{ width: 240, height: 240 }}
                  accessibilityLabel="WhatsApp QR code"
                />
                <Text class={"text-sm " + look.text.secondary}>Scan in WhatsApp · Linked devices · Link a device</Text>
              </View>
            </If>
            <Text class={"text-sm " + look.text.secondary}>
              Sends receipts and messages from the linked phone. The session is kept in this computer's data folder.
            </Text>
            <View
              role="button"
              testID="whatsapp-advanced"
              accessibilityLabel="Advanced WhatsApp options"
              onPress={() => advanced.set(!advanced())}
              class={linkRow}
            >
              <Text class={"text-base font-medium " + look.accent.text}>
                {advanced() ? "Hide advanced" : "Advanced"}
              </Text>
            </View>
            <If when={advanced()}>
              <View class={"gap-3 p-3 " + look.well}>
                <View
                  role="button"
                  testID="whatsapp-filter-groups"
                  accessibilityLabel="Toggle group message filter"
                  onPress={toggleFilterGroups}
                  class={switchRow}
                >
                  <View class="flex-1 gap-1">
                    <Text class={"text-base " + look.text.primary}>Ignore group messages</Text>
                    <Text class={"text-sm " + look.text.secondary}>Only direct messages go to the inbox.</Text>
                  </View>
                  <Text testID="whatsapp-filter-groups-state" class={"text-base font-medium " + (status().filterGroups ? look.accent.text : look.text.muted)}>
                    {status().filterGroups ? "On" : "Off"}
                  </Text>
                </View>
                <View
                  role="button"
                  testID="whatsapp-disable"
                  accessibilityLabel="Turn off WhatsApp"
                  onPress={doDisable}
                  class={linkRow}
                >
                  <Text class={"text-base font-medium " + look.text.danger}>Turn off WhatsApp</Text>
                </View>
              </View>
            </If>
          </View>
        }
      >
        <View class="gap-3">
          <View class={"gap-1 border p-3 " + look.separatorBorder + " " + look.well}>
            <Text class={"text-sm " + look.text.primary}>
              Flo links this computer as a WhatsApp Web device. Messages go out from the store's own phone number.
            </Text>
            <Text class={"text-sm " + look.text.secondary}>
              Automated sending has the same account-ban risk as any unofficial WhatsApp link. Only message customers who expect it.
            </Text>
          </View>
          <View
            role="button"
            testID="whatsapp-ack"
            accessibilityLabel="Acknowledge WhatsApp risk"
            onPress={() => ack.set(!ack())}
            class={switchRow}
          >
            <Text testID="whatsapp-ack-state" class={"text-base font-medium " + (ack() ? look.accent.text : look.text.muted)}>
              {ack() ? "[x]" : "[ ]"}
            </Text>
            <Text class={"flex-1 text-base " + look.text.primary}>
              I understand the risk and I will only message customers who expect it.
            </Text>
          </View>
          <View class="flex-row">
            <View
              role="button"
              testID="whatsapp-enable"
              accessibilityLabel="Enable WhatsApp"
              onPress={doEnable}
              class={"min-h-12 px-4 " + look.button.primary}
            >
              <Text class={"text-base font-medium " + look.text.onAccent}>Enable WhatsApp</Text>
            </View>
          </View>
        </View>
      </If>
    </View>
  );
}
