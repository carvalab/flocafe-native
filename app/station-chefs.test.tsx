// Kitchen stations: chefs assigned to a station, and the KOT language picker showing language names.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("a chef assigned to a station shows on the station and can be removed", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const chef = "Station Chef " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);

  await app.press("id:nav-staff");
  await app.press("id:staff-new");
  await app.type("id:staff-name", chef);
  await app.type("id:staff-email", "chef" + suffix + "@example.com");
  await app.type("id:staff-pin", "8642");
  await app.type("id:staff-password", "secret1");
  await app.press("id:staff-advanced");
  await app.press("id:staff-role");
  await app.press("role:option Chef");
  await app.press("id:staff-save");
  expect(app.value("id:staff-status")).toBe("Saved");

  await app.press("id:nav-settings");
  await app.press("id:settings-nav-stations");
  await app.press("id:station-add");
  await app.type("id:station-name", "Grill");
  await app.press("id:station-mode-rest");
  await app.press("text:" + chef);
  await app.press("id:station-save");
  expect(app.value("id:stations-status")).toBe("Saved");
  expect(app.shows("Grill")).toBe(true);
  expect(app.shows("Chefs: " + chef)).toBe(true);

  // The saved chef comes back from the database when the form reopens.
  await app.press("text:Edit >> nth=0");
  await app.press("text:" + chef);
  await app.press("id:station-save");
  expect(app.value("id:stations-status")).toBe("Saved");
  expect(app.shows("Chefs: " + chef)).toBe(false);

  await app.press("text:Delete >> nth=0");
  await app.press("id:station-delete-confirm");
  expect(app.shows("id:stations-empty")).toBe(true);
  await app.press("id:sign-out");
});

test("the kitchen ticket language select shows language names, not codes", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-stations");
  await app.press("id:kot-language");
  expect(app.shows("role:option English")).toBe(true);
  expect(app.shows("role:option Español")).toBe(true);
  expect(app.shows("role:option en")).toBe(false);
  await app.press("role:option Español");
  expect(app.texts()).toContain("Español");
  expect(app.texts()).not.toContain("English");
  // Back to the store language: the field shows the store language's name.
  await app.press("id:kot-language");
  await app.press("role:option Business language");
  expect(app.texts()).toContain("English");
  await app.press("id:sign-out");
});
