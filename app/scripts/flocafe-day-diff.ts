// Drives one business day through FloCafe's own HTTP routes on a DB copy and
// writes tickets, KOT bytes and report numbers for scripts/day-diff.sh.
// Run from the FloCafe checkout (FLOCAFE_DIR) with FLO_E2E_DB_PATH set:
//   npx tsx <repo>/app/scripts/flocafe-day-diff.ts <out.json> <today>
import fs from 'node:fs';
import path from 'node:path';

const outPath = process.argv[2];
const today = process.argv[3] || new Date().toLocaleDateString('en-CA', { timeZone: 'Asia/Kolkata' });
if (!outPath) throw new Error('usage: flocafe-day-diff.ts <out.json> <today>');
const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => path.dirname(outPath), getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

const OWNER_ID = 'f6b9ae83-0e5e-49aa-acf9-d867be72185f';
const TABLE1 = 'tbl-1c27b5d3';
const TABLE2 = 'tbl-2';
const CUSTOMER1 = 'cust-demo-1';
const PROD_BC = 'prod-demo-butter-chicken';
const PROD_PT = 'prod-demo-paneer-tikka';
const PROD_COLA = 'prod-demo-cola';
const VAR_LARGE = 'var-bc-large';
const ADDON_CHEESE = 'ad-cheese';


function seedSide(db: any) {
  const now = '2026-01-01 00:00:00';
  db.prepare(`INSERT OR REPLACE INTO product_variants
    (id, product_id, name, sku, price, track_inventory, stock_quantity, is_active, sort_order, created_at, updated_at)
    VALUES ('var-bc-large', ?, 'Large', 'BC-L', 360, 1, 15, 1, 1, ?, ?)`).run(PROD_BC, now, now);
  db.prepare(`INSERT OR REPLACE INTO addon_groups
    (id, name, description, is_required, min_selection, max_selection, allow_multiple_quantities, is_active, sort_order, created_at, updated_at)
    VALUES ('ag-extras', 'Extras', NULL, 0, 0, 2, 1, 1, 1, ?, ?)`).run(now, now);
  db.prepare(`INSERT OR REPLACE INTO addons
    (id, addon_group_id, name, price, is_active, sort_order, created_at, updated_at, track_inventory, stock_quantity)
    VALUES ('ad-cheese', 'ag-extras', 'Extra Cheese', 30, 1, 1, ?, ?, 1, 10)`).run(now, now);
  db.prepare(`INSERT OR REPLACE INTO addon_group_product (product_id, addon_group_id) VALUES (?, 'ag-extras')`).run(PROD_BC);
  db.prepare(`UPDATE products SET track_inventory = 1, stock_quantity = 20 WHERE id IN (?, ?)`).run(PROD_BC, PROD_PT);
  db.prepare(`INSERT OR REPLACE INTO supplies
    (id, name, base_unit, stock_quantity, low_stock_threshold, unit_cost, is_active, created_at, updated_at)
    VALUES ('sup-paneer', 'Paneer', 'g', 1000, 100, 0.5, 1, ?, ?)`).run(now, now);
  db.prepare(`INSERT OR REPLACE INTO recipes (id, product_id, yield_quantity, is_active, created_at, updated_at)
    VALUES ('rec-butter-chicken', ?, 1, 1, ?, ?)`).run(PROD_BC, now, now);
  db.prepare(`INSERT OR REPLACE INTO recipe_items (id, recipe_id, supply_id, quantity, unit, created_at)
    VALUES ('reci-paneer', 'rec-butter-chicken', 'sup-paneer', 100, 'g', ?)`).run(now);
}

