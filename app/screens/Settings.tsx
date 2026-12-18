import { Scroll, signal, Text, View, windowSize } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Image, Select } from "nsgo/ui";
import {
  getSettings,
  kotPreview,
  listPrinters,
  listProfiles,
  printerStatus,
  saveSettings,
  testPrint,
  ticketPreview,
} from "app/settings";
import { refreshMoneyFormat } from "../ui/money";
import { PaymentMethodsSection } from "./PaymentMethodsSection";
import { StationsSection } from "./StationsSection";
import { WhatsAppSection } from "./WhatsAppSection";
import { AppearanceSettingsTab } from "./AppearanceSettingsTab";
import { OrderFlowSettingsTab } from "./OrderFlowSettingsTab";
import { PosWorkflowSettingsTab } from "./PosWorkflowSettingsTab";
import { AccountSettingsTab } from "./AccountSettingsTab";
import { CountersSettingsTab } from "./CountersSettingsTab";
import { DiscountsSettingsTab } from "./DiscountsSettingsTab";
import { LoyaltySettingsTab } from "./LoyaltySettingsTab";
import { PrivacySettingsTab } from "./PrivacySettingsTab";
import { TaxSection } from "./TaxSection";
import { DataSettingsTab } from "./DataSettingsTab";
import { UpdatesSettingsTab } from "./UpdatesSettingsTab";
import { QrMenuSettingsTab } from "./QrMenuSettingsTab";
import { MobileAccessSettingsTab } from "./MobileAccessSettingsTab";
import { ServerAppSettingsTab } from "./ServerAppSettingsTab";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";

const fieldLabel = "text-sm font-medium " + look.text.secondary;
const switchRow = "min-h-12 flex-row items-center justify-between gap-3 py-3 " + look.row;
const linkRow = "min-h-11 justify-center self-start px-3 py-3 " + look.row;
const optOn = "min-h-12 flex-row items-center px-4 py-3 " + look.row + " " + look.card + " " + look.accent.border + " " + look.accent.soft;
const optOff = "min-h-12 flex-row items-center px-4 py-3 " + look.row + " " + look.card;

const paperWidths = ["cols-32", "cols-36", "cols-40", "cols-42", "cols-44", "cols-48"].map((v) => ({
  value: v,
  label: v.slice(5) + " columns",
}));

