// A 0-decimal currency (JPY, FloCafe getCurrencyFractionDigits main/countries.ts:638) shows and takes no decimals.
import { expect, open, test } from "nsgo/test";
import { getSettings, saveSettings } from "app/settings";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("a 0-decimal currency shows and takes no decimals in POS, Pay and Cash", async () => {
  const original: any = getSettings(ownerID);
  const jpy: any = JSON.parse(JSON.stringify(original));
  jpy.business.currency = "JPY";
  saveSettings(ownerID, jpy);
  try {
    const app = await open("App.tsx", { width: 1280, height: 800 });
    await signIn(app);
    await app.press("id:table-1");
    await app.press("id:product-prod-demo-butter-chicken");
    expect(app.shows("¥320")).toBe(true);
    expect(app.shows("¥320.00")).toBe(false);
    await app.press("id:pay");
    expect(app.value("id:due")).toBe("¥320");
    expect(app.value("id:tendered")).toBe("320");
    expect(app.shows("Complete payment · ¥320")).toBe(true);
    await app.clear("id:tendered");
    await app.type("id:tendered", "500");
    expect(app.value("id:tendered")).toBe("500");
    await app.type("id:tendered", ".");
    expect(app.value("id:tendered")).toBe("500");
    expect(app.value("id:change")).toBe("¥180");
    await app.press("id:complete-payment");
    expect(app.value("id:paid-total")).toBe("¥320");
    expect(app.value("id:paid-change")).toBe("¥180");
    await app.press("id:new-order");
    await app.press("id:nav-cash");
    await app.type("id:cash-opening-float", "1000");
    await app.press("id:cash-open");
    expect(app.value("id:cash-float")).toBe("¥1,000");
    expect(app.value("id:cash-expected")).toBe("¥1,000");
    await app.type("id:cash-counted", "1000");
    await app.press("id:cash-close");
    expect(app.value("id:cash-result-variance")).toBe("¥0");
    await app.press("id:sign-out");
  } finally {
    saveSettings(ownerID, original);
  }
});
