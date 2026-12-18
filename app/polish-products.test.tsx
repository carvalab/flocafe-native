// Product and category delete dialogs use singular and plural counts correctly.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("category delete says 1 product, not 1 product(s)", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const catName = "Plural Cat " + suffix;
  const app = await open("App.tsx", { width: 1280, height: 800 });
  await signIn(app);
  await app.press("id:nav-products");
  await app.press("id:category-new");
  await app.type("id:category-name", catName);
  await app.press("id:category-save");
  await app.press("id:product-new");
  await app.type("id:product-name", "Plural Dish " + suffix);
  await app.type("id:product-price", "12");
  await app.press("id:product-save");
  await app.press("id:category-edit");
  await app.press("id:category-delete");
  expect(app.shows("This category has 1 product. Move them to another category or delete them too.")).toBe(true);
  expect(app.shows("product(s)")).toBe(false);
  await app.press("id:category-delete-cancel");
  await app.press("id:sign-out");
});
