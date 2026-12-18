// Keyboard: the token buttons (View role="button" onPress) keep the keyboard
// stops and activation the nsgo Button had: Tab reaches them, Return and
// Space press them (nsgo v0.7.0 core: OnPress makes a view a stop).
import { expect, open, test } from "nsgo/test";
import { listTables } from "app/tables";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

test("Settings: Tab reaches the section rows and Return and Space activate them", async () => {
  const app = await open("zz-gallery.tsx", {
    platform: "macos",
    width: 1280,
    height: 800,
    host: { params: { screen: "Settings" } },
  });
  await app.waitFor("id:settings-nav-business");
  // First Tab stop is Store details, second is Tax.
  await app.keyboard.press("Tab");
  await app.keyboard.press("Tab");
  await app.keyboard.press("Return");
  expect(app.shows("id:tax-section")).toBe(true);
  // The next Tab stop is the Kitchen row; Space toggles its section open.
  await app.keyboard.press("Tab");
  await app.keyboard.press("Space");
  expect(app.shows("id:settings-kds-enabled")).toBe(true);
});

test("Tables: Tab reaches the view chips and Return and Space activate them", async () => {
  const tables: any = listTables(ownerID);
  const first = tables.find((t: any) => t.active) || tables[0];
  const app = await open("zz-gallery.tsx", {
    platform: "macos",
    width: 1280,
    height: 800,
    host: { params: { screen: "Tables" } },
  });
  await app.waitFor("id:tables-screen");
  // First Tab stop is List, second is Floor.
  await app.keyboard.press("Tab");
  await app.keyboard.press("Tab");
  await app.keyboard.press("Return");
  expect(app.shows("id:table-floor-open-" + first.id)).toBe(true);
  // The next Tab stop is Add table; Space opens the form.
  await app.keyboard.press("Tab");
  await app.keyboard.press("Space");
  expect(app.shows("id:table-form-name")).toBe(true);
});
