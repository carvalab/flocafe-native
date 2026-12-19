// The MVP flow: sign in with PIN, open a table, add items, pay cash, write the ticket file.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  await app.press("id:pin-digit-1");
  await app.press("id:pin-digit-2");
  await app.press("id:pin-digit-3");
  await app.press("id:pin-digit-4");
  await app.press("id:sign-in");
}

test("opens a table, adds items and pays cash", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  expect(app.value("id:signed-in-user")).toBe("Demo Owner");
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:product-prod-demo-butter-chicken");
  expect(app.value("id:qty-prod-demo-butter-chicken")).toBe("2");
  expect(app.value("id:subtotal")).toBe("₹640.00");
  expect(app.value("id:total")).toBe("₹640.00");
  await app.press("id:plus-prod-demo-butter-chicken");
  expect(app.value("id:qty-prod-demo-butter-chicken")).toBe("3");
  await app.press("id:minus-prod-demo-butter-chicken");
  expect(app.value("id:qty-prod-demo-butter-chicken")).toBe("2");
  await app.press("id:pay");
  await app.clear("id:tendered");
  await app.type("id:tendered", "700");
  expect(app.value("id:change")).toBe("₹60.00");
  await app.press("id:complete-payment");
  expect(app.shows("Paid")).toBe(true);
  expect(String(app.value("id:ticket-path")).endsWith(".bin")).toBe(true);
  await app.press("id:new-order");
  expect(app.shows("Tables")).toBe(true);
  await app.press("id:sign-out");
  expect(app.shows("Choose a staff member.")).toBe(true);
});

test("wrong PIN shows an error and does not sign in", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await app.press("id:pin-user-" + ownerID);
  await app.press("id:pin-digit-0");
  await app.press("id:pin-digit-0");
  await app.press("id:pin-digit-0");
  await app.press("id:pin-digit-0");
  await app.press("id:sign-in");
  expect(app.shows("invalid PIN")).toBe(true);
  expect(app.shows("Sign out")).toBe(false);
  expect(app.value("id:pin-display")).toBe("Enter PIN");
  await app.press("id:pin-digit-1");
  await app.press("id:pin-digit-2");
  await app.press("id:pin-digit-3");
  await app.press("id:pin-digit-4");
  await app.press("id:sign-in");
  expect(app.value("id:signed-in-user")).toBe("Demo Owner");
});

test("settings save and load", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-settings");
  expect(app.value("id:settings-name")).toBe("Demo Cafe");
  await app.press("id:settings-nav-printer");
  expect(app.shows("id:preview-ready")).toBe(true);
  await app.press("id:settings-nav-business");
  await app.clear("id:settings-name");
  await app.type("id:settings-name", "Cafe Test");
  await app.press("id:settings-save");
  expect(app.value("id:settings-status")).toBe("Saved");
  await app.press("id:nav-pos");
  await app.press("id:nav-settings");
  expect(app.value("id:settings-name")).toBe("Cafe Test");
  await app.clear("id:settings-name");
  await app.type("id:settings-name", "Demo Cafe");
  await app.press("id:settings-save");
  await app.press("id:sign-out");
});

test("settings kitchen section saves KOT options and previews the ticket", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-kitchen");
  expect(app.shows("id:settings-kds-enabled-state >> state:checked")).toBe(true);
  expect(app.shows("id:settings-kot-enabled-state >> state:checked")).toBe(true);
  expect(app.shows("id:settings-kot-auto-state >> state:unchecked")).toBe(true);
  await app.press("id:settings-kot-auto");
  expect(app.shows("id:settings-kot-auto-state >> state:checked")).toBe(true);
  await app.press("id:settings-kot-preview-button");
  expect(app.shows("id:kot-preview")).toBe(true);
  expect(app.value("id:kot-preview-note")).toBe("Kitchen ticket preview updated");
  await app.press("id:settings-save");
  expect(app.value("id:settings-status")).toBe("Saved");
  await app.press("id:settings-kot-auto");
  await app.press("id:settings-save");
  expect(app.shows("id:settings-kot-auto-state >> state:unchecked")).toBe(true);
  await app.press("id:sign-out");
});

