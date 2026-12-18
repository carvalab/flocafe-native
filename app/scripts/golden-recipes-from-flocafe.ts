// Run from the FloCafe checkout (FLOCAFE_DIR):
//   APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-recipes-from-flocafe.ts
// Runs FloCafe's own recipe and order code (main/services/recipes.ts,
// main/routes/orders.ts, main/services/refund.ts) on a fresh temp database and
// writes testdata/golden-recipes.json: recipe save errors, stock and
// supply_movements after sale, cancel, void and refund.
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import Module from 'node:module';
import { createRequire } from 'node:module';

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
if (!fs.existsSync(path.join(APP, 'testdata/packs'))) throw new Error(`APP_DIR wrong: ${APP}`);

const testDir = fs.mkdtempSync(path.join(os.tmpdir(), 'flo-golden-recipes-'));
const originalLoad = (Module as any)._load;
(Module as any)._load = function (request: string, parent: any, isMain: boolean) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => testDir, getVersion: () => 'golden' } };
  }
  return originalLoad.apply(this, arguments);
};

const require = createRequire(import.meta.url);
const setup = require(`${FLO}/tests/helpers/test-setup.ts`);
const { orderRoutes } = require(`${FLO}/main/routes/orders.ts`);
const { orderItemRoutes } = require(`${FLO}/main/routes/order-items.ts`);
const { billRoutes } = require(`${FLO}/main/routes/bills.ts`);
const { refundRoutes } = require(`${FLO}/main/routes/refunds.ts`);
const { createSupply } = require(`${FLO}/main/services/supplies.ts`);
const { saveRecipe } = require(`${FLO}/main/services/recipes.ts`);

const SUPPLIES = [
  { id: 'sup-g-beans', name: 'Beans', baseUnit: 'g', stock: 1000, unitCost: 0.02 },
  { id: 'sup-g-milk', name: 'Milk', baseUnit: 'ml', stock: 5000, unitCost: 0.005 },
];
const RECIPES = [
  {
    productId: 'prod-g-latte', yieldQuantity: 1,
    items: [{ supply_id: 'sup-g-beans', quantity: 18, unit: 'g' }, { supply_id: 'sup-g-milk', quantity: 200, unit: 'ml' }],
  },
  {
    productId: 'prod-g-mocha', yieldQuantity: 1,
    items: [{ supply_id: 'sup-g-beans', quantity: 10, unit: 'g' }, { supply_id: 'sup-g-milk', quantity: 0.15, unit: 'l' }],
  },
];

