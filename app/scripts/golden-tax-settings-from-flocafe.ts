// Run from the FloCafe checkout (FLOCAFE_DIR): APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-tax-settings-from-flocafe.ts
// Builds a manual tax pack and computes order tax with FloCafe's own routes and
// tax code (c71c7e10). Writes app/testdata/golden-tax-settings.json.
import fs from 'node:fs';
import path from 'node:path';
import os from 'node:os';
import Module from 'node:module';
import { createRequire } from 'node:module';

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
if (!fs.existsSync(path.join(APP, 'testdata/packs'))) throw new Error(`APP_DIR wrong: ${APP}`);

const testDir = fs.mkdtempSync(path.join(os.tmpdir(), 'flo-golden-tax-settings-'));
const originalLoad = (Module as any)._load;
(Module as any)._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => testDir, getVersion: () => 'golden' } };
  }
  return originalLoad.apply(this, arguments as any);
};
const require = createRequire(import.meta.url);
const setup = require(`${FLO}/tests/helpers/test-setup.ts`);
const { taxPackRoutes } = require(`${FLO}/main/routes/tax-packs.ts`);
const { settingsRoutes } = require(`${FLO}/main/routes/settings.ts`);
const tax = require(`${FLO}/main/services/tax.ts`);
const taxEngine = require(`${FLO}/main/services/tax-engine.ts`);
const charges = require(`${FLO}/shared/charges.ts`);
const countries = require(`${FLO}/main/countries.ts`);

const svc10 = { id: 'service_charge', name: 'Service charge', type: 'percentage', value: 10, calculation_basis: 'net', order_types: ['dine_in', 'takeaway'], is_optional: false, is_default_active: true, is_active: true };
const pkg20 = { id: 'packaging_charge', name: 'Packaging', type: 'fixed', value: 20, calculation_basis: 'gross', order_types: ['dine_in', 'takeaway'], is_optional: false, is_default_active: true, is_active: true };

