// split_checks_enabled gates guest-check splitting like FloCafe: the "By item"
// chip hides (frontend/src/components/pos/PaymentModal.tsx:1073-1074) while the
// equal-share split stays, and the route refuses when off
// (main/routes/bills.ts:2094-2096).
import { expect, open, test } from "nsgo/test";
import { listOrders } from "app/orders";
import { payBillWithMethod } from "app/pos";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

async function setSplitChecks(app: any, on: boolean) {
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-payment");
  expect(app.shows("id:split-checks-toggle")).toBe(true);
  if ((app.value("id:split-checks-state") === "Enabled") !== on) {
    await app.press("id:split-checks-toggle");
  }
  expect(app.value("id:split-checks-state")).toBe(on ? "Enabled" : "Hidden");
}

// Split creates an open order on table 1; pay its bill so other tests get a free table.
function settleTable1() {
  const page: any = listOrders(ownerID, {
    startDate: "", endDate: "", status: "", tableID: "tbl-1c27b5d3", cursor: "", limit: 50,
  });
  for (const o of page.orders || []) {
    if (o.status === "completed" || o.status === "cancelled") continue;
    if (o.billID > 0) payBillWithMethod(ownerID, o.billID, "cash", 0, 100000);
  }
}

async function openSplitMore(app: any) {
  await app.press("id:nav-pos");
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.press("id:split");
  await app.press("id:split-more");
}

test("hides by-item split checks while the setting is off and shows them when on", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await setSplitChecks(app, false);
  await openSplitMore(app);
  expect(app.shows("id:split-mode-amount")).toBe(true);
  expect(app.shows("id:split-mode-items")).toBe(false);
  await app.press("id:split-back");
  settleTable1();
  await setSplitChecks(app, true);
  await openSplitMore(app);
  expect(app.shows("id:split-mode-items")).toBe(true);
  await app.press("id:split-back");
  settleTable1();
  await setSplitChecks(app, false);
  await app.press("id:sign-out");
});
