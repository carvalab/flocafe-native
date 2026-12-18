// Reads the merged order actions, refunds and open cash session through
// FloCafe's own API routes on the same migrated DB copy and compares them with
// the rows the MVP packages wrote.
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/flocafe-pos-actions-reader.ts <dir>
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-pos-actions-reader.ts <dir>');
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

function sameJSON(a: unknown, b: unknown): boolean {
  const norm = (v: any): any => {
    if (Array.isArray(v)) return v.map(norm);
    if (v && typeof v === 'object') {
      return Object.fromEntries(Object.keys(v).sort().map((k) => [k, norm(v[k])]));
    }
    return v;
  };
  return JSON.stringify(norm(a)) === JSON.stringify(norm(b));
}

async function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const { orderRoutes } = require(path.join(FLO, 'main/routes/orders'));
  const { refundRoutes } = require(path.join(FLO, 'main/routes/refunds'));
  const { cashSessionRoutes } = require(path.join(FLO, 'main/routes/cash-sessions'));
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({
    '/api/orders': orderRoutes,
    '/api/refunds': refundRoutes,
    '/api/cash-sessions': cashSessionRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);
  const get = async (url: string) => {
    const res = await setup.api(baseUrl, url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };
  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (!sameJSON(actual, expected)) {
      failures.push(`${label}: FloCafe read ${JSON.stringify(actual)}, MVP saved ${JSON.stringify(expected)}`);
    } else {
      console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
    }
  };
  const num = (n: any) => Number(n || 0);

  try {
    for (const key of ['1', '2', '3', '4', '5']) {
      const order = mvp['order' + key];
      const bill = mvp['bill' + key];
      const data = await get(`/api/orders/${order.id}`);
      const fo = data.order || data;
      check(`order${key} subtotal`, num(fo.subtotal), order.subtotal);
      check(`order${key} tax`, num(fo.tax_amount), order.taxAmount);
      check(`order${key} discount`, num(fo.discount_amount), order.discountAmount);
      check(`order${key} discount_type`, fo.discount_type || '', order.discountType);
      check(`order${key} discount_value`, num(fo.discount_value), order.discountValue);
      check(`order${key} total`, num(fo.total), order.total);
      check(`order${key} status`, fo.status, order.status);
      const floItems = (fo.items || []).map((it: any) => ({ id: it.id, status: it.status, total: num(it.total) }));
      check(`order${key} items`, floItems, order.items);
      const fb = fo.bill || bill;
      check(`order${key} bill total`, num(fb.total), bill.total);
      check(`order${key} bill balance`, num(fb.balance), bill.balance);
      check(`order${key} bill discount`, num(fb.discount_amount), bill.discountAmount);
      check(`order${key} bill status`, fb.payment_status, bill.paymentStatus);
    }
    for (const key of ['1', '2', '3']) {
      const mine = mvp['refund' + key];
      const list: any[] = (await get(`/api/refunds?bill_id=${mine.billId}`)).refunds || [];
      const row = list.find((r: any) => Number(r.id) === Number(mine.id));
      check(`refund${key} listed`, Boolean(row), true);
      if (row) {
        const flo = {
          id: Number(row.id), billId: Number(row.bill_id),
          orderItemId: row.order_item_id === null || row.order_item_id === undefined ? null : Number(row.order_item_id),
          amountCents: Number(row.amount_cents), method: row.method, reason: row.reason || '',
          approvedBy: row.approved_by, createdBy: row.created_by, createdAt: row.created_at,
          cashSessionId: row.cash_session_id === null || row.cash_session_id === undefined ? null : Number(row.cash_session_id),
        };
        check(`refund${key} row`, flo, mine);
      }
    }
    const current = await get('/api/cash-sessions/current');
    check('open session id', Number(current?.id), mvp.session.id);
    check('open session float', Number(current?.opening_float_cents), mvp.session.openingFloatCents);
    check('open session expected cash', Number(current?.expected_cash_cents), mvp.session.expectedCashCents);
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe pos actions round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe pos actions round-trip passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