async function main() {
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const managerId = setup.seedManagerUser(db).userId;
  setup.seedCategory(db, 'cat-g', 'Recipes');
  setup.seedProduct(db, 'prod-g-latte', 'cat-g', 'Latte', 250, { track_inventory: false, stock_quantity: 0 });
  setup.seedProduct(db, 'prod-g-mocha', 'cat-g', 'Mocha', 300, { track_inventory: false, stock_quantity: 0 });
  setup.seedTable(db, 'tbl-g-1', 1, 4);
  for (const s of SUPPLIES) {
    createSupply(db, {
      id: s.id, name: s.name, baseUnit: s.baseUnit, stockQuantity: s.stock,
      unitCost: s.unitCost, unitCostUnit: s.baseUnit, actorUserId: owner.userId,
    });
  }

  // Recipe save validation messages straight from FloCafe's saveRecipe.
  const validation: any[] = [];
  const invalid: { name: string; input: any }[] = [
    { name: 'product_missing', input: { productId: '', items: [{ supply_id: 'sup-g-beans', quantity: 18, unit: 'g' }] } },
    { name: 'product_unknown', input: { productId: 'prod-nope', items: [{ supply_id: 'sup-g-beans', quantity: 18, unit: 'g' }] } },
    { name: 'items_missing', input: { productId: 'prod-g-latte', items: [] } },
    { name: 'supply_id_missing', input: { productId: 'prod-g-latte', items: [{ quantity: 18, unit: 'g' }] } },
    { name: 'duplicate_supply', input: { productId: 'prod-g-latte', items: [{ supply_id: 'sup-g-beans', quantity: 18, unit: 'g' }, { supply_id: 'sup-g-beans', quantity: 2, unit: 'g' }] } },
    { name: 'supply_missing', input: { productId: 'prod-g-latte', items: [{ supply_id: 'sup-nope', quantity: 1, unit: 'g' }] } },
    { name: 'quantity_zero', input: { productId: 'prod-g-latte', items: [{ supply_id: 'sup-g-beans', quantity: 0, unit: 'g' }] } },
    { name: 'unit_invalid', input: { productId: 'prod-g-latte', items: [{ supply_id: 'sup-g-beans', quantity: 1, unit: 'cup' }] } },
    { name: 'dimension_mismatch', input: { productId: 'prod-g-latte', items: [{ supply_id: 'sup-g-beans', quantity: 1, unit: 'ml' }] } },
    { name: 'yield_zero', input: { productId: 'prod-g-latte', yieldQuantity: 0, items: [{ supply_id: 'sup-g-beans', quantity: 18, unit: 'g' }] } },
  ];
  for (const v of invalid) {
    try {
      saveRecipe(db, v.input);
      validation.push({ name: v.name, message: null });
    } catch (error: any) {
      validation.push({ name: v.name, message: String(error.message) });
    }
  }

  for (const r of RECIPES) saveRecipe(db, r);
  db.prepare(`INSERT INTO product_variants (id, product_id, name, sku, barcode, price, online_price, cost_price,
    track_inventory, stock_quantity, low_stock_threshold, inventory_product_id, inventory_deduction_quantity,
    recipe_multiplier, is_active, sort_order, created_at, updated_at)
    VALUES ('var-g-mocha-large', 'prod-g-mocha', 'Large', 'MO-L', NULL, 360, NULL, NULL, 0, 0, NULL, NULL, 1, 2, 1, 1, datetime('now'), datetime('now'))`).run();

  const app = setup.createApp({
    '/api/orders': orderRoutes,
    '/api/order-items': orderItemRoutes,
    '/api/bills': billRoutes,
    '/api/refunds': refundRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);

  const stocks = () => {
    const out: Record<string, number> = {};
    for (const s of SUPPLIES) {
      out[s.id] = Number((db.prepare('SELECT stock_quantity FROM supplies WHERE id = ?').get(s.id) as any).stock_quantity);
    }
    return out;
  };
  const maxMovementID = () =>
    Number((db.prepare('SELECT COALESCE(MAX(id), 0) AS m FROM supply_movements').get() as any).m);
  const movementsSince = (sinceID: number, itemIDs: number[]) => {
    const rows = db.prepare(`SELECT * FROM supply_movements WHERE id > ? ORDER BY id`).all(sinceID) as any[];
    return rows.map((m) => ({
      supplyId: m.supply_id,
      quantityDelta: Number(m.quantity_delta),
      movementType: m.movement_type,
      reason: m.reason,
      referenceType: m.reference_type,
      referenceKind: itemIDs.some((id) => String(id) === String(m.reference_id))
        ? 'item'
        : itemIDs.some((id) => String(m.reference_id || '').startsWith(String(id) + ':'))
          ? 'item:timestamp'
          : String(m.reference_id),
      unit: m.unit,
      stockAfter: Number(m.stock_after),
    }));
  };
  const snapshots = (orderID: number) =>
    (db.prepare(`SELECT id, recipe_snapshot, ingredient_cost, ingredient_cost_known
      FROM order_items WHERE order_id = ? ORDER BY id`).all(orderID) as any[]).map((r) => {
      const snap = r.recipe_snapshot ? JSON.parse(r.recipe_snapshot) : null;
      if (!snap) return null;
      const components: Record<string, number> = {};
      const componentCosts: Record<string, { unitCost: number | null; lineCost: number | null }> = {};
      for (const c of snap.components) {
        components[c.supply_id] = Number(c.quantity);
        componentCosts[c.supply_id] = {
          unitCost: c.unit_cost === null || c.unit_cost === undefined ? null : Number(c.unit_cost),
          lineCost: c.line_cost === null || c.line_cost === undefined ? null : Number(c.line_cost),
        };
      }
      return {
        itemId: r.id,
        productId: snap.product_id,
        yieldQuantity: Number(snap.yield_quantity),
        costKnown: snap.cost_known,
        totalIngredientCost: snap.total_ingredient_cost === null || snap.total_ingredient_cost === undefined
          ? null : Number(snap.total_ingredient_cost),
        ingredientCost: r.ingredient_cost === null || r.ingredient_cost === undefined ? null : Number(r.ingredient_cost),
        ingredientCostKnown: Number(r.ingredient_cost_known ?? 0),
        components,
        componentCosts,
      };
    });
  const itemIDsOf = (orderID: number) =>
    (db.prepare('SELECT id FROM order_items WHERE order_id = ? ORDER BY id').all(orderID) as any[]).map((r) => Number(r.id));
  const placeOrder = async (items: any[]) => {
    const res = await setup.api(baseUrl, '/api/orders', {
      method: 'POST', headers: owner.authHeader,
      body: { type: 'takeaway', items },
    });
    if (res.status !== 201) throw new Error(`order ${res.status} ${JSON.stringify(res.data)}`);
    return res.data.order.id as number;
  };

  try {
    // 1. Sale and pending item cancel.
    const before1 = maxMovementID();
    const saleStock = stocks();
    const order1 = await placeOrder([
      { product_id: 'prod-g-latte', quantity: 2 },
      { product_id: 'prod-g-mocha', quantity: 1, variant_id: 'var-g-mocha-large' },
    ]);
    const ids1 = itemIDsOf(order1);
    const afterSale = { stocks: stocks(), movements: movementsSince(before1, ids1), snapshots: snapshots(order1) };
    const beforeCancel = maxMovementID();
    const cancel = await setup.api(baseUrl, `/api/orders/${order1}/items/${ids1[0]}/cancel`, {
      method: 'PATCH', headers: owner.authHeader, body: {},
    });
    if (cancel.status !== 200) throw new Error(`cancel ${cancel.status} ${JSON.stringify(cancel.data)}`);
    const afterCancel = { stocks: stocks(), movements: movementsSince(beforeCancel, ids1) };

    // 2. Sale and void of an in-progress item.
    const beforeVoidSale = maxMovementID();
    const order2 = await placeOrder([{ product_id: 'prod-g-mocha', quantity: 1, variant_id: 'var-g-mocha-large' }]);
    const ids2 = itemIDsOf(order2);
    const voidSale = { stocks: stocks(), movements: movementsSince(beforeVoidSale, ids2) };
    await setup.api(baseUrl, `/api/order-items/${ids2[0]}/status`, {
      method: 'PATCH', headers: owner.authHeader, body: { status: 'preparing' },
    });
    const beforeVoid = maxMovementID();
    const voidRes = await setup.api(baseUrl, `/api/orders/${order2}/items/${ids2[0]}/cancel`, {
      method: 'PATCH', headers: owner.authHeader, body: { override_pin: '1234' },
    });
    if (voidRes.status !== 200) throw new Error(`void ${voidRes.status} ${JSON.stringify(voidRes.data)}`);
    const afterVoid = { stocks: stocks(), movements: movementsSince(beforeVoid, ids2) };

    // 3. Sale and refund of a paid item.
    const beforeRefundSale = maxMovementID();
    const order3 = await placeOrder([{ product_id: 'prod-g-mocha', quantity: 1, variant_id: 'var-g-mocha-large' }]);
    const ids3 = itemIDsOf(order3);
    const refundSale = { stocks: stocks(), movements: movementsSince(beforeRefundSale, ids3) };
    const bill = await setup.api(baseUrl, '/api/bills/generate', {
      method: 'POST', headers: owner.authHeader, body: { order_id: order3 },
    });
    if (bill.status !== 201) throw new Error(`bill ${bill.status} ${JSON.stringify(bill.data)}`);
    const pay = await setup.api(baseUrl, `/api/bills/${bill.data.bill.id}/payment`, {
      method: 'POST', headers: owner.authHeader, body: { method: 'cash', amount: null },
    });
    if (pay.status !== 200) throw new Error(`pay ${pay.status} ${JSON.stringify(pay.data)}`);
    db.prepare("UPDATE order_items SET status = 'served' WHERE id = ?").run(ids3[0]);
    const beforeRefund = maxMovementID();
    const refund = await setup.api(baseUrl, '/api/refunds', {
      method: 'POST', headers: owner.authHeader,
      body: { bill_id: bill.data.bill.id, order_item_id: ids3[0], method: 'cash', approver_id: managerId, override_pin: '1234' },
    });
    if (refund.status !== 201) throw new Error(`refund ${refund.status} ${JSON.stringify(refund.data)}`);
    const afterRefund = { stocks: stocks(), movements: movementsSince(beforeRefund, ids3) };

    const out = {
      validation,
      supplies: SUPPLIES,
      recipes: RECIPES,
      variants: [{ id: 'var-g-mocha-large', productId: 'prod-g-mocha', name: 'Large', price: 360, recipeMultiplier: 2 }],
      expected: {
        afterSale,
        afterCancel,
        voidSale,
        afterVoid,
        refundSale,
        afterRefund,
      },
    };
    fs.writeFileSync(path.join(APP, 'testdata/golden-recipes.json'), JSON.stringify(out, null, 2) + '\n');
    console.log('wrote golden-recipes.json');
    void before1;
    void saleStock;
  } finally {
    server.close();
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
