// Run from the FloCafe checkout (FLOCAFE_DIR): APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-coupons-from-flocafe.ts
// FloCafe's own routes (6e71bbc3) make an order and put a coupon on it, then edit
// it. The golden keeps the rows before the edits, so this app can open the same
// store and make the same edits, and the rows FloCafe had after them.
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import Module from 'node:module';
import { createRequire } from 'node:module';

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
if (!fs.existsSync(path.join(APP, 'testdata/packs'))) throw new Error(`APP_DIR wrong: ${APP}`);

const testDir = fs.mkdtempSync(path.join(os.tmpdir(), 'flo-golden-coupons-'));
const originalLoad = (Module as any)._load;
(Module as any)._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => testDir, getVersion: () => 'golden' } };
  }
  return originalLoad.apply(this, arguments);
};

const require = createRequire(import.meta.url);
const setup = require(`${FLO}/tests/helpers/test-setup.ts`);
const { orderRoutes } = require(`${FLO}/main/routes/orders.ts`);
const { billRoutes } = require(`${FLO}/main/routes/bills.ts`);
const { couponRoutes, orderCouponRoutes } = require(`${FLO}/main/routes/coupons.ts`);
const loadPack = (name: string) =>
  JSON.parse(fs.readFileSync(path.join(APP, 'testdata/packs', `${name}.json`), 'utf8'));

const US = { country: 'US', currency: 'USD', pack: 'community-united-states' };
const FR = { country: 'FR', currency: 'EUR', pack: 'community-france' };
const JP = { country: 'JP', currency: 'JPY', pack: 'community-japan' };

const PRODUCTS = [
  { id: 'meal', name: 'Meal', price: 500 },
  { id: 'tea', name: 'Tea', price: 100 },
  { id: 'odd', name: 'Odd', price: 333 },
];

const COUPONS = [
  { code: 'CAP', discount_type: 'percentage', value: 20, max_discount: 150, min_subtotal: 500 },
  { code: 'TEN', discount_type: 'percentage', value: 10 },
  { code: 'ODD', discount_type: 'percentage', value: 15 },
  { code: 'FLAT50', discount_type: 'amount', value: 50 },
];

type Line = [product: string, quantity: number];
type Op =
  | { kind: 'add'; items: Line[] }
  | { kind: 'cancelItem'; index: number; prepareStatus?: string }
  | { kind: 'itemDiscount'; index: number; type: string; value: number }
  | { kind: 'orderDiscount'; type: string; value: number }
  | { kind: 'cancelOrder' }
  | { kind: 'bill' }
  | { kind: 'split' };
type Case = {
  id: string; tenant: typeof US; code: string; items: Line[]; billFirst: boolean;
  dineIn?: boolean; ops: Op[];
};

const c = (id: string, code: string, items: Line[], ops: Op[], extra: Partial<Case> = {}): Case =>
  ({ id, tenant: US, code, items, ops, billFirst: true, ...extra });

const cases: Case[] = [
  c('add-stays-capped', 'CAP', [['meal', 1], ['tea', 3]], [{ kind: 'add', items: [['meal', 1]] }]),
  c('cancel-to-minimum-then-below', 'CAP', [['meal', 1], ['tea', 1]], [
    { kind: 'cancelItem', index: 1 },
    { kind: 'add', items: [['tea', 1]] },
    { kind: 'cancelItem', index: 0 },
  ]),
  c('amount-inclusive-fr', 'FLAT50', [['meal', 1], ['tea', 2]], [
    { kind: 'add', items: [['odd', 1]] },
    { kind: 'cancelItem', index: 1 },
  ], { tenant: FR }),
  c('percent-rounding-jpy', 'ODD', [['odd', 1], ['tea', 1]], [{ kind: 'add', items: [['odd', 2]] }], { tenant: JP }),
  c('item-discount-not-eligible', 'TEN', [['meal', 1], ['tea', 2]], [
    { kind: 'itemDiscount', index: 0, type: 'percentage', value: 20 },
  ]),
  c('item-discount-drops-below-minimum', 'CAP', [['meal', 1], ['tea', 1]], [
    { kind: 'itemDiscount', index: 0, type: 'amount', value: 30 },
  ]),
  c('manual-replaces', 'TEN', [['meal', 1], ['tea', 1]], [{ kind: 'orderDiscount', type: 'percentage', value: 25 }]),
  c('manual-zero-removes', 'TEN', [['meal', 1]], [{ kind: 'orderDiscount', type: 'percentage', value: 0 }]),
  c('void-item-in-kitchen', 'TEN', [['meal', 1], ['tea', 2]], [
    { kind: 'cancelItem', index: 0, prepareStatus: 'preparing' },
  ]),
  c('cancel-every-item', 'TEN', [['meal', 1], ['tea', 1]], [
    { kind: 'cancelItem', index: 0 },
    { kind: 'cancelItem', index: 1 },
  ]),
  c('cancel-order', 'TEN', [['meal', 1], ['tea', 1]], [{ kind: 'cancelOrder' }]),
  c('bill-after-coupon', 'CAP', [['meal', 2]], [{ kind: 'bill' }], { billFirst: false }),
  c('split-checks', 'TEN', [['meal', 1], ['tea', 2]], [{ kind: 'split' }], { dineIn: true }),
];

