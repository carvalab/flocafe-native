// POS cart with several lines at 1280x800 and 1024x768: the Pay button stays
// inside the window (E2E-REPORT.md polish: the POS Pay button was cut off once
// the cart had an item).
import { afterEach, expect, open, test } from "nsgo/test";
import { signOut } from "app/role";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

afterEach(() => {
  try {
    signOut();
  } catch {}
});

// Products in the demo DB, cheapest last, so five lines fill the cart panel.
const lines = [
  "prod-demo-butter-chicken",
  "prod-demo-cola",
  "prod-demo-gulab-jamun",
  "prod-demo-paneer-tikka",
  "prod-demo-chicken-wings",
];

for (const size of [{ width: 1280, height: 800 }, { width: 1024, height: 768 }]) {
  test("POS Pay button is reachable with a full cart at " + size.width + "x" + size.height, async () => {
    const app = await open("App.tsx", { width: size.width, height: size.height });
    await app.press("id:pin-user-" + ownerID);
    for (const d of "1234") await app.press("id:pin-digit-" + d);
    await app.press("id:sign-in");
    await app.press("id:table-1");
    for (const id of lines) await app.press("id:product-" + id);
    expect(app.shows("id:subtotal")).toBe(true);
    await app.press("id:pay");
    await app.waitFor("id:complete-payment");
    expect(app.shows("Payment")).toBe(true);
  });
}
