// A PIN can be typed on a hardware keyboard, not only tapped on the pad.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

test("the keyboard types, deletes and submits the PIN", async () => {
  const app = await open("App.tsx", { width: 1280, height: 800 });
  await app.keyboard.press("1"); // no user chosen yet: ignored
  await app.press("id:pin-user-" + ownerID);
  expect(app.value("id:pin-display")).toBe("Enter PIN");
  for (const k of ["1", "2", "9", "backspace", "3", "4"]) await app.keyboard.press(k);
  expect(app.value("id:pin-display")).toBe("••••");
  await app.keyboard.press("enter");
  await app.waitFor("id:table-1");
  // Signed in: the login keys are gone and do not throw or type anywhere.
  await app.keyboard.press("1");
  expect(app.shows("Choose a table to start an order.")).toBe(true);
});
