// Staff role permission matrix and staff actions: role defaults, staff
// exceptions, reset PIN/password, history, delete and reactivate.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("owner edits a role permission then returns it to the default", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-staff");
  await app.press("id:staff-roles");
  await app.waitFor("id:staff-roles-view");
  expect(app.shows("id:perm-pos.use")).toBe(true);
  // First row is pos.use: manager default is allow; deny it and save.
  await app.press("id:perm-pos.use");
  await app.press("role:option Deny");
  await app.press("id:staff-roles-save");
  expect(app.value("id:staff-roles-status")).toBe("Saved");
  await app.press("id:staff-matrix-user");
  await app.waitFor("id:staff-matrix-user-select");
  await app.press("id:staff-matrix-role");
  await app.press("id:perm-pos.use");
  await app.press("role:option Default");
  await app.press("id:staff-roles-save");
  expect(app.value("id:staff-roles-status")).toBe("Saved");
  await app.press("id:staff-roles-back");
  await app.press("id:sign-out");
});

test("owner resets a PIN and password, reads history and deletes a staff member", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const name = "Action Staff " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-staff");
  await app.press("id:staff-new");
  await app.type("id:staff-name", name);
  await app.type("id:staff-email", "action" + suffix + "@example.com");
  await app.type("id:staff-pin", "2468");
  await app.type("id:staff-password", "secret1");
  await app.press("id:staff-save");
  expect(app.value("id:staff-status")).toBe("Saved");

  await app.press("text:" + name);
  await app.press("id:staff-reset-pin");
  await app.type("id:staff-reset-value", "5555");
  await app.press("id:staff-reset-save");
  expect(app.value("id:staff-status")).toBe("PIN reset");

  await app.press("text:" + name);
  await app.press("id:staff-reset-password");
  await app.type("id:staff-reset-value", "newpass1");
  await app.press("id:staff-reset-save");
  expect(app.value("id:staff-status")).toBe("Password reset");

  await app.press("text:" + name);
  await app.press("id:staff-history");
  await app.waitFor("id:staff-history-back");
  await app.press("id:staff-history-back");

  await app.press("id:staff-delete");
  await app.press("id:staff-delete");
  expect(app.value("id:staff-status")).toBe("Deleted");
  expect(app.shows(name)).toBe(false);
  await app.press("id:sign-out");
});

test("owner deactivates and reactivates a staff member", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const name = "Reactivate Staff " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-staff");
  await app.press("id:staff-new");
  await app.type("id:staff-name", name);
  await app.type("id:staff-email", "reactivate" + suffix + "@example.com");
  await app.type("id:staff-password", "secret1");
  await app.press("id:staff-save");
  await app.press("text:" + name);
  await app.press("id:staff-toggle-active");
  expect(app.value("id:staff-status")).toBe("Deactivated");
  await app.press("id:staff-toggle-active");
  expect(app.value("id:staff-status")).toBe("Reactivated");
  await app.press("id:staff-cancel");
  await app.press("id:sign-out");
});
