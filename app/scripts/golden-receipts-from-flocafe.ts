// Run from the FloCafe checkout (FLOCAFE_DIR):
//   APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-receipts-from-flocafe.ts
// Renders receipt feature fixtures with FloCafe's classic renderer
// (main/printers/document-classic.ts) and writes testdata/receipts-fixture.json
// and testdata/golden-receipts.json.
import fs from 'node:fs';
import path from 'node:path';

const PAGES = ['cp437', 'cp850', 'cp858', 'windows1252'];

const OPTIONS = {
  columns: 48,
  language: 'en',
  isReprint: false,
  useUnicode: false,
  arabicShaping: false,
  cutMode: 'partial',
  codePage: 'ascii',
};

const BASE_BUSINESS = {
  name: 'Demo Cafe',
  address: '12 Main St',
  phone: '+91 98765 43210',
  country: 'IN',
  currency: 'INR',
  timezone: 'Asia/Kolkata',
  trim_decimals: false,
  show_name: true,
  show_address: true,
  show_phone: true,
  show_tax_id: false,
  show_tax_breakdown: true,
  show_table_number: true,
  show_customer_name: true,
  show_customer_phone: true,
  show_large_order_number: true,
  customer_name: 'Asha Rao',
  customer_phone: '+91 98765 43210',
};

function billCase(overrides: Record<string, any>) {
  const business = { ...BASE_BUSINESS, ...(overrides.business || {}) };
  const options = { ...OPTIONS, ...(overrides.options || {}) };
  return {
    id: overrides.id,
    order: overrides.order,
    bill: overrides.bill,
    business,
    options,
  };
}

const ITEMS_760 = [
  { product_name: 'Butter Chicken', quantity: 2, unit_price: 320, total: 640, status: 'pending' },
  { product_name: 'Garlic Naan', quantity: 2, unit_price: 60, total: 120, status: 'pending' },
];

