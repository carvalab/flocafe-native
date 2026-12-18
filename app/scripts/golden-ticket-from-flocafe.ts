// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx app/scripts/golden-ticket-from-flocafe.ts
// Renders the ticket fixture with FloCafe's classic renderer (c71c7e10).
import fs from 'node:fs';
import path from 'node:path';

const CODE_PAGES = ['cp437', 'cp850', 'cp858', 'windows1252'];

// Same bill as the ASCII fixture: 5 x 100 = 500 subtotal, 7.5% tax = 37.50,
// so the line totals (107.50 each) add up to the bill total of 537.50.
const ACCENTED_ITEMS = [
  ['Café con leche', 100, 107.5],
  ['Crème brûlée', 100, 107.5],
  ['Niño ½', 100, 107.5],
  ['Straße', 100, 107.5],
  ['Ørsted €', 100, 107.5],
];

async function main() {
  const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
  const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
  const classic = await import(`${FLO}/main/printers/document-classic.ts`);
  const caps = await import(`${FLO}/shared/print/thermal-capabilities.ts`);
  const fixture = JSON.parse(fs.readFileSync(path.join(APP, 'testdata/ticket-fixture.json'), 'utf8'));

  // Existing ASCII ticket golden (generic ASCII capabilities).
  const result = classic.renderClassicReceiptViaDocument(
    fixture.order,
    fixture.bill,
    fixture.business,
    fixture.options,
  );
  const out = {
    source: 'FloCafe c71c7e10 renderClassicReceiptViaDocument via app/scripts/golden-ticket-from-flocafe.ts',
    lines: result.lines,
    bytesBase64: Buffer.from(result.data).toString('base64'),
    warnings: result.warnings,
  };
  fs.writeFileSync(path.join(APP, 'testdata/golden-ticket.json'), JSON.stringify(out, null, 2) + '\n');
  console.log('ascii lines:', result.lines.length, 'bytes:', result.data.length, 'warnings:', result.warnings.length);

  // Accented ticket fixture: same bill, accented item and business names.
  const accented = JSON.parse(JSON.stringify(fixture));
  accented.business.name = 'Café Muñoz';
  accented.order.items = ACCENTED_ITEMS.map(([name, unit, total]) => ({
    product_name: name,
    quantity: 1,
    unit_price: unit,
    total,
    status: 'pending',
  }));
  delete accented.options.codePage;
  fs.writeFileSync(
    path.join(APP, 'testdata/ticket-fixture-accented.json'),
    JSON.stringify(accented, null, 2) + '\n',
  );

  const goldens: Record<string, unknown> = {};
  for (const page of CODE_PAGES) {
    const capabilities = {
      ...caps.LATIN_THERMAL_CAPABILITIES,
      encoding: {
        codePages: [page, ...CODE_PAGES.filter((p) => p !== page), 'ascii'],
        preferredCodePage: page,
      },
    };
    const accentedResult = classic.renderClassicReceiptViaDocument(
      accented.order,
      accented.bill,
      accented.business,
      { ...accented.options, capabilities },
    );
    goldens[page] = {
      lines: accentedResult.lines,
      bytesBase64: Buffer.from(accentedResult.data).toString('base64'),
      warnings: accentedResult.warnings,
    };
    console.log(page, 'lines:', accentedResult.lines.length, 'bytes:', accentedResult.data.length, 'warnings:', accentedResult.warnings.length);
  }
  fs.writeFileSync(
    path.join(APP, 'testdata/golden-ticket-accented.json'),
    JSON.stringify({
      source: 'FloCafe c71c7e10 renderClassicReceiptViaDocument with LATIN_THERMAL_CAPABILITIES via app/scripts/golden-ticket-from-flocafe.ts',
      codePages: goldens,
    }, null, 2) + '\n',
  );

  // Receipt with a variant heading and add-on rows (priced, quantity 2, free).
  const addonsFixture = JSON.parse(JSON.stringify(fixture));
  addonsFixture.order.items = [
    {
      product_name: 'Butter Chicken',
      quantity: 2,
      unit_price: 320,
      total: 740,
      status: 'pending',
      variant_selection: { id: 'var-bc-large', name: 'Large', price: 320, sku: 'BC-L' },
      addons: [
        { id: 'ad-gravy', name: 'Extra gravy', price: 20, quantity: 1 },
        { id: 'ad-cheese', name: 'Cheese', price: 15, quantity: 2 },
        { id: 'ad-free', name: 'Napkins', price: 0, quantity: 1 },
      ],
    },
    {
      product_name: 'Cola',
      quantity: 1,
      unit_price: 60,
      total: 60,
      status: 'pending',
      variant_selection: null,
      addons: [],
    },
    {
      product_name: 'Paneer Tikka',
      quantity: 1,
      unit_price: 180,
      total: 205,
      status: 'pending',
      variant_selection: { id: 'var-pt-half', name: 'Half', price: 180, sku: null },
      addons: [{ id: 'ad-sauce', name: 'Extra roasted garlic butter sauce', price: 25, quantity: 1 }],
    },
  ];
  addonsFixture.bill = {
    ...fixture.bill,
    subtotal: 1005,
    tax_amount: 0,
    total: 1005,
    tax_breakdown: '[]',
    payment_details: JSON.stringify([{ method: 'cash', amount: 1005, tendered_amount: 1100, change_amount: 95, timestamp: '2026-12-16 14:05:00' }]),
  };
  fs.writeFileSync(
    path.join(APP, 'testdata/ticket-fixture-addons.json'),
    JSON.stringify(addonsFixture, null, 2) + '\n',
  );
  const addonsResult = classic.renderClassicReceiptViaDocument(
    addonsFixture.order,
    addonsFixture.bill,
    addonsFixture.business,
    addonsFixture.options,
  );
  fs.writeFileSync(
    path.join(APP, 'testdata/golden-ticket-addons.json'),
    JSON.stringify({
      source: 'FloCafe c71c7e10 renderClassicReceiptViaDocument with variant and add-ons via app/scripts/golden-ticket-from-flocafe.ts',
      lines: addonsResult.lines,
      bytesBase64: Buffer.from(addonsResult.data).toString('base64'),
      warnings: addonsResult.warnings,
    }, null, 2) + '\n',
  );
  console.log('addons lines:', addonsResult.lines.length, 'bytes:', addonsResult.data.length, 'warnings:', addonsResult.warnings.length);
}
main().catch((e) => { console.error(e); process.exit(1); });
