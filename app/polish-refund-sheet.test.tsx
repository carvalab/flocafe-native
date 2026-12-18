// The refund panel opens as a sheet from the order detail, so it is visible without scrolling.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("orders detail opens the refund panel as a sheet from the Refund button", async () => {
  const app = await open("App.tsx", { width: 1280, height: 800 });
  await signIn(app);
  await app.press("id:table-1");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.press("id:complete-payment");
  await app.press("id:new-order");
  await app.press("id:nav-orders");
  await app.press("id:order-latest");
  expect(app.shows("id:refund-open")).toBe(true);
  expect(app.shows("id:refund-apply")).toBe(false);
  await app.press("id:refund-open");
  expect(app.shows("id:refund-panel")).toBe(true);
  expect(app.shows("id:refund-apply")).toBe(true);
  await app.press("id:refund-cancel");
  expect(app.shows("id:refund-panel")).toBe(false);
  await app.press("id:orders-back");
  await app.press("id:sign-out");
});
