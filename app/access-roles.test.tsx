// Access rules from FloCafe shared/permissions.ts: dashboard.view is owner-only
// (:400), settings.view is all staff (:472). The sidebar and screens follow them.
import { expect, open, test } from "nsgo/test";
import { removeStaff, saveStaff } from "app/staff";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signInDigits(app: any, id: string, pin: string) {
  await app.press("id:pin-user-" + id);
  for (const d of pin) await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("a manager has no Dashboard but can open Settings", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const m: any = saveStaff(ownerID, {
    id: "",
    name: "Access Manager " + suffix,
    email: "manager" + suffix + "@example.com",
    password: "secret1",
    role: "manager",
    pin: "4321",
  });
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signInDigits(app, m.id, "4321");
  expect(app.shows("Demo Owner")).toBe(false);
  expect(app.shows("id:nav-dashboard")).toBe(false);
  expect(app.shows("id:nav-settings")).toBe(true);
  await app.press("id:nav-settings");
  expect(app.shows("id:settings-nav")).toBe(true);
  await app.press("id:sign-out");
  // Archive the manager so the approver list tests keep Demo Owner first.
  removeStaff(ownerID, m.id);
});

test("a server has Settings but no Dashboard", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signInDigits(app, "user-demo-server", "1234");
  expect(app.shows("id:nav-dashboard")).toBe(false);
  expect(app.shows("id:nav-settings")).toBe(true);
  await app.press("id:nav-settings");
  expect(app.shows("id:settings-nav")).toBe(true);
  await app.press("id:sign-out");
});
