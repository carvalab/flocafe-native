import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("expenses record a partial and a full payment and show paid and balance", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const catName = "Pay Cat " + suffix;
  const desc = "Pay Expense " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-expenses");
  await app.press("id:expenses-categories");
  await app.type("id:category-name", catName);
  await app.press("id:category-save");
  await app.press("id:expenses-add");
  await app.type("id:expense-description", desc);
  await app.type("id:expense-amount", "200");
  await app.press("id:expense-save");
  expect(app.value("id:expenses-status")).toBe("Saved");
  expect(app.shows("Paid ₹0.00 · Balance ₹200.00")).toBe(true);

  await app.press("text:" + desc);
  await app.press("id:expense-record-payment");
  expect(app.value("id:expense-payment-amount")).toBe("200.00");
  await app.clear("id:expense-payment-amount");
  await app.type("id:expense-payment-amount", "50");
  await app.type("id:expense-payment-reference", "REF-" + suffix);
  await app.press("id:expense-payment-save");
  expect(app.value("id:expenses-status")).toBe("Payment recorded");
  expect(app.shows("Paid ₹50.00 · Balance ₹150.00")).toBe(true);
  expect(app.shows("Partially paid")).toBe(true);

  await app.press("text:" + desc);
  await app.press("id:expense-record-payment");
  await app.press("id:expense-payment-save");
  expect(app.value("id:expenses-status")).toBe("Payment recorded");
  expect(app.shows("Paid ₹200.00 · Balance ₹0.00")).toBe(true);
  expect(app.shows("Paid")).toBe(true);
  await app.press("id:sign-out");
});

test("category delete moves products to another category like FloCafe", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const catName = "Move Cat " + suffix;
  const prodName = "Move Dish " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-products");
  await app.press("id:category-new");
  await app.type("id:category-name", catName);
  await app.press("id:category-save");
  await app.press("id:product-new");
  await app.type("id:product-name", prodName);
  await app.type("id:product-price", "12");
  await app.press("id:product-save");
  expect(app.shows(prodName)).toBe(true);

  await app.press("id:category-edit");
  await app.press("id:category-delete");
  expect(app.shows("id:category-delete-note")).toBe(true);
  await app.press("id:category-delete-target");
  await app.press("role:option Main Course");
  await app.press("id:category-delete-reassign");
  expect(app.value("id:products-status")).toBe("Deleted");
  expect(app.shows(catName)).toBe(false);
  await app.press("id:category-row-cat-demo-main");
  expect(app.shows(prodName)).toBe(true);
  await app.press("id:sign-out");
});

test("category delete with products can soft-delete the products too", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const catName = "Bulk Cat " + suffix;
  const prodName = "Bulk Dish " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-products");
  await app.press("id:category-new");
  await app.type("id:category-name", catName);
  await app.press("id:category-save");
  await app.press("id:product-new");
  await app.type("id:product-name", prodName);
  await app.type("id:product-price", "9");
  await app.press("id:product-save");
  await app.press("id:category-edit");
  await app.press("id:category-delete");
  await app.press("id:category-delete-all");
  expect(app.value("id:products-status")).toBe("Deleted");
  await app.press("id:category-row-all");
  expect(app.shows(prodName)).toBe(false);
  await app.press("id:sign-out");
});