const CASES = [
  billCase({
    id: 'inr-features',
    order: {
      order_number: 'ORD-20261218-0001',
      created_at: '2026-12-18 11:55:46',
      type: 'dine_in',
      table: { name: '4' },
      items: ITEMS_760,
    },
    bill: {
      bill_number: 'INV-20261218-0001',
      subtotal: 760,
      discount_amount: 0,
      tax_amount: 38,
      total: 874,
      service_charge: 76,
      packaging_charge: 0,
      delivery_charge: 0,
      tax_breakdown: JSON.stringify([
        { title: 'CGST', rate: 2.5, amount: 19 },
        { title: 'SGST', rate: 2.5, amount: 19 },
      ]),
      tax_snapshot: null,
      payment_details: JSON.stringify([
        { method: 'cash', amount: 874, tendered_amount: 900, change_amount: 26, timestamp: '2026-12-18 11:56:00' },
      ]),
    },
  }),
  billCase({
    id: 'usd-exact-cash',
    order: {
      order_number: 'ORD-20261218-0002',
      created_at: '2026-12-18 12:25:46',
      type: 'takeaway',
      table: { name: '' },
      items: ITEMS_760,
    },
    bill: {
      bill_number: 'INV-20261218-0002',
      subtotal: 760,
      discount_amount: 0,
      tax_amount: 57,
      total: 817,
      service_charge: 0,
      packaging_charge: 0,
      delivery_charge: 0,
      tax_breakdown: JSON.stringify([{ title: 'Sales Tax', rate: 7.5, amount: 57 }]),
      tax_snapshot: null,
      payment_details: JSON.stringify([
        { method: 'cash', amount: 817, tendered_amount: 817, change_amount: 0, timestamp: '2026-12-18 12:26:00' },
      ]),
    },
    business: {
      country: 'US',
      currency: 'USD',
      timezone: 'America/New_York',
      phone: '+1 555 0100',
      customer_name: 'John Doe',
      customer_phone: '+1 555 0199',
      show_table_number: true,
    },
  }),
  billCase({
    id: 'eur-de',
    order: {
      order_number: 'ORD-20261218-0003',
      created_at: '2026-12-18 12:25:46',
      type: 'dine_in',
      table: { name: '7' },
      items: [
        { product_name: 'Schnitzel', quantity: 2, unit_price: 100, total: 200, status: 'pending' },
        { product_name: 'Apfelschorle', quantity: 1, unit_price: 50, total: 50, status: 'pending' },
      ],
    },
    bill: {
      bill_number: 'INV-20261218-0003',
      subtotal: 250,
      discount_amount: 0,
      tax_amount: 47.5,
      total: 322.5,
      service_charge: 25,
      packaging_charge: 0,
      delivery_charge: 0,
      tax_breakdown: JSON.stringify([{ title: 'VAT', rate: 19, amount: 47.5 }]),
      tax_snapshot: null,
      payment_details: JSON.stringify([
        { method: 'cash', amount: 322.5, tendered_amount: 350, change_amount: 27.5, timestamp: '2026-12-18 12:26:00' },
      ]),
    },
    business: {
      country: 'DE',
      currency: 'EUR',
      timezone: 'Europe/Berlin',
      phone: '+49 30 123456',
      customer_name: 'Lena Meyer',
      customer_phone: '+49 170 1234567',
    },
  }),
  billCase({
    id: 'gbp-gb',
    order: {
      order_number: 'ORD-20261218-0004',
      created_at: '2026-12-18 12:25:46',
      type: 'dine_in',
      table: { name: '2' },
      items: [
        { product_name: 'Fish and Chips', quantity: 2, unit_price: 150, total: 300, status: 'pending' },
        { product_name: 'Tea', quantity: 2, unit_price: 50, total: 100, status: 'pending' },
      ],
    },
    bill: {
      bill_number: 'INV-20261218-0004',
      subtotal: 400,
      discount_amount: 0,
      tax_amount: 80,
      total: 480,
      service_charge: 0,
      packaging_charge: 0,
      delivery_charge: 0,
      tax_breakdown: JSON.stringify([{ title: 'VAT', rate: 20, amount: 80 }]),
      tax_snapshot: null,
      payment_details: JSON.stringify([
        { method: 'cash', amount: 480, tendered_amount: 500, change_amount: 20, timestamp: '2026-12-18 12:26:00' },
      ]),
    },
    business: {
      country: 'GB',
      currency: 'GBP',
      timezone: 'Europe/London',
      phone: '+44 20 7946 0000',
      customer_name: 'Oliver Smith',
      customer_phone: '+44 7700 900123',
    },
  }),
  billCase({
    id: 'jpy-jp',
    order: {
      order_number: 'ORD-20261218-0005',
      created_at: '2026-12-18 12:25:46',
      type: 'dine_in',
      table: { name: '3' },
      items: [
        { product_name: 'Ramen', quantity: 2, unit_price: 400, total: 800, status: 'pending' },
        { product_name: 'Green Tea', quantity: 2, unit_price: 100, total: 200, status: 'pending' },
      ],
    },
    bill: {
      bill_number: 'INV-20261218-0005',
      subtotal: 1000,
      discount_amount: 0,
      tax_amount: 100,
      total: 1100,
      service_charge: 0,
      packaging_charge: 0,
      delivery_charge: 0,
      tax_breakdown: JSON.stringify([{ title: 'Consumption Tax', rate: 10, amount: 100 }]),
      tax_snapshot: null,
      payment_details: JSON.stringify([
        { method: 'cash', amount: 1100, tendered_amount: 2000, change_amount: 900, timestamp: '2026-12-18 12:26:00' },
      ]),
    },
    business: {
      country: 'JP',
      currency: 'JPY',
      timezone: 'Asia/Tokyo',
      phone: '+81 3 1234 5678',
      customer_name: 'Yuki Tanaka',
      customer_phone: '+81 90 1234 5678',
    },
  }),
  billCase({
    id: 'aed-ae',
    order: {
      order_number: 'ORD-20261218-0006',
      created_at: '2026-12-18 12:25:46',
      type: 'dine_in',
      table: { name: '6' },
      items: [
        { product_name: 'Shawarma', quantity: 2, unit_price: 60, total: 120, status: 'pending' },
        { product_name: 'Hummus', quantity: 2, unit_price: 40, total: 80, status: 'pending' },
      ],
    },
    bill: {
      bill_number: 'INV-20261218-0006',
      subtotal: 200,
      discount_amount: 0,
      tax_amount: 10,
      total: 230,
      service_charge: 20,
      packaging_charge: 0,
      delivery_charge: 0,
      tax_breakdown: JSON.stringify([{ title: 'VAT', rate: 5, amount: 10 }]),
      tax_snapshot: null,
      payment_details: JSON.stringify([
        { method: 'cash', amount: 230, tendered_amount: 250, change_amount: 20, timestamp: '2026-12-18 12:26:00' },
      ]),
    },
    business: {
      country: 'AE',
      currency: 'AED',
      timezone: 'Asia/Dubai',
      phone: '+971 4 123 4567',
      customer_name: 'Omar Ali',
      customer_phone: '+971 50 123 4567',
    },
  }),
  billCase({
    id: 'usd-customer-off',
    order: {
      order_number: 'ORD-20261218-0007',
      created_at: '2026-12-18 12:25:46',
      type: 'takeaway',
      table: { name: '' },
      items: ITEMS_760,
    },
    bill: {
      bill_number: 'INV-20261218-0007',
      subtotal: 760,
      discount_amount: 10,
      tax_amount: 57,
      total: 807,
      service_charge: 0,
      packaging_charge: 0,
      delivery_charge: 0,
      tax_breakdown: JSON.stringify([{ title: 'Sales Tax', rate: 7.5, amount: 57 }]),
      tax_snapshot: null,
      payment_details: JSON.stringify([
        { method: 'cash', amount: 807, tendered_amount: 807, change_amount: 0, timestamp: '2026-12-18 12:26:00' },
      ]),
    },
    business: {
      country: 'US',
      currency: 'USD',
      timezone: 'America/New_York',
      phone: '+1 555 0100',
      customer_name: 'John Doe',
      customer_phone: '+1 555 0199',
      show_customer_name: false,
      show_customer_phone: false,
      show_large_order_number: false,
    },
  }),
  billCase({
    id: 'inr-cp437',
    order: {
      order_number: 'ORD-20261218-0008',
      created_at: '2026-12-18 11:55:46',
      type: 'dine_in',
      table: { name: '4' },
      items: ITEMS_760,
    },
    bill: {
      bill_number: 'INV-20261218-0008',
      subtotal: 760,
      discount_amount: 0,
      tax_amount: 38,
      total: 874,
      service_charge: 76,
      packaging_charge: 0,
      delivery_charge: 0,
      tax_breakdown: JSON.stringify([{ title: 'CGST', rate: 2.5, amount: 19 }]),
      tax_snapshot: null,
      payment_details: JSON.stringify([
        { method: 'cash', amount: 874, tendered_amount: 900, change_amount: 26, timestamp: '2026-12-18 11:56:00' },
      ]),
    },
    options: { codePage: 'cp437' },
  }),
];