test("send to kitchen prints one ticket per send with the new items", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:send-kitchen");
  expect(String(app.value("id:kot-status")).includes("KOT sent · 1 item · ORD-")).toBe(true);
  expect(app.shows("id:open-order")).toBe(true);
  await app.press("id:product-prod-demo-dal-makhani");
  await app.press("id:send-kitchen");
  expect(String(app.value("id:kot-status")).includes("KOT sent · 1 item · ORD-")).toBe(true);
  // Pay the open order so table 1 is free for the other tests.
  await app.press("id:pay-open-order");
  await app.press("id:complete-payment");
  await app.press("id:new-order");
  await app.press("id:sign-out");
});

test("collapsed sidebar is an icon rail and switches screens", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  expect(app.shows("id:signed-in-user")).toBe(true);
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("label:Sidebar");
  expect(app.shows("id:sidebar")).toBe(true);
  expect(app.shows("id:signed-in-user")).toBe(false);
  expect(app.shows("id:sign-out")).toBe(true);
  expect(app.value("id:qty-prod-demo-butter-chicken")).toBe("1");
  await app.press("id:nav-orders");
  expect(app.shows("id:orders-screen")).toBe(true);
  await app.press("label:Sidebar");
  expect(app.shows("id:signed-in-user")).toBe(true);
});

test("narrow window starts on the icon rail", async () => {
  const app = await open("App.tsx", { width: 1000, height: 768 });
  await signIn(app);
  expect(app.shows("id:sidebar")).toBe(true);
  expect(app.shows("id:signed-in-user")).toBe(false);
  await app.press("id:nav-dashboard");
  expect(app.shows("id:dashboard-screen")).toBe(true);
});

test("sidebar switches screens", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-orders");
  expect(app.shows("id:orders-screen")).toBe(true);
  expect(app.shows("Orders")).toBe(true);
  await app.press("id:nav-dashboard");
  expect(app.shows("id:dashboard-screen")).toBe(true);
  expect(app.shows("Sales by hour")).toBe(true);
  await app.press("id:nav-settings");
  expect(app.shows("Settings")).toBe(true);
  await app.press("id:nav-pos");
  expect(app.shows("Tables")).toBe(true);
});

test("orders list shows the sale, opens detail and reprints", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.clear("id:tendered");
  await app.type("id:tendered", "400");
  await app.press("id:complete-payment");
  await app.press("id:new-order");
  await app.press("id:nav-orders");
  expect(app.shows("id:order-latest")).toBe(true);
  await app.press("id:order-latest");
  expect(app.value("id:order-detail-number")).toBeTruthy();
  expect(app.shows("Butter Chicken")).toBe(true);
  expect(app.value("id:order-detail-bill")).toBeTruthy();
  await app.press("id:orders-reprint");
  expect(String(app.value("id:orders-reprint-note")).includes(".bin")).toBe(true);
  await app.press("id:orders-back");
  expect(app.shows("id:order-latest")).toBe(true);
  await app.press("id:orders-range-7d");
  expect(app.shows("id:order-latest")).toBe(true);
});

test("dashboard shows today's numbers and switches ranges", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-dashboard");
  expect(app.shows("id:dashboard-screen")).toBe(true);
  expect(String(app.value("id:dash-sales")).includes("₹")).toBe(true);
  expect(app.value("id:dash-orders")).toBeTruthy();
  expect(app.value("id:dash-average")).toBeTruthy();
  expect(app.shows("Payments")).toBe(true);
  expect(app.shows("Top products")).toBe(true);
  expect(app.shows("Sales by hour")).toBe(true);
  await app.press("id:dash-range-7d");
  expect(String(app.value("id:dash-sales")).includes("₹")).toBe(true);
  await app.press("id:dash-range-30d");
  expect(String(app.value("id:dash-sales")).includes("₹")).toBe(true);
  expect(app.shows("id:dash-hours-chart")).toBe(true);
});

