// The cash drawer movement sheet and the Orders cancel action.
import { expect, open, test } from "nsgo/test";
import { businessToday, closeSession, currentSession, listMovements } from "app/cashsessions";
import { getOrder } from "app/orders";
import { startOrder } from "app/pos";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("cash drawer sheet records a pay-out and voids it with a reason", async () => {
  const app = await open("App.tsx", { width: 1280, height: 800 });
  await signIn(app);
  await app.press("id:nav-cash");
  if (app.shows("id:cash-open")) {
    await app.type("id:cash-opening-float", "1000");
    await app.press("id:cash-open");
  }
  await app.press("id:cash-movements-open");
  expect(app.shows("id:cash-movement-panel")).toBe(true);
  await app.press("id:cash-move-pay-out");
  await app.type("id:cash-move-amount", "100");
  await app.type("id:cash-move-reason", "Milk delivery");
  await app.press("id:cash-move-record");
  expect(app.value("id:cash-move-status")).toBe("Movement recorded");
  const date = businessToday(ownerID);
  const listed: any = listMovements(ownerID, date);
  const row = (listed.movements || []).find((m: any) => m.movementType === "pay_out" && m.reason === "Milk delivery");
  expect(Boolean(row)).toBe(true);
  expect(app.shows("id:cash-move-row-" + row.id)).toBe(true);
  await app.press("id:cash-move-void-" + row.id);
  await app.type("id:cash-move-void-reason", "wrong amount");
  await app.press("id:cash-move-void-confirm");
  expect(app.value("id:cash-move-status")).toBe("Movement voided");
  const after: any = listMovements(ownerID, date);
  const voided = (after.movements || []).find((m: any) => m.id === row.id);
  expect(Boolean(voided.voidedAt)).toBe(true);
  await app.press("id:cash-movement-close");
  const cur: any = currentSession(ownerID, 0);
  if (cur && cur.id > 0) closeSession(ownerID, cur.id, cur.expectedCashCents, "test cleanup");
  await app.press("id:sign-out");
});

test("orders detail cancels an order with a reason and keeps the totals", async () => {
  const app = await open("App.tsx", { width: 1280, height: 800 });
  await signIn(app);
  const started: any = startOrder(ownerID, {
    items: [{ productID: "prod-demo-butter-chicken", quantity: 1, itemDiscount: 0 }],
    orderType: "takeaway",
    orderDiscountValue: 0,
  }, "", "");
  await app.press("id:nav-orders");
  await app.press("id:order-latest");
  expect(app.shows("id:order-cancel-open")).toBe(true);
  await app.press("id:order-cancel-open");
  expect(app.shows("id:cancel-order-panel")).toBe(true);
  await app.type("id:cancel-order-reason", "customer changed mind");
  await app.press("id:cancel-order-confirm");
  expect(app.value("id:order-action-status")).toBe("Order cancelled");
  expect(app.shows("id:order-cancelled-banner")).toBe(true);
  const order: any = getOrder(ownerID, started.orderID);
  expect(order.status).toBe("cancelled");
  expect(order.cancellationReason).toBe("customer changed mind");
  expect(Number(order.total)).toBeGreaterThan(0);
  await app.press("id:orders-back");
  await app.press("id:sign-out");
});
