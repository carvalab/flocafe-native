// TSX part of the accessibility gate (docs/ux/a11y.md). The full tree audit
// (roles, names, Tab reading order, focus ring) is app/a11y_gate_test.go,
// because nsgo-tsx v0.2.0's nsgo/test App has no view-tree access. This test
// covers what nsgo/test can query with selectors: every gallery screen
// mounts and every interactive role carries a label or visible text.
import { expect, open, test } from "nsgo/test";

const screens = [
  "AccountSettingsTab",
  "AppearanceSettingsTab",
  "Cash",
  "CountersSettingsTab",
  "Customers",
  "Dashboard",
  "DataSettingsTab",
  "DiscountsSettingsTab",
  "Expenses",
  "Inventory",
  "KitchenCore",
  "Kitchen",
  "Login",
  "LoyaltySettingsTab",
  "MobileAccessSettingsTab",
  "OrderFlowSettingsTab",
  "Orders",
  "PaymentMethodsSection",
  "PosCartLine",
  "PosCustomerPicker",
  "PosDiscountFields",
  "PosDiscountSheet",
  "PosPaid",
  "PosTablePicker",
  "Pos",
  "PosWorkflowSettingsTab",
  "PrivacySettingsTab",
  "ProductOptionsSheet",
  "Products",
  "QrMenuSettingsTab",
  "RecipeSection",
  "Role",
  "ServerAppSettingsTab",
  "Settings",
  "Split",
  "Staff",
  "StationsSection",
  "Tables",
  "TaxSection",
  "UpdatesSettingsTab",
  "Waiter",
  "WhatsAppSection",
];

const interactive = [
  "button",
  "link",
  "checkbox",
  "switch",
  "radio",
  "tab",
  "option",
  "combobox",
  "textbox",
  "searchbox",
  "spinbutton",
  "adjustable",
  "menuitem",
  "menuitemcheckbox",
  "menuitemradio",
];

// Known failures: text fields with no label and no text, listed with
// their testID in docs/ux/a11y.md. A new failure fails this test.
const known: Record<string, number> = {
  "Cash": 1,
  "Customers": 1,
  "DiscountsSettingsTab": 1,
  "Expenses": 2,
  "LoyaltySettingsTab": 1,
  "OrderFlowSettingsTab": 1,
  "Orders": 1,
  "PaymentMethodsSection": 1,
  "PosCustomerPicker": 1,
  "PosDiscountFields": 1,
  "PosDiscountSheet": 2,
  "RecipeSection": 1,
  "Settings": 4,
  "Staff": 1,
  "Waiter": 1,
};

test("every gallery screen mounts with no nameless interactive control", async () => {
  const app = await open("zz-gallery.tsx", {
    width: 1280,
    height: 800,
    host: { params: { screen: screens[0] }, handlers: { env: null } },
  });
  const failures: string[] = [];
  for (let i = 0; i < screens.length; i++) {
    const name = screens[i];
    if (i > 0) await app.host.send("screen", name);
    await app.waitFor("id:gallery-screen-" + name);
    for (const role of interactive) {
      const total = app.count("role:" + role);
      if (total === 0) continue;
      // role:<role> /./ matches when the label or the visible text is non-empty.
      const named = app.count("role:" + role + " /./");
      if (named < total) {
        const missing = total - named;
        const allowed = role === "textbox" ? known[name] || 0 : 0;
        if (missing > allowed) {
          failures.push(name + ": " + (missing - allowed) + " role=" + role + " with no label and no text");
        }
      }
    }
  }
  expect(failures).toEqual([]);
});
