// Reads supplies, stock movements, product stock and expenses through FloCafe's
// own API routes on the same migrated DB copy, compares them with what the MVP
// wrote, then writes one supply, category and expense through FloCafe's routes
// for the MVP reader to check in the other direction.
// Run from the FloCafe checkout (FLOCAFE_DIR):
//   npx tsx <repo>/app/scripts/flocafe-inventory-expenses-reader.ts <dir>
//   npx tsx <repo>/app/scripts/flocafe-inventory-expenses-reader.ts summary <dir>
import fs from 'node:fs';
import path from 'node:path';

const args = process.argv.slice(2);
const summaryMode = args[0] === 'summary';
const scratch = summaryMode ? args[1] : args[0];
if (!scratch) throw new Error('usage: flocafe-inventory-expenses-reader.ts [summary] <dir>');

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
  const { supplyRoutes } = require(path.join(FLO, 'main/routes/supplies'));
  const { inventoryRoutes } = require(path.join(FLO, 'main/routes/inventory'));
  const { expenseRoutes } = require(path.join(FLO, 'main/routes/expenses'));
  const { inventoryCsvRoutes } = require(path.join(FLO, 'main/routes/inventory-csv'));
  const { productRoutes } = require(path.join(FLO, 'main/routes/products'));
  const { orderRoutes } = require(path.join(FLO, 'main/routes/orders'));

  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({
    '/api/supplies': supplyRoutes,
    '/api/inventory': inventoryRoutes,
    '/api/expenses': expenseRoutes,
    '/api/inventory-csv': inventoryCsvRoutes,
    '/api/products': productRoutes,
    '/api/orders': orderRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);
  const getJSON = async (url: string) => {
    const res = await setup.api(baseUrl, url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };
  const getText = async (url: string) => {
    const res = await fetch(baseUrl + url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${await res.text()}`);
    return res.text();
  };
  const post = async (url: string, body: unknown, extraHeaders: Record<string, string> = {}) => {
    const res = await fetch(baseUrl + url, {
      method: 'POST',
      headers: { ...owner.authHeader, 'Content-Type': 'application/json', ...extraHeaders },
      body: JSON.stringify(body),
    });
    const text = await res.text();
    if (res.status >= 300) throw new Error(`POST ${url} -> ${res.status} ${text}`);
    return JSON.parse(text);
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

  try {
    if (summaryMode) {
      const mvp = JSON.parse(fs.readFileSync(path.join(scratch, 'mvp-summary.json'), 'utf8'));
      console.log(`== 1-year summary ${mvp.from}..${mvp.to} ==`);
      const actual = await getJSON(`/api/expenses/summary?from=${mvp.from}&to=${mvp.to}`);
      const totals = (mvp.summary.totals || []).map((t: any) => ({
        currency_code: t.currencyCode,
        expense_count: t.expenseCount,
        incurred_minor: t.incurredMinor,
        net_paid_minor: t.netPaidMinor,
        due_minor: t.dueMinor,
      }));
      const groups = (mvp.summary.groups || []).map((g: any) => ({
        currency_code: g.currencyCode,
        category_id: g.categoryID,
        category_name: g.categoryName,
        expense_count: g.expenseCount,
        incurred_minor: g.incurredMinor,
        net_paid_minor: g.netPaidMinor,
        due_minor: g.dueMinor,
      }));
      check('summary.totals', actual.totals, totals);
      check('summary.groups', actual.groups, groups);
    } else {
      const mvp = JSON.parse(fs.readFileSync(path.join(scratch, 'mvp.json'), 'utf8'));

      // Supplies and their movements.
      const supplies = (await getJSON('/api/supplies?include_inactive=true')).supplies || [];
      const sup = supplies.find((s: any) => s.id === mvp.supply.id);
      check('supply listed', Boolean(sup), true);
      if (sup) {
        check('supply name', sup.name, mvp.supply.name);
        check('supply base_unit', sup.base_unit, mvp.supply.baseUnit);
        check('supply stock_quantity', Number(sup.stock_quantity), mvp.supply.stockQuantity);
        check('supply low_stock_threshold', sup.low_stock_threshold, mvp.supply.lowStockThreshold);
        check('supply unit_cost', sup.unit_cost, mvp.supply.unitCost);
        check('supply is_active', sup.is_active === 1, mvp.supply.active);
      }
      check('deleted supply absent', supplies.some((s: any) => s.id === mvp.deletedSupplyID), false);
      for (const imp of mvp.csvImport?.toCreate || []) {
        const found = supplies.find((s: any) => s.name === imp.name);
        check(`csv supply ${imp.name} listed`, Boolean(found), true);
        if (found) {
          check(`csv supply ${imp.name} stock`, Number(found.stock_quantity), imp.openingStock);
          check(`csv supply ${imp.name} unit`, found.base_unit, imp.baseUnit);
        }
      }
      const movePage = await getJSON(`/api/supplies/movements?supply_id=${mvp.supply.id}&per_page=10`);
      const movements = movePage.movements || [];
      check('supply movement count', movements.length, (mvp.supplyMovements || []).length);
      for (const want of mvp.supplyMovements || []) {
        const got = movements.find(
          (m: any) => m.movement_type === want.movementType && Math.abs(m.quantity_delta - want.quantityDelta) <= TOLERANCE,
        );
        check(`movement ${want.movementType} found`, Boolean(got), true);
        if (got) {
          check(`movement ${want.movementType} stock_after`, Number(got.stock_after), want.stockAfter);
          check(`movement ${want.movementType} reason`, got.reason || '', want.reason || '');
        }
      }
      const exported = await getText('/api/inventory-csv/export/supplies');
      check('supplies CSV export', exported, mvp.csvExport);

      // Sale stock deduction.
      const productsBefore = (await getJSON('/api/products')).products || [];
      const prod = productsBefore.find((p: any) => p.id === mvp.sale.productID);
      check('product stock after MVP sale', Number(prod?.stock_quantity), mvp.sale.stockAfter);
      const saleMovements = (await getJSON(`/api/inventory/movements?product_id=${mvp.sale.productID}&per_page=5`)).movements || [];
      const saleMv = saleMovements.find((m: any) => String(m.reference_id) === String(mvp.sale.itemID));
      check('sale movement listed', Boolean(saleMv), true);
      if (saleMv) {
        check('sale movement delta', Number(saleMv.quantity_delta), mvp.sale.quantityDelta);
        check('sale movement type', saleMv.movement_type, mvp.sale.movementType);
        check('sale movement stock_after', Number(saleMv.stock_after), mvp.sale.stockAfter);
        check('sale movement reference_type', saleMv.reference_type, mvp.sale.referenceType);
      }
      // FloCafe sells the same item and moves stock the same way.
      await post('/api/orders', { type: 'takeaway', items: [{ product_id: mvp.sale.productID, quantity: 2 }] });
      const productsAfter = (await getJSON('/api/products')).products || [];
      const prodAfter = productsAfter.find((p: any) => p.id === mvp.sale.productID);
      check(
        'FloCafe sale deducts same quantity',
        Number(prodAfter?.stock_quantity),
        Number(mvp.sale.stockAfter) + Number(mvp.sale.quantityDelta),
      );
      const floSales = (await getJSON(`/api/inventory/movements?product_id=${mvp.sale.productID}&per_page=2`)).movements || [];
      const newest = floSales[0];
      check('FloCafe sale movement delta', Number(newest?.quantity_delta), mvp.sale.quantityDelta);
      check('FloCafe sale movement type', newest?.movement_type, mvp.sale.movementType);
      check('FloCafe sale movement reference_type', newest?.reference_type, mvp.sale.referenceType);

      // Expense categories and expenses MVP wrote.
      const categories = (await getJSON('/api/expenses/categories?include_inactive=true')).categories || [];
      const cat = categories.find((c: any) => c.id === mvp.category.id);
      check('category listed', Boolean(cat), true);
      if (cat) {
        check('category name', cat.name, mvp.category.name);
        check('category active', cat.is_active === 1, mvp.category.active);
      }
      const inactiveCat = categories.find((c: any) => c.id === mvp.inactiveCategory.id);
      check('inactive category listed', Boolean(inactiveCat), true);
      if (inactiveCat) check('inactive category active', inactiveCat.is_active, 0);

      const { from, to } = mvp.range;
      const list = await getJSON(`/api/expenses?from=${from}&to=${to}&status=all&limit=100`);
      const rows = list.expenses || [];
      check('expense list count', rows.length, (mvp.expenseList || []).length);
      const byId = new Map(rows.map((r: any) => [r.id, r]));
      const orig = byId.get(mvp.expenseOriginal.id);
      check('replaced expense listed', Boolean(orig), true);
      if (orig) check('replaced expense status', orig.status, 'replaced');
      const repl = byId.get(mvp.expenseReplacement.id);
      check('replacement expense listed', Boolean(repl), true);
      if (repl) {
        check('replacement amount_minor', repl.amount_minor, mvp.expenseReplacement.amountMinor);
        check('replacement description', repl.description, mvp.expenseReplacement.description);
        check('replacement category_name', repl.category_name, mvp.expenseReplacement.categoryName);
        check('replacement payee', repl.payee || '', mvp.expenseReplacement.payee);
        check('replacement notes', repl.notes || '', mvp.expenseReplacement.notes);
        check('replacement incurred_on', repl.incurred_on, mvp.expenseReplacement.incurredOn);
        check('replacement currency', repl.currency_code, mvp.expenseReplacement.currencyCode);
        check('replacement status', repl.status, 'active');
        check('replacement replaces id', repl.replaces_expense_id, mvp.expenseOriginal.id);
        check('replacement paid_minor', repl.paid_minor, mvp.expensePaid.paidMinor);
        check('replacement due_minor', repl.due_minor, mvp.expensePaid.dueMinor);
      }
      const replDetail = await getJSON(`/api/expenses/${mvp.expenseReplacement.id}`);
      const replPayment = (replDetail.payments || []).find(
        (p: any) => p.reference === mvp.expensePayment.reference,
      );
      check('MVP expense payment listed', Boolean(replPayment), true);
      if (replPayment) {
        check('MVP expense payment amount_minor', replPayment.amount_minor, mvp.expensePayment.amountMinor);
        check('MVP expense payment method', replPayment.method, mvp.expensePayment.method);
        check('MVP expense payment business_date', replPayment.business_date, mvp.expensePayment.businessDate);
        check('MVP expense payment cash_movement_id', replPayment.cash_movement_id, null);
      }
      const voided = byId.get(mvp.expenseVoided.id);
      check('voided expense listed', Boolean(voided), true);
      if (voided) check('voided expense status', voided.status, 'voided');

      const summary = await getJSON(`/api/expenses/summary?from=${from}&to=${to}`);
      const mvpTotals = (mvp.summary.totals || []).map((t: any) => ({
        currency_code: t.currencyCode,
        expense_count: t.expenseCount,
        incurred_minor: t.incurredMinor,
        net_paid_minor: t.netPaidMinor,
        due_minor: t.dueMinor,
      }));
      check('summary totals', summary.totals, mvpTotals);
      const mvpGroups = (mvp.summary.groups || []).map((g: any) => ({
        currency_code: g.currencyCode,
        category_id: g.categoryID,
        category_name: g.categoryName,
        expense_count: g.expenseCount,
        incurred_minor: g.incurredMinor,
        net_paid_minor: g.netPaidMinor,
        due_minor: g.dueMinor,
      }));
      check('summary groups', summary.groups, mvpGroups);

      // FloCafe writes its own supply, category and expense for the MVP reader.
      const floSupply = (
        await post('/api/supplies', {
          name: 'FloCafe Roundtrip Supply', base_unit: 'each', stock_quantity: 3,
          low_stock_threshold: 1, unit_cost: 1.5, is_active: true,
        })
      ).supply;
      const floCategory = (
        await post(
          '/api/expenses/categories',
          { name: 'FloCafe Roundtrip Cat' },
          { 'Idempotency-Key': 'roundtrip-cat-1' },
        )
      ).category;
      const floExpense = (
        await post(
          '/api/expenses',
          {
            category_id: floCategory.id, description: 'FloCafe Roundtrip Expense',
            amount_minor: 25000, incurred_on: to, payee: 'Vendor', notes: 'from FloCafe',
          },
          { 'Idempotency-Key': 'roundtrip-exp-1' },
        )
      ).expense;
      const floPay = await post(
        `/api/expenses/${floExpense.id}/payments`,
        {
          amount_minor: 10000,
          method: 'card',
          currency_code: floExpense.currency_code,
          reference: 'FLO-PAY-1',
        },
        { 'Idempotency-Key': 'roundtrip-pay-1' },
      );
      const floSummary = await getJSON(`/api/expenses/summary?from=${from}&to=${to}`);
      fs.writeFileSync(
        path.join(scratch, 'flocafe.json'),
        JSON.stringify(
          {
            supply: floSupply,
            supplyMovements: (await getJSON(`/api/supplies/movements?supply_id=${floSupply.id}`)).movements,
            category: floCategory,
            expense: floPay.expense,
            expensePayment: floPay.payment,
            summary: floSummary,
            range: { from, to },
          },
          null,
          2,
        ) + '\n',
      );
    }
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe inventory/expenses round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe inventory/expenses reader passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
