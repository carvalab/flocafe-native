// Waiter and Kitchen devices with a test hub: send an order with an add-on, see a ready item
// through the hub's SSE stream, and mark it served.
import { afterEach, expect, open, test } from "nsgo/test";
import { selectRole, signOut } from "app/role";
import { listOpenOrders, setItemStatus } from "app/orders";
import { listStations } from "app/stations";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

afterEach(() => {
  try {
    signOut();
  } catch {}
  try {
    selectRole("pos");
  } catch {}
});

test("waiter sends an order with an add-on, sees ready live and marks served", async () => {
  const app = await open("Device.tsx", { width: 390, height: 844 });
  await app.press("id:role-pick-waiter");
  await app.type("id:role-user", ownerID);
  await app.type("id:role-pin", "1234");
  await app.press("id:role-sign-in");
  await app.waitFor("id:waiter-table-1");
  expect(app.shows("Table 1")).toBe(true);

  await app.press("id:waiter-table-1");
  await app.waitFor("id:waiter-search");
  await app.press("id:waiter-product-prod-demo-cappuccino");
  expect(app.shows("id:options-sheet")).toBe(true);
  await app.press("id:option-variant-var-demo-cappuccino-large");
  await app.press("id:option-addon-addon-demo-oat");
  await app.press("id:options-qty-plus");
  expect(app.value("id:options-qty")).toBe("2");
  await app.type("id:options-note", "no sugar");
  await app.press("id:options-add");
  expect(app.shows("id:options-sheet")).toBe(false);
  expect(app.shows("Pay at the counter")).toBe(true);

  await app.press("id:waiter-send");
  await app.waitFor("id:waiter-order");
  // The bottom bar is the only "Pay at the counter" (the order card dropped its copy).
  expect(app.count("text:Pay at the counter")).toBe(1);
  expect(app.shows("2 × Cappuccino (Large)")).toBe(true);
  expect(app.shows("+ Oat milk")).toBe(true);

  const list: any = listOpenOrders(ownerID, "");
  const order = list.find((o: any) =>
    (o.items || []).some((it: any) => it.productName === "Cappuccino" && it.specialInstructions === "no sugar"),
  );
  expect(order !== undefined).toBe(true);
  const item = order.items.find((it: any) => it.specialInstructions === "no sugar");
  expect(item.quantity).toBe(2);
  expect(item.variantName).toBe("Large");
  expect(app.value("id:waiter-item-status-" + item.id)).toBe("Pending");

  // The kitchen moves the item to ready; the waiter screen hears it on SSE.
  setItemStatus(ownerID, item.id, "ready", "pending");
  await app.waitUntil(() => app.value("id:waiter-item-status-" + item.id) === "Ready", { timeout: 5000 });
  expect(app.shows("id:waiter-served-" + item.id)).toBe(true);
  await app.press("id:waiter-served-" + item.id);
  await app.waitUntil(() => app.value("id:waiter-item-status-" + item.id) === "Served", { timeout: 5000 });

  const after: any = listOpenOrders(ownerID, "");
  const servedOrder = after.find((o: any) => o.id === order.id);
  const servedItem = servedOrder.items.find((it: any) => it.id === item.id);
  expect(servedItem.status).toBe("served");
});

// A server user lacks kitchen.status.update by default (FloCafe
// shared/permissions.ts:378). The waiter screen shows the Ready badge and
// no Served button; the hub would refuse the call (app/orders/status.go:23).
test("waiter with a server role sees the Ready badge with no Served button", async () => {
  selectRole("waiter");
  const app = await open("Device.tsx", { width: 390, height: 844 });
  await app.type("id:role-user", ownerID);
  await app.type("id:role-pin", "1234");
  await app.press("id:role-sign-in");
  await app.waitFor("id:waiter-table-1");
  await app.press("id:waiter-table-1");
  await app.waitFor("id:waiter-product-prod-demo-cola");
  await app.press("id:waiter-product-prod-demo-cola");
  await app.press("id:waiter-send");
  await app.waitFor("id:waiter-order");

  const list: any = listOpenOrders(ownerID, "");
  const order = list.find((o: any) => (o.items || []).some((it: any) => it.productName === "Cola"));
  const item = order.items.find((it: any) => it.productName === "Cola");
  setItemStatus(ownerID, item.id, "ready", "pending");

  await app.press("id:waiter-sign-out");
  await app.waitFor("id:role-user");
  await app.clear("id:role-user");
  await app.type("id:role-user", "user-demo-server");
  await app.type("id:role-pin", "1234");
  await app.press("id:role-sign-in");
  await app.waitFor("id:waiter-table-1");
  await app.press("id:waiter-table-1");
  await app.waitFor("id:waiter-order");
  await app.waitUntil(() => app.value("id:waiter-item-status-" + item.id) === "Ready", { timeout: 5000 });
  expect(app.shows("id:waiter-served-" + item.id)).toBe(false);
});

// FloCafe's demo database has no kitchen stations. The kitchen stays up and shows
// every ticket, as FloCafe does with no station_id (main/routes/kds.ts:133,195).
test("a kitchen with no stations shows a new ticket and moves it", async () => {
  expect((listStations(ownerID) as any[]).length).toBe(0);
  const pos = await open("App.tsx", { width: 1280, height: 800 });
  await pos.press("id:pin-user-" + ownerID);
  for (const d of "1234") await pos.press("id:pin-digit-" + d);
  await pos.press("id:sign-in");
  await pos.press("id:table-1");
  await pos.press("id:product-prod-demo-butter-chicken");
  await pos.press("id:send-kitchen");
  await pos.press("id:sign-out");

  selectRole("kitchen");
  const app = await open("Device.tsx", { width: 1280, height: 800 });
  await app.type("id:role-user", ownerID);
  await app.type("id:role-pin", "1234");
  await app.press("id:role-sign-in");
  await app.waitFor("text:1× Butter Chicken");
  expect(app.shows("id:kitchen-error")).toBe(false);
  // The board is the whole window: no sign-in title or card around it.
  expect(app.shows("id:role-label")).toBe(false);
  await app.press("text:Ready >> nth=0");
  await app.waitFor("text:Served");
});
