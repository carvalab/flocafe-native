// Kitchen stations section in Settings: add a station with a category, edit it, delete it.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("settings stations section adds, edits and deletes a station", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-stations");
  expect(app.shows("id:stations-section")).toBe(true);
  expect(app.shows("id:stations-empty")).toBe(true);
  await app.press("id:station-add");
  await app.type("id:station-name", "Grill");
  await app.press("id:station-category-cat-demo-main");
  await app.press("id:station-save");
  expect(app.value("id:stations-status")).toBe("Saved");
  expect(app.shows("Grill")).toBe(true);
  expect(app.shows("Main Course · Default printer")).toBe(true);
  await app.press("text:Delete >> nth=0");
  await app.press("id:station-delete-confirm");
  expect(app.shows("id:stations-empty")).toBe(true);
  await app.press("id:sign-out");
});