async function main() {
  const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
  const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
  const classic = await import(`${FLO}/main/printers/document-classic.ts`);
  const caps = await import(`${FLO}/shared/print/thermal-capabilities.ts`);

  const goldens: Record<string, unknown> = {};
  for (const fx of CASES) {
    let options = fx.options;
    if (fx.options.codePage !== 'ascii') {
      const page = fx.options.codePage;
      options = {
        ...fx.options,
        capabilities: {
          ...caps.LATIN_THERMAL_CAPABILITIES,
          encoding: {
            codePages: [page, ...PAGES.filter((p) => p !== page), 'ascii'],
            preferredCodePage: page,
          },
        },
      };
    }
    const result = classic.renderClassicReceiptViaDocument(
      fx.order,
      fx.bill,
      fx.business,
      options,
    );
    goldens[fx.id] = {
      lines: result.lines,
      bytesBase64: Buffer.from(result.data).toString('base64'),
      warnings: result.warnings,
    };
    console.log(
      fx.id,
      'lines:',
      result.lines.length,
      'bytes:',
      result.data.length,
      'warnings:',
      result.warnings.length,
    );
  }

  fs.mkdirSync(path.join(APP, 'testdata'), { recursive: true });
  fs.writeFileSync(
    path.join(APP, 'testdata/receipts-fixture.json'),
    JSON.stringify(
      {
        source: 'fixtures used by app/scripts/golden-receipts-from-flocafe.ts',
        cases: CASES,
      },
      null,
      2,
    ) + '\n',
  );
  fs.writeFileSync(
    path.join(APP, 'testdata/golden-receipts.json'),
    JSON.stringify(
      {
        source:
          'FloCafe main/printers/document-classic.ts renderClassicReceiptViaDocument via app/scripts/golden-receipts-from-flocafe.ts',
        cases: goldens,
      },
      null,
      2,
    ) + '\n',
  );
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
