// UX polish C1-c: audit gaps G12 (page titles), G14 (Products list) and G15
// (dead date range on a single order) on the Orders, Products, Customers and
// Staff screens.
import { expect, open, test } from "nsgo/test";
import { startOrder } from "app/pos";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("Orders, Products, Customers and Staff show a page title", async () => {
  const app = await open("zz-gallery.tsx", {
    width: 1280,
    height: 800,
    host: { params: { screen: "Orders" }, handlers: { env: null } },
  });
  const missing: string[] = [];
  for (const name of ["Orders", "Products", "Customers", "Staff"]) {
    await app.host.send("screen", name);
    await app.waitFor("id:gallery-screen-" + name);
    if (!app.shows("role:header " + name)) missing.push(name);
  }
  expect(missing).toEqual([]);
});

test("product rows do not repeat the country default tax label", async () => {
  const app = await open("App.tsx", { width: 1280, height: 800 });
  await signIn(app);
  await app.press("id:nav-products");
  expect(app.shows("id:product-row-prod-demo-butter-chicken")).toBe(true);
  expect(app.shows("Country tax default")).toBe(false);
  await app.press("id:sign-out");
});

test("orders detail hides the date range that changes nothing", async () => {
  startOrder(ownerID, {
    items: [{ productID: "prod-demo-butter-chicken", quantity: 1, itemDiscount: 0 }],
    orderType: "takeaway",
    orderDiscountValue: 0,
  }, "", "");
  const app = await open("App.tsx", { width: 1280, height: 800 });
  await signIn(app);
  await app.press("id:nav-orders");
  expect(app.shows("id:orders-range-today")).toBe(true);
  await app.press("id:order-latest");
  expect(app.shows("id:order-detail")).toBe(true);
  expect(app.shows("id:orders-range-today")).toBe(false);
  await app.press("id:orders-back");
  await app.press("id:sign-out");
});
