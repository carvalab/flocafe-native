// Run from the FloCafe checkout (FLOCAFE_DIR): APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-loyalty-ticket-from-flocafe.ts
// Renders a ticket with loyalty points through FloCafe's classic renderer.
import fs from 'node:fs';
import path from 'node:path';

async function main() {
  const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
  const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
  const classic = await import(`${FLO}/main/printers/document-classic.ts`);
  const fixture = JSON.parse(fs.readFileSync(path.join(APP, 'testdata/ticket-fixture.json'), 'utf8'));
  const loyalty = JSON.parse(JSON.stringify(fixture));
  // main/routes/printers.ts:1300-1308 passes the bill points into business.
  loyalty.business.points_earned = 12;
  loyalty.business.points_redeemed = 50;
  loyalty.business.points_balance = 62;
  loyalty.bill.total = 537.5;
  fs.writeFileSync(
    path.join(APP, 'testdata/ticket-fixture-loyalty.json'),
    JSON.stringify(loyalty, null, 2) + '\n',
  );
  const result = classic.renderClassicReceiptViaDocument(
    loyalty.order,
    loyalty.bill,
    loyalty.business,
    loyalty.options,
  );
  fs.writeFileSync(
    path.join(APP, 'testdata/golden-ticket-loyalty.json'),
    JSON.stringify({
      source: 'FloCafe c71c7e10 renderClassicReceiptViaDocument with points via app/scripts/golden-loyalty-ticket-from-flocafe.ts',
      lines: result.lines,
      bytesBase64: Buffer.from(result.data).toString('base64'),
      warnings: result.warnings,
    }, null, 2) + '\n',
  );
  console.log(result.lines.join('\n'));
  console.log('loyalty lines:', result.lines.length, 'bytes:', result.data.length, 'warnings:', result.warnings.length);
}
main().catch((e) => { console.error(e); process.exit(1); });
