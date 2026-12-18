// Reads the order the LAN e2e proof paid through FloCafe's own order detail
// route (GET /api/orders/:id, main/routes/orders.ts:1952) on the final DB copy
// and compares the order, its items, the add-on and the bill with the MVP Go
// result in mvp.json.
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/flocafe-lan-e2e-reader.ts <dir>
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-lan-e2e-reader.ts <dir>');
const mvp = JSON.parse(fs.readFileSync(path.join(scratch, 'mvp.json'), 'utf8'));
const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => scratch, getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

const num = (n: any) => Number(n || 0);

function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const { orderRoutes } = require(path.join(FLO, 'main/routes/orders'));
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({ '/api/orders': orderRoutes });
  return setup.startServer(app).then(async ({ baseUrl, server }: any) => {
    const failures: string[] = [];
    const check = (label: string, actual: unknown, expected: unknown) => {
      if (JSON.stringify(actual) !== JSON.stringify(expected)) {
        failures.push(`${label}: FloCafe read ${JSON.stringify(actual)}, MVP got ${JSON.stringify(expected)}`);
      } else {
        console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
      }
    };
    try {
      const id = mvp.detail.id;
      const res = await setup.api(baseUrl, `/api/orders/${id}`, { headers: owner.authHeader });
      if (res.status !== 200) throw new Error(`GET /api/orders/${id} -> ${res.status} ${JSON.stringify(res.data)}`);
      const fo = res.data.order;
      const d = mvp.detail;
      check('order.number', fo.order_number, d.orderNumber);
      check('order.type', fo.type, d.type);
      check('order.status', fo.status, d.status);
      check('order.subtotal', num(fo.subtotal), num(d.subtotal));
      check('order.tax', num(fo.tax_amount), num(d.taxAmount));
      check('order.discount', num(fo.discount_amount), num(d.discountAmount));
      check('order.total', num(fo.total), num(d.total));
      const floItems = (fo.items || [])
        .map((it: any) => ({
          id: Number(it.id),
          productID: it.product_id,
          productName: it.product_name,
          quantity: num(it.quantity),
          unitPrice: num(it.unit_price),
          subtotal: num(it.subtotal),
          total: num(it.total),
          status: it.status,
        }))
        .sort((a: any, b: any) => a.id - b.id);
      const mvpItems = (d.items || [])
        .map((it: any) => ({
          id: Number(it.id),
          productID: it.productID,
          productName: it.productName,
          quantity: num(it.quantity),
          unitPrice: num(it.unitPrice),
          subtotal: num(it.subtotal),
          total: num(it.total),
          status: it.status,
        }))
        .sort((a: any, b: any) => a.id - b.id);
      check('items', floItems, mvpItems);
      // The add-on snapshot: FloCafe attachEffectiveAddons (main/db.ts:12863).
      const floAddons: any[] = [];
      for (const it of fo.items || []) {
        for (const a of it.addons || []) {
          floAddons.push({
            itemID: Number(it.id),
            addonID: a.id || '',
            name: a.name,
            price: num(a.price),
            quantity: num(a.quantity),
          });
        }
      }
      const mvpAddons = (mvp.addons || []).map((a: any) => ({
        itemID: Number(a.itemID),
        addonID: a.addonID || '',
        name: a.name,
        price: num(a.price),
        quantity: num(a.quantity),
      }));
      check('addons', floAddons, mvpAddons);
      if (floAddons.length === 0) failures.push('addons: FloCafe read no add-on rows');
      const fb = fo.bill || {};
      const b = mvp.bill;
      check('bill.number', fb.bill_number, b.BillNumber);
      check('bill.subtotal', num(fb.subtotal), num(b.Subtotal));
      check('bill.tax', num(fb.tax_amount), num(b.TaxAmount));
      check('bill.total', num(fb.total), num(b.Total));
      check('bill.paidAmount', num(fb.paid_amount), num(b.PaidAmount));
      check('bill.balance', num(fb.balance), num(b.Balance));
      check('bill.status', fb.payment_status, b.PaymentStatus);
      check('bill.paidAtSet', Boolean(fb.paid_at), Boolean(b.PaidAt));
      if (fb.payment_status !== 'paid' || num(fb.balance) !== 0 || num(fb.paid_amount) !== num(fb.total)) {
        failures.push(
          `bill: FloCafe read status=${fb.payment_status} paid=${fb.paid_amount} balance=${fb.balance} total=${fb.total}`,
        );
      }
    } finally {
      server.close();
    }
    if (failures.length > 0) {
      console.error('FloCafe LAN e2e reader FAILED:');
      for (const f of failures) console.error('  - ' + f);
      process.exit(1);
    }
    console.log('FloCafe LAN e2e reader passed');
  });
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
