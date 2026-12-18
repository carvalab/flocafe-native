// Dialogs fade and zoom in over 200 ms (ui/motion.tsx). With reduce motion on,
// the panel is in place and takes input at once: the app holds a manual clock
// and the test never moves it, so no display frame runs for a motion.
import { afterEach, expect, open, test } from "nsgo/test";
import { signOut } from "app/role";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

afterEach(() => {
  try {
    signOut();
  } catch {}
});

async function openDiscountSheet(reducedMotion: boolean) {
  const app = await open("App.tsx", { width: 1280, height: 800, reducedMotion, clock: {} });
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
  await app.press("id:table-1");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.type("id:pos-discount-value", "10");
  await app.press("id:pos-discount-details");
  await app.waitFor("id:pos-discount-panel");
  return app;
}

test("with reduce motion the discount sheet opens with no display frame and closes at once", async () => {
  const app = await openDiscountSheet(true);
  // No app.clock.runFor: the panel is already in its place to take a press.
  await app.type("id:pos-discount-reason", "Staff meal");
  expect(app.value("id:pos-discount-reason")).toBe("Staff meal");
  await app.press("id:pos-discount-close");
  await app.waitFor("id:pos-discount-panel", { state: "gone" });
});

test("without reduce motion the discount sheet still opens and closes on a manual clock", async () => {
  const app = await openDiscountSheet(false);
  await app.type("id:pos-discount-reason", "Staff meal");
  expect(app.value("id:pos-discount-reason")).toBe("Staff meal");
  await app.press("id:pos-discount-close");
  await app.clock.runFor(500);
  await app.waitFor("id:pos-discount-panel", { state: "gone" });
});