async function main() {
  const db = setup.initTestDb();
  const { authHeader } = setup.seedOwnerUser(db);
  const app = setup.createApp({ '/api/tax-packs': taxPackRoutes, '/api/settings': settingsRoutes });
  const { baseUrl, server } = await setup.startServer(app);
  const setSetting = (key: string, value: string) =>
    db.prepare("INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now')) ON CONFLICT(key) DO UPDATE SET value = excluded.value").run(key, value);
  setSetting('country', 'IN');
  setSetting('currency', 'INR');
  setSetting('business_type', 'restaurant');
  try {
    const body = {
      inclusive: false,
      categories: [
        { tempId: 'g1', label: 'Standard', components: [
          { label: 'GST', type: 'percent', value: '10' },
          { label: 'Levy', type: 'fixed', value: '2' },
        ] },
        { tempId: 'g2', label: 'Reduced', components: [{ label: '', type: 'percent', value: '5' }] },
      ],
      defaultProductCategoryTempId: 'g1',
      packagingCategoryTempId: 'g1',
      deliveryCategoryTempId: 'g2',
      serviceChargeCategoryTempId: 'g1',
    };
    const saved = await setup.api(baseUrl, '/api/tax-packs/manual-config', { method: 'POST', body, headers: authHeader });
    if (saved.status !== 200) throw new Error(`manual-config ${saved.status} ${JSON.stringify(saved.data)}`);
    const detail = await setup.api(baseUrl, '/api/tax-packs/manual-in', { headers: authHeader });
    if (detail.status !== 200) throw new Error(`detail ${detail.status} ${JSON.stringify(detail.data)}`);
    const pack = detail.data.active_version.definition;

    const tenant = { country: 'IN', business_type: 'restaurant', state_code: '', currency: 'INR', taxes_enabled: true };
    const item = (id: string, name: string, unitPrice: number, quantity: number, taxCategoryId: string, extra: Record<string, unknown> = {}) =>
      ({ productId: id, name, unitPrice, quantity, taxCategoryId, ...extra });
    const cases = [
      { id: 'manual-standard-two-line', orderType: 'dine_in', items: [item('p1', 'Paneer', 100, 2, 'standard')] },
      { id: 'manual-override-reduced', orderType: 'dine_in', items: [item('p2', 'Cola', 100, 1, 'standard', { merchantCategoryId: 'reduced' })] },
      { id: 'manual-inclusive-fixed-levy', orderType: 'dine_in', items: [item('p3', 'Tea', 112, 1, 'standard', { taxBehavior: 'inclusive' })] },
      { id: 'manual-charges-mixed-categories', orderType: 'takeaway', items: [item('p4', 'Thali', 200, 1, 'reduced', { merchantCategoryId: 'reduced' })], chargeDefinitions: [svc10, pkg20], chargeTaxCategories: { service_charge: { categoryId: 'standard' }, packaging: { categoryId: 'reduced' } } },
      { id: 'manual-order-discount-standard', orderType: 'dine_in', items: [item('p5', 'Curry', 100, 2, 'standard')], orderDiscount: { type: 'percentage', value: 10 } },
    ];

    function expected(c: any) {
      const currency = tenant.currency;
      const decimals = countries.getCurrencyFractionDigits(currency);
      const minorFactor = countries.getCurrencyMinorUnitFactor(currency);
      let subtotal = 0;
      const prepared = c.items.map((it: any, idx: number) => {
        const lineSubtotal = Math.max(0, it.unitPrice * it.quantity - (it.itemDiscount || 0));
        subtotal += lineSubtotal;
        return { item: it, lineId: `line-${String(idx + 1).padStart(4, '0')}`, lineSubtotal, itemDiscount: it.itemDiscount || 0 };
      });
      subtotal = Number(subtotal.toFixed(10));
      let orderDiscount = 0;
      if (c.orderDiscount && subtotal > 0) {
        const v = Number(c.orderDiscount.value) || 0;
        orderDiscount = c.orderDiscount.type === 'percentage'
          ? Math.min(subtotal, Number(((subtotal * v) / 100).toFixed(decimals)))
          : Math.min(subtotal, Number(v.toFixed(decimals)));
      }
      const discountedSubtotal = Math.max(0, subtotal - orderDiscount);
      const appliedCharges = charges.calculateAppliedCharges({ definitions: c.chargeDefinitions || [], orderType: c.orderType, subtotal, discountAmount: orderDiscount, currencyDecimals: decimals });
      const columns = charges.toStandardChargeColumns(appliedCharges, decimals);
      const cc = c.chargeTaxCategories || {};
      const chargeContext = {
        service_charge: columns.service_charge, packaging_charge: columns.packaging_charge, delivery_charge: 0,
        packaging_tax_category_id: cc.packaging?.categoryId || null,
        delivery_tax_category_id: cc.delivery?.categoryId || null,
        service_charge_tax_category_id: cc.service_charge?.categoryId || null,
      };
      // FloCafe calculateDocumentTaxes applies a product override as
      // merchantCategoryId; with packOverride it reads no DB rows, so pass the
      // override category as the product category (same engine result).
      const { itemResults, chargeTaxes } = tax.calculateDocumentTaxes(tenant, {
        items: prepared.map((line: any) => ({
          lineId: line.lineId,
          product: {
            id: line.item.productId, name: line.item.name, price: line.item.unitPrice,
            tax_type: line.item.taxBehavior || 'country_default', tax_rate: 0,
            tax_category_id: line.item.merchantCategoryId || line.item.taxCategoryId,
            tax_behavior: line.item.taxBehavior || 'country_default',
          },
          taxableAmount: line.lineSubtotal,
        })),
        chargeContext, customer: null, packOverride: pack,
      });
      const taxRatio = tax.computeDiscountTaxRatio(discountedSubtotal, subtotal);
      const rolled = tax.rollupOrderTaxes({
        items: itemResults.map((r: any, idx: number) => ({ taxAmount: r.tax_amount, taxType: r.tax_type, breakdown: r.tax_breakdown, snapshot: r.tax_snapshot, lineIdOverride: prepared[idx].lineId })),
        chargeTaxes, currency, decimals, minorFactor, itemTaxRatio: taxRatio, taxesEnabled: true,
      });
      const preRoundTotal = Number((discountedSubtotal + rolled.taxRollup.exclusiveTaxAmount + columns.service_charge + columns.packaging_charge + columns.other_charges).toFixed(10));
      const total = Number(preRoundTotal.toFixed(decimals));
      const payable = taxEngine.applyPayableRounding(total, pack, currency);
      return {
        decimals,
        items: prepared.map((line: any, idx: number) => {
          const r = itemResults[idx];
          const scaledTax = Number((Number(r.tax_amount || 0) * taxRatio.toNumber()).toFixed(decimals));
          const itemTotal = Number((line.lineSubtotal + (r.tax_type === 'inclusive' ? 0 : scaledTax)).toFixed(decimals));
          return { lineId: line.lineId, productId: line.item.productId, name: line.item.name, unitPrice: line.item.unitPrice, quantity: line.item.quantity, itemDiscount: line.itemDiscount, subtotal: line.lineSubtotal, taxAmount: scaledTax, taxType: r.tax_type, taxBreakdown: r.tax_breakdown, total: itemTotal };
        }),
        subtotal, appliedCharges,
        serviceCharge: columns.service_charge, packagingCharge: columns.packaging_charge, otherCharges: columns.other_charges,
        orderDiscount, discountedSubtotal,
        chargeTaxAmount: chargeTaxes.taxAmount,
        taxAmount: rolled.taxRollup.taxAmount, exclusiveTaxAmount: rolled.taxRollup.exclusiveTaxAmount,
        taxBreakdown: tax.aggregateTaxBreakdown(rolled.taxRollup.breakdowns, minorFactor),
        preRoundTotal, total, roundOff: payable.adjustment, payableTotal: payable.total,
      };
    }

    const out = {
      source: 'FloCafe c71c7e10 via app/scripts/golden-tax-settings-from-flocafe.ts',
      pack,
      cases: cases.map((c) => ({ ...c, expected: expected(c) })),
    };
    fs.writeFileSync(path.join(APP, 'testdata/golden-tax-settings.json'), JSON.stringify(out, null, 2) + '\n');
    console.log(`wrote ${out.cases.length} manual tax cases`);
    for (const c of out.cases) console.log(c.id, 'total', c.expected.total, 'tax', c.expected.taxAmount, 'roundOff', c.expected.roundOff);
  } finally {
    server.close();
  }
}
main().catch((e) => { console.error(e); process.exit(1); });
