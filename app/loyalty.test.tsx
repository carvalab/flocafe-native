// Loyalty slice (usage-25 B3): points show in POS, earn on payment, wallet
// method appears for a customer with points, and the customer screen shows them.
import { expect, open, test } from "nsgo/test";
import { applyGlobalRate, getLoyalty, saveLoyalty } from "app/settings";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("POS shows points, earns on cash payment and offers the loyalty wallet", async () => {
  const original: any = getLoyalty(ownerID);
  applyGlobalRate(ownerID);
  saveLoyalty(ownerID, { loyaltyEnabled: true, globalCashbackPercent: 10 });
  try {
    const app = await open("App.tsx", { width: 1366, height: 900 });
    await signIn(app);
    await app.press("id:nav-pos");
    await app.press("id:table-1");
    await app.type("id:pos-customer-search", "Aarav");
    await app.press("id:pos-customer-cust-demo-1");
    expect(String(app.value("id:pos-customer-points")).includes("pts")).toBe(true);
    await app.press("id:product-prod-demo-butter-chicken");
    await app.press("id:pay");
    await app.press("id:complete-payment");
    expect(app.value("id:paid-points")).toBe("Payment recorded! 32 loyalty points credited.");

    // A second order for the same customer offers the loyalty wallet.
    await app.press("id:new-order");
    await app.press("id:table-1");
    await app.type("id:pos-customer-search", "Aarav");
    await app.press("id:pos-customer-cust-demo-1");
    expect(String(app.value("id:pos-customer-points")).includes("32 pts")).toBe(true);
    await app.press("id:product-prod-demo-butter-chicken");
    await app.press("id:pay");
    expect(app.shows("id:method-wallet")).toBe(true);
    await app.press("id:method-wallet");
    expect(String(app.value("id:wallet-note")).includes("32 points")).toBe(true);
    await app.press("id:sign-out");
  } finally {
    saveLoyalty(ownerID, original);
  }
});

test("customers screen shows the customer's points", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:nav-customers");
  await app.press("id:customer-row-cust-demo-1");
  expect(String(app.value("id:customers-detail-wallet")).includes("pts")).toBe(true);
  await app.press("id:customers-back");
  await app.press("id:sign-out");
});
