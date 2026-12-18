// Run from the FloCafe checkout (FLOCAFE_DIR):
//   APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-money-format-from-flocafe.ts
// Runs FloCafe's own money formatters (main/printers/formatting-helpers.ts
// formatCurrency for receipts, main/countries.ts formatMoney for screens) and
// writes testdata/golden-money-format.json.
import fs from 'node:fs';
import path from 'node:path';

type Case = {
  id: string;
  amount: number;
  country: string;
  currency: string;
  symbol: string;
  trimDecimals: boolean;
};

const CASES: Case[] = [
  // India: details grouped 2-3-3 (en-IN locale, main/countries.ts:46).
  { id: 'in-lakh', amount: 100000, country: 'IN', currency: 'INR', symbol: '₹', trimDecimals: false },
  { id: 'in-crore', amount: 1234567.89, country: 'IN', currency: 'INR', symbol: '₹', trimDecimals: false },
  { id: 'in-two-lakh', amount: 123456.78, country: 'IN', currency: 'INR', symbol: '₹', trimDecimals: false },
  { id: 'in-ten-thousand', amount: 12345, country: 'IN', currency: 'INR', symbol: '₹', trimDecimals: false },
  { id: 'in-thousand', amount: 1000, country: 'IN', currency: 'INR', symbol: '₹', trimDecimals: false },
  { id: 'in-zero', amount: 0, country: 'IN', currency: 'INR', symbol: '₹', trimDecimals: false },
  { id: 'in-negative', amount: -123456.5, country: 'IN', currency: 'INR', symbol: '₹', trimDecimals: false },
  { id: 'in-trim-whole', amount: 100000, country: 'IN', currency: 'INR', symbol: '₹', trimDecimals: true },
  { id: 'in-trim-half', amount: 100000.5, country: 'IN', currency: 'INR', symbol: '₹', trimDecimals: true },
  // Western 3-digit grouping stays the same.
  { id: 'us-hundred-thousand', amount: 100000, country: 'US', currency: 'USD', symbol: '$', trimDecimals: false },
  { id: 'us-millions', amount: 1234567.89, country: 'US', currency: 'USD', symbol: '$', trimDecimals: false },
  { id: 'us-negative', amount: -1234.5, country: 'US', currency: 'USD', symbol: '$', trimDecimals: false },
  { id: 'jp-zero-decimals', amount: 1234567.89, country: 'JP', currency: 'JPY', symbol: '¥', trimDecimals: false },
  { id: 'gb-thousand', amount: 1000, country: 'GB', currency: 'GBP', symbol: '£', trimDecimals: false },
];

async function main() {
  const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
  const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
  const countries = await import(`${FLO}/main/countries.ts`);
  const helpers = await import(`${FLO}/main/printers/formatting-helpers.ts`);

  const out = CASES.map((c) => {
    const snapshot = countries.resolveRegionalSnapshot({ country: c.country, currency: c.currency });
    const locale = snapshot.locale;
    const thermal = helpers.formatCurrency(
      c.amount,
      c.symbol,
      locale,
      c.trimDecimals,
      snapshot.currencyFractionDigits,
    );
    const ui = countries.formatMoney(c.amount, c.currency, locale, { digits: 'locale' });
    return { ...c, locale, thermal, ui };
  });
  const golden = {
    source: 'FloCafe main/printers/formatting-helpers.ts formatCurrency and main/countries.ts formatMoney via app/scripts/golden-money-format-from-flocafe.ts',
    cases: out,
  };
  fs.mkdirSync(path.join(APP, 'testdata'), { recursive: true });
  fs.writeFileSync(path.join(APP, 'testdata/golden-money-format.json'), JSON.stringify(golden, null, 2) + '\n');
  console.log(out.map((c) => `${c.id}: thermal=${c.thermal} ui=${c.ui}`).join('\n'));
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