export function Settings() {
  const name = signal("");
  const address = signal("");
  const phone = signal("");
  const currency = signal("");
  const target = signal("");
  const paperWidth = signal("cols-48");
  const profileId = signal("xprinter-xp-v320m-v330m");
  const codePage = signal("cp437");
  const kdsEnabled = signal(true);
  const kotEnabled = signal(true);
  const autoPrintKot = signal(false);
  const kotImage = signal("");
  const kotNote = signal("");
  const profiles = signal<any[]>([]);
  const printers = signal<string[]>([]);
  const printersNote = signal("");
  const preview = signal("");
  const status = signal("");
  const printerState = signal("");
  const printerNote = signal("");
  const error = signal("");
  const advanced = signal(false);

  const apply = (s: any) => {
    name.set(s.business.name || "");
    address.set(s.business.address || "");
    phone.set(s.business.phone || "");
    currency.set(s.business.currency || "");
    target.set(s.printer.target || "");
    paperWidth.set(s.printer.paperWidth || "cols-48");
    profileId.set(s.printer.profileID || "xprinter-xp-v320m-v330m");
    codePage.set(s.printer.codePage || "cp437");
    kdsEnabled.set(s.kitchen?.kdsEnabled !== false);
    kotEnabled.set(s.kitchen?.kotPrintingEnabled !== false);
    autoPrintKot.set(Boolean(s.kitchen?.autoPrintKot));
  };

  const current = () => ({
    business: { name: name(), address: address(), phone: phone(), currency: currency() },
    tax: { mode: "", rate: "" },
    printer: { target: target(), paperWidth: paperWidth(), profileID: profileId(), codePage: codePage(), columns: 0 },
    kitchen: { kdsEnabled: kdsEnabled(), kotPrintingEnabled: kotEnabled(), autoPrintKot: autoPrintKot() },
  });

  const refreshKotPreview = () => {
    try {
      const p: any = kotPreview(currentUserID());
      kotImage.set(p.dataURL || "");
    } catch (e: any) {
      kotImage.set("");
    }
  };

  const refreshPreview = () => {
    try {
      const p = ticketPreview(currentUserID());
      preview.set(p.dataURL || "");
    } catch (e: any) {
      preview.set("");
    }
  };

  const checkStatus = () => {
    printerState.set("");
    if (!target().startsWith("tcp://")) return;
    try {
      const st: any = printerStatus(currentUserID());
      printerState.set(
        !st.reachable
          ? "Printer not reachable"
          : !st.answered
            ? "Printer reachable, no status reply"
            : st.online
              ? "Printer online"
              : "Printer offline",
      );
    } catch (e: any) {
      printerState.set("Status unavailable");
    }
  };

  try {
    apply(getSettings(currentUserID()));
    profiles.set(listProfiles(currentUserID()));
    refreshPreview();
    refreshKotPreview();
  } catch (e: any) {
    error.set(errorText(e));
  }
  try {
    printers.set(listPrinters(currentUserID()));
  } catch (e: any) {
    printersNote.set(errorText(e));
  }

  const profileOptions = () => {
    const list = profiles().map((p: any) => ({
      value: p.id,
      label: p.label + " · " + String(p.codePage).toUpperCase(),
    }));
    if (profileId() && !list.some((p) => p.value === profileId())) {
      list.push({ value: profileId(), label: profileId() });
    }
    return list;
  };

  const save = () => {
    try {
      error.set("");
      status.set("");
      apply(saveSettings(currentUserID(), current()));
      refreshMoneyFormat();
      status.set("Saved");
      refreshPreview();
      checkStatus();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const previewKitchenTicket = () => {
    try {
      error.set("");
      status.set("");
      apply(saveSettings(currentUserID(), current()));
      refreshMoneyFormat();
      refreshKotPreview();
      kotNote.set("Kitchen ticket preview updated");
      refreshPreview();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const sendTestPrint = () => {
    try {
      error.set("");
      status.set("");
      apply(saveSettings(currentUserID(), current()));
      refreshMoneyFormat();
      testPrint(currentUserID());
      status.set("Test print sent");
      printerNote.set("Test print sent to " + target());
      refreshPreview();
      checkStatus();
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const sections = [
    { id: "business", label: "Store details" },
    { id: "tax", label: "Tax" },
    { id: "kitchen", label: "Kitchen" },
    { id: "stations", label: "Kitchen stations" },
    { id: "printer", label: "Receipt printer" },
    { id: "payment", label: "Payment methods" },
    { id: "whatsapp", label: "WhatsApp" },
    { id: "orderflow", label: "Order numbers" },
    { id: "pos-workflow", label: "POS workflow" },
    { id: "appearance", label: "Appearance" },
    { id: "counters", label: "Counters" },
    { id: "loyalty", label: "Loyalty" },
    { id: "discounts", label: "Discounts" },
    { id: "account", label: "Account" },
    { id: "privacy", label: "Privacy" },
    { id: "qr-menu", label: "QR menu" },
    { id: "mobile-access", label: "Mobile access" },
    { id: "server-app", label: "Server app" },
    { id: "data", label: "Data" },
    { id: "updates", label: "Updates" },
  ];
  const section = signal("business");
  const narrowOpen = signal(false);
  const narrow = () => windowSize().width < 900;
  const pickSection = (id: string) => {
    section.set(id);
    narrowOpen.set(true);
  };
  const savesHere = () =>
    (section() === "business" || section() === "kitchen" || section() === "printer") &&
    (!narrow() || narrowOpen());
  const navOn = look.sidebarRowActive;
  const navOff = look.sidebarRow;
  const navText = (on: boolean) => (on ? "text-base font-medium " : "text-base ") + look.text.primary;

  return (
    <View class="flex-1 gap-4">
      <If when={error() !== ""}>
        <ErrorBanner testID="settings-error" text={error()} />
      </If>

      <View class="flex-1 flex-row gap-4">
        <If when={!narrow() || !narrowOpen()}>
          <View testID="settings-nav" class={narrow() ? "flex-1 gap-3" : "w-56 gap-1"}>
            <Scroll class="flex-1">
              <View class={"gap-0.5 p-2 " + look.card}>
                <Each of={sections} key={(s: any) => s.id}>
                  {(s: any) => (
                    <View
                      role="button"
                      testID={"settings-nav-" + s().id}
                      accessibilityLabel={s().label}
                      accessibilityState={{ selected: !narrow() && section() === s().id }}
                      onPress={() => pickSection(s().id)}
                      class={!narrow() && section() === s().id ? navOn : navOff}
                    >
                      <Text class={navText(!narrow() && section() === s().id)}>{s().label}</Text>
                    </View>
                  )}
                </Each>
              </View>
            </Scroll>
          </View>
        </If>

        <If when={!narrow() || narrowOpen()}>
          <Scroll class="flex-1">
            <View testID="settings-content" class="max-w-2xl gap-4 pb-6">
              <If when={narrow()}>
                <View
                  role="button"
                  testID="settings-nav-back"
                  accessibilityLabel="Back to settings sections"
                  onPress={() => narrowOpen.set(false)}
                  class={linkRow}
                >
                  <Text class={"text-base font-medium " + look.accent.text}>‹ Settings</Text>
                </View>
              </If>
              <If when={savesHere()}>
                <View class="flex-row items-center justify-end gap-3">
                  <If when={status() !== ""}>
                    <Text testID="settings-status" class={"text-base " + look.text.secondary}>
                      {status()}
                    </Text>
                  </If>
                  <View
                    role="button"
                    testID="settings-save"
                    accessibilityLabel="Save changes"
                    onPress={save}
                    class={"min-h-12 px-4 " + look.button.primary}
                  >
                    <Text class={"text-base font-medium " + look.text.onAccent}>Save changes</Text>
                  </View>
                </View>
              </If>
              <If when={section() === "business"}>
          <View class={"gap-4 p-5 " + look.card}>
            <Text class={"text-xl font-semibold " + look.text.primary}>Business</Text>
            <View class="gap-2">
              <Text class={fieldLabel}>Business name</Text>
              <Input class={"py-3 " + look.input} testID="settings-name" value={name()} onChange={({ value }: any) => name.set(value)} />
            </View>
            <View class="gap-2">
              <Text class={fieldLabel}>Address</Text>
              <Input class={"py-3 " + look.input} testID="settings-address" value={address()} onChange={({ value }: any) => address.set(value)} />
            </View>
            <View class="flex-row gap-3">
              <View class="flex-1 gap-1">
                <Text class={fieldLabel}>Phone</Text>
                <Input class={"py-3 " + look.input} testID="settings-phone" value={phone()} onChange={({ value }: any) => phone.set(value)} />
              </View>
              <View class="w-20 gap-1">
                <Text class={fieldLabel}>Currency</Text>
                <Input class={"py-3 " + look.input} testID="settings-currency" value={currency()} onChange={({ value }: any) => currency.set(value)} />
              </View>
            </View>
          </View>
              </If>
              <If when={section() === "tax"}>
                <TaxSection />
              </If>
              <If when={section() === "kitchen"}>
          <View class={"gap-4 p-5 " + look.card}>
            <Text class={"text-xl font-semibold " + look.text.primary}>Kitchen</Text>
            <View
              role="button"
              testID="settings-kds-enabled"
              accessibilityLabel="Kitchen display"
              onPress={() => kdsEnabled.set(!kdsEnabled())}
              class={switchRow}
            >
              <View class="flex-1 gap-1">
                <Text class={"text-base " + look.text.primary}>Kitchen display (KDS)</Text>
                <Text class={"text-sm " + look.text.secondary}>Show orders on the kitchen screen.</Text>
              </View>
              <Text testID="settings-kds-enabled-state" class={"text-base font-medium " + (kdsEnabled() ? look.accent.text : look.text.muted)}>
                {kdsEnabled() ? "On" : "Off"}
              </Text>
            </View>
            <View class={look.separator} />
            <View
              role="button"
              testID="settings-kot-enabled"
              accessibilityLabel="Kitchen tickets"
              onPress={() => kotEnabled.set(!kotEnabled())}
              class={switchRow}
            >
              <View class="flex-1 gap-1">
                <Text class={"text-base " + look.text.primary}>Kitchen tickets (KOT)</Text>
                <Text class={"text-sm " + look.text.secondary}>Print a ticket for the kitchen when items are sent.</Text>
              </View>
              <Text testID="settings-kot-enabled-state" class={"text-base font-medium " + (kotEnabled() ? look.accent.text : look.text.muted)}>
                {kotEnabled() ? "On" : "Off"}
              </Text>
            </View>
            <View class={look.separator} />
            <View
              role="button"
              testID="settings-kot-auto"
              accessibilityLabel="Auto-print kitchen tickets"
              onPress={() => autoPrintKot.set(!autoPrintKot())}
              class={switchRow}
            >
              <View class="flex-1 gap-1">
                <Text class={kotEnabled() ? ("text-base " + look.text.primary) : ("text-base " + look.text.muted)}>
                  Auto-print tickets
                </Text>
                <Text class={"text-sm " + look.text.secondary}>Print a KOT when an order is placed or items are added.</Text>
              </View>
              <Text testID="settings-kot-auto-state" class={"text-base font-medium " + (autoPrintKot() && kotEnabled() ? look.accent.text : look.text.muted)}>
                {autoPrintKot() && kotEnabled() ? "On" : "Off"}
              </Text>
            </View>
            <View class={look.separator} />
            <View class="gap-2">
              <Text class={fieldLabel}>Kitchen printer</Text>
              <Input
                class={"py-3 " + look.input}
                testID="settings-kot-printer"
                value={target()}
                placeholder="tcp://192.0.2.50:9100 or queue://EPSON TM-T20III"
                onChange={({ value }: any) => target.set(value)}
              />
              <Text class={"text-sm " + look.text.secondary}>Kitchen tickets use the default printer row.</Text>
            </View>
            <View class={look.separator} />
            <View class={"flex-row items-center justify-between gap-3 py-3 " + look.row}>
              <View class="flex-1">
                <Text class={"text-base " + look.text.primary}>Kitchen ticket preview</Text>
                <If when={kotNote() !== ""}>
                  <Text testID="kot-preview-note" class={"text-sm " + look.text.secondary}>
                    {kotNote()}
                  </Text>
                </If>
              </View>
              <View
                role="button"
                testID="settings-kot-preview-button"
                accessibilityLabel="Preview"
                onPress={previewKitchenTicket}
                class={"min-h-12 px-4 " + look.button.secondary}
              >
                <Text class={"text-base " + look.text.primary}>Preview</Text>
              </View>
            </View>
            <If when={kotImage() !== ""}>
              <View class="items-center gap-1">
                <Image
                  testID="kot-preview"
                  source={kotImage()}
                  resizeMode="contain"
                  aspectRatio={0.65}
                  style={{ width: 220 }}
                  accessibilityLabel="Kitchen ticket preview"
                />
                <Text class={"text-sm " + look.text.muted}>Kitchen order ticket · {paperWidth().slice(5)} columns</Text>
              </View>
            </If>
          </View>
              </If>
              <If when={section() === "stations"}>
          <StationsSection />
              </If>
              <If when={section() === "printer"}>
          <View class={"gap-4 p-5 " + look.card}>
            <View class="flex-row items-center justify-between">
              <Text class={"text-xl font-semibold " + look.text.primary}>Receipt printer</Text>
              <View
                role="button"
                testID="settings-test-print"
                accessibilityLabel="Test print"
                onPress={sendTestPrint}
                class={"min-h-12 px-4 " + look.button.secondary}
              >
                <Text class={"text-base " + look.text.primary}>Test print</Text>
              </View>
            </View>
            <Text class={fieldLabel}>Printers found on this computer</Text>
            <If when={printers().length === 0}>
              <Text testID="settings-no-printers" class={"text-base " + look.text.secondary}>
                {printersNote() || "No OS print queues found. Set a target under Advanced."}
              </Text>
            </If>
            <View class="gap-2">
              <Each of={printers()} key={(p: any) => p}>
                {(p: any) => (
                  <View
                    role="button"
                    testID={"settings-printer-" + p()}
                    accessibilityLabel={"Use printer " + p()}
                    onPress={() => target.set("queue://" + p())}
                    class={target() === "queue://" + p() ? optOn : optOff}
                  >
                    <Text class={"text-base " + look.text.primary}>{p()}</Text>
                  </View>
                )}
              </Each>
            </View>
            <If when={printerNote() !== ""}>
              <Text testID="printer-note" class={"text-base " + look.text.secondary}>
                {printerNote()}
              </Text>
            </If>
            <If when={printerState() !== ""}>
              <Text testID="printer-status" class={"text-base " + look.text.secondary}>
                {printerState()}
              </Text>
            </If>
            <View
              role="button"
              testID="settings-advanced"
              accessibilityLabel="Advanced printer options"
              onPress={() => advanced.set(!advanced())}
              class={linkRow}
            >
              <Text class={"text-base font-medium " + look.accent.text}>
                {advanced() ? "Hide advanced" : "Advanced"}
              </Text>
            </View>
            <If when={advanced()}>
              <View class={"gap-3 p-4 " + look.well}>
                <View class="flex-row gap-3">
                  <View class="flex-1 gap-1">
                    <Text class={fieldLabel}>Printer model ({codePage().toUpperCase()})</Text>
                    <Select
                      style={{ height: 48, fontSize: 16 } as any}
                      testID="settings-profile"
                      options={profileOptions()}
                      value={profileId()}
                      onChange={({ value }: any) => profileId.set(value)}
                    />
                  </View>
                  <View class="w-48 gap-1">
                    <Text class={fieldLabel}>Paper width</Text>
                    <Select
                      style={{ height: 48, fontSize: 16, width: 192 } as any}
                      testID="settings-paper-width"
                      options={paperWidths}
                      value={paperWidth()}
                      onChange={({ value }: any) => paperWidth.set(value)}
                    />
                  </View>
                </View>
                <View class="gap-2">
                  <Text class={fieldLabel}>Printer target</Text>
                  <Input
                    class={"py-3 " + look.input}
                    testID="settings-target"
                    value={target()}
                    placeholder="tcp://192.0.2.50:9100 or queue://EPSON TM-T20III"
                    onChange={({ value }: any) => target.set(value)}
                  />
                </View>
              </View>
            </If>
            <View class={look.separator} />
            <View class="items-center gap-1">
              <If when={preview() !== ""}>
                <Text testID="preview-ready" class={"text-sm " + look.text.secondary}>
                  Ticket preview · {paperWidth().slice(5)} columns · {codePage().toUpperCase()}
                </Text>
                <Image
                  testID="printer-preview"
                  source={preview()}
                  resizeMode="contain"
                  aspectRatio={0.65}
                  style={{ width: 96 }}
                  accessibilityLabel="Ticket preview"
                />
              </If>
              <If when={preview() === ""}>
                <Text class={"text-base " + look.text.secondary}>Ticket preview loads after settings are read.</Text>
              </If>
            </View>
          </View>
              </If>
              <If when={section() === "payment"}>
          <PaymentMethodsSection />
              </If>
              <If when={section() === "whatsapp"}>
          <WhatsAppSection />
              </If>
              <If when={section() === "orderflow"}>
          <OrderFlowSettingsTab />
              </If>
              <If when={section() === "pos-workflow"}>
          <PosWorkflowSettingsTab />
              </If>
              <If when={section() === "appearance"}>
          <AppearanceSettingsTab />
              </If>
              <If when={section() === "counters"}>
          <CountersSettingsTab />
              </If>
              <If when={section() === "loyalty"}>
          <LoyaltySettingsTab />
              </If>
              <If when={section() === "discounts"}>
          <DiscountsSettingsTab />
              </If>
              <If when={section() === "account"}>
          <AccountSettingsTab />
              </If>
              <If when={section() === "privacy"}>
          <PrivacySettingsTab />
              </If>
              <If when={section() === "qr-menu"}>
                <QrMenuSettingsTab />
              </If>
              <If when={section() === "mobile-access"}>
                <MobileAccessSettingsTab />
              </If>
              <If when={section() === "server-app"}>
                <ServerAppSettingsTab />
              </If>
              <If when={section() === "data"}>
                <DataSettingsTab />
              </If>
              <If when={section() === "updates"}>
                <UpdatesSettingsTab />
              </If>
            </View>
          </Scroll>
        </If>
      </View>
    </View>
  );
}
