// Gallery entry for app/zz-gallery.test.tsx: renders one screen of the app by
// the name the test sends over the host channel, with the owner signed in.
// Headless it proves every screen mounts; with -target it saves a PNG.
import { host, mount, platform, Scroll, setColorScheme, signal, Text, View } from "nsgo";
import { kitchenTickets, setFontScale } from "app/gallerytest";
import { look } from "./ui/look";
import { setSessionUser } from "./ui/session";
import { AccountSettingsTab } from "./screens/AccountSettingsTab";
import { AppearanceSettingsTab } from "./screens/AppearanceSettingsTab";
import { Cash } from "./screens/Cash";
import { CountersSettingsTab } from "./screens/CountersSettingsTab";
import { Customers } from "./screens/Customers";
import { Dashboard } from "./screens/Dashboard";
import { DataSettingsTab } from "./screens/DataSettingsTab";
import { DiscountsSettingsTab } from "./screens/DiscountsSettingsTab";
import { Expenses } from "./screens/Expenses";
import { Inventory } from "./screens/Inventory";
import { KitchenCore } from "./screens/KitchenCore";
import { Login } from "./screens/Login";
import { LoyaltySettingsTab } from "./screens/LoyaltySettingsTab";
import { MobileAccessSettingsTab } from "./screens/MobileAccessSettingsTab";
import { OrderFlowSettingsTab } from "./screens/OrderFlowSettingsTab";
import { Orders } from "./screens/Orders";
import { PaymentMethodsSection } from "./screens/PaymentMethodsSection";
import { PosCartLine } from "./screens/PosCartLine";
import { PosCustomerPicker } from "./screens/PosCustomerPicker";
import { PosDiscountFields } from "./screens/PosDiscountFields";
import { PosDiscountSheet } from "./screens/PosDiscountSheet";
import { PosPaid } from "./screens/PosPaid";
import { PosTablePicker } from "./screens/PosTablePicker";
import { Pos } from "./screens/Pos";
import { PosWorkflowSettingsTab } from "./screens/PosWorkflowSettingsTab";
import { PrivacySettingsTab } from "./screens/PrivacySettingsTab";
import { ProductOptionsSheet } from "./screens/ProductOptionsSheet";
import { Products } from "./screens/Products";
import { QrMenuSettingsTab } from "./screens/QrMenuSettingsTab";
import { RecipeSection } from "./screens/RecipeSection";
import { RoleGate } from "./screens/Role";
import { ServerAppSettingsTab } from "./screens/ServerAppSettingsTab";
import { Settings } from "./screens/Settings";
import { Split } from "./screens/Split";
import { Staff } from "./screens/Staff";
import { StationsSection } from "./screens/StationsSection";
import { Tables } from "./screens/Tables";
import { TaxSection } from "./screens/TaxSection";
import { UpdatesSettingsTab } from "./screens/UpdatesSettingsTab";
import { Waiter } from "./screens/Waiter";
import { WhatsAppSection } from "./screens/WhatsAppSection";

const owner = { id: "f6b9ae83-0e5e-49aa-acf9-d867be72185f", name: "Demo Owner", role: "owner" };
setSessionUser(owner);

// The OS the app itself runs as, for the test's screenshot folders: the test
// file's own platform is the headless host, not the target the app runs on.
host.post("env", { platform: platform.os, look: look.os });

const initial = (host.params || {}) as any;
const screen = signal(String(initial.screen || ""));
const state = signal(String(initial.state || "base"));
const scale = signal(Number(initial.scale || 100));
const rev = signal(0);
if (Number(initial.scale || 100) !== 100) setFontScale(Number(initial.scale) / 100);
// Login clears the session when it mounts, so every switch signs the owner in again.
host.on("screen", (data: any) => {
  setSessionUser(owner);
  if (data && typeof data === "object") {
    if (data.scheme) setColorScheme(data.scheme === "dark" ? "dark" : "light");
    if (data.keep) return;
    screen.set(String(data.name || ""));
    state.set(String(data.state || "base"));
    const sc = Number(data.scale || 100);
    scale.set(sc);
    rev.set(Number(data.rev || 0));
    setFontScale(sc / 100);
  } else {
    screen.set(String(data || ""));
  }
});