// The test runs the same queries on this app's database.
const QUERIES: Record<string, string> = {
  order: `SELECT status, subtotal, tax_amount, discount_amount, discount_type, discount_value, discount_reason,
    coupon_code, total, round_off FROM orders WHERE id = ?`,
  bills: `SELECT subtotal, tax_amount, discount_amount, discount_type, discount_value, discount_reason,
    coupon_code, total, balance, round_off, payment_status FROM bills WHERE order_id = ? ORDER BY id`,
  items: `SELECT status, quantity, unit_price, subtotal, tax_amount, discount_amount, total
    FROM order_items WHERE order_id = ? ORDER BY id`,
  redemptions: `SELECT code, released_at IS NOT NULL AS released, release_reason
    FROM coupon_redemptions WHERE order_id = ? ORDER BY code`,
  audit: `SELECT action, actor_user_id, details_json FROM order_audit_log
    WHERE order_id = ? AND id > ? ORDER BY id`,
};

const SETTINGS = [
  'country', 'business_type', 'currency', 'currency_symbol', 'timezone', 'taxes_enabled', 'custom_charges',
  'discount_mode', 'discount_requires_approval', 'discount_max_percentage', 'discount_max_amount',
  'split_checks_enabled',
];

async function main() {
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const manager = setup.seedManagerUser(db);
  // PIN 1234, the hash scripts/copy-db.sh uses.
  db.prepare('UPDATE users SET pin_hash = ? WHERE id = ?').run(
    require(`${FLO}/node_modules/bcryptjs`).hashSync('1234', 10), manager.userId);
  setup.seedCategory(db, 'menu', 'Menu');
  setup.seedTable(db, 't9', 9);
  const app = setup.createApp({ '/api/orders': orderRoutes, '/api/bills': billRoutes, '/api/coupons': couponRoutes });
  app.use('/api/orders', orderCouponRoutes);
  const { baseUrl, server } = await setup.startServer(app);
  const set = db.prepare(
    "INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now')) ON CONFLICT(key) DO UPDATE SET value = excluded.value",
  );
  let key = 0;
  const call = async (id: string, method: string, url: string, body?: unknown, status = 200) => {
    const res = await setup.api(baseUrl, `/api${url}`, {
      method, body, headers: { ...owner.authHeader, 'Idempotency-Key': `golden-${(key += 1)}` },
    });
    if (res.status !== status) throw new Error(`${id}: ${method} ${url} ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };
  const all = (query: string, ...args: unknown[]) => db.prepare(query).all(...args);
  const lines = (items: Line[]) => items.map(([product_id, quantity]) => ({ product_id, quantity }));

  const out: unknown[] = [];
  try {
    for (const [k, v] of [
      ['business_type', 'restaurant'], ['currency_symbol', ''], ['timezone', 'UTC'], ['custom_charges', '[]'],
      ['discount_mode', 'both'], ['discount_requires_approval', 'false'], ['discount_max_percentage', '0'],
      ['discount_max_amount', '0'], ['split_checks_enabled', 'true'], ['taxes_enabled', 'true'],
    ]) set.run(k, v);
    for (const coupon of COUPONS) await call('setup', 'POST', '/coupons', { name: coupon.code, shared: true, ...coupon }, 201);

    for (const test of cases) {
      set.run('country', test.tenant.country);
      set.run('currency', test.tenant.currency);
      setup.installAndActivateTestTaxPack(db, loadPack(test.tenant.pack));
      for (const p of PRODUCTS) {
        db.prepare('DELETE FROM products WHERE id = ?').run(p.id);
        setup.seedProduct(db, p.id, 'menu', p.name, p.price, { tax_category_id: 'standard', tax_behavior: 'country_default' });
      }
      const orderType = test.dineIn ? 'dine_in' : 'takeaway';
      const created = await call(test.id, 'POST', '/orders',
        { type: orderType, table_id: test.dineIn ? 't9' : undefined, items: lines(test.items) }, 201);
      const orderID = created.order.id;
      if (test.billFirst) await call(test.id, 'POST', '/bills/generate', { order_id: orderID }, 201);
      await call(test.id, 'POST', `/orders/${orderID}/coupon`, { code: test.code });

      const itemIDs = () => all('SELECT id FROM order_items WHERE order_id = ? ORDER BY id', orderID).map((r: any) => r.id);
      const before = {
        settings: all(`SELECT * FROM settings WHERE key IN (${SETTINGS.map(() => '?').join()})`, ...SETTINGS),
        users: all('SELECT * FROM users'),
        categories: all("SELECT * FROM categories WHERE id = 'menu'"),
        products: all(`SELECT * FROM products WHERE id IN (${PRODUCTS.map(() => '?').join()})`, ...PRODUCTS.map((p) => p.id)),
        tables: all("SELECT * FROM tables WHERE id = 't9'"),
        country_pack_versions: all('SELECT v.* FROM country_pack_versions v JOIN country_packs p ON p.active_version_id = v.id WHERE p.country = ?', test.tenant.country),
        country_packs: all('SELECT * FROM country_packs WHERE country = ?', test.tenant.country),
        coupons: all('SELECT * FROM coupons'),
        coupon_codes: all('SELECT * FROM coupon_codes'),
        orders: all('SELECT * FROM orders WHERE id = ?', orderID),
        order_items: all('SELECT * FROM order_items WHERE order_id = ? ORDER BY id', orderID),
        bills: all('SELECT * FROM bills WHERE order_id = ? ORDER BY id', orderID),
        coupon_redemptions: all('SELECT * FROM coupon_redemptions WHERE order_id = ?', orderID),
        order_audit_log: all('SELECT * FROM order_audit_log WHERE order_id = ? ORDER BY id', orderID),
      };
      const auditMark = Math.max(0, ...before.order_audit_log.map((r: any) => r.id));

      for (const op of test.ops) {
        if (op.kind === 'add') {
          await call(test.id, 'POST', `/orders/${orderID}/items`, { items: lines(op.items) });
        } else if (op.kind === 'cancelItem') {
          const itemID = itemIDs()[op.index];
          const body: any = { reason: 'golden' };
          if (op.prepareStatus) {
            db.prepare('UPDATE order_items SET status = ? WHERE id = ?').run(op.prepareStatus, itemID);
            body.override_pin = '1234';
            body.approver_id = manager.userId;
          }
          await call(test.id, 'PATCH', `/orders/${orderID}/items/${itemID}/cancel`, body);
        } else if (op.kind === 'itemDiscount') {
          await call(test.id, 'PATCH', `/orders/${orderID}/items/${itemIDs()[op.index]}/discount`,
            { discount_type: op.type, discount_value: op.value });
        } else if (op.kind === 'orderDiscount') {
          await call(test.id, 'PATCH', `/orders/${orderID}/discount`,
            { discount_type: op.type, discount_value: op.value, replace_coupon: true });
        } else if (op.kind === 'cancelOrder') {
          await call(test.id, 'PATCH', `/orders/${orderID}/status`, { status: 'cancelled', reason: 'golden' });
        } else if (op.kind === 'bill') {
          await call(test.id, 'POST', '/bills/generate', { order_id: orderID }, 201);
        } else {
          const bill: any = db.prepare('SELECT id FROM bills WHERE order_id = ?').get(orderID);
          await call(test.id, 'POST', `/bills/${bill.id}/split-check`, {
            checks: all('SELECT id, quantity FROM order_items WHERE order_id = ? ORDER BY id', orderID)
              .map((i: any) => ({ items: [{ order_item_id: i.id, quantity: i.quantity }] })),
          }, 201);
        }
      }

      const after: Record<string, unknown[]> = {};
      for (const [name, query] of Object.entries(QUERIES)) {
        after[name] = all(query, ...(name === 'audit' ? [orderID, auditMark] : [orderID]));
      }
      out.push({ id: test.id, orderType, orderID, auditMark, ops: test.ops, managerID: manager.userId,
        ownerID: owner.userId, before, after });
    }
  } finally {
    server.close();
  }
  fs.writeFileSync(path.join(APP, 'testdata/golden-coupons.json'),
    '{"source":"FloCafe 6e71bbc3 via app/scripts/golden-coupons-from-flocafe.ts","queries":' +
    JSON.stringify(QUERIES) + ',"cases":[\n' + out.map((o) => JSON.stringify(o)).join(',\n') + '\n]}\n');
  console.log(`wrote ${out.length} coupon goldens`);
}

main()
  .then(() => process.exit(0))
  .catch((err) => {
    console.error(err);
    process.exit(1);
  });
