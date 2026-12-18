// Reads orders list, order detail and report numbers through FloCafe's own API
// routes on a migrated DB copy, and compares them with the MVP Go results.
// Run from the FloCafe checkout (FLOCAFE_DIR):
//   npx tsx <repo>/app/scripts/flocafe-orders-dashboard-reader.ts <dir> <start> <end> [...]
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
const rangeArgs = process.argv.slice(3);
if (!scratch || rangeArgs.length < 2 || rangeArgs.length % 2 !== 0) {
  throw new Error('usage: flocafe-orders-dashboard-reader.ts <dir> <start> <end> [...]');
}
const mvpRanges = JSON.parse(fs.readFileSync(path.join(scratch, 'mvp.json'), 'utf8'));

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => scratch, getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

const TOLERANCE = 0.0001;

async function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const { orderRoutes } = require(path.join(FLO, 'main/routes/orders'));
  const { reportRoutes } = require(path.join(FLO, 'main/routes/reports'));

  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({ '/api/orders': orderRoutes, '/api/reports': reportRoutes });
  const { baseUrl, server } = await setup.startServer(app);
  const getJSON = async (url: string) => {
    const res = await setup.api(baseUrl, url, { headers: owner.authHeader });
    if (res.status !== 200) {
      throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    }
    return res.data;
  };
  const getText = async (url: string) => {
    const res = await fetch(baseUrl + url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${await res.text()}`);
    return res.text();
  };

  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (typeof actual === 'number' && typeof expected === 'number') {
      if (Math.abs(actual - expected) <= TOLERANCE) {
        console.log(`  ok ${label}: ${actual}`);
        return;
      }
    } else if (JSON.stringify(actual) === JSON.stringify(expected)) {
      console.log(`  ok ${label}: ${JSON.stringify(actual).slice(0, 80)}`);
      return;
    }
    failures.push(
      `${label}: FloCafe read ${JSON.stringify(actual)}, MVP got ${JSON.stringify(expected)}`,
    );
  };
  const parseSummaryCSV = (text: string) => {
    const out: Record<string, string> = {};
    for (const line of text.trim().split('\n').slice(1)) {
      const idx = line.indexOf(',');
      if (idx < 0) continue;
      out[line.slice(0, idx)] = line.slice(idx + 1).replace(/^"|"$/g, '');
    }
    return out;
  };

  try {
    for (let i = 0; i < rangeArgs.length; i += 2) {
      const start = rangeArgs[i];
      const end = rangeArgs[i + 1];
      const mvp = mvpRanges[i / 2];
      if (!mvp || mvp.startDate !== start || mvp.endDate !== end) {
        throw new Error(`MVP output missing range ${start}..${end}`);
      }
      console.log(`== ${start}..${end} ==`);
      const q = `start_date=${start}&end_date=${end}`;

      // Daily sales summary: order/paid bill counts, gross, refunds, net, discounts.
      const summaryText = await getText(
        `/api/reports/daily-sales/export?from=${start}&to=${end}&format=csv&part=summary`,
      );
      const summary = parseSummaryCSV(summaryText);
      const num = (k: string) => Number(summary[k] || 0);
      check('stats.paidOrders', num('order_count'), mvp.stats.paidOrders);
      check('stats.billCount', num('paid_bill_count'), mvp.stats.billCount);
      check('stats.gross', num('gross_collected'), mvp.stats.gross);
      check('stats.refunded', num('refunds_issued'), mvp.stats.refunded);
      check('stats.net', num('net_collected'), mvp.stats.net);
      check('stats.discounts', num('discount_total'), mvp.stats.discounts);

      // Sales route: orders created and their totals.
      const sales = await getJSON(`/api/reports/sales?${q}`);
      const daily = sales.sales.dailySales || [];
      const ordersCount = daily.reduce((sum: number, d: any) => sum + Number(d.orders || 0), 0);
      const ordersTotal = daily.reduce((sum: number, d: any) => sum + Number(d.sales || 0), 0);
      check('stats.ordersCount', ordersCount, mvp.stats.ordersCount);
      check('stats.ordersTotal', ordersTotal, mvp.stats.ordersTotal);

      // Tax components: bill tax for bills created in range, non-cancelled orders.
      const tax = await getJSON(`/api/reports/tax-components?${q}`);
      check('stats.tax', Number(tax.taxComponents.taxAmount || 0), mvp.stats.tax);

      // Payments by method from financial-summary (paidOnly, refunds on bill date).
      const fin = await getJSON(`/api/reports/financial-summary?${q}`);
      const finMethods = (fin.financialSummary.paymentMethods || [])
        .map((p: any) => ({ method: String(p.method), total: Number(p.total || 0) }))
        .filter((p: any) => Math.abs(p.total) > TOLERANCE);
      const mvpMethods = (mvp.stats.payments || [])
        .map((p: any) => ({ method: String(p.method), total: Number(p.total || 0) }))
        .filter((p: any) => Math.abs(p.total) > TOLERANCE);
      check('stats.payments', finMethods, mvpMethods);

      // Top 5 products by quantity.
      const top = await getJSON(`/api/reports/topProducts?${q}&limit=5`);
      const finTop = (top.topProducts || []).map((p: any) => ({
        productID: String(p.product_id),
        quantity: Number(p.total_quantity || 0),
        revenue: Number(p.total_revenue || 0),
      }));
      const mvpTop = (mvp.stats.topProducts || []).map((p: any) => ({
        productID: String(p.productID),
        quantity: Number(p.quantity || 0),
        revenue: Number(p.revenue || 0),
      }));
      check('stats.topProducts', finTop, mvpTop);

      // Insights: order count, average ticket and busiest hour.
      const insights = await getJSON(`/api/reports/insights?${q}`);
      if (insights.ordersAnalyzed > 0) {
        const best = (mvp.stats.salesByHour || []).reduce(
          (acc: any, h: any) => (h.orders > (acc?.orders ?? 0) ? h : acc),
          null,
        );
        check('stats.salesByHourBusiest', insights.busiestHour, best ? { hour: best.hour, orderCount: best.orders } : null);
      }
      check('stats.averageTicket', Number(insights.aov || 0), mvp.stats.averageTicket);

      // Orders list page 1 (ids and totals).
      const list = await getJSON(`/api/orders?${q}&per_page=20`);
      const finList = (list.orders || []).map((o: any) => ({ id: Number(o.id), total: Number(o.total || 0) }));
      const mvpList = (mvp.list.orders || []).map((o: any) => ({ id: Number(o.id), total: Number(o.total || 0) }));
      check('list.orders', finList, mvpList);
      check('list.hasNext', Boolean(list.nextCursor), Boolean(mvp.list.nextCursor));

      // Order detail for the first order on page 1.
      if (finList.length > 0) {
        if (!mvp.detail) throw new Error('MVP detail missing');
        const detail = await getJSON(`/api/orders/${finList[0].id}`);
        const fo = detail.order;
        check('detail.orderNumber', fo.order_number, mvp.detail.orderNumber);
        check('detail.total', Number(fo.total || 0), mvp.detail.total);
        check('detail.status', fo.status, mvp.detail.status);
        const finItems = (fo.items || []).map((it: any) => ({
          productName: it.product_name,
          quantity: Number(it.quantity || 0),
          total: Number(it.total || 0),
        }));
        const mvpItems = (mvp.detail.items || []).map((it: any) => ({
          productName: it.productName,
          quantity: Number(it.quantity || 0),
          total: Number(it.total || 0),
        }));
        check('detail.items', finItems, mvpItems);
        const finBill = fo.bill
          ? {
              billNumber: fo.bill.bill_number,
              status: fo.bill.payment_status,
              total: Number(fo.bill.total || 0),
              paidAmount: Number(fo.bill.paid_amount || 0),
            }
          : null;
        const mvpBill = mvp.detail.billID
          ? {
              billNumber: mvp.detail.billNumber,
              status: mvp.detail.paymentStatus,
              total: Number(mvp.detail.bill.total || 0),
              paidAmount: Number(mvp.detail.paidAmount || 0),
            }
          : null;
        check('detail.bill', finBill, mvpBill);
      }
    }
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe orders/dashboard oracle FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe orders/dashboard oracle passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
