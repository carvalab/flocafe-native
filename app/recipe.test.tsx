// The product Recipe section: add an ingredient, save, reload and remove the recipe.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  await app.press("id:pin-digit-1");
  await app.press("id:pin-digit-2");
  await app.press("id:pin-digit-3");
  await app.press("id:pin-digit-4");
  await app.press("id:sign-in");
}

test("product recipe: add an ingredient, save, reload and remove", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const supplyName = "Recipe Beans " + suffix;
  const productName = "Recipe Dish " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);

  // A supply the recipe can use.
  await app.press("id:nav-inventory");
  await app.press("id:inventory-add");
  await app.type("id:inventory-name", supplyName);
  await app.press("id:inventory-save");
  expect(app.shows(supplyName)).toBe(true);

  // A product to hold the recipe.
  await app.press("id:nav-products");
  await app.press("id:category-row-cat-demo-main");
  await app.press("id:product-new");
  await app.type("id:product-name", productName);
  await app.type("id:product-price", "95");
  await app.press("id:product-save");
  expect(app.shows(productName)).toBe(true);

  // Edit the product: the first ingredient row starts on the first supply.
  await app.press("text:" + productName);
  expect(app.shows("Recipe")).toBe(true);
  expect(app.shows("No ingredients. A sale takes no supply stock for this product.")).toBe(true);
  await app.press("id:recipe-add");
  await app.type("id:recipe-quantity-r0", "18");
  await app.press("id:recipe-save");
  expect(app.shows("Recipe saved")).toBe(true);

  // Reopen the product: the saved ingredient and quantity come back.
  await app.press("id:product-cancel");
  await app.press("text:" + productName);
  expect(app.value("id:recipe-quantity-r0")).toBe("18");
  expect(app.shows("No ingredients. A sale takes no supply stock for this product.")).toBe(false);

  // Remove the recipe and check it stays gone after a reload.
  await app.press("id:recipe-delete");
  expect(app.shows("Recipe removed")).toBe(true);
  await app.press("id:product-cancel");
  await app.press("text:" + productName);
  expect(app.shows("No ingredients. A sale takes no supply stock for this product.")).toBe(true);

  // Hide the test product so the POS stays clean for other tests.
  await app.press("id:product-visible");
  await app.press("id:product-save");
});
