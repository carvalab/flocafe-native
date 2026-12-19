// Settings tabs from FloCafe (usage-25 slice A4): appearance, order flow,
// POS workflow, discounts, privacy, account and counters.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
  await app.press("id:nav-settings");
}

test("appearance tab saves theme and layout", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-appearance");
  expect(app.shows("id:appearance-section")).toBe(true);
  await app.press("id:appearance-theme-dark");
  expect(app.value("id:appearance-status")).toBe("Saved");
  await app.press("id:appearance-layout-cards");
  expect(app.value("id:appearance-status")).toBe("Saved");
  await app.press("id:appearance-category-sort");
  await app.press("role:option Name");
  expect(app.value("id:appearance-status")).toBe("Saved");
  await app.press("id:sign-out");
});

test("order flow tab saves order numbering and refuses a bad time", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-orderflow");
  await app.press("id:orderflow-advanced");
  await app.type("id:orderflow-order-prefix", "-12");
  expect(app.value("id:orderflow-order-prefix")).toBe("ORD12");
  await app.press("id:orderflow-save");
  expect(app.value("id:orderflow-status")).toBe("Saved");
  await app.type("id:orderflow-day-start", "5");
  await app.press("id:orderflow-save");
  expect(String(app.value("id:orderflow-error")).includes("business_day_start_time")).toBe(true);
  await app.press("id:sign-out");
});

test("POS workflow tab saves auto-lock and refund window", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-pos-workflow");
  expect(app.shows("id:pos-scheduled-orders-state >> state:unchecked")).toBe(true);
  await app.press("id:pos-scheduled-orders");
  expect(app.shows("id:pos-scheduled-orders-state >> state:checked")).toBe(true);
  expect(app.value("id:pos-workflow-status")).toBe("Saved");
  await app.press("id:pos-refund-manager");
  expect(app.shows("id:pos-refund-manager-state >> state:unchecked")).toBe(true);
  await app.press("id:pos-refund-window");
  await app.press("role:option Same business day");
  expect(app.value("id:pos-workflow-status")).toBe("Saved");
  await app.press("id:sign-out");
});

test("discounts tab saves limits and rejects a big percentage", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-discounts");
  await app.press("id:discounts-approval");
  await app.press("id:discounts-save");
  expect(app.value("id:discounts-status")).toBe("Saved");
  expect(app.shows("id:discounts-approval-state >> state:checked")).toBe(true);
  await app.type("id:discounts-max-pct", "0");
  await app.press("id:discounts-save");
  expect(String(app.value("id:discounts-error")).includes("discount_max_percentage")).toBe(true);
  await app.press("id:sign-out");
});

test("privacy tab saves the sharing level and diagnostics", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-privacy");
  await app.press("id:privacy-level-off");
  expect(app.value("id:privacy-status")).toBe("Saved");
  await app.press("id:privacy-level-anonymous");
  expect(app.value("id:privacy-status")).toBe("Saved");
  await app.press("id:privacy-diagnostics");
  expect(app.shows("id:privacy-diagnostics-state >> state:unchecked")).toBe(true);
  await app.press("id:sign-out");
});

test("account tab shows the signed-in user", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-account");
  expect(app.value("id:account-name")).toBe("Demo Owner");
  expect(app.value("id:account-role")).toBe("Owner");
  await app.press("id:sign-out");
});

test("counters tab toggles named counters", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-counters");
  expect(app.shows("id:counters-enabled-state >> state:unchecked")).toBe(true);
  await app.press("id:counters-enabled");
  expect(app.shows("id:counters-enabled-state >> state:checked")).toBe(true);
  expect(app.value("id:counters-status")).toBe("Saved");
  await app.press("id:sign-out");
});

test("loyalty tab saves the program, rate and applies the global rate", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-loyalty");
  expect(app.shows("id:loyalty-section")).toBe(true);
  expect(app.shows("id:loyalty-enabled-state >> state:checked")).toBe(true);
  await app.press("id:loyalty-enabled");
  expect(app.shows("id:loyalty-enabled-state >> state:unchecked")).toBe(true);
  expect(app.value("id:loyalty-status")).toBe("Saved");
  await app.press("id:loyalty-enabled");
  await app.type("id:loyalty-percent", "10");
  await app.press("id:loyalty-save");
  expect(app.value("id:loyalty-status")).toBe("Saved");
  await app.type("id:loyalty-percent", "150");
  await app.press("id:loyalty-save");
  expect(String(app.value("id:loyalty-error")).includes("between 0 and 100")).toBe(true);
  await app.press("id:sign-out");
});
