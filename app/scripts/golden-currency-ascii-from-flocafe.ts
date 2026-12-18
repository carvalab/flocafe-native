// Run from the FloCafe checkout (FLOCAFE_DIR):
//   APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-currency-ascii-from-flocafe.ts
// Runs FloCafe's own currency ASCII fallback (shared/print/currency.ts) and
// resolveCurrencyPrefix (main/printers/formatting-helpers.ts:587) and writes
// testdata/golden-currency-ascii.json.
import fs from 'node:fs';
import path from 'node:path';

async function main() {
  const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
  const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
  const currency = await import(`${FLO}/shared/print/currency.ts`);
  const helpers = await import(`${FLO}/main/printers/formatting-helpers.ts`);
  const caps = await import(`${FLO}/shared/print/thermal-capabilities.ts`);

  const map: Record<string, string> = currency.CURRENCY_ASCII_MAP;

  const inputs = new Set<string>();
  for (const symbol of Object.keys(map)) {
    inputs.add(symbol);
    inputs.add(`A${symbol}`);
    inputs.add(`${symbol}A`);
    inputs.add(`A${symbol}A`);
    inputs.add(`1${symbol}2`);
    inputs.add(`\u0628${symbol}`);
    inputs.add(`${symbol}\u0628`);
  }
  for (const extra of [
    'GH\u20b5 100', 'GH\u20b5x', 'xGH\u20b5', '\u20b5 50', 'A\u20b5', '\u0628\u20b5\u062c',
    '\u062f.\u0625 10', '\u062f.\u0625. 10', 'x\u062f.\u0625.', '\u062f.\u0625.x',
    '\u00a3LB 5', '\u00a3L 5', '\u00a3 5', '\u00a3GB', 'A\u00a3B',
    'CN\u00a510', '10CN\u00a5', 'xCN\u00a5', 'CN\u00a5x', '\u00a5CN', 'JP\u00a5', 'UK\u00a3',
    'F\u202fCFA 10', 'F CFA 10', 'xF\u202fCFA', 'F\u202fCFAx',
    '\u00cdkr 100', '\u00cdkrx', 'x\u00cdkr',
    '\u0422\u041c\u0422 10', '\u0422\u041c\u0422x', 'x\u0422\u041c\u0422',
    '\u043b\u0432. 10', '\u0440\u0443\u0431. 5', '\u0631\u06cc\u0627\u0644 10',
    'x\u0631\u06cc\u0627\u0644', '\u0631\u06cc\u0627\u0644x', '\u06f1\u0631\u06cc\u0627\u0644',
    '\u20ac\u20ac', '\u20acEUR', 'Rs', '$100', '',
  ]) {
    inputs.add(extra);
  }

  const normalize = [...inputs].map((input) => ({
    input,
    normalized: currency.normalizeCurrencyToAscii(input),
    stripped: currency.stripCurrencyTokens(input),
  }));

  const seen = new Set<string>();
  const prefixes: Array<Record<string, unknown>> = [];
  const pushPrefix = (
    symbol: string,
    useUnicode: boolean,
    capabilityMode: 'none' | 'ascii' | 'latin',
    preserve: boolean,
    currencyCode?: string,
  ) => {
    const key = JSON.stringify([symbol, useUnicode, capabilityMode, preserve, currencyCode ?? null]);
    if (seen.has(key)) return;
    seen.add(key);
    const capability =
      capabilityMode === 'none'
        ? undefined
        : capabilityMode === 'ascii'
          ? caps.GENERIC_THERMAL_CAPABILITIES
          : caps.LATIN_THERMAL_CAPABILITIES;
    prefixes.push({
      symbol,
      useUnicode,
      capabilityMode,
      preserve,
      currencyCode: currencyCode ?? null,
      prefix: helpers.resolveCurrencyPrefix(
        symbol,
        useUnicode,
        capability,
        preserve,
        currencyCode,
      ),
    });
  };

  const symbols = [...Object.keys(map), '$', '\u00a4', '\u20bf', 'Rs', ''];
  for (const symbol of new Set(symbols)) {
    const fallback = map[symbol];
    const code = fallback && /^[A-Z]{3}$/.test(fallback) ? fallback : undefined;
    pushPrefix(symbol, false, 'none', false, code);
    pushPrefix(symbol, true, 'none', false, code);
    pushPrefix(symbol, false, 'ascii', false, code);
    pushPrefix(symbol, false, 'latin', false, code);
    pushPrefix(symbol, false, 'ascii', true, code);
  }
  for (const [symbol, code] of [
    ['$', 'USD'], ['$', 'CAD'], ['\u00a5', 'JPY'], ['\u00a5', 'CNY'],
    ['\uffe5', 'JPY'], ['\uffe5', 'USD'], ['\u00a3', 'GBP'], ['\u00a3', 'SYP'],
    ['\u00a3', 'LBP'], ['\u20a9', 'KRW'], ['\u20a9', 'USD'], ['\u0631\u06cc\u0627\u0644', 'IRR'],
    ['\u20ac', 'EUR'], ['\u20b9', 'INR'], ['\u062f.\u0625.', 'AED'],
    ['\u00a4', 'XXX'], ['\u20bf', 'BTC'], ['\u20b9', ''], ['\u20ac', ''],
  ] as Array<[string, string]>) {
    for (const mode of ['none', 'ascii', 'latin'] as const) {
      pushPrefix(symbol, false, mode, false, code || undefined);
      pushPrefix(symbol, true, mode, false, code || undefined);
    }
    pushPrefix(symbol, false, 'ascii', true, code || undefined);
  }

  const golden = {
    source:
      'FloCafe shared/print/currency.ts normalizeCurrencyToAscii/stripCurrencyTokens and main/printers/formatting-helpers.ts resolveCurrencyPrefix via app/scripts/golden-currency-ascii-from-flocafe.ts',
    normalize,
    prefixes,
  };
  fs.mkdirSync(path.join(APP, 'testdata'), { recursive: true });
  fs.writeFileSync(
    path.join(APP, 'testdata/golden-currency-ascii.json'),
    JSON.stringify(golden, null, 2) + '\n',
  );
  console.log('normalize:', normalize.length, 'prefixes:', prefixes.length);
  for (const p of prefixes) {
    if (p.symbol === '\u20b9' || p.symbol === '\u20ac' || p.symbol === '\uffe5') {
      console.log(JSON.stringify(p));
    }
  }
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
