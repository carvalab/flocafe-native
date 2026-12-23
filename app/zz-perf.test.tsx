// Frame-time gate for real POS and Orders interactions on the 1-year DB
// (docs/ux/perf.md, docs/spec/ux-polish.md A4). Run on a target with the
// performance monitor:
//   go tool nsgo test -target linux -fps -run 'TestTSX/zz-perf'
// The 1-year seed DB is not in git; copy bench/data/flo-1y.db to
// app/testdata/flo.db first. Without it (CI, the small demo DB) the test
// skips itself and says so in its name.
//
// Interactions, each between console markers so the -fps lines can be read
// per interaction: scroll the POS product grid (200 products), add 12 lines
// to the cart, open payment, scroll the orders list (500 orders), open a
// 40-line ticket.
import { expect, open, test } from "nsgo/test";
import { listCatalog, saveProduct } from "app/catalog";
import { listPosProducts, startOrder } from "app/pos";
import { listTables } from "app/tables";

// The 1-year seed's owner (seed/README.md: usr-owner, PIN 4321). The demo DB
// owner is f6b9ae83... with PIN 1234, which the skip below excludes.
const ownerID = "usr-owner";
const ownerPin = "4321";
// hold spins for ms of real time so the 1 Hz -fps monitor logs a line for
// the interaction that just ran (a manual clock's wait() returns at once).
const hold = (ms: number) => {
  const t0 = Date.now();
  while (Date.now() - t0 < ms) {}
};

// The 1-year seed has 120 products; the demo DB has 8. The test needs the
// 1-year DB's 54,857 orders for the orders list and the 40-line ticket.
const catalog: any = (() => {
  try {
    return listCatalog(ownerID);
  } catch (e) {
    return null;
  }
})();
const products0 = catalog && catalog.products ? catalog.products : [];
const has1y = products0.length >= 100;

const skipName =
  "perf interactions skipped: 1-year DB not present (app/testdata/flo.db has " +
  products0.length +
  " products, need the 1-year seed: copy bench/data/flo-1y.db, migrate it to v169 and put it at app/testdata/flo.db)";

if (!has1y) {
  test.skip(skipName, () => {});
} else {
  test("perf interactions on the 1-year DB", async () => {
    // Prepare: 200 active products and one 40-line order (taken on the last
    // table so Table 1 stays empty for the cart interaction).
    let prods = products0.filter((p: any) => p.active !== false && p.active !== 0);
    const cats = (catalog && catalog.categories) || [];
    // Bakery has no add-on groups in the 1-year seed (seed/README.md), so a
    // seeded product opens no options sheet.
    const safeCat = cats.find((c: any) => c.id === "cat-bakery") || cats.find((c: any) => c.name === "Bakery") || cats[0] || { id: "" };
    const created: any[] = [];
    for (let i = prods.length; i < 200; i++) {
      const p: any = saveProduct(ownerID, {
        id: "",
        categoryID: safeCat.id,
        name: "Perf Product " + (i + 1),
        description: "",
        price: 10,
        sku: "PERF-" + (i + 1),
        taxCategoryID: "",
        taxBehavior: "country_default",
        active: true,
        sortOrder: 0,
        variants: [],
      });
      prods.push(p);
      created.push(p);
    }
    expect(prods.length).toBeGreaterThanOrEqual(200);

    const simple =
      created.length >= 40 ? created : prods.filter((p: any) => !(p.variants && p.variants.length));
    const tables: any = listTables(ownerID);
    const lastTable = tables[tables.length - 1];
    const ticketItems = simple.slice(0, 40).map((p: any) => ({ productID: p.id, quantity: 1 }));
    const ticket: any = startOrder(
      ownerID,
      { items: ticketItems, orderType: "dine_in", orderDiscountValue: 0 },
      String(lastTable.id),
      String(lastTable.number),
    );
    const ticketNumber = String(ticket.orderNumber || "");

    const app = await open("App.tsx", { width: 1280, height: 800 });
    await app.press("id:pin-user-" + ownerID);
    for (const d of ownerPin) await app.press("id:pin-digit-" + d);
    await app.press("id:sign-in");
    await app.waitFor("id:shell");
    await app.press("id:table-1");
    await app.waitFor("id:pos-search");

    // Product grid: 200 products. Keep a shown product id for the scroll
    // selector, since a Scroll shows only the views inside its viewport.
    const productIDs = prods.map((p: any) => String(p.id));
    let shownProduct = "";
    const findShownProduct = (): string => {
      if (shownProduct !== "" && app.shows("id:product-" + shownProduct)) return shownProduct;
      for (const id of productIDs) {
        if (app.shows("id:product-" + id)) {
          shownProduct = id;
          return id;
        }
      }
      return productIDs[0];
    };

    // 1. Scroll the POS product grid with 200 products.
    console.log("PERF_MARK start scroll-products");
    for (let r = 0; r < 3; r++) {
      await app.scroll("id:product-" + findShownProduct(), 700);
      await app.scroll("id:product-" + findShownProduct(), -700);
    }
    hold(1200);
    console.log("PERF_MARK end scroll-products");

    // 2. Add 12 lines to the cart: 12 visible seeded products (no variants
    // and no add-ons; they sort first), one each.
    const simpleIDs = simple.map((p: any) => String(p.id));
    const cartPick: string[] = [];
    for (const id of simpleIDs) {
      if (app.shows("id:product-" + id)) cartPick.push(id);
      if (cartPick.length === 12) break;
    }
    expect(cartPick.length).toBe(12);
    console.log("PERF_MARK start add-12-lines");
    for (const id of cartPick) await app.press("id:product-" + id);
    hold(1200);
    console.log("PERF_MARK end add-12-lines");

    // 3. Open payment.
    console.log("PERF_MARK start open-payment");
    await app.press("id:pay");
    await app.waitFor("id:complete-payment");
    hold(1200);
    console.log("PERF_MARK end open-payment");

    // Setup for the orders interaction: 500 orders in the 30-day range
    // (first page of 20 plus 24 Load more presses, each reached by scrolling
    // the list to the end; the target scrolls 20 pt per 16 ms wheel step).
    await app.press("id:nav-orders");
    await app.waitFor("id:orders-screen");
    await app.press("id:orders-range-30d");
    await app.waitFor("id:order-latest");
    for (let page = 0; page < 24; page++) {
      for (let s = 0; s < 8 && !app.shows("id:orders-more"); s++) {
        await app.scroll("id:orders-screen", 900);
      }
      if (!app.shows("id:orders-more")) break;
      await app.press("id:orders-more");
    }

    // 4. Scroll the orders list with 500 orders.
    console.log("PERF_MARK start scroll-orders");
    for (let r = 0; r < 3; r++) {
      await app.scroll("id:orders-screen", -1600);
      await app.scroll("id:orders-screen", 1600);
    }
    hold(1200);
    console.log("PERF_MARK end scroll-orders");

    // 5. Open the 40-line ticket: search it by order number (the newest
    // order, created above) and open the row.
    await app.clear("id:orders-search");
    await app.type("id:orders-search", ticketNumber);
    await app.waitFor("id:order-latest");
    console.log("PERF_MARK start open-ticket");
    await app.press("id:order-latest");
    await app.waitFor("id:order-detail");
    expect(String(app.value("id:order-detail-number"))).toBe(ticketNumber);
    expect(app.count("text:×")).toBeGreaterThanOrEqual(40);
    hold(1200);
    console.log("PERF_MARK end open-ticket");
  });
}
