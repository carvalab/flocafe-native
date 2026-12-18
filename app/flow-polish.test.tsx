// The polished MVP flows: exact cash and number pad, product search, send to kitchen and pay the open order,
// order search, take payment on an open order, counted cash before close, and Go error messages.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
  await app.press("id:table-1");
}

test("cash screen prefills the exact amount and the number pad changes it", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  expect(app.value("id:tendered")).toBe("320");
  expect(app.value("id:change")).toBe("₹0.00");
  expect(app.shows("Complete payment · ₹320.00")).toBe(true);
  await app.press("id:numpad-clear");
  await app.press("id:numpad-5");
  await app.press("id:numpad-0");
  await app.press("id:numpad-0");
  expect(app.value("id:tendered")).toBe("500");
  expect(app.value("id:change")).toBe("₹180.00");
  await app.press("id:numpad-exact");
  expect(app.value("id:tendered")).toBe("320");
  await app.press("id:complete-payment");
  expect(app.shows("Paid")).toBe(true);
  await app.press("id:new-order");
  await app.press("id:sign-out");
});

test("POS shows all products, filters by category and product search", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  expect(app.shows("id:product-prod-demo-butter-chicken")).toBe(true);
  expect(app.shows("id:product-prod-demo-cola")).toBe(true);
  await app.type("id:pos-search", "cola");
  expect(app.shows("id:product-prod-demo-cola")).toBe(true);
  expect(app.shows("id:product-prod-demo-butter-chicken")).toBe(false);
  await app.clear("id:pos-search");
  await app.press("id:category-cat-demo-starters");
  expect(app.shows("id:product-prod-demo-paneer-tikka")).toBe(true);
  expect(app.shows("id:product-prod-demo-cola")).toBe(false);
  await app.press("id:sign-out");
});

test("send to kitchen then pay the open order from the POS", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:send-kitchen");
  expect(String(app.value("id:kot-status")).includes("KOT sent · 1 item · ORD-")).toBe(true);
  expect(app.shows("id:pay-open-order")).toBe(true);
  await app.press("id:pay-open-order");
  expect(app.value("id:due")).toBe("₹320.00");
  expect(app.value("id:tendered")).toBe("320");
  await app.press("id:complete-payment");
  expect(app.shows("Paid")).toBe(true);
  expect(String(app.value("id:ticket-path")).endsWith(".bin")).toBe(true);
  expect(app.value("id:paid-change")).toBe("₹0.00");
  await app.press("id:new-order");
  expect(app.shows("Tables")).toBe(true);
  await app.press("id:sign-out");
});

test("orders detail takes payment on an open order and searches by order number", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:send-kitchen");
  const kot = String(app.value("id:kot-status"));
  const orderNumber = kot.slice(kot.lastIndexOf("ORD-")).trim();
  await app.press("id:nav-orders");
  expect(app.shows("id:orders-screen")).toBe(true);
  await app.type("id:orders-search", "no-such-order-zzz");
  expect(app.shows("id:orders-empty")).toBe(true);
  await app.clear("id:orders-search");
  await app.type("id:orders-search", orderNumber);
  expect(app.shows("id:order-latest")).toBe(true);
  await app.press("id:order-latest");
  expect(app.shows("id:take-payment")).toBe(true);
  await app.press("id:take-payment");
  expect(app.value("id:order-action-status")).toBe("Paid ₹320.00");
  expect(app.shows("id:take-payment")).toBe(false);
  await app.press("id:orders-back");
  await app.press("id:sign-out");
});

test("cash shift close asks for the counted cash and shows the Go error message", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-cash");
  await app.type("id:cash-opening-float", "1000");
  await app.press("id:cash-open");
  expect(app.value("id:cash-status")).toBe("Shift opened");
  expect(app.value("id:cash-counted")).toBe("");
  await app.press("id:cash-close");
  expect(app.shows("Enter the counted cash before closing the shift")).toBe(true);
  expect(app.shows("id:cash-result-variance")).toBe(false);
  await app.type("id:cash-counted", "1000");
  await app.press("id:cash-close");
  expect(app.value("id:cash-status")).toBe("Shift closed");
  expect(app.value("id:cash-result-variance")).toBe("₹0.00");
  await app.press("id:sign-out");
});

test("short cash shows the Go error message, not a code", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.clear("id:tendered");
  await app.type("id:tendered", "100");
  await app.press("id:complete-payment");
  expect(app.shows("id:error")).toBe(true);
  expect(app.shows("Paid")).toBe(false);
  await app.press("id:sign-out");
});