test("splits a check into equal cash parts and prints each ticket", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.press("id:split");
  expect(app.shows("Split check")).toBe(true);
  expect(app.value("id:split-balance")).toBe("₹640.00");
  expect(app.value("id:split-share-0")).toBe("₹320.00");
  expect(app.value("id:split-share-1")).toBe("₹320.00");
  await app.press("id:split-pay-0");
  expect(app.value("id:split-balance")).toBe("₹320.00");
  expect(String(app.value("id:split-ticket-path")).endsWith("-part-1.bin")).toBe(true);
  await app.press("id:split-pay-0");
  expect(app.value("id:split-balance")).toBe("₹0.00");
  expect(app.value("id:split-status")).toBe("Paid");
  expect(String(app.value("id:split-ticket-path")).endsWith("-part-2.bin")).toBe(true);
});

test("creates a product and pays it with a custom method at once", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const productName = "MVP Dish " + suffix;
  const methodName = "MVP Voucher " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);

  await app.press("id:nav-settings");
  await app.press("id:settings-nav-payment");
  await app.type("id:payment-new-name", methodName);
  await app.press("id:payment-add");
  expect(app.shows(methodName)).toBe(true);

  await app.press("id:nav-products");
  expect(app.shows("Products")).toBe(true);
  await app.press("id:category-row-cat-demo-main");
  await app.press("id:product-new");
  await app.type("id:product-name", productName);
  await app.type("id:product-price", "123.45");
  await app.press("id:product-save");
  expect(app.shows(productName)).toBe(true);
  expect(app.shows("₹123.45")).toBe(true);

  await app.press("id:nav-pos");
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("text:" + productName);
  expect(app.value("id:subtotal")).toBe("₹123.45");
  await app.press("id:pay");
  await app.press("text:" + methodName);
  expect(app.shows("Charge the full amount by " + methodName + ".")).toBe(true);
  await app.press("id:complete-payment");
  expect(app.shows("Paid")).toBe(true);
  expect(app.shows(methodName)).toBe(true);
  expect(String(app.value("id:ticket-path")).endsWith(".bin")).toBe(true);

  // Hide the newly created product again so the POS stays clean for other tests.
  await app.press("id:nav-products");
  await app.press("id:category-row-cat-demo-main");
  await app.press("text:" + productName);
  await app.press("id:product-visible");
  await app.press("id:product-save");
  expect(app.shows("Hidden")).toBe(true);
});

test("splits a check by item into separate bills and pays one part", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  // Split checks ship off (main/routes/settings.ts:192); turn them on first.
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-payment");
  if (app.value("id:split-checks-state") !== "Enabled") {
    await app.press("id:split-checks-toggle");
  }
  expect(app.value("id:split-checks-state")).toBe("Enabled");
  await app.press("id:nav-pos");
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.press("id:split");
  await app.press("id:split-more");
  await app.press("id:split-mode-items");
  expect(app.shows("Create 2 checks")).toBe(true);
  await app.press("id:split-create");
  expect(app.shows("Guest 1")).toBe(true);
  await app.press("id:split-part-pay-0");
  expect(app.shows("Paid")).toBe(true);
  expect(String(app.value("id:split-ticket-path")).endsWith(".bin")).toBe(true);
  // Pay the other part so the table 1 order closes for the other tests.
  await app.press("id:split-part-pay-1");
});

test("staff screen creates, edits and deactivates a staff member", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const name = "MVP Server " + suffix;
  const edited = "MVP Server Edited " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  expect(app.shows("id:nav-staff")).toBe(true);
  await app.press("id:nav-staff");
  expect(app.shows("id:staff-screen")).toBe(true);
  await app.press("id:staff-new");
  await app.type("id:staff-name", name);
  await app.type("id:staff-email", "server" + suffix + "@example.com");
  await app.type("id:staff-pin", "2468");
  await app.type("id:staff-password", "secret1");
  await app.press("id:staff-save");
  expect(app.value("id:staff-status")).toBe("Saved");
  expect(app.shows(name)).toBe(true);

  await app.type("id:staff-search", "MVP Server " + suffix);
  expect(app.shows(name)).toBe(true);
  await app.clear("id:staff-search");

  await app.press("text:" + name);
  await app.clear("id:staff-name");
  await app.type("id:staff-name", edited);
  await app.clear("id:staff-pin");
  await app.type("id:staff-pin", "13579");
  await app.press("id:staff-save");
  expect(app.shows(edited)).toBe(true);

  await app.press("text:" + edited);
  await app.press("id:staff-toggle-active");
  expect(app.value("id:staff-status")).toBe("Deactivated");
  await app.press("id:staff-cancel");
  expect(app.shows("Inactive")).toBe(true);
  await app.press("id:sign-out");
});

