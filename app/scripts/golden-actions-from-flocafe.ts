// Run from the FloCafe checkout (FLOCAFE_DIR): APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-actions-from-flocafe.ts
// Computes order discount, item discount, cancel and void goldens through
// FloCafe's own routes (78635ea7) on a fresh temp database.
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import Module from 'node:module';
import { createRequire } from 'node:module';

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
if (!fs.existsSync(path.join(APP, 'testdata/packs'))) throw new Error(`APP_DIR wrong: ${APP}`);

const testDir = fs.mkdtempSync(path.join(os.tmpdir(), 'flo-golden-actions-'));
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

const parseJson = (raw: any) => {
  if (raw === null || raw === undefined || raw === '') return null;
  if (typeof raw !== 'string') return raw;
  try { return JSON.parse(raw); } catch { return raw; }
};

const tenantOut = (t: any) => ({
  country: t.country, businessType: 'restaurant', stateCode: '',
  currency: t.currency, taxesEnabled: t.taxesEnabled,
});

const US = { country: 'US', currency: 'USD', taxesEnabled: true, pack: 'community-united-states' };
const FR = { country: 'FR', currency: 'EUR', taxesEnabled: true, pack: 'community-france' };
const JP = { country: 'JP', currency: 'JPY', taxesEnabled: true, pack: 'community-japan' };

const P = (productId: string, name: string, unitPrice: number, quantity: number) => ({
  productId, name, unitPrice, quantity, taxCategoryId: 'standard', taxBehavior: 'country_default',
});

const cases = [
  {
    id: 'order-pct-10-us', tenant: US, orderType: 'takeaway',
    items: [P('prod-a', 'Paneer Tikka', 180, 2), P('prod-b', 'Cola', 60, 1)],
    ops: [{ kind: 'orderDiscount', type: 'percentage', value: 10, reason: 'golden' }],
  },
  {
    id: 'order-flat-50-us', tenant: US, orderType: 'takeaway',
    items: [P('prod-a', 'Paneer Tikka', 180, 2), P('prod-b', 'Cola', 60, 1)],
    ops: [{ kind: 'orderDiscount', type: 'amount', value: 50, reason: 'golden' }],
  },
  {
    id: 'item-pct-20-us', tenant: US, orderType: 'takeaway',
    items: [P('prod-a', 'Paneer Tikka', 180, 2), P('prod-b', 'Cola', 60, 1)],
    ops: [{ kind: 'itemDiscount', itemIndex: 0, type: 'percentage', value: 20 }],
  },
  {
    id: 'item-flat-30-fr-inclusive', tenant: FR, orderType: 'takeaway',
    items: [P('prod-a', 'Paneer Tikka', 180, 1), P('prod-b', 'Cola', 60, 2)],
    ops: [{ kind: 'itemDiscount', itemIndex: 0, type: 'amount', value: 30 }],
  },
  {
    id: 'cancel-item-us', tenant: US, orderType: 'takeaway',
    items: [P('prod-a', 'Paneer Tikka', 180, 2), P('prod-b', 'Cola', 60, 1)],
    ops: [{ kind: 'cancelItem', itemIndex: 1, prepareStatus: 'pending' }],
  },
  {
    id: 'void-inprogress-item-us', tenant: US, orderType: 'takeaway',
    items: [P('prod-a', 'Paneer Tikka', 180, 2), P('prod-b', 'Cola', 60, 1)],
    ops: [{ kind: 'cancelItem', itemIndex: 0, prepareStatus: 'preparing' }],
  },
  {
    id: 'order-discount-then-cancel-us', tenant: US, orderType: 'takeaway',
    items: [P('prod-a', 'Paneer Tikka', 180, 2), P('prod-b', 'Cola', 60, 1), P('prod-c', 'Dal', 120, 1)],
    ops: [
      { kind: 'orderDiscount', type: 'percentage', value: 15, reason: 'golden' },
      { kind: 'cancelItem', itemIndex: 2, prepareStatus: 'pending' },
    ],
  },
  {
    id: 'item-discount-jpy-0dec', tenant: JP, orderType: 'takeaway',
    items: [P('prod-a', 'Gulab Jamun', 250, 2), P('prod-b', 'Cola', 150, 1)],
    ops: [{ kind: 'itemDiscount', itemIndex: 0, type: 'percentage', value: 10 }],
  },
];

