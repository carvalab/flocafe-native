// Run from the FloCafe checkout (FLOCAFE_DIR):
//   APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-addons-from-flocafe.ts
// Computes variant and add-on order totals through FloCafe's own order route
// (main/routes/orders.ts, main/services/product-variants.ts) on a fresh temp
// database, and writes testdata/golden-addons.json.
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import Module from 'node:module';
import { createRequire } from 'node:module';

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
if (!fs.existsSync(path.join(APP, 'testdata/packs'))) throw new Error(`APP_DIR wrong: ${APP}`);

const testDir = fs.mkdtempSync(path.join(os.tmpdir(), 'flo-golden-addons-'));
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
const { billRoutes } = require(`${FLO}/main/routes/bills.ts`);
const loadPack = (name: string) =>
  JSON.parse(fs.readFileSync(path.join(APP, 'testdata/packs', `${name}.json`), 'utf8'));

const tenantOut = (t: any) => ({
  country: t.country, businessType: 'restaurant', stateCode: '',
  currency: t.currency, taxesEnabled: t.taxesEnabled,
});

const US = { country: 'US', currency: 'USD', taxesEnabled: true, pack: 'community-united-states' };
const FR = { country: 'FR', currency: 'EUR', taxesEnabled: true, pack: 'community-france' };

const baseProduct = (id: string, name: string, price: number) => ({
  id, name, price, categoryId: 'cat-addons', taxCategoryId: 'standard', taxBehavior: 'country_default',
});

const group = (id: string, name: string, opts: any = {}) => ({
  id, name,
  required: Boolean(opts.required),
  minSelection: opts.minSelection ?? 0,
  maxSelection: opts.maxSelection ?? 1,
  allowMultiple: Boolean(opts.allowMultiple),
  sortOrder: opts.sortOrder ?? 1,
  active: true,
});

const addon = (id: string, groupId: string, name: string, price: number, opts: any = {}) => ({
  id, groupId, name, price,
  maxQuantity: opts.maxQuantity ?? null,
  active: true,
  sortOrder: opts.sortOrder ?? 1,
  taxCategoryId: null,
  taxBehavior: 'country_default',
  inheritParentTaxCategory: true,
  trackInventory: Boolean(opts.trackInventory),
  stockQuantity: opts.stockQuantity ?? 0,
});

