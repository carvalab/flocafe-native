// Options sheet for a product with variants and add-on groups, and one-tap add for a plain product.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
  await app.press("id:table-1");
}

test("a plain product adds with one tap and a product with options opens the sheet", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:product-prod-demo-cappuccino");
  expect(app.shows("id:options-sheet")).toBe(true);
  expect(app.shows("id:qty-prod-demo-cappuccino")).toBe(false);
  await app.press("id:options-close");
  expect(app.shows("id:options-sheet")).toBe(false);
  expect(app.shows("id:qty-prod-demo-cappuccino")).toBe(false);
  await app.press("id:product-prod-demo-butter-chicken");
  expect(app.shows("id:options-sheet")).toBe(false);
  expect(app.value("id:qty-prod-demo-butter-chicken")).toBe("1");
  await app.press("id:sign-out");
});

test("the options sheet enforces group rules, updates the live price and adds the line", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:product-prod-demo-cappuccino");
  expect(app.shows("id:options-sheet")).toBe(true);
  // First active variant is picked by default (Small 150).
  expect(app.value("id:options-total")).toBe("₹150.00");
  expect(app.shows("Select at least 1")).toBe(true);
  // Add is disabled while the required Milk group has no selection.
  await app.press("id:options-add");
  expect(app.shows("id:options-sheet")).toBe(true);
  await app.press("id:option-variant-var-demo-cappuccino-large");
  expect(app.value("id:options-total")).toBe("₹220.00");
  await app.press("id:option-addon-addon-demo-oat");
  expect(app.value("id:options-total")).toBe("₹250.00");
  expect(app.shows("Select at least 1")).toBe(false);
  await app.press("id:option-addon-addon-demo-shot");
  expect(app.value("id:options-total")).toBe("₹290.00");
  expect(app.value("id:option-rule-ag-demo-extras")).toBe("1 of 2 selected");
  await app.press("id:option-addon-addon-demo-whip");
  expect(app.value("id:options-total")).toBe("₹315.00");
  expect(app.value("id:option-rule-ag-demo-extras")).toBe("Selection complete");
  // The Extras group max is 2, so a third toggle does not change the total.
  await app.press("id:option-addon-addon-demo-vanilla");
  expect(app.value("id:options-total")).toBe("₹315.00");
  await app.press("id:options-add");
  expect(app.shows("id:options-sheet")).toBe(false);
  expect(app.shows("Cappuccino (Large)")).toBe(true);
  expect(app.shows("+ Oat milk")).toBe(true);
  expect(app.shows("+ Extra shot")).toBe(true);
  expect(app.value("id:subtotal")).toBe("₹315.00");
  expect(app.value("id:total")).toBe("₹315.00");
  await app.press("id:pay");
  expect(app.value("id:tendered")).toBe("315");
  await app.press("id:complete-payment");
  expect(app.shows("Paid")).toBe(true);
  expect(String(app.value("id:ticket-path")).endsWith(".bin")).toBe(true);
  await app.press("id:new-order");
  await app.press("id:sign-out");
});


test("an add-on group with multiple quantities shows a - / + stepper", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:product-prod-demo-cappuccino");
  expect(app.shows("id:option-addon-plus-addon-demo-shot")).toBe(true);
  expect(app.shows("id:option-addon-minus-addon-demo-shot")).toBe(true);
  // Milk does not allow multiple quantities, so it stays a plain toggle.
  expect(app.shows("id:option-addon-plus-addon-demo-oat")).toBe(false);
  await app.press("id:option-addon-addon-demo-oat");
  await app.press("id:option-addon-plus-addon-demo-shot");
  expect(app.value("id:option-addon-qty-addon-demo-shot")).toBe("1");
  await app.press("id:option-addon-plus-addon-demo-shot");
  expect(app.value("id:option-addon-qty-addon-demo-shot")).toBe("2");
  // Small 150 + Oat 30 + 2 x Extra shot 40 = 260.
  expect(app.value("id:options-total")).toBe("₹260.00");
  await app.press("id:option-addon-minus-addon-demo-shot");
  expect(app.value("id:option-addon-qty-addon-demo-shot")).toBe("1");
  expect(app.value("id:options-total")).toBe("₹220.00");
  await app.press("id:option-addon-plus-addon-demo-shot");
  expect(app.value("id:options-total")).toBe("₹260.00");
  await app.press("id:options-add");
  expect(app.shows("Cappuccino (Small)")).toBe(true);
  expect(app.shows("+ Extra shot x2")).toBe(true);
  expect(app.value("id:subtotal")).toBe("₹260.00");
  await app.press("id:sign-out");
});