test("customers screen creates, searches, edits and shows order history", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const digits = String(Math.floor(Math.random() * 1e5)).padStart(5, "0");
  const name = "MVP Guest " + suffix;
  const edited = "MVP Guest Edited " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  expect(app.shows("id:nav-customers")).toBe(true);
  await app.press("id:nav-customers");
  expect(app.shows("id:customers-screen")).toBe(true);
  await app.press("id:customers-new");
  await app.type("id:customers-name", name);
  await app.type("id:customers-phone", "90002 " + digits);
  await app.type("id:customers-email", "guest" + suffix + "@example.com");
  await app.press("id:customers-advanced");
  await app.type("id:customers-address", "12 Test Lane");
  await app.press("id:customers-save");
  expect(app.value("id:customers-status")).toBe("Saved");
  expect(app.value("id:customers-detail-name")).toBe(name);
  expect(app.shows("id:customers-no-orders")).toBe(true);
  expect(app.shows("id:customers-detail-wallet")).toBe(true);

  await app.press("id:customers-back");
  await app.type("id:customers-search", name);
  expect(app.shows(name)).toBe(true);
  await app.clear("id:customers-search");
  await app.type("id:customers-search", "90002 " + digits);
  expect(app.shows(name)).toBe(true);
  await app.clear("id:customers-search");
  await app.type("id:customers-search", "no-such-person-zz");
  expect(app.shows("id:customers-empty")).toBe(true);
  await app.clear("id:customers-search");

  await app.clear("id:customers-search");
  await app.press("text:" + name);
  await app.press("id:customers-edit");
  await app.clear("id:customers-name");
  await app.type("id:customers-name", edited);
  await app.press("id:customers-save");
  expect(app.value("id:customers-detail-name")).toBe(edited);
  await app.press("id:sign-out");
});

test("PIN lockout shows the message and time left; other staff still sign in", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const name = "MVP Locked " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-staff");
  await app.press("id:staff-new");
  await app.type("id:staff-name", name);
  await app.type("id:staff-email", "locked" + suffix + "@example.com");
  await app.type("id:staff-pin", "4321");
  await app.type("id:staff-password", "secret1");
  await app.press("id:staff-save");
  expect(app.value("id:staff-status")).toBe("Saved");
  await app.press("id:sign-out");

  await app.press("text:" + name);
  for (let i = 0; i < 5; i++) {
    for (const d of ["0", "0", "0", "0"]) await app.press("id:pin-digit-" + d);
    await app.press("id:sign-in");
  }
  expect(app.value("id:login-error")).toBe("Too many failed attempts. Try again in 15 minutes.");
  expect(String(app.value("id:login-error")).includes("15 minutes")).toBe(true);
  await app.press("id:pin-cancel");
  await app.press("id:pin-user-" + ownerID);
  await app.press("id:pin-digit-1");
  await app.press("id:pin-digit-2");
  await app.press("id:pin-digit-3");
  await app.press("id:pin-digit-4");
  await app.press("id:sign-in");
  expect(app.value("id:signed-in-user")).toBe("Demo Owner");
  await app.press("id:sign-out");
});

test("server role does not see the Staff route", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const name = "MVP Role " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-staff");
  await app.press("id:staff-new");
  await app.type("id:staff-name", name);
  await app.type("id:staff-email", "role" + suffix + "@example.com");
  await app.type("id:staff-pin", "8642");
  await app.type("id:staff-password", "secret1");
  await app.press("id:staff-save");
  await app.press("id:sign-out");

  await app.press("text:" + name);
  await app.press("id:pin-digit-8");
  await app.press("id:pin-digit-6");
  await app.press("id:pin-digit-4");
  await app.press("id:pin-digit-2");
  await app.press("id:sign-in");
  expect(app.value("id:signed-in-user")).toBe(name);
  expect(app.shows("id:nav-customers")).toBe(true);
  expect(app.shows("id:nav-staff")).toBe(false);
  await app.press("id:sign-out");
});

