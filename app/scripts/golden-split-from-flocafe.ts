// Run from the FloCafe checkout (FLOCAFE_DIR): APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-split-from-flocafe.ts
// Computes expected split-check and split-payment rows with FloCafe's own routes (c71c7e10).
// Uses a fresh temp FloCafe database; never touches FloCafe's flo.db.
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import Module from 'node:module';
import { createRequire } from 'node:module';

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
if (!fs.existsSync(path.join(APP, 'testdata/packs'))) throw new Error(`APP_DIR wrong: ${APP}`);

// FloCafe main code expects the Electron app object for the userData path.
const testDir = fs.mkdtempSync(path.join(os.tmpdir(), 'flo-golden-split-'));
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
const { settingsRoutes } = require(`${FLO}/main/routes/settings.ts`);
const { allocateEqualShares } = require(`${FLO}/frontend/src/lib/money.ts`);

const loadPack = (name: string) =>
  JSON.parse(fs.readFileSync(path.join(APP, 'testdata/packs', `${name}.json`), 'utf8'));

async function main() {
  const db = setup.initTestDb();
  const { authHeader } = setup.seedOwnerUser(db);
  setup.seedCategory(db, 'cat-split', 'Menu');
  const app = setup.createApp({
    '/api/orders': orderRoutes,
    '/api/bills': billRoutes,
    '/api/settings': settingsRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);

  const setSetting = (key: string, value: string) => {
    db.prepare(
      "INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now')) ON CONFLICT(key) DO UPDATE SET value = excluded.value",
    ).run(key, value);
  };

  const svc10 = {
    id: 'service_charge', name: 'Service charge', type: 'percentage', value: 10,
    calculation_basis: 'gross', order_types: ['dine_in', 'takeaway'],
    is_optional: false, is_default_active: true, is_active: true,
  };

  const cases: any[] = [];

  async function makeBill(c: any) {
    setSetting('country', c.tenant.country);
    setSetting('business_type', 'restaurant');
    setSetting('currency', c.tenant.currency);
    setSetting('currency_symbol', c.tenant.symbol || '');
    setSetting('taxes_enabled', c.tenant.taxesEnabled ? 'true' : 'false');
    setSetting('split_checks_enabled', 'true');
    setSetting('custom_charges', JSON.stringify(c.chargeDefinitions || []));
    if (c.pack) setup.installAndActivateTestTaxPack(db, loadPack(c.pack));
    for (const item of c.items) {
      setup.seedProduct(db, item.productId, 'cat-split', item.name, item.unitPrice, {
        tax_category_id: item.taxCategoryId || null,
        tax_behavior: item.taxBehavior || 'country_default',
      });
    }
    const orderRes = await setup.api(baseUrls(), '/api/orders', {
      method: 'POST',
      body: { type: c.orderType, items: c.items.map((it: any) => ({ product_id: it.productId, quantity: it.quantity })) },
      headers: authHeader,
    });
    if (orderRes.status !== 201) throw new Error(`${c.id}: order ${orderRes.status} ${JSON.stringify(orderRes.data)}`);
    const order = orderRes.data.order;
    if (c.orderDiscount) {
      const disc = await setup.api(baseUrls(), `/api/orders/${order.id}/discount`, {
        method: 'PATCH',
        body: { discount_type: c.orderDiscount.type, discount_value: c.orderDiscount.value, discount_reason: 'golden' },
        headers: authHeader,
      });
      if (disc.status !== 200) throw new Error(`${c.id}: discount ${disc.status} ${JSON.stringify(disc.data)}`);
    }
    const billRes = await setup.api(baseUrls(), '/api/bills/generate', {
      method: 'POST', body: { order_id: order.id }, headers: authHeader,
    });
    if (billRes.status !== 201) throw new Error(`${c.id}: bill ${billRes.status} ${JSON.stringify(billRes.data)}`);
    const orderItems = order.items.map((it: any, index: number) => ({
      index, productId: it.product_id, name: it.product_name, quantity: it.quantity,
      unitPrice: it.unit_price, subtotal: it.subtotal, taxAmount: it.tax_amount, total: it.total,
    }));
    return { order, bill: billRes.data.bill, orderItems };
  }
  const baseUrls = () => baseUrl;

  function billSummary(b: any) {
    return {
      subtotal: b.subtotal, taxAmount: b.tax_amount, discountAmount: b.discount_amount,
      deliveryCharge: b.delivery_charge, packagingCharge: b.packaging_charge,
      serviceCharge: b.service_charge, roundOff: b.round_off, total: b.total,
      balance: b.balance, paidAmount: b.paid_amount, paymentStatus: b.payment_status,
      chargesBreakdown: parseJson(b.charges_breakdown), taxBreakdown: parseJson(b.tax_breakdown),
    };
  }
  const outTenant = (t: any) => ({
    country: t.country, business_type: 'restaurant', state_code: '',
    currency: t.currency, taxes_enabled: t.taxesEnabled,
  });
  const parseJson = (raw: any) => {
    if (raw === null || raw === undefined || raw === '') return null;
    if (typeof raw !== 'string') return raw;
    try { return JSON.parse(raw); } catch { return raw; }
  };

  async function payCase(c: any) {
    const { bill } = await makeBill(c);
    const minorFactor = c.tenant.currency === 'JPY' ? 1 : 100;
    const count = c.parts === 'equal' ? c.count : 0;
    const amounts: number[] = c.parts === 'equal'
      ? allocateEqualShares(Math.round(bill.total * minorFactor), count).map((m: number) => m / minorFactor)
      : c.parts;
    const steps = [];
    for (const amount of amounts) {
      const existing = db.prepare('SELECT payment_details FROM bills WHERE id = ?').get(bill.id) as any;
      const payRes = await setup.api(baseUrls(), `/api/bills/${bill.id}/payments`, {
        method: 'POST', body: { payments: [{ method: 'cash', amount }] }, headers: authHeader,
      });
      if (payRes.status !== 200) throw new Error(`${c.id}: payment ${payRes.status} ${JSON.stringify(payRes.data)}`);
      const row = db.prepare('SELECT * FROM bills WHERE id = ?').get(bill.id) as any;
      const details = parseJson(row.payment_details) || [];
      const added = details[details.length - 1];
      steps.push({
        amount,
        paidAmount: row.paid_amount, balance: row.balance, paymentStatus: row.payment_status,
        payment: {
          method: added.method, amount: added.amount, requestedAmount: added.requested_amount,
          amountOmitted: added.amount_omitted, tenderedAmount: added.tendered_amount,
          changeAmount: added.change_amount,
        },
      });
      void existing;
    }
    const finalRow = db.prepare('SELECT * FROM bills WHERE id = ?').get(bill.id) as any;
    cases.push({
      id: c.id, kind: 'payments', pack: c.pack || null, tenant: outTenant(c.tenant), orderType: c.orderType,
      items: c.items, orderDiscount: c.orderDiscount || null,
      chargeDefinitions: c.chargeDefinitions || [], chargeTaxCategories: c.chargeTaxCategories || {},
      parts: { mode: c.parts === 'equal' ? 'equal' : 'amounts', count: c.count || null, amounts },
      sourceBill: billSummary(bill),
      expected: {
        bill: {
          paidAmount: finalRow.paid_amount, balance: finalRow.balance, paymentStatus: finalRow.payment_status,
        },
        paymentDetails: (parseJson(finalRow.payment_details) || []).map((p: any) => ({
          method: p.method, amount: p.amount, requestedAmount: p.requested_amount,
          amountOmitted: p.amount_omitted, tenderedAmount: p.tendered_amount, changeAmount: p.change_amount,
        })),
        steps,
      },
    });
  }

  function partRows(order: any, rows: any[]) {
    return rows.map((row: any) => {
      const allocs = db
        .prepare('SELECT order_item_id, quantity FROM bill_items WHERE bill_id = ? ORDER BY order_item_id')
        .all(row.id) as any[];
      return {
        label: row.split_label,
        ...billSummary(row),
        taxSnapshot: row.tax_snapshot ?? null,
        items: allocs.map((a: any) => ({
          itemIndex: order.items.findIndex((oi: any) => Number(oi.id) === Number(a.order_item_id)),
          quantity: a.quantity,
        })),
      };
    });
  }

  async function checkCase(c: any) {
    const { order, bill, orderItems } = await makeBill(c);
    const checks = c.checks.map((ch: any) => ({
      label: ch.label,
      items: ch.items.map((it: any) => ({
        order_item_id: order.items[it.itemIndex].id, quantity: it.quantity,
      })),
    }));
    const res = await setup.api(baseUrls(), `/api/bills/${bill.id}/split-check`, {
      method: 'POST', body: { checks }, headers: authHeader,
    });
    if (res.status !== 201) throw new Error(`${c.id}: split ${res.status} ${JSON.stringify(res.data)}`);
    const groupId = res.data.bills[0].split_group_id;
    const rows = db.prepare('SELECT * FROM bills WHERE split_group_id = ? ORDER BY id').all(groupId) as any[];
    const expectedParts = partRows(order, rows);
    let resplit: any = null;
    if (c.resplit) {
      const sourceRow = rows[c.resplit.partIndex];
      const sourceAllocs = db
        .prepare('SELECT order_item_id, quantity FROM bill_items WHERE bill_id = ? ORDER BY order_item_id')
        .all(sourceRow.id) as any[];
      const sourceBill = partRows(order, [sourceRow])[0];
      const checks2 = c.resplit.checks.map((ch: any) => ({
        label: ch.label,
        items: ch.items.map((it: any) => ({
          order_item_id: order.items[it.itemIndex].id, quantity: it.quantity,
        })),
      }));
      const res2 = await setup.api(baseUrls(), `/api/bills/${sourceRow.id}/split-check`, {
        method: 'POST', body: { checks: checks2 }, headers: authHeader,
      });
      if (res2.status !== 201) throw new Error(`${c.id}: re-split ${res2.status} ${JSON.stringify(res2.data)}`);
      const groupId2 = res2.data.bills[0].split_group_id;
      if (groupId2 !== groupId) throw new Error(`${c.id}: re-split changed group ${groupId} -> ${groupId2}`);
      const afterRows = db.prepare('SELECT * FROM bills WHERE split_group_id = ? ORDER BY id').all(groupId2) as any[];
      resplit = {
        partIndex: c.resplit.partIndex,
        sourceBill,
        sourceAllocations: sourceAllocs.map((a: any) => ({
          itemIndex: order.items.findIndex((oi: any) => Number(oi.id) === Number(a.order_item_id)),
          quantity: a.quantity,
        })),
        checks: c.resplit.checks.map((ch: any) => ({ label: ch.label, items: ch.items })),
        expected: {
          parts: partRows(order, res2.data.bills.map((b: any) => db.prepare('SELECT * FROM bills WHERE id = ?').get(b.id))),
          group: partRows(order, afterRows),
        },
      };
    }
    cases.push({
      id: c.id, kind: c.resplit ? 'resplit' : 'checks', pack: c.pack || null, tenant: outTenant(c.tenant), orderType: c.orderType,
      items: c.items, orderDiscount: c.orderDiscount || null,
      chargeDefinitions: c.chargeDefinitions || [], chargeTaxCategories: c.chargeTaxCategories || {},
      checks: c.checks.map((ch: any) => ({ label: ch.label, items: ch.items })),
      sourceBill: billSummary(bill),
      sourceItems: orderItems,
      expected: { parts: expectedParts, ...(resplit ? { resplit } : {}) },
    });
  }

  try {
    const usd = { country: 'US', currency: 'USD', symbol: '$', taxesEnabled: false };
    const usdTax = { country: 'US', currency: 'USD', symbol: '$', taxesEnabled: true };
    const jpy = { country: 'JP', currency: 'JPY', symbol: '¥', taxesEnabled: false };
    const jpyTax = { country: 'JP', currency: 'JPY', symbol: '¥', taxesEnabled: true };

    await payCase({
      id: 'equal-2-odd-cents', tenant: usd, orderType: 'dine_in',
      items: [{ productId: 'p-1001', name: 'Tea', unitPrice: 10.01, quantity: 1 }],
      parts: 'equal', count: 2,
    });
    await payCase({
      id: 'equal-3-odd-cents', tenant: usd, orderType: 'dine_in',
      items: [{ productId: 'p-1000', name: 'Coffee', unitPrice: 10.0, quantity: 1 }],
      parts: 'equal', count: 3,
    });
    await payCase({
      id: 'equal-7-odd-cents', tenant: usd, orderType: 'dine_in',
      items: [{ productId: 'p-1000b', name: 'Coffee', unitPrice: 10.0, quantity: 1 }],
      parts: 'equal', count: 7,
    });
    await payCase({
      id: 'equal-jpy-3', tenant: jpy, orderType: 'dine_in',
      items: [{ productId: 'p-1000j', name: 'Ramen', unitPrice: 1000, quantity: 1 }],
      parts: 'equal', count: 3,
    });
    await payCase({
      id: 'by-amount', tenant: usd, orderType: 'dine_in',
      items: [{ productId: 'p-1000c', name: 'Coffee', unitPrice: 10.0, quantity: 1 }],
      parts: [3.25, 6.75],
    });
    await checkCase({
      id: 'split-by-item', tenant: usd, orderType: 'dine_in',
      items: [
        { productId: 'p-1250', name: 'Pasta', unitPrice: 12.5, quantity: 1 },
        { productId: 'p-725', name: 'Soup', unitPrice: 7.25, quantity: 1 },
      ],
      checks: [
        { label: 'Guest 1', items: [{ itemIndex: 0, quantity: 1 }] },
        { label: 'Guest 2', items: [{ itemIndex: 1, quantity: 1 }] },
      ],
    });
    await checkCase({
      id: 'split-with-tax', pack: 'community-united-states', tenant: usdTax, orderType: 'dine_in',
      items: [
        { productId: 'p-tax1', name: 'Dish A', unitPrice: 10.0, quantity: 1, taxCategoryId: 'standard', taxBehavior: 'exclusive' },
        { productId: 'p-tax2', name: 'Dish B', unitPrice: 20.0, quantity: 1, taxCategoryId: 'standard', taxBehavior: 'exclusive' },
      ],
      checks: [
        { label: 'Guest 1', items: [{ itemIndex: 0, quantity: 1 }] },
        { label: 'Guest 2', items: [{ itemIndex: 1, quantity: 1 }] },
      ],
    });
    await checkCase({
      id: 'split-with-discount', tenant: usd, orderType: 'dine_in',
      items: [
        { productId: 'p-disc1', name: 'Dish A', unitPrice: 12.0, quantity: 1 },
        { productId: 'p-disc2', name: 'Dish B', unitPrice: 8.0, quantity: 1 },
      ],
      orderDiscount: { type: 'percentage', value: 10 },
      checks: [
        { label: 'Guest 1', items: [{ itemIndex: 0, quantity: 1 }] },
        { label: 'Guest 2', items: [{ itemIndex: 1, quantity: 1 }] },
      ],
    });
    await checkCase({
      id: 'split-with-service-charge', tenant: usd, orderType: 'dine_in',
      items: [
        { productId: 'p-svc1', name: 'Dish A', unitPrice: 12.0, quantity: 1 },
        { productId: 'p-svc2', name: 'Dish B', unitPrice: 8.0, quantity: 1 },
      ],
      chargeDefinitions: [svc10],
      checks: [
        { label: 'Guest 1', items: [{ itemIndex: 0, quantity: 1 }] },
        { label: 'Guest 2', items: [{ itemIndex: 1, quantity: 1 }] },
      ],
    });
    await checkCase({
      id: 'split-jpy-zero-decimal', pack: 'community-japan', tenant: jpyTax, orderType: 'dine_in',
      items: [
        { productId: 'p-jpy333', name: 'Sushi', unitPrice: 333, quantity: 3, taxCategoryId: 'standard', taxBehavior: 'exclusive' },
      ],
      checks: [
        { label: 'Guest 1', items: [{ itemIndex: 0, quantity: 1 }] },
        { label: 'Guest 2', items: [{ itemIndex: 0, quantity: 1 }] },
        { label: 'Guest 3', items: [{ itemIndex: 0, quantity: 1 }] },
      ],
    });
    await checkCase({
      id: 'resplit-no-tax', tenant: usd, orderType: 'dine_in',
      items: [
        { productId: 'p-rs1', name: 'Pasta', unitPrice: 12.5, quantity: 2 },
        { productId: 'p-rs2', name: 'Cola', unitPrice: 5.0, quantity: 1 },
      ],
      checks: [
        { label: 'Guest 1', items: [{ itemIndex: 0, quantity: 2 }] },
        { label: 'Guest 2', items: [{ itemIndex: 1, quantity: 1 }] },
      ],
      resplit: {
        partIndex: 0,
        checks: [
          { label: 'Guest 1a', items: [{ itemIndex: 0, quantity: 1 }] },
          { label: 'Guest 1b', items: [{ itemIndex: 0, quantity: 1 }] },
        ],
      },
    });
    await checkCase({
      id: 'resplit-shared-item', tenant: usd, orderType: 'dine_in',
      items: [
        { productId: 'p-rs3', name: 'Dish A', unitPrice: 10.0, quantity: 3 },
      ],
      checks: [
        { label: 'Guest 1', items: [{ itemIndex: 0, quantity: 1 }] },
        { label: 'Guest 2', items: [{ itemIndex: 0, quantity: 2 }] },
      ],
      resplit: {
        partIndex: 1,
        checks: [
          { label: 'Guest 2a', items: [{ itemIndex: 0, quantity: 1 }] },
          { label: 'Guest 2b', items: [{ itemIndex: 0, quantity: 1 }] },
        ],
      },
    });
    await checkCase({
      id: 'resplit-tax-and-service', pack: 'community-united-states', tenant: usdTax, orderType: 'dine_in',
      items: [
        { productId: 'p-rs4', name: 'Dish A', unitPrice: 10.0, quantity: 2, taxCategoryId: 'standard', taxBehavior: 'exclusive' },
        { productId: 'p-rs5', name: 'Dish B', unitPrice: 20.0, quantity: 1, taxCategoryId: 'standard', taxBehavior: 'exclusive' },
      ],
      chargeDefinitions: [svc10],
      checks: [
        { label: 'Guest 1', items: [{ itemIndex: 0, quantity: 2 }] },
        { label: 'Guest 2', items: [{ itemIndex: 1, quantity: 1 }] },
      ],
      resplit: {
        partIndex: 0,
        checks: [
          { label: 'Guest 1a', items: [{ itemIndex: 0, quantity: 1 }] },
          { label: 'Guest 1b', items: [{ itemIndex: 0, quantity: 1 }] },
        ],
      },
    });
  } finally {
    server.close();
  }

  const out = {
    source: 'FloCafe c71c7e10 via app/scripts/golden-split-from-flocafe.ts',
    cases,
  };
  fs.writeFileSync(path.join(APP, 'testdata/golden-split.json'), JSON.stringify(out, null, 2) + '\n');
  console.log(`wrote ${cases.length} split cases`);
  for (const c of cases) {
    if (c.kind === 'payments') {
      console.log(c.id, 'parts', c.expected.steps.map((s: any) => s.amount).join(','), 'final', c.expected.bill.paymentStatus);
    } else {
      console.log(c.id, 'parts', c.expected.parts.map((p: any) => `${p.label}:${p.total}`).join(','));
    }
  }
  process.exit(0);
}

main().catch((e) => { console.error(e); process.exit(1); });
