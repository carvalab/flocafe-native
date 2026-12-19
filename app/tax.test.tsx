// Settings tax section: choose manual, set a rate, inclusive pricing, save,
// open Advanced, then turn tax off again.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("settings tax section saves manual groups and overrides", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-tax");
  expect(app.shows("id:tax-section")).toBe(true);
  expect(app.value("id:tax-mode-hint")).toBe("Tax is off. Prices have no tax.");

  await app.press("id:tax-mode-manual");
  expect(app.shows("id:tax-group-0")).toBe(true);
  await app.type("id:tax-comp-value-0-0", "10");
  await app.press("id:tax-inclusive-toggle");
  expect(app.shows("id:tax-inclusive-state >> state:checked")).toBe(true);
  await app.press("id:tax-save");
  expect(app.value("id:tax-status")).toBe("Saved");
  expect(app.shows("id:tax-error")).toBe(false);

  await app.press("id:tax-advanced");
  expect(app.shows("id:tax-charge-packaging")).toBe(true);
  expect(app.shows("id:tax-ov-type")).toBe(true);
  expect(app.shows("id:tax-overrides-empty")).toBe(true);
  expect(app.shows("id:tax-rounding-info")).toBe(true);

  // Leave taxes off for the other settings tests.
  await app.press("id:tax-mode-off");
  await app.press("id:tax-save");
  expect(app.value("id:tax-status")).toBe("Saved");
  expect(app.value("id:tax-mode-hint")).toBe("Tax is off. Prices have no tax.");
  await app.press("id:sign-out");
});