const cases = [
  {
    id: 'variant-only-us',
    tenant: US,
    orderType: 'takeaway',
    products: [baseProduct('prod-addons-1', 'Latte', 180)],
    variants: [{ id: 'var-addons-1-large', productId: 'prod-addons-1', name: 'Large', sku: 'LAT-L', price: 220, active: true, sortOrder: 1 }],
    addonGroups: [],
    addons: [],
    links: [],
    items: [{ productId: 'prod-addons-1', quantity: 1, variantId: 'var-addons-1-large', addons: [] }],
  },
  {
    id: 'addons-only-us',
    tenant: US,
    orderType: 'takeaway',
    products: [baseProduct('prod-addons-2', 'Fries', 100)],
    variants: [],
    addonGroups: [group('ag-addons-2', 'Toppings', { maxSelection: 2, allowMultiple: true })],
    addons: [
      addon('ad-addons-2-cheese', 'ag-addons-2', 'Cheese', 25, { sortOrder: 1 }),
      addon('ad-addons-2-bacon', 'ag-addons-2', 'Bacon', 40, { sortOrder: 2 }),
    ],
    links: [{ productId: 'prod-addons-2', groupId: 'ag-addons-2' }],
    items: [{ productId: 'prod-addons-2', quantity: 1, version: 1, addons: [{ id: 'ad-addons-2-cheese', quantity: 1 }, { id: 'ad-addons-2-bacon', quantity: 1 }] }],
  },
  {
    id: 'variant-and-addons-us',
    tenant: US,
    orderType: 'dine_in',
    products: [baseProduct('prod-addons-3', 'Coffee', 150)],
    variants: [
      { id: 'var-addons-3-small', productId: 'prod-addons-3', name: 'Small', sku: null, price: 150, active: true, sortOrder: 1 },
      { id: 'var-addons-3-large', productId: 'prod-addons-3', name: 'Large', sku: 'COF-L', price: 200, active: true, sortOrder: 2 },
    ],
    addonGroups: [
      group('ag-addons-3-milk', 'Milk', { maxSelection: 1, sortOrder: 1 }),
      group('ag-addons-3-extras', 'Extras', { maxSelection: 3, allowMultiple: true, sortOrder: 2 }),
    ],
    addons: [
      addon('ad-addons-3-oat', 'ag-addons-3-milk', 'Oat milk', 30),
      addon('ad-addons-3-shot', 'ag-addons-3-extras', 'Extra shot', 40),
    ],
    links: [
      { productId: 'prod-addons-3', groupId: 'ag-addons-3-milk' },
      { productId: 'prod-addons-3', groupId: 'ag-addons-3-extras' },
    ],
    items: [{ productId: 'prod-addons-3', quantity: 1, variantId: 'var-addons-3-large', addons: [{ id: 'ad-addons-3-oat', quantity: 1 }, { id: 'ad-addons-3-shot', quantity: 1 }] }],
  },
  {
    id: 'priced-addon-qty2-us',
    tenant: US,
    orderType: 'takeaway',
    products: [baseProduct('prod-addons-4', 'Cold Brew', 160)],
    variants: [{ id: 'var-addons-4-reg', productId: 'prod-addons-4', name: 'Regular', sku: 'CB-R', price: 190, active: true, sortOrder: 1 }],
    addonGroups: [group('ag-addons-4', 'Extras', { maxSelection: 4, allowMultiple: true })],
    addons: [addon('ad-addons-4-shot', 'ag-addons-4', 'Extra shot', 40)],
    links: [{ productId: 'prod-addons-4', groupId: 'ag-addons-4' }],
    items: [{ productId: 'prod-addons-4', quantity: 1, variantId: 'var-addons-4-reg', addons: [{ id: 'ad-addons-4-shot', quantity: 2 }] }],
  },
  {
    id: 'quantity-three-us',
    tenant: US,
    orderType: 'takeaway',
    products: [baseProduct('prod-addons-5', 'Mocha', 175)],
    variants: [{ id: 'var-addons-5-large', productId: 'prod-addons-5', name: 'Large', sku: 'MOC-L', price: 220, active: true, sortOrder: 1 }],
    addonGroups: [
      group('ag-addons-5-milk', 'Milk', { maxSelection: 1, sortOrder: 1 }),
      group('ag-addons-5-extras', 'Extras', { maxSelection: 2, allowMultiple: true, sortOrder: 2 }),
    ],
    addons: [
      addon('ad-addons-5-almond', 'ag-addons-5-milk', 'Almond milk', 30),
      addon('ad-addons-5-shot', 'ag-addons-5-extras', 'Extra shot', 40),
    ],
    links: [
      { productId: 'prod-addons-5', groupId: 'ag-addons-5-milk' },
      { productId: 'prod-addons-5', groupId: 'ag-addons-5-extras' },
    ],
    items: [{ productId: 'prod-addons-5', quantity: 3, variantId: 'var-addons-5-large', addons: [{ id: 'ad-addons-5-almond', quantity: 1 }, { id: 'ad-addons-5-shot', quantity: 1 }] }],
  },
  {
    id: 'tracked-variant-and-addon-us',
    tenant: US,
    orderType: 'takeaway',
    products: [baseProduct('prod-addons-7', 'Espresso', 120)],
    variants: [{ id: 'var-addons-7-large', productId: 'prod-addons-7', name: 'Large', sku: 'ESP-L', price: 160, active: true, sortOrder: 1, trackInventory: true, stockQuantity: 5 }],
    addonGroups: [group('ag-addons-7', 'Extras', { maxSelection: 4, allowMultiple: true })],
    addons: [addon('ad-addons-7-shot', 'ag-addons-7', 'Extra shot', 40, { trackInventory: true, stockQuantity: 10 })],
    links: [{ productId: 'prod-addons-7', groupId: 'ag-addons-7' }],
    items: [{ productId: 'prod-addons-7', quantity: 2, variantId: 'var-addons-7-large', addons: [{ id: 'ad-addons-7-shot', quantity: 2 }] }],
  },
  {
    id: 'inclusive-france-qty2',
    tenant: FR,
    orderType: 'dine_in',
    products: [baseProduct('prod-addons-6', 'Chocolat chaud', 120)],
    variants: [{ id: 'var-addons-6-grand', productId: 'prod-addons-6', name: 'Grand', sku: 'CH-G', price: 150, active: true, sortOrder: 1 }],
    addonGroups: [group('ag-addons-6', 'Extras', { maxSelection: 2, allowMultiple: true })],
    addons: [addon('ad-addons-6-chantilly', 'ag-addons-6', 'Chantilly', 25)],
    links: [{ productId: 'prod-addons-6', groupId: 'ag-addons-6' }],
    items: [{ productId: 'prod-addons-6', quantity: 2, variantId: 'var-addons-6-grand', addons: [{ id: 'ad-addons-6-chantilly', quantity: 1 }] }],
  },
];

