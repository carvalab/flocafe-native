// Reads categories, products, custom payment methods and one paid bill through
// FloCafe's own API routes on the same DB copy and compares them with the values
// the MVP wrote.
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/flocafe-catalog-reader.ts <dir>
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-catalog-reader.ts <dir>');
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

async function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const { categoryRoutes } = require(path.join(FLO, 'main/routes/categories'));
  const { productRoutes } = require(path.join(FLO, 'main/routes/products'));
  const { paymentMethodRoutes } = require(path.join(FLO, 'main/routes/payment-methods'));
  const { billRoutes } = require(path.join(FLO, 'main/routes/bills'));

  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({
    '/api/categories': categoryRoutes,
    '/api/products': productRoutes,
    '/api/payment-methods': paymentMethodRoutes,
    '/api/bills': billRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);
  const get = async (url: string) => {
    const res = await setup.api(baseUrl, url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };

  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (actual !== expected) failures.push(`${label}: FloCafe read ${JSON.stringify(actual)}, MVP saved ${JSON.stringify(expected)}`);
    else console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
  };

  try {
    const categories = (await get('/api/categories')).categories || [];
    const cat = categories.find((c: any) => c.id === mvp.category.id);
    check('category listed', Boolean(cat), true);
    if (cat) {
      check('category name', cat.name, mvp.category.name);
      check('category active', cat.is_active, mvp.category.active);
      check('category sort_order', cat.sort_order, mvp.category.sortOrder);
      check('category description', cat.description || '', mvp.category.description);
    }
    check('deleted category absent', categories.some((c: any) => c.id === mvp.deletedCategoryID), false);

    const products = (await get('/api/products')).products || [];
    const prod = products.find((p: any) => p.id === mvp.product.id);
    check('product listed', Boolean(prod), true);
    if (prod) {
      check('product name', prod.name, mvp.product.name);
      check('product price', prod.price, mvp.product.price);
      check('product sku', prod.sku || '', mvp.product.sku);
      check('product category_id', prod.category_id, mvp.product.categoryID);
      check('product tax_category_id', prod.tax_category_id || '', mvp.product.taxCategoryID);
      check('product tax_behavior', prod.tax_behavior, mvp.product.taxBehavior);
      check('product is_active', prod.is_active, mvp.product.active);
      check('product variant count', (prod.variants || []).length, mvp.product.variants.length);
      for (const want of mvp.product.variants) {
        const got = (prod.variants || []).find((v: any) => v.id === want.id);
        check(`variant ${want.name} listed`, Boolean(got), true);
        if (got) {
          check(`variant ${want.name} name`, got.name, want.name);
          check(`variant ${want.name} price`, got.price, want.price);
          check(`variant ${want.name} active`, got.is_active, true);
        }
      }
    }
    const hidden = products.find((p: any) => p.id === mvp.hiddenProduct.id);
    check('hidden product listed', Boolean(hidden), true);
    if (hidden) check('hidden product is_active', hidden.is_active, false);
    check('deleted product absent', products.some((p: any) => p.id === mvp.deletedProductID), false);

    const methods = (await get('/api/payment-methods?include_inactive=true')).payment_methods || [];
    const method = methods.find((m: any) => m.id === mvp.paymentMethod.id);
    check('payment method listed', Boolean(method), true);
    if (method) {
      check('payment method name', method.name, mvp.paymentMethod.name);
      check('payment method active', method.is_active, mvp.paymentMethod.active);
      check('payment method sort_order', method.sort_order, mvp.paymentMethod.sortOrder);
      check('payment method used once', method.usage_count, 1);
    }
    check('deleted payment method absent', methods.some((m: any) => m.id === mvp.deletedPaymentMethodID), false);

    const bill = (await get(`/api/bills/${mvp.billID}`)).bill;
    check('bill status', bill.payment_status, 'paid');
    let lines = bill.payment_details;
    if (typeof lines === 'string') lines = JSON.parse(lines);
    if (!Array.isArray(lines)) lines = [lines];
    const line = lines.find((l: any) => l.method === mvp.paymentMethod.name);
    check('bill payment line uses custom method', Boolean(line), true);
    if (line) {
      check('bill payment method_id', line.payment_method_id, mvp.paymentMethod.id);
      check('bill payment amount', line.amount, mvp.billTotal);
    }
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe catalog round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe catalog round-trip passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
