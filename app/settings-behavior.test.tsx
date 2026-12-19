// Settings navigation and the behavior of saved settings: theme, auto-lock,
// and POS catalog sorting (settings saved by slice A4).
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

async function selectOption(app: any, testID: string, label: string) {
  await app.press("id:" + testID);
  await app.press("role:option " + label);
}

test("settings navigation lists sections, shows one at a time, and narrow is list then section", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-settings");
  expect(app.shows("id:settings-nav")).toBe(true);
  expect(app.shows("id:settings-name")).toBe(true);
  expect(app.shows("id:appearance-section")).toBe(false);
  await app.press("id:settings-nav-whatsapp");
  expect(app.shows("id:whatsapp-section")).toBe(true);
  expect(app.shows("id:settings-name")).toBe(false);
  await app.press("id:settings-nav-payment");
  expect(app.shows("id:payment-methods-section")).toBe(true);
  await app.press("id:settings-nav-stations");
  expect(app.shows("id:stations-section")).toBe(true);
  // The highlight follows the selection, in the section list and the sidebar.
  expect(app.count("id:settings-nav >> state:selected >> text:Kitchen stations")).toBe(1);
  expect(app.count("id:settings-nav >> state:selected >> text:Store details")).toBe(0);
  expect(app.count("state:selected >> text:POS")).toBe(0);
  await app.press("id:sign-out");

  const narrow = await open("App.tsx", { width: 390, height: 844 });
  await signIn(narrow);
  await narrow.press("id:nav-settings");
  expect(narrow.shows("id:settings-nav")).toBe(true);
  expect(narrow.shows("id:settings-name")).toBe(false);
  await narrow.press("id:settings-nav-appearance");
  expect(narrow.shows("id:settings-nav")).toBe(false);
  expect(narrow.shows("id:appearance-section")).toBe(true);
  await narrow.press("id:settings-nav-back");
  expect(narrow.shows("id:settings-nav")).toBe(true);
  await narrow.press("id:sign-out");
});

test("theme setting changes the app appearance and restores system", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-appearance");
  await app.press("id:appearance-theme-system");
  const lightColor = app.spanStyle("text:POS sorting").color;
  await app.press("id:appearance-theme-dark");
  expect(app.value("id:appearance-status")).toBe("Saved");
  const darkColor = app.spanStyle("text:POS sorting").color;
  expect(darkColor).not.toBe(lightColor);
  await app.press("id:appearance-theme-light");
  expect(app.spanStyle("text:POS sorting").color).toBe(lightColor);
  await app.press("id:appearance-theme-system");
  expect(app.spanStyle("text:POS sorting").color).toBe(lightColor);
  await app.press("id:sign-out");
});

test("auto-lock returns to the PIN screen after the idle time", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768, clock: {} });
  await signIn(app);
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-pos-workflow");
  await selectOption(app, "pos-auto-lock", "1 minute");
  expect(app.value("id:pos-workflow-status")).toBe("Saved");
  await app.press("id:sign-out");
  await signIn(app);

  // Activity before the timeout resets it.
  await app.clock.runFor(30_000);
  await app.press("id:nav-orders");
  await app.clock.runFor(40_000);
  expect(app.shows("id:sign-out")).toBe(true);
  await app.clock.runFor(25_000);
  expect(app.shows("id:sign-out")).toBe(false);
  expect(app.shows("id:pin-user-" + ownerID)).toBe(true);

  // Turn auto-lock off again for the other tests.
  await signIn(app);
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-pos-workflow");
  await selectOption(app, "pos-auto-lock", "Off");
  expect(app.value("id:pos-workflow-status")).toBe("Saved");
  await app.press("id:sign-out");
});

test("POS catalog follows pos_category_sort and pos_item_sort", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-appearance");
  await selectOption(app, "appearance-category-sort", "Name");
  await selectOption(app, "appearance-item-sort", "Price, high to low");
  expect(app.value("id:appearance-status")).toBe("Saved");

  await app.press("id:nav-pos");
  await app.press("id:table-1");
  const texts = app.texts();
  const at = (s: string) => texts.indexOf(s);
  expect(at("Beverages")).toBeGreaterThan(-1);
  expect(at("Beverages")).toBeLessThan(at("Starters"));
  expect(at("Desserts")).toBeLessThan(at("Main Course"));
  expect(at("Butter Chicken")).toBeLessThan(at("Chicken Wings"));
  expect(at("Chicken Wings")).toBeLessThan(at("Cola"));

  // Back to the saved order for the other tests.
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-appearance");
  await selectOption(app, "appearance-category-sort", "Saved order");
  await selectOption(app, "appearance-item-sort", "Saved order");
  await app.press("id:sign-out");
});
