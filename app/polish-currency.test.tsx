// USD and JPY stores show their own symbol and decimals in POS, Products and Dashboard.
import { expect, open, test } from "nsgo/test";
import { getSettings, saveSettings } from "app/settings";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

async function checkCurrency(code: string, price: string, salesPattern: RegExp) {
  const original: any = getSettings(ownerID);
  const changed: any = JSON.parse(JSON.stringify(original));
  changed.business.currency = code;
  saveSettings(ownerID, changed);
  try {
    const app = await open("App.tsx", { width: 1280, height: 800 });
    await signIn(app);
    await app.press("id:table-1");
    await app.press("id:product-prod-demo-butter-chicken");
    expect(app.value("id:subtotal")).toBe(price);
    expect(app.value("id:total")).toBe(price);
    await app.press("id:nav-products");
    expect(app.shows("id:products-screen")).toBe(true);
    expect(app.shows(price)).toBe(true);
    await app.press("id:nav-dashboard");
    expect(app.shows("id:dashboard-screen")).toBe(true);
    expect(salesPattern.test(String(app.value("id:dash-sales")))).toBe(true);
    await app.press("id:sign-out");
  } finally {
    saveSettings(ownerID, original);
  }
}

test("a USD store shows $ with 2 decimals in POS, Products and Dashboard", async () => {
  await checkCurrency("USD", "$320.00", /^-?\$\d{1,3}(,\d{3})*\.\d\d$/);
});

test("a JPY store shows ¥ with 0 decimals in POS, Products and Dashboard", async () => {
  await checkCurrency("JPY", "¥320", /^-?¥\d{1,3}(,\d{3})*$/);
});