test("cashier does not see Dashboard, Staff or Products and sees Settings", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const name = "MVP Cashier " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-staff");
  await app.press("id:staff-new");
  await app.type("id:staff-name", name);
  await app.type("id:staff-email", "cashier" + suffix + "@example.com");
  await app.type("id:staff-pin", "9753");
  await app.type("id:staff-password", "secret1");
  await app.press("id:staff-advanced");
  await app.press("id:staff-role");
  await app.press("role:option Cashier");
  await app.press("id:staff-save");
  expect(app.value("id:staff-status")).toBe("Saved");
  await app.press("id:sign-out");

  await app.press("text:" + name);
  await app.press("id:pin-digit-9");
  await app.press("id:pin-digit-7");
  await app.press("id:pin-digit-5");
  await app.press("id:pin-digit-3");
  await app.press("id:sign-in");
  expect(app.value("id:signed-in-user")).toBe(name);
  expect(app.shows("id:nav-pos")).toBe(true);
  expect(app.shows("id:nav-orders")).toBe(true);
  expect(app.shows("id:nav-dashboard")).toBe(false);
  expect(app.shows("id:nav-settings")).toBe(true);
  expect(app.shows("id:nav-staff")).toBe(false);
  expect(app.shows("id:nav-products")).toBe(false);
  await app.press("id:sign-out");
});

test("hold order saves the cart, marks the table held and tapping the held table resumes it", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:product-prod-demo-dal-makhani");
  expect(app.value("id:subtotal")).toBe("₹540.00");
  await app.press("id:hold-order");
  expect(app.value("id:pos-hold-note")).toBe("Order held for Table 1");
  expect(app.shows("id:table-held-1")).toBe(true);
  expect(app.shows("text:4 seats · Held")).toBe(true);
  expect(app.shows("text:4 seats · held")).toBe(false);
  // FloCafe POS restores the held items into the cart and frees the table.
  await app.press("id:table-1");
  expect(app.shows("id:qty-prod-demo-butter-chicken")).toBe(true);
  expect(app.value("id:subtotal")).toBe("₹540.00");
  await app.press("label:Back to tables");
  expect(app.shows("id:table-held-1")).toBe(false);
  await app.press("id:sign-out");
});

test("POS discount applies to the quote and an order; tapping an occupied table opens that order", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:product-prod-demo-dal-makhani");
  const subtotal = app.value("id:subtotal");
  expect(subtotal).toBe("₹540.00");
  await app.type("id:pos-discount-value", "10");
  expect(app.value("id:pos-discount-total")).toBe("₹54.00");
  expect(app.value("id:total")).toBe("₹486.00");
  await app.press("id:send-kitchen");
  const kot = String(app.value("id:kot-status"));
  const orderNumber = kot.slice(kot.lastIndexOf("ORD-")).trim();
  // Tapping the occupied table opens the active order instead of starting a second one.
  await app.press("label:Back to tables");
  await app.press("id:table-1");
  expect(String(app.value("id:open-order")).includes(orderNumber)).toBe(true);
  expect(app.shows("id:pay-open-order")).toBe(true);
  await app.press("id:nav-orders");
  await app.press("id:order-latest");
  expect(app.shows("id:order-discount-value")).toBe(true);
  await app.press("text:Remove >> nth=0");
  expect(app.value("id:order-action-status")).toBe("Item removed");
  await app.type("id:order-discount-value", "5");
  await app.press("id:order-discount-apply");
  expect(String(app.value("id:order-action-status")).includes("Discount ₹")).toBe(true);
  // Pay the open order so table 1 is free for the other tests.
  await app.press("id:take-payment");
  expect(String(app.value("id:order-action-status")).startsWith("Paid ₹")).toBe(true);
  await app.press("id:orders-back");
  await app.press("id:sign-out");
});

