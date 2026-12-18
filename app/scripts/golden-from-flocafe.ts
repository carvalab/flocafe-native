// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx app/scripts/golden-from-flocafe.ts
// Computes expected order totals with FloCafe's original TS (c71c7e10).
// Reads products and prices from FloCafe's flo.db (read only).
import fs from 'node:fs';
import path from 'node:path';
import { DatabaseSync } from 'node:sqlite';

async function main() {

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
if (!fs.existsSync(path.join(APP, 'money.ts'))) throw new Error(`APP_DIR wrong: ${APP}`);

const tax = await import(`${FLO}/main/services/tax.ts`);
const taxEngine = await import(`${FLO}/main/services/tax-engine.ts`);
const charges = await import(`${FLO}/shared/charges.ts`);
const countries = await import(`${FLO}/main/countries.ts`);

const db = new DatabaseSync(path.join(FLO, 'flo.db'), { readOnly: true });
const productRows = db.prepare('SELECT id, name, price FROM products WHERE is_active = 1').all() as Array<{ id: string; name: string; price: number }>;
const products = new Map(productRows.map((p) => [p.id, p]));

function P(id: string, quantity: number, extra: Record<string, unknown> = {}) {
  const row = products.get(id);
  if (!row) throw new Error(`unknown product ${id}`);
  return { productId: id, name: row.name, unitPrice: Number(row.price), quantity, ...extra };
}

const packs: Record<string, unknown> = {};
for (const name of ['generic', 'community-japan', 'community-united-states', 'community-ghana', 'community-france']) {
  packs[name] = JSON.parse(fs.readFileSync(path.join(APP, 'testdata/packs', `${name}.json`), 'utf8'));
}

const svc10 = { id: 'service_charge', name: 'Service charge', type: 'percentage', value: 10, calculation_basis: 'net', order_types: ['dine_in', 'takeaway'], is_optional: false, is_default_active: true, is_active: true };
const pkg20 = { id: 'packaging_charge', name: 'Packaging', type: 'fixed', value: 20, calculation_basis: 'gross', order_types: ['dine_in', 'takeaway'], is_optional: false, is_default_active: true, is_active: true };
const svc5 = { ...svc10, value: 5 };

const cases = [
  { id: 'no-tax-2qty', pack: 'generic', tenant: { country: 'IN', business_type: 'restaurant', state_code: '', currency: 'INR', taxes_enabled: false }, orderType: 'dine_in', items: [P('prod-demo-butter-chicken', 2)] },
  { id: 'exclusive-us-lines', pack: 'community-united-states', tenant: { country: 'US', business_type: 'restaurant', state_code: '', currency: 'USD', taxes_enabled: true }, orderType: 'dine_in', items: [P('prod-demo-chicken-wings', 1, { taxCategoryId: 'standard' }), P('prod-demo-dal-makhani', 1, { taxCategoryId: 'standard' })] },
  { id: 'inclusive-france-qty2', pack: 'community-france', tenant: { country: 'FR', business_type: 'restaurant', state_code: '', currency: 'EUR', taxes_enabled: true }, orderType: 'dine_in', items: [P('prod-demo-paneer-tikka', 1, { taxCategoryId: 'standard' }), P('prod-demo-gulab-jamun', 2, { taxCategoryId: 'standard' })] },
  { id: 'item-discount-exclusive-us', pack: 'community-united-states', tenant: { country: 'US', business_type: 'restaurant', state_code: '', currency: 'USD', taxes_enabled: true }, orderType: 'takeaway', items: [P('prod-demo-paneer-tikka', 2, { taxCategoryId: 'standard', itemDiscount: 90 }), P('prod-demo-cola', 1, { taxCategoryId: 'standard' })] },
  { id: 'order-pct-discount-jpy-0dec', pack: 'community-japan', tenant: { country: 'JP', business_type: 'restaurant', state_code: '', currency: 'JPY', taxes_enabled: true }, orderType: 'dine_in', items: [P('prod-demo-butter-chicken', 1, { taxCategoryId: 'standard' }), P('prod-demo-lemon-soda', 2, { taxCategoryId: 'standard' })], orderDiscount: { type: 'percentage', value: 10 } },
  { id: 'flat-discount-ghana-compound-charges', pack: 'community-ghana', tenant: { country: 'GH', business_type: 'restaurant', state_code: '', currency: 'GHS', taxes_enabled: true }, orderType: 'takeaway', items: [P('prod-demo-jeera-rice', 3, { taxCategoryId: 'standard' }), P('prod-demo-cola', 1, { taxCategoryId: 'standard' })], orderDiscount: { type: 'flat', value: 50 }, chargeDefinitions: [svc10, pkg20], chargeTaxCategories: { service_charge: { categoryId: 'service_charge' }, packaging: { categoryId: 'packaging' } } },
  { id: 'charges-taxed-inclusive-france', pack: 'community-france', tenant: { country: 'FR', business_type: 'restaurant', state_code: '', currency: 'EUR', taxes_enabled: true }, orderType: 'dine_in', items: [P('prod-demo-paneer-tikka', 2, { taxCategoryId: 'standard' })], chargeDefinitions: [svc10, pkg20], chargeTaxCategories: { service_charge: { categoryId: 'service_charge' }, packaging: { categoryId: 'packaging' } } },
  { id: 'item-order-discount-jpy-charges', pack: 'community-japan', tenant: { country: 'JP', business_type: 'restaurant', state_code: '', currency: 'JPY', taxes_enabled: true }, orderType: 'dine_in', items: [P('prod-demo-gulab-jamun', 2, { taxCategoryId: 'standard', itemDiscount: 10 }), P('prod-demo-cola', 1, { taxCategoryId: 'takeaway' })], orderDiscount: { type: 'percentage', value: 5 }, chargeDefinitions: [svc5], chargeTaxCategories: { service_charge: { categoryId: 'service_charge' } } },
  { id: 'mixed-behavior-france', pack: 'community-france', tenant: { country: 'FR', business_type: 'restaurant', state_code: '', currency: 'EUR', taxes_enabled: true }, orderType: 'takeaway', items: [P('prod-demo-paneer-tikka', 1, { taxCategoryId: 'standard', taxBehavior: 'inclusive' }), P('prod-demo-chicken-wings', 1, { taxCategoryId: 'standard', taxBehavior: 'exclusive' })], chargeDefinitions: [pkg20], chargeTaxCategories: { packaging: { categoryId: 'packaging' } } },
  { id: 'exempt-line-us', pack: 'community-united-states', tenant: { country: 'US', business_type: 'restaurant', state_code: '', currency: 'USD', taxes_enabled: true }, orderType: 'takeaway', items: [P('prod-demo-dal-makhani', 1, { taxCategoryId: 'standard', taxBehavior: 'exempt' })], orderDiscount: { type: 'percentage', value: 50 } },
];

function expected(c: any) {
  const tenant = c.tenant;
  const currency = tenant.currency;
  const decimals = countries.getCurrencyFractionDigits(currency);
  const minorFactor = countries.getCurrencyMinorUnitFactor(currency);
  const pack = packs[c.pack];
  let subtotal = 0;
  const prepared = c.items.map((item: any, idx: number) => {
    const gross = item.unitPrice * item.quantity;
    const itemDiscount = Math.max(0, item.itemDiscount || 0);
    const lineSubtotal = Math.max(0, gross - itemDiscount);
    subtotal += lineSubtotal;
    return { item, lineId: `line-${String(idx + 1).padStart(4, '0')}`, itemDiscount, lineSubtotal };
  });
  subtotal = Number(subtotal.toFixed(10));
  let orderDiscount = 0;
  if (c.orderDiscount && subtotal > 0) {
    const v = Number(c.orderDiscount.value) || 0;
    orderDiscount = c.orderDiscount.type === 'percentage' && v > 0
      ? Math.min(subtotal, Number(((subtotal * v) / 100).toFixed(decimals)))
      : Math.min(subtotal, Number(v.toFixed(decimals)));
  }
  const discountedSubtotal = Math.max(0, subtotal - orderDiscount);
  const appliedCharges = charges.calculateAppliedCharges({ definitions: c.chargeDefinitions || [], orderType: c.orderType, subtotal, discountAmount: orderDiscount, currencyDecimals: decimals });
  const columns = charges.toStandardChargeColumns(appliedCharges, decimals);
  const cc = c.chargeTaxCategories || {};
  const chargeContext = {
    service_charge: columns.service_charge,
    packaging_charge: columns.packaging_charge,
    delivery_charge: 0,
    packaging_tax_category_id: cc.packaging?.categoryId || null,
    delivery_tax_category_id: cc.delivery?.categoryId || null,
    service_charge_tax_category_id: cc.service_charge?.categoryId || null,
  };
  const { itemResults, chargeTaxes } = tax.calculateDocumentTaxes(tenant, {
    items: prepared.map((line: any) => ({
      lineId: line.lineId,
      product: { id: line.item.productId, name: line.item.name, price: line.item.unitPrice, tax_type: line.item.taxBehavior || 'country_default', tax_rate: 0, tax_category_id: line.item.taxCategoryId || undefined, tax_behavior: line.item.taxBehavior || 'country_default' },
      taxableAmount: line.lineSubtotal,
    })),
    chargeContext,
    customer: null,
    packOverride: pack,
  });
  const taxRatio = tax.computeDiscountTaxRatio(discountedSubtotal, subtotal);
  const rolled = tax.rollupOrderTaxes({
    items: itemResults.map((r: any, idx: number) => ({ taxAmount: r.tax_amount, taxType: r.tax_type, breakdown: r.tax_breakdown, snapshot: r.tax_snapshot, lineIdOverride: prepared[idx].lineId })),
    chargeTaxes, currency, decimals, minorFactor, itemTaxRatio: taxRatio, taxesEnabled: tenant.taxes_enabled,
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
    subtotal,
    appliedCharges,
    chargesBreakdown: JSON.stringify(appliedCharges),
    serviceCharge: columns.service_charge,
    packagingCharge: columns.packaging_charge,
    otherCharges: columns.other_charges,
    orderDiscount,
    discountedSubtotal,
    chargeTaxAmount: chargeTaxes.taxAmount,
    taxAmount: rolled.taxRollup.taxAmount,
    exclusiveTaxAmount: rolled.taxRollup.exclusiveTaxAmount,
    taxBreakdown: tax.aggregateTaxBreakdown(rolled.taxRollup.breakdowns, minorFactor),
    preRoundTotal,
    total,
    roundOff: payable.adjustment,
    payableTotal: payable.total,
  };
}

const out = {
  source: 'FloCafe c71c7e10 via app/scripts/golden-from-flocafe.ts',
  dbUserVersion: (db.prepare('PRAGMA user_version').get() as any).user_version,
  cases: cases.map((c) => ({ ...c, expected: expected(c) })),
};
fs.writeFileSync(path.join(APP, 'testdata/golden.json'), JSON.stringify(out, null, 2) + '\n');
console.log(`wrote ${out.cases.length} cases, db user_version ${out.dbUserVersion}`);
for (const c of out.cases) console.log(c.id, 'total', c.expected.total, 'tax', c.expected.taxAmount, 'roundOff', c.expected.roundOff);
}
main().catch((e) => { console.error(e); process.exit(1); });
