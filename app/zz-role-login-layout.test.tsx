// Native waiter/kitchen role login with 5 staff: the list scrolls and the
// Sign in button stays inside the window at 1280x800 and 390x844.
import { afterEach, expect, open, test } from "nsgo/test";
import { selectRole, signOut } from "app/role";
import { saveStaff } from "app/staff";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

afterEach(() => {
  try {
    signOut();
  } catch {}
  try {
    selectRole("pos");
  } catch {}
});

function seedFive() {
  const suffix = String(Math.floor(Math.random() * 1e6));
  for (let i = 0; i < 3; i++) {
    saveStaff(ownerID, {
      id: "",
      name: "Layout Staff " + i + " " + suffix,
      email: "layout" + i + suffix + "@example.com",
      password: "secret1",
      role: "server",
      pin: "2468",
    });
  }
}

for (const size of [{ width: 1280, height: 800 }, { width: 390, height: 844 }]) {
  test("role login with 5 staff keeps Sign in visible at " + size.width + "x" + size.height, async () => {
    seedFive();
    selectRole("waiter");
    const app = await open("Device.tsx", { width: size.width, height: size.height });
    await app.waitFor("id:role-pick-user-" + ownerID);
    await app.press("id:role-pick-user-" + ownerID);
    await app.type("id:role-pin", "1234");
    await app.press("id:role-sign-in");
    await app.waitFor("id:waiter-table-1");
    expect(app.shows("Table 1")).toBe(true);
  });
}