const stamp = () => "datetime('now')";

async function main() {
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  setup.seedCategory(db, 'cat-addons', 'Addons');
  const app = setup.createApp({
    '/api/orders': orderRoutes,
    '/api/bills': billRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);
  const setSetting = (key: string, value: string) => {
    db.prepare(
      "INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now')) ON CONFLICT(key) DO UPDATE SET value = excluded.value",
    ).run(key, value);
  };

  const out: any[] = [];
  try {
    for (const c of cases) {
      setSetting('country', c.tenant.country);
      setSetting('business_type', 'restaurant');
      setSetting('currency', c.tenant.currency);
      setSetting('currency_symbol', '');
      setSetting('taxes_enabled', c.tenant.taxesEnabled ? 'true' : 'false');
      setSetting('custom_charges', '[]');
      setSetting('discount_mode', 'both');
      setSetting('split_checks_enabled', 'true');
      setup.installAndActivateTestTaxPack(db, loadPack(c.tenant.pack));

      db.prepare('DELETE FROM addon_group_product WHERE product_id LIKE ?').run(c.products[0].id + '%');
      db.prepare('DELETE FROM product_variants WHERE product_id LIKE ?').run(c.products[0].id + '%');
      db.prepare('DELETE FROM addons WHERE id LIKE ?').run('ad-' + c.id + '%');
      db.prepare('DELETE FROM addon_groups WHERE id LIKE ?').run('ag-' + c.id + '%');
      for (const p of c.products) {
        db.prepare('DELETE FROM products WHERE id = ?').run(p.id);
        setup.seedProduct(db, p.id, p.categoryId, p.name, p.price, {
          tax_category_id: p.taxCategoryId, tax_behavior: p.taxBehavior,
        });
      }
      for (const v of c.variants) {
        db.prepare(`INSERT INTO product_variants (id, product_id, name, sku, barcode, price, online_price,
          cost_price, track_inventory, stock_quantity, low_stock_threshold, inventory_product_id,
          inventory_deduction_quantity, recipe_multiplier, is_active, sort_order, created_at, updated_at)
          VALUES (?, ?, ?, ?, NULL, ?, NULL, NULL, ?, ?, NULL, NULL, 1, 1, ?, ?, datetime('now'), datetime('now'))`)
          .run(v.id, v.productId, v.name, v.sku, v.price, v.trackInventory ? 1 : 0, v.stockQuantity ?? 0, v.active ? 1 : 0, v.sortOrder);
      }
      for (const g of c.addonGroups) {
        db.prepare(`INSERT INTO addon_groups (id, name, description, is_required, min_selection,
          max_selection, allow_multiple_quantities, is_active, sort_order, created_at, updated_at)
          VALUES (?, ?, NULL, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`)
          .run(g.id, g.name, g.required ? 1 : 0, g.minSelection, g.maxSelection,
            g.allowMultiple ? 1 : 0, g.active ? 1 : 0, g.sortOrder);
      }
      for (const a of c.addons) {
        db.prepare(`INSERT INTO addons (id, addon_group_id, name, price, max_quantity, tax_category_id,
          tax_behavior, inherit_parent_tax_category, track_inventory, stock_quantity, low_stock_threshold,
          is_active, sort_order, created_at, updated_at)
          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`)
          .run(a.id, a.groupId, a.name, a.price, a.maxQuantity, a.taxCategoryId, a.taxBehavior,
            a.inheritParentTaxCategory ? 1 : 0, a.trackInventory ? 1 : 0, a.stockQuantity, null,
            a.active ? 1 : 0, a.sortOrder);
      }
      for (const l of c.links) {
        db.prepare('INSERT INTO addon_group_product (product_id, addon_group_id) VALUES (?, ?)')
          .run(l.productId, l.groupId);
      }

      const orderRes = await setup.api(baseUrl, '/api/orders', {
        method: 'POST',
        body: {
          type: c.orderType,
          items: c.items.map((it: any) => ({
            product_id: it.productId,
            quantity: it.quantity,
            ...(it.variantId ? { variant_id: it.variantId } : {}),
            ...(it.addons && it.addons.length ? { addons: it.addons } : {}),
          })),
        },
        headers: owner.authHeader,
      });
      if (orderRes.status !== 201) throw new Error(`${c.id}: order ${orderRes.status} ${JSON.stringify(orderRes.data)}`);
      const orderID = orderRes.data.order.id;
      const billRes = await setup.api(baseUrl, '/api/bills/generate', {
        method: 'POST', body: { order_id: orderID }, headers: owner.authHeader,
      });
      if (billRes.status !== 201) throw new Error(`${c.id}: bill ${billRes.status} ${JSON.stringify(billRes.data)}`);
      const orderRow = db.prepare('SELECT * FROM orders WHERE id = ?').get(orderID) as any;
      const billRow = db.prepare('SELECT * FROM bills WHERE id = ?').get(billRes.data.bill.id) as any;
      const itemRows = db.prepare('SELECT * FROM order_items WHERE order_id = ? ORDER BY id').all(orderID) as any[];
      const addonRowsByItem = new Map<number, any[]>();
      for (const row of db.prepare(`SELECT * FROM order_item_addons WHERE order_item_id IN
        (SELECT id FROM order_items WHERE order_id = ?) ORDER BY id`).all(orderID) as any[]) {
        const list = addonRowsByItem.get(row.order_item_id) || [];
        list.push({
          addonId: row.addon_id, name: row.addon_name,
          price: row.price, quantity: row.quantity,
          inventoryDeductedQuantity: row.inventory_deducted_quantity ?? 0,
        });
        addonRowsByItem.set(row.order_item_id, list);
      }
      const itemInventory = itemRows.map((it) => ({
        inventoryDeductedQuantity: it.inventory_deducted_quantity ?? 0,
        inventoryProductId: it.inventory_product_id ?? null,
        inventoryVariantId: it.inventory_variant_id ?? null,
        movements: (db.prepare(`SELECT product_id, variant_id, addon_id, quantity_delta, movement_type,
          stock_after, reference_id, reason FROM inventory_movements
          WHERE reference_type = 'order_item' AND reference_id = ? ORDER BY id`).all(String(it.id)) as any[]),
      }));
      const variantStocks = c.variants.map((v: any) => ({
        id: v.id,
        stockQuantity: Number((db.prepare('SELECT stock_quantity FROM product_variants WHERE id = ?').get(v.id) as any).stock_quantity),
      }));
      const addonStocks = c.addons.map((a: any) => ({
        id: a.id,
        stockQuantity: Number((db.prepare('SELECT stock_quantity FROM addons WHERE id = ?').get(a.id) as any).stock_quantity),
      }));
      out.push({
        id: c.id,
        tenant: tenantOut(c.tenant),
        pack: c.tenant.pack,
        orderType: c.orderType,
        products: c.products,
        variants: c.variants,
        addonGroups: c.addonGroups,
        addons: c.addons,
        links: c.links,
        items: c.items,
        expected: {
          order: {
            subtotal: orderRow.subtotal, taxAmount: orderRow.tax_amount,
            discountAmount: orderRow.discount_amount, total: orderRow.total,
            roundOff: orderRow.round_off, status: orderRow.status,
          },
          bill: {
            subtotal: billRow.subtotal, taxAmount: billRow.tax_amount,
            discountAmount: billRow.discount_amount, total: billRow.total,
            balance: billRow.balance, roundOff: billRow.round_off,
          },
          items: itemRows.map((it) => ({
            productId: it.product_id, variantId: it.variant_id ?? null,
            variantSelection: it.variant_selection ? JSON.parse(it.variant_selection) : null,
            unitPrice: it.unit_price, quantity: it.quantity,
            subtotal: it.subtotal, taxAmount: it.tax_amount,
            discountAmount: it.discount_amount, total: it.total,
            addons: addonRowsByItem.get(it.id) || [],
          })),
          inventory: {
            itemInventory,
            variantStocks,
            addonStocks,
            addonDeducted: addonRowsByItem.size
              ? itemRows.flatMap((it) => (addonRowsByItem.get(it.id) || []).map((a: any) => ({
                  addonId: a.addonId, inventoryDeductedQuantity: a.inventoryDeductedQuantity,
                })))
              : [],
          },
        },
      });
    }
  } finally {
    server.close();
  }
  fs.writeFileSync(path.join(APP, 'testdata/golden-addons.json'), JSON.stringify({ cases: out }, null, 2) + '\n');
  console.log(`wrote ${out.length} add-on goldens`);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