const noop = () => {};
const recipeItems = signal<any[]>([{ key: "r0", supplyID: "sup-demo-chicken", quantity: "100", unit: "g" }]);
const recipeSupplies = () => [{ id: "sup-demo-chicken", name: "Chicken", baseUnit: "g" }];

// Kitchen.tsx wraps this board around the device hub; the gallery renders the
// same board with a static hub so no hub connection is opened.
const kitchenHub: any = {
  userName: () => "Demo Chef",
  listStations: () => [{ id: "st-demo-kitchen", name: "Kitchen", isActive: true }],
  display: () => ({
    station: { id: "st-demo-kitchen", name: "Kitchen" },
    orders: state() === "base"
      ? [
          {
            id: 1,
            orderNumber: "ORD-1001",
            tableName: "Table 1",
            orderNotes: "",
            createdAt: "2026-12-18 12:00:00",
            items: [
              { id: 1, productName: "Butter Chicken", quantity: 2, status: "cooking", specialInstructions: "" },
              { id: 2, productName: "Garlic Naan", quantity: 1, status: "pending", specialInstructions: "No butter" },
            ],
          },
        ]
      : kitchenTickets(),
  }),
  updateItem: () => null,
  events: () => new Promise(() => {}),
  signOut: noop,
};

function Screen(props: { name: string }) {
  const name = props.name;
  return (
    // Settings tabs sit in the Settings screen's Scroll (screens/Settings.tsx), so
    // the gallery shows them in one too; else the probe sees overflow users never do.
    <View testID={"gallery-screen-" + name} class="flex-1">
      {/* Probe fixture (content_past_window_test.go), not in the matrix: taller than the window, no Scroll. */}
      <If when={name === "ProbeOverflow"}><View testID="probe-overflow" class="h-[1200px] w-40" /></If>
      <If when={name === "AccountSettingsTab"}><Scroll class="flex-1"><AccountSettingsTab /></Scroll></If>
      <If when={name === "AppearanceSettingsTab"}><Scroll class="flex-1"><AppearanceSettingsTab /></Scroll></If>
      <If when={name === "Cash"}><Cash /></If>
      <If when={name === "CountersSettingsTab"}><Scroll class="flex-1"><CountersSettingsTab /></Scroll></If>
      <If when={name === "Customers"}><Customers /></If>
      <If when={name === "Dashboard"}><Dashboard /></If>
      <If when={name === "DataSettingsTab"}><Scroll class="flex-1"><DataSettingsTab /></Scroll></If>
      <If when={name === "DiscountsSettingsTab"}><Scroll class="flex-1"><DiscountsSettingsTab /></Scroll></If>
      <If when={name === "Expenses"}><Expenses /></If>
      <If when={name === "Inventory"}><Inventory /></If>
      <If when={name === "Kitchen" || name === "KitchenCore"}><KitchenCore hub={kitchenHub} /></If>
      <If when={name === "Login"}><Login onSignIn={noop} /></If>
      <If when={name === "LoyaltySettingsTab"}><Scroll class="flex-1"><LoyaltySettingsTab /></Scroll></If>
      <If when={name === "MobileAccessSettingsTab"}><Scroll class="flex-1"><MobileAccessSettingsTab /></Scroll></If>
      <If when={name === "OrderFlowSettingsTab"}><Scroll class="flex-1"><OrderFlowSettingsTab /></Scroll></If>
      <If when={name === "Orders" || name === "OrderDetail"}><Orders /></If>
      <If when={name === "PaymentMethodsSection"}><PaymentMethodsSection /></If>
      <If when={name === "PosCartLine"}>
        <PosCartLine
          item={{ key: "i1", quantity: 2, variantName: "Large", addons: [{ id: "a1", name: "Extra cheese", quantity: 1 }] }}
          name="Butter Chicken"
          onChangeQty={noop}
        />
      </If>
      <If when={name === "PosCustomerPicker"}>
        <PosCustomerPicker
          selected={null}
          customers={[{ id: "cust-demo-1", name: "Aarav Sharma", walletBalance: 120 }]}
          query=""
          narrow={false}
          onSearch={noop}
          onSelect={noop}
          onClear={noop}
        />
      </If>
      <If when={name === "PosDiscountFields"}>
        <PosDiscountFields
          type="percentage"
          value="10"
          hasValue={true}
          approval={false}
          pinEmpty={true}
          discount={32}
          decimals={2}
          onType={noop}
          onValue={noop}
          onOpen={noop}
        />
      </If>
      <If when={name === "PosDiscountSheet"}>
        <PosDiscountSheet open={true} approval={true} reason="Staff meal" pin="" onChangeReason={noop} onChangePin={noop} onClose={noop} />
      </If>
      <If when={name === "PosPaid"}>
        <PosPaid
          result={{ billNumber: "B-1001", total: 640, tendered: 1000, change: 360, loyaltyPointsEarned: 12, ticketPath: "/tmp/ticket.bin", ticketBytes: 120 }}
          paidMethod="Cash"
          decimals={2}
          onNew={noop}
        />
      </If>
      <If when={name === "PosTablePicker"}>
        <PosTablePicker
          tables={[
            { id: "tbl-demo-1", number: "1", capacity: 4, status: "available", activeOrder: null },
            { id: "tbl-demo-2", number: "2", capacity: 2, status: "cleaning", activeOrder: null },
          ]}
          holdNote=""
          narrow={false}
          heldFor={() => undefined}
          tableStatus={(t: any) => t.status}
          onTap={noop}
        />
      </If>
      <If when={name === "Pos" || name === "PosPay"}><Pos /></If>
      <If when={name === "PosWorkflowSettingsTab"}><Scroll class="flex-1"><PosWorkflowSettingsTab /></Scroll></If>
      <If when={name === "PrivacySettingsTab"}><Scroll class="flex-1"><PrivacySettingsTab /></Scroll></If>
      <If when={name === "ProductOptionsSheet"}>
        <ProductOptionsSheet
          product={{ name: "Butter Chicken", price: 320 }}
          options={{
            variants: [{ id: "var-demo-large", name: "Large", price: 380 }],
            addonGroups: [
              { id: "g1", name: "Add-ons", required: false, minSelection: 0, maxSelection: 2, addons: [{ id: "addon-demo-oat", name: "Oat milk", price: 30, maxQuantity: 1 }] },
            ],
          }}
          decimals={2}
          onAdd={noop}
          onClose={noop}
        />
      </If>
      <If when={name === "Products"}><Products /></If>
      <If when={name === "QrMenuSettingsTab"}><Scroll class="flex-1"><QrMenuSettingsTab /></Scroll></If>
      <If when={name === "RecipeSection"}>
        <RecipeSection
          items={recipeItems}
          supplies={recipeSupplies}
          onChange={(items: any[]) => recipeItems.set(items)}
          onSave={noop}
          onDelete={noop}
          hasRecipe={() => false}
        />
      </If>
      <If when={name === "Role"}><RoleGate initial="" /></If>
      <If when={name === "ServerAppSettingsTab"}><Scroll class="flex-1"><ServerAppSettingsTab /></Scroll></If>
      <If when={name === "Settings"}><Settings /></If>
      <If when={name === "Split"}><Split billID={1} onClose={noop} /></If>
      <If when={name === "Staff"}><Staff /></If>
      <If when={name === "StationsSection"}><StationsSection /></If>
      <If when={name === "Tables"}><Tables /></If>
      <If when={name === "TaxSection"}><TaxSection /></If>
      <If when={name === "UpdatesSettingsTab"}><Scroll class="flex-1"><UpdatesSettingsTab /></Scroll></If>
      <If when={name === "Waiter"}><Waiter onSignOut={noop} /></If>
      <If when={name === "WhatsAppSection"}><WhatsAppSection /></If>
    </View>
  );
}

function Gallery() {
  const renderKey = () => screen() + "|" + state() + "|" + scale() + "|" + rev();
  return (
    <View testID="gallery-root" class={"flex-1 p-6 gap-4 " + look.page}>
      <Each of={[renderKey()]} key={(k: string) => k}>
        {(k: any) => <Screen name={screen()} />}
      </Each>
    </View>
  );
}

mount(Gallery);
