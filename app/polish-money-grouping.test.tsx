// FloCafe's Intl en-US formatter groups thousands: $1,000.00, ¥1,234,568, -$1,234.50.
import { expect, open, test } from "nsgo/test";
import { getSettings, saveSettings } from "app/settings";
import { money, refreshMoneyFormat } from "./ui/money";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

async function withCurrency(code: string, run: () => void, country?: string) {
  const original: any = getSettings(ownerID);
  const changed: any = JSON.parse(JSON.stringify(original));
  changed.business.currency = code;
  if (country) changed.country = country;
  saveSettings(ownerID, changed);
  refreshMoneyFormat();
  try {
    run();
  } finally {
    saveSettings(ownerID, original);
    refreshMoneyFormat();
  }
}

test("USD groups thousands and keeps the minus sign before the symbol", async () => {
  await withCurrency("USD", () => {
    expect(money(1000)).toBe("$1,000.00");
    expect(money(1234567.89)).toBe("$1,234,567.89");
    expect(money(-1234.5)).toBe("-$1,234.50");
  }, "US");
});

test("INR in India groups lakhs as 1,00,000.00 like FloCafe en-IN", async () => {
  await withCurrency("INR", () => {
    expect(money(100000)).toBe("₹1,00,000.00");
    expect(money(1234567.89)).toBe("₹12,34,567.89");
    expect(money(123456.78)).toBe("₹1,23,456.78");
    expect(money(1000)).toBe("₹1,000.00");
    expect(money(-123456.5)).toBe("-₹1,23,456.50");
  }, "IN");
});

test("JPY groups thousands with 0 decimals and keeps the minus sign before the symbol", async () => {
  await withCurrency("JPY", () => {
    expect(money(1000)).toBe("¥1,000");
    expect(money(1234567.89)).toBe("¥1,234,568");
    expect(money(-2000)).toBe("-¥2,000");
  }, "JP");
});

test("a currency saved in Settings shows at once on the next screen", async () => {
  const original: any = getSettings(ownerID);
  try {
    const app = await open("App.tsx", { width: 1280, height: 800 });
    await signIn(app);
    await app.press("id:nav-settings");
    await app.clear("id:settings-currency");
    await app.type("id:settings-currency", "USD");
    await app.press("id:settings-save");
    expect(app.value("id:settings-status")).toBe("Saved");
    await app.press("id:nav-pos");
    await app.press("id:table-1");
    await app.press("id:product-prod-demo-butter-chicken");
    expect(app.value("id:subtotal")).toBe("$320.00");
    await app.press("id:sign-out");
  } finally {
    saveSettings(ownerID, original);
    refreshMoneyFormat();
  }
});