test("Orders detail refunds a paid bill with manager PIN", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.clear("id:tendered");
  await app.type("id:tendered", "400");
  await app.press("id:complete-payment");
  await app.press("id:new-order");
  await app.press("id:nav-orders");
  await app.press("id:order-latest");
  expect(app.shows("id:refund-apply")).toBe(false);
  await app.press("id:refund-open");
  expect(app.shows("id:refund-apply")).toBe(true);
  expect(app.value("id:refund-approver-name")).toBe("Approver: Demo Owner");
  await app.clear("id:refund-amount");
  await app.type("id:refund-amount", "100");
  await app.type("id:refund-reason", "test refund");
  await app.type("id:refund-pin", "1234");
  await app.press("id:refund-apply");
  expect(app.value("id:order-action-status")).toBe("Refunded ₹100.00");
  expect(app.shows("cash · test refund")).toBe(true);
  await app.press("id:orders-back");
  await app.press("id:sign-out");
});

test("Cash shift opens with float, tracks expected cash and closes with variance", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-cash");
  expect(app.shows("id:cash-screen")).toBe(true);
  await app.type("id:cash-opening-float", "1000");
  await app.press("id:cash-open");
  expect(app.value("id:cash-status")).toBe("Shift opened");
  expect(app.value("id:cash-expected")).toBe("₹1,000.00");
  await app.press("id:nav-pos");
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.clear("id:tendered");
  await app.type("id:tendered", "400");
  await app.press("id:complete-payment");
  await app.press("id:new-order");
  await app.press("id:nav-cash");
  expect(app.value("id:cash-expected")).toBe("₹1,320.00");
  await app.clear("id:cash-counted");
  await app.type("id:cash-counted", "1320");
  await app.press("id:cash-close");
  expect(app.value("id:cash-status")).toBe("Shift closed");
  expect(app.value("id:cash-result-variance")).toBe("₹0.00");
  await app.press("id:sign-out");
});

test("inventory adds a supply, records a movement and exports CSV", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const name = "MVP Beans " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-inventory");
  expect(app.shows("id:inventory-screen")).toBe(true);
  await app.press("id:inventory-add");
  await app.type("id:inventory-name", name);
  await app.type("id:inventory-opening", "5");
  await app.type("id:inventory-threshold", "1");
  await app.press("id:inventory-save");
  expect(app.value("id:inventory-status")).toBe("Saved");
  expect(app.shows(name)).toBe(true);
  await app.press("text:" + name + " >> nth=0");
  await app.press("id:inventory-movement");
  await app.type("id:inventory-move-qty", "2");
  await app.press("id:inventory-move-save");
  expect(app.value("id:inventory-status")).toBe("Movement recorded");
  expect(app.shows("Recent movements")).toBe(true);
  await app.press("id:inventory-advanced");
  await app.press("id:inventory-export");
  expect(String(app.value("id:inventory-csv-out")).includes(name)).toBe(true);
  await app.press("text:" + name + " >> nth=0");
  await app.press("id:inventory-delete");
  expect(app.value("id:inventory-status")).toBe("Archived");
});

test("expenses create a category, add, edit and void an expense", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const catName = "AAA Rent " + suffix;
  const desc = "MVP Rent " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-expenses");
  expect(app.shows("id:expenses-screen")).toBe(true);
  await app.press("id:expenses-categories");
  await app.type("id:category-name", catName);
  await app.press("id:category-save");
  expect(app.value("id:expenses-status")).toBe("Category saved");
  await app.press("id:expenses-add");
  await app.type("id:expense-description", desc);
  await app.type("id:expense-amount", "125.50");
  await app.type("id:expense-payee", "Landlord");
  await app.press("id:expense-save");
  expect(app.value("id:expenses-status")).toBe("Saved");
  expect(app.shows(desc)).toBe(true);
  expect(String(app.value("id:expenses-total")).includes("125.50")).toBe(true);
  await app.press("text:" + desc);
  await app.type("id:expense-reason", "typo");
  await app.clear("id:expense-description");
  await app.type("id:expense-description", desc + " fixed");
  await app.press("id:expense-save");
  expect(app.value("id:expenses-status")).toBe("Replaced");
  expect(app.shows(desc + " fixed")).toBe(true);
  await app.press("text:" + desc + " fixed");
  await app.type("id:expense-reason", "duplicate");
  await app.press("id:expense-void");
  expect(app.value("id:expenses-status")).toBe("Voided");
});