async function main() {
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const manager = setup.seedManagerUser(db);
  setup.seedCategory(db, 'cat-actions', 'Menu');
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
      setSetting('discount_requires_approval', 'false');
      setSetting('discount_max_percentage', '0');
      setSetting('discount_max_amount', '0');
      setSetting('split_checks_enabled', 'true');
      setup.installAndActivateTestTaxPack(db, loadPack(c.tenant.pack));
      for (const it of c.items) {
        db.prepare('DELETE FROM products WHERE id = ?').run(it.productId);
        setup.seedProduct(db, it.productId, 'cat-actions', it.name, it.unitPrice, {
          tax_category_id: it.taxCategoryId, tax_behavior: it.taxBehavior,
        });
      }
      const orderRes = await setup.api(baseUrl, '/api/orders', {
        method: 'POST',
        body: { type: c.orderType, items: c.items.map((it: any) => ({ product_id: it.productId, quantity: it.quantity })) },
        headers: owner.authHeader,
      });
      if (orderRes.status !== 201) throw new Error(`${c.id}: order ${orderRes.status} ${JSON.stringify(orderRes.data)}`);
      const orderID = orderRes.data.order.id;
      for (const op of c.ops) {
        if (op.kind === 'orderDiscount') {
          const res = await setup.api(baseUrl, `/api/orders/${orderID}/discount`, {
            method: 'PATCH',
            body: { discount_type: op.type, discount_value: op.value, discount_reason: op.reason || null },
            headers: owner.authHeader,
          });
          if (res.status !== 200) throw new Error(`${c.id}: order discount ${res.status} ${JSON.stringify(res.data)}`);
        } else if (op.kind === 'itemDiscount') {
          const itemID = orderRes.data.order.items[op.itemIndex].id;
          const res = await setup.api(baseUrl, `/api/orders/${orderID}/items/${itemID}/discount`, {
            method: 'PATCH',
            body: { discount_type: op.type, discount_value: op.value },
            headers: owner.authHeader,
          });
          if (res.status !== 200) throw new Error(`${c.id}: item discount ${res.status} ${JSON.stringify(res.data)}`);
        } else if (op.kind === 'cancelItem') {
          const itemID = orderRes.data.order.items[op.itemIndex].id;
          if (op.prepareStatus !== 'pending') {
            db.prepare('UPDATE order_items SET status = ? WHERE id = ?').run(op.prepareStatus, itemID);
          }
          const body: any = { reason: 'golden' };
          if (op.prepareStatus !== 'pending') {
            body.override_pin = '1234';
            body.approver_id = manager.userId;
          }
          const res = await setup.api(baseUrl, `/api/orders/${orderID}/items/${itemID}/cancel`, {
            method: 'PATCH', body, headers: owner.authHeader,
          });
          if (res.status !== 200) throw new Error(`${c.id}: cancel ${res.status} ${JSON.stringify(res.data)}`);
        }
      }
      const billRes = await setup.api(baseUrl, '/api/bills/generate', {
        method: 'POST', body: { order_id: orderID }, headers: owner.authHeader,
      });
      if (billRes.status !== 201) throw new Error(`${c.id}: bill ${billRes.status} ${JSON.stringify(billRes.data)}`);
      const orderRow = db.prepare('SELECT * FROM orders WHERE id = ?').get(orderID) as any;
      const billRow = db.prepare('SELECT * FROM bills WHERE id = ?').get(billRes.data.bill.id) as any;
      const itemRows = db.prepare('SELECT id, status, quantity, unit_price, subtotal, tax_amount, discount_amount, total FROM order_items WHERE order_id = ? ORDER BY id').all(orderID) as any[];
      out.push({
        id: c.id,
        tenant: tenantOut(c.tenant),
        pack: c.tenant.pack,
        orderType: c.orderType,
        items: c.items,
        ops: c.ops,
        expected: {
          order: {
            subtotal: orderRow.subtotal, taxAmount: orderRow.tax_amount,
            discountAmount: orderRow.discount_amount, discountType: orderRow.discount_type,
            discountValue: orderRow.discount_value, total: orderRow.total,
            roundOff: orderRow.round_off, status: orderRow.status,
            discountReason: orderRow.discount_reason,
          },
          bill: {
            subtotal: billRow.subtotal, taxAmount: billRow.tax_amount,
            discountAmount: billRow.discount_amount, discountType: billRow.discount_type,
            discountValue: billRow.discount_value, total: billRow.total,
            balance: billRow.balance, roundOff: billRow.round_off,
          },
          items: itemRows.map((it) => ({
            status: it.status, quantity: it.quantity, unitPrice: it.unit_price,
            subtotal: it.subtotal, taxAmount: it.tax_amount,
            discountAmount: it.discount_amount, total: it.total,
          })),
        },
      });
    }
  } finally {
    server.close();
  }
  fs.writeFileSync(path.join(APP, 'testdata/golden-actions.json'), JSON.stringify({ cases: out }, null, 2));
  console.log(`wrote ${out.length} action goldens`);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