async function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const jwt = require(path.join(FLO, 'node_modules/jsonwebtoken'));
  const { getJWTSecret } = require(path.join(FLO, 'main/routes/auth'));
  require(path.join(FLO, 'main/routes/orders'));
  const { orderRoutes } = require(path.join(FLO, 'main/routes/orders'));
  const { billRoutes } = require(path.join(FLO, 'main/routes/bills'));
  const { kdsRoutes } = require(path.join(FLO, 'main/routes/kds'));
  const { heldOrderRoutes } = require(path.join(FLO, 'main/routes/held-orders'));
  const { refundRoutes } = require(path.join(FLO, 'main/routes/refunds'));
  const { cashSessionRoutes } = require(path.join(FLO, 'main/routes/cash-sessions'));
  const { cashClosureRoutes } = require(path.join(FLO, 'main/routes/cash-closures'));
  const { expenseRoutes } = require(path.join(FLO, 'main/routes/expenses'));
  const { reportRoutes } = require(path.join(FLO, 'main/routes/reports'));

  const db = setup.initTestDb();
  const token = jwt.sign(
    { userId: OWNER_ID, email: 'owner@demo.local', role: 'owner' },
    getJWTSecret(),
    { expiresIn: '2h' },
  );
  const authHeader = { Authorization: `Bearer ${token}` };
  const app = setup.createApp({
    '/api/orders': orderRoutes,
    '/api/bills': billRoutes,
    '/api/kds': kdsRoutes,
    '/api/held-orders': heldOrderRoutes,
    '/api/refunds': refundRoutes,
    '/api/cash-sessions': cashSessionRoutes,
    '/api/cash-closures': cashClosureRoutes,
    '/api/expenses': expenseRoutes,
    '/api/reports': reportRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);

  const call = async (method: string, url: string, body?: unknown, extraHeaders: Record<string, string> = {}) => {
    const res = await setup.api(baseUrl, url, {
      method,
      body,
      headers: { ...authHeader, ...extraHeaders },
    });
    if (res.status >= 300) {
      throw new Error(`${method} ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    }
    return res.data;
  };
  const getSetting = (key: string) => {
    const row = db.prepare('SELECT value FROM settings WHERE key = ?').get(key) as any;
    return row ? String(row.value ?? '') : '';
  };

  seedSide(db);
  const classic = await import(`${FLO}/main/printers/document-classic.ts`);
  const kotRenderer = await import(`${FLO}/main/printers/document-kot.ts`);
  const thermal = require(path.join(FLO, 'main/printers/thermal'));
  const printerRow = db.prepare('SELECT * FROM printers ORDER BY is_default DESC, name LIMIT 1').get();
  const printerCtx = printerRow ? thermal.resolvePrinterContext(printerRow) : null;
  const sideOut: any = { tickets: {}, kots: {}, reports: {}, missing: [] };

  const renderKot = (orderId: number | string) => {
    const orderRow = db
      .prepare(
        `SELECT o.*, COALESCE(t.number,'') AS table_number FROM orders o
         LEFT JOIN tables t ON t.id=o.table_id WHERE o.id=?`,
      )
      .get(orderId) as any;
    const rows = db
      .prepare(
        `SELECT id, product_name, quantity, status, COALESCE(requires_kitchen,1) AS requires_kitchen,
                COALESCE(special_instructions,'') AS special_instructions, variant_selection
         FROM order_items WHERE order_id=? ORDER BY id`,
      )
      .all(orderId) as any[];
    const items = rows
      .filter((it) => Number(it.requires_kitchen) === 1 && it.status === 'pending')
      .map((it) => {
        const addons = db
          .prepare('SELECT addon_name AS name, price, quantity FROM order_item_addons WHERE order_item_id=? ORDER BY id')
          .all(it.id) as any[];
        return {
          product_name: it.product_name,
          quantity: Number(it.quantity),
          status: it.status,
          requires_kitchen: 1,
          special_instructions: it.special_instructions,
          variant_selection: it.variant_selection ? JSON.parse(it.variant_selection) : null,
          addons: addons.map((a) => ({ name: a.name, price: Number(a.price), quantity: Number(a.quantity) })),
        };
      });
    const order = {
      order_number: orderRow.order_number,
      created_at: orderRow.created_at,
      type: orderRow.type,
      table: { name: orderRow.table_number },
      show_large_order_number: getSetting('bill_show_large_order_number') !== 'false',
    };
    const res = kotRenderer.renderKotViaDocument(order, items, 'Kitchen', {
      columns: printerCtx ? printerCtx.columns : 48,
      language: 'en',
      locale: 'en-US',
      timezone: getSetting('timezone') || 'Asia/Kolkata',
      useUnicode: false,
      arabicShaping: printerCtx ? printerCtx.capabilities.shaping.arabic : false,
      cutMode: printerCtx ? printerCtx.profile.cutMode : 'partial',
      ...(printerCtx ? { capabilities: printerCtx.capabilities } : {}),
    });
    sideOut.kots[orderRow.order_number] = Buffer.from(res.data).toString('base64');
  };

  const renderReceipt = (billId: number | string) => {
    const bill = db.prepare('SELECT * FROM bills WHERE id = ?').get(billId) as any;
    const orderRow = db
      .prepare(
        `SELECT o.*, COALESCE(t.number,'') AS table_number FROM orders o
         LEFT JOIN tables t ON t.id=o.table_id WHERE o.id=?`,
      )
      .get(bill.order_id) as any;
    const itemRows = db
      .prepare(
        `SELECT id, product_name, quantity, unit_price, total, status, COALESCE(special_instructions,'') AS special_instructions,
                variant_selection FROM order_items WHERE order_id=? ORDER BY id`,
      )
      .all(bill.order_id) as any[];
    const items = itemRows.map((it) => {
      const addons = db
        .prepare('SELECT addon_name AS name, price, quantity FROM order_item_addons WHERE order_item_id=? ORDER BY id')
        .all(it.id) as any[];
      return {
        product_name: it.product_name,
        quantity: Number(it.quantity),
        unit_price: Number(it.unit_price),
        total: Number(it.total),
        status: it.status,
        special_instructions: it.special_instructions,
        variant_selection: it.variant_selection ? JSON.parse(it.variant_selection) : null,
        addons: addons.map((a) => ({ name: a.name, price: Number(a.price), quantity: Number(a.quantity) })),
      };
    });
    const customerId = bill.customer_id || orderRow.customer_id || '';
    const customer = customerId
      ? (db.prepare('SELECT name, phone, country_code FROM customers WHERE id = ?').get(customerId) as any)
      : null;
    const phone = customer?.phone
      ? customer.country_code && !String(customer.phone).startsWith(String(customer.country_code))
        ? `${customer.country_code} ${customer.phone}`
        : customer.phone
      : '';
    const earnedRow = db
      .prepare("SELECT COALESCE(SUM(amount),0) AS v FROM loyalty_ledger WHERE bill_id=? AND type='credit'")
      .get(billId) as any;
    const redeemedRow = db
      .prepare("SELECT COALESCE(SUM(amount),0) AS v FROM loyalty_ledger WHERE bill_id=? AND type='debit'")
      .get(billId) as any;
    let balance: number | null = null;
    if (customerId && ['true', '1'].includes(getSetting('loyalty_enabled'))) {
      const c = db
        .prepare("SELECT COALESCE(SUM(CASE WHEN type='credit' THEN amount ELSE -amount END),0) AS v FROM loyalty_ledger WHERE customer_id=?")
        .get(customerId) as any;
      balance = Math.max(0, Number(c.v || 0));
    }
    const order = {
      order_number: orderRow.order_number,
      created_at: orderRow.created_at,
      type: orderRow.type,
      table: { name: orderRow.table_number },
      items,
    };
    const business = {
      name: getSetting('business_name'),
      address: getSetting('business_address') || getSetting('address'),
      phone: getSetting('business_phone') || getSetting('phone'),
      country: getSetting('country'),
      currency: getSetting('currency'),
      currency_symbol: getSetting('currency_symbol'),
      timezone: getSetting('timezone'),
      trim_decimals: getSetting('printer_trim_decimals') === 'true',
      show_name: getSetting('bill_show_name') !== 'false',
      show_address: getSetting('bill_show_address') !== 'false',
      show_phone: getSetting('bill_show_phone') !== 'false',
      show_tax_id: false,
      show_tax_breakdown: getSetting('bill_show_tax_breakdown') === 'true',
      show_table_number: getSetting('bill_show_table_number') !== 'false',
      show_customer_name: getSetting('bill_show_customer_name') !== 'false',
      show_customer_phone: getSetting('bill_show_customer_phone') !== 'false',
      show_large_order_number: getSetting('bill_show_large_order_number') !== 'false',
      customer_name: customer?.name || '',
      customer_phone: phone,
      footer_note: getSetting('bill_footer_message'),
      points_earned: Number(earnedRow.v || 0),
      points_redeemed: Number(redeemedRow.v || 0),
      points_balance: balance,
    };
    const res = classic.renderClassicReceiptViaDocument(order, bill, business, {
      columns: printerCtx ? printerCtx.columns : 48,
      language: 'en',
      isReprint: false,
      useUnicode: false,
      arabicShaping: printerCtx ? printerCtx.capabilities.shaping.arabic : false,
      cutMode: printerCtx ? printerCtx.profile.cutMode : 'partial',
      ...(printerCtx ? { capabilities: printerCtx.capabilities } : {}),
    });
    sideOut.tickets[bill.bill_number] = Buffer.from(res.data).toString('base64');
  };

  const orderItemIds = (order: any): number[] => {
    const data = order.items && order.items.length ? order.items : [];
    return data.map((it: any) => Number(it.id));
  };

  try {
    // Step 1: open cash session, dine-in order with variant and add-on, send to
    // kitchen, move items preparing/ready/served, pay cash with change.
    const opened = await call('POST', '/api/cash-sessions/open', { opening_float_cents: 100000 });
    const sessionId = Number(opened.id);
    const order1 = await call('POST', '/api/orders', {
      type: 'dine_in',
      table_id: TABLE1,
      items: [
        {
          product_id: PROD_BC, variant_id: VAR_LARGE, quantity: 1,
          addons: [{ id: ADDON_CHEESE, name: 'Extra Cheese', price: 30, quantity: 1 }],
        },
        { product_id: PROD_PT, quantity: 2 },
      ],
    });
    const o1 = order1.order;
    renderKot(o1.id);
    for (const itemId of orderItemIds(o1)) {
      for (const status of ['preparing', 'ready', 'served']) {
        await call('PATCH', `/api/kds/items/${itemId}/status`, { status });
      }
    }
    const bill1 = (await call('POST', '/api/bills/generate', { order_id: o1.id })).bill;
    const total1 = Number(bill1.total);
    await call('POST', `/api/bills/${bill1.id}/payments`, {
      payments: [{ method: 'cash', amount: total1 + 100 }],
    });

    // Step 2a: takeaway with item discount and order discount %, paid by card.
    const order2a = (await call('POST', '/api/orders', {
      type: 'takeaway',
      items: [{ product_id: PROD_BC, variant_id: VAR_LARGE, quantity: 2 }, { product_id: PROD_COLA, quantity: 1 }],
    })).order;
    const ids2a = orderItemIds(order2a);
    await call('PATCH', `/api/orders/${order2a.id}/items/${ids2a[0]}/discount`, {
      discount_type: 'amount', discount_value: 50,
    });
    await call('PATCH', `/api/orders/${order2a.id}/discount`, {
      discount_type: 'percentage', discount_value: 10, discount_reason: 'day diff',
    });
    const bill2a = (await call('POST', '/api/bills/generate', { order_id: order2a.id })).bill;
    await call('POST', `/api/bills/${bill2a.id}/payments`, {
      payments: [{ method: 'card', amount: Number(bill2a.total) }],
    });

    // Step 2b: dine-in order with a tax-override product and the service charge,
    // paid with the custom UPI payment method.
    const order2b = (await call('POST', '/api/orders', {
      type: 'dine_in',
      table_id: TABLE2,
      items: [{ product_id: PROD_PT, quantity: 2 }],
    })).order;
    const bill2b = (await call('POST', '/api/bills/generate', { order_id: order2b.id })).bill;
    await call('POST', `/api/bills/${bill2b.id}/payments`, {
      payments: [{ method: 'custom', payment_method_id: 1, amount: Number(bill2b.total) }],
    });

    // Step 3: loyalty earn on a customer order, then redeem with wallet payment.
    const order3a = (await call('POST', '/api/orders', {
      type: 'takeaway', customer_id: CUSTOMER1,
      items: [{ product_id: PROD_BC, variant_id: VAR_LARGE, quantity: 3 }],
    })).order;
    const bill3a = (await call('POST', '/api/bills/generate', { order_id: order3a.id })).bill;
    await call('POST', `/api/bills/${bill3a.id}/payments`, {
      payments: [{ method: 'cash', amount: Number(bill3a.total) }],
      customer_id: CUSTOMER1,
    });
    const order3b = (await call('POST', '/api/orders', {
      type: 'takeaway', customer_id: CUSTOMER1,
      items: [{ product_id: PROD_COLA, quantity: 1 }],
    })).order;
    const bill3b = (await call('POST', '/api/bills/generate', { order_id: order3b.id })).bill;
    await call('POST', `/api/bills/${bill3b.id}/payments`, {
      payments: [{ method: 'wallet', amount: Number(bill3b.total) }],
      customer_id: CUSTOMER1,
    });

    // Step 4a: split check into 2 parts, pay one cash and one card.
    const order4a = (await call('POST', '/api/orders', {
      type: 'dine_in', table_id: TABLE1,
      items: [{ product_id: PROD_BC, variant_id: VAR_LARGE, quantity: 1 }, { product_id: PROD_COLA, quantity: 1 }],
    })).order;
    const ids4a = orderItemIds(order4a);
    const bill4a = (await call('POST', '/api/bills/generate', { order_id: order4a.id })).bill;
    const splitData = await call('POST', `/api/bills/${bill4a.id}/split-check`, {
      checks: [
        { label: 'Guest 1', items: [{ order_item_id: ids4a[0], quantity: 1 }] },
        { label: 'Guest 2', items: [{ order_item_id: ids4a[1], quantity: 1 }] },
      ],
    });
    const parts: any[] = splitData.bills || [];
    if (parts.length !== 2) throw new Error(`split-check returned ${parts.length} bills`);
    const partCash = parts.find((b) => b.split_label === 'Guest 1') || parts[0];
    const partCard = parts.find((b) => b.split_label === 'Guest 2') || parts[1];
    await call('POST', `/api/bills/${partCash.id}/payments`, {
      payments: [{ method: 'cash', amount: Number(partCash.total) }],
    });
    await call('POST', `/api/bills/${partCard.id}/payments`, {
      payments: [{ method: 'card', amount: Number(partCard.total) }],
    });

    // Step 4b: hold an order on table 2, resume it, pay it.
    const held = await call('POST', '/api/held-orders', {
      tableId: TABLE2,
      items: [{
        id: 'line-1', product: { id: PROD_BC, name: 'Butter Chicken' },
        quantity: 1, addons: [], special_instructions: '',
      }],
      guestCount: 1,
    });
    const order4b = (await call('POST', '/api/orders', {
      type: 'dine_in', table_id: TABLE2,
      items: [{ product_id: PROD_BC, variant_id: VAR_LARGE, quantity: 1 }],
    })).order;
    await call('DELETE', `/api/held-orders/${encodeURIComponent(TABLE2)}?heldOrderId=${encodeURIComponent(held.id)}`);
    const bill4b = (await call('POST', '/api/bills/generate', { order_id: order4b.id })).bill;
    await call('POST', `/api/bills/${bill4b.id}/payments`, {
      payments: [{ method: 'cash', amount: Number(bill4b.total) }],
    });

    // Step 5a: open dine-in order on table 1, start one item, void it with PIN.
    const order5a = (await call('POST', '/api/orders', {
      type: 'dine_in', table_id: TABLE1,
      items: [{ product_id: PROD_BC, variant_id: VAR_LARGE, quantity: 1 }, { product_id: PROD_COLA, quantity: 1 }],
    })).order;
    renderKot(order5a.id);
    const ids5a = orderItemIds(order5a);
    await call('PATCH', `/api/kds/items/${ids5a[0]}/status`, { status: 'preparing' });
    await call('PATCH', `/api/orders/${order5a.id}/items/${ids5a[0]}/cancel`, {
      reason: 'void test', override_pin: '1234', approver_id: OWNER_ID,
    });

    // Step 5b: cancel another order.
    const order5b = (await call('POST', '/api/orders', {
      type: 'takeaway',
      items: [{ product_id: PROD_COLA, quantity: 1 }],
    })).order;
    await call('PATCH', `/api/orders/${order5b.id}/status`, {
      status: 'cancelled', reason: 'customer changed mind',
    });

    // Step 5c: partial cash refund with approver PIN, then a wallet refund.
    await call('POST', '/api/refunds', {
      bill_id: bill2a.id, amount: 20, method: 'cash', reason: 'partial cash',
      approver_id: OWNER_ID, override_pin: '1234',
    });
    await call('POST', '/api/refunds', {
      bill_id: bill3a.id, amount: 10, method: 'wallet', reason: 'goodwill',
      approver_id: OWNER_ID, override_pin: '1234',
    });

    // Step 6a: a cash expense from the drawer.
    const cat = (await call('POST', '/api/expenses/categories', { name: 'Supplies' }, { 'Idempotency-Key': 'day-diff-expcat-1' })).category;
    const expense = (await call('POST', '/api/expenses', {
      category_id: cat.id, description: 'Napkins', amount_minor: 5000, currency_code: 'INR',
      incurred_on: today, payee: 'Vendor',
    }, { 'Idempotency-Key': 'day-diff-exp-1' })).expense;
    await call('POST', `/api/expenses/${expense.id}/payments`, {
      amount_minor: 5000, method: 'cash', reference: 'petty',
    }, { 'Idempotency-Key': 'day-diff-exp-pay-1' });

    // Step 6b: a manual pay-out drawer movement.
    await call('POST', '/api/cash-closures/movements', {
      business_date: today, movement_type: 'pay_out', amount_cents: 2500, reason: 'Milk delivery',
    });

    // Step 6c: close the session with counted cash that gives a variance.
    await call('POST', `/api/cash-sessions/${sessionId}/close`, {
      counted_cash_cents: 150000, notes: 'day close',
    });

    // Receipt bytes for every bill that had money collected.
    const bills = db
      .prepare('SELECT id FROM bills WHERE paid_amount > 0 ORDER BY id')
      .all() as any[];
    for (const b of bills) renderReceipt(b.id);

    // Dashboard/report numbers for the day (same shape as app/dashboard.Stats).
    const getJSON = async (url: string) => {
      const res = await setup.api(baseUrl, url, { headers: authHeader });
      if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
      return res.data;
    };
    const getText = async (url: string) => {
      const res = await fetch(baseUrl + url, { headers: authHeader });
      if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${await res.text()}`);
      return res.text();
    };
    const q = `start_date=${today}&end_date=${today}`;
    const summaryText = await getText(
      `/api/reports/daily-sales/export?from=${today}&to=${today}&format=csv&part=summary`,
    );
    const summary: Record<string, string> = {};
    for (const line of summaryText.trim().split('\n').slice(1)) {
      const idx = line.indexOf(',');
      if (idx < 0) continue;
      summary[line.slice(0, idx)] = line.slice(idx + 1).replace(/^"|"$/g, '');
    }
    const num = (k: string) => Number(summary[k] || 0);
    const sales = await getJSON(`/api/reports/sales?${q}`);
    const daily = sales.sales.dailySales || [];
    const tax = await getJSON(`/api/reports/tax-components?${q}`);
    const fin = await getJSON(`/api/reports/financial-summary?${q}`);
    const top = await getJSON(`/api/reports/topProducts?${q}&limit=5`);
    sideOut.reports = {
      paidOrders: num('order_count'),
      billCount: num('paid_bill_count'),
      gross: num('gross_collected'),
      refunded: num('refunds_issued'),
      net: num('net_collected'),
      discounts: num('discount_total'),
      ordersCount: daily.reduce((s: number, d: any) => s + Number(d.orders || 0), 0),
      ordersTotal: daily.reduce((s: number, d: any) => s + Number(d.sales || 0), 0),
      tax: Number(tax.taxComponents.taxAmount || 0),
      payments: (fin.financialSummary.paymentMethods || [])
        .map((p: any) => ({ method: String(p.method), total: Number(p.total || 0) }))
        .filter((p: any) => Math.abs(p.total) > 0.0001),
      topProducts: (top.topProducts || []).map((p: any) => ({
        productID: String(p.product_id),
        quantity: Number(p.total_quantity || 0),
        revenue: Number(p.total_revenue || 0),
      })),
    };
  } finally {
    server.close();
  }
  fs.writeFileSync(outPath, JSON.stringify(sideOut, null, 2) + '\n');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
