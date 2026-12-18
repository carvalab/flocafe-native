import { getSettings } from "app/store";

// FloCafe getCurrencyFractionDigits (main/countries.ts:638), same table as Go tax.CurrencyDecimals.
export function currencyDecimals(currency: string): number {
  const code = String(currency || "").trim().toUpperCase();
  if ("BIF CLP COP DJF GNF ISK JPY KMF KRW PYG RWF UGX UYI VND VUV XAF XOF XPF".split(" ").includes(code)) return 0;
  if ("BHD IQD JOD KWD LYD OMR TND".split(" ").includes(code)) return 3;
  return 2;
}

// The tenant's currency, symbol and country from settings (currency,
// currency_symbol, country; FloCafe main/routes/settings.ts:269, main/db.ts:3603).
// FloCafe's formatter (main/countries.ts:569 formatCurrency, exposed by
// frontend/src/lib/countries.ts:11) puts the symbol before the amount with no
// space for en-US and groups by the store country's locale (IN is en-IN,
// main/countries.ts:46).
function appMoneyFormat(): { symbol: string; decimals: number; country: string } {
  try {
    const s: any = getSettings();
    const code = String(s?.currency || "").trim();
    const symbol = String(s?.currencySymbol || "").trim() || code;
    const country = String(s?.country || s?.business?.country || "").trim().toUpperCase();
    return { symbol, decimals: code ? currencyDecimals(code) : 2, country };
  } catch (e: any) {
    return { symbol: "", decimals: 2, country: "" };
  }
}

export function appDecimals(): number {
  return currentFormat().decimals;
}

export function appSymbol(): string {
  return currentFormat().symbol;
}

let cachedFormat = { symbol: "", decimals: 2, country: "" };
let cachedReady = false;

// Screens call this when they mount: one settings read per screen, then money() formats in JS.
// Settings save lives in Settings; navigating to another screen mounts it and refreshes.
export function refreshMoneyFormat(): void {
  cachedFormat = appMoneyFormat();
  cachedReady = true;
}

function currentFormat(): { symbol: string; decimals: number; country: string } {
  if (!cachedReady) refreshMoneyFormat();
  return cachedFormat;
}

// groupDigits groups the integer part like Intl.NumberFormat: en-IN puts the
// last three digits in one group and then pairs (1,00,000); other locales
// here keep Western threes (frontend/src/lib/currency-input.ts:38).
function groupDigits(whole: string, country: string): string {
  if (country !== "IN") return whole.replace(/\B(?=(\d{3})+(?!\d))/g, ",");
  const head = Math.max(0, whole.length - 3);
  let out = "";
  for (let i = 0; i < head; i++) {
    if (i > 0 && (head - i) % 2 === 0) out += ",";
    out += whole[i];
  }
  return (head > 0 ? out + "," : "") + whole.slice(head);
}

export function money(n: number, decimals?: number, symbol?: string): string {
  const format = currentFormat();
  const d = decimals === undefined ? format.decimals : decimals;
  const s = symbol === undefined ? format.symbol : symbol;
  const value = Number(n || 0);
  const fixed = Math.abs(value).toFixed(d);
  const parts = fixed.split(".");
  const whole = groupDigits(parts[0], format.country);
  const number = parts.length > 1 ? whole + "." + parts[1] : whole;
  return (value < 0 ? "-" : "") + s + number;
}

// Keeps digits and, when the currency has decimals, one dot with at most that many after it,
// as the user types (FloCafe frontend/src/lib/currency-input.ts:16 sanitizeAmountKeystrokes).
export function amountInput(raw: string, decimals: number): string {
  let out = "";
  let seenDot = false;
  let fraction = 0;
  for (const ch of String(raw || "")) {
    if (ch >= "0" && ch <= "9") {
      if (seenDot) {
        if (fraction >= decimals) continue;
        fraction++;
      }
      out += ch;
      continue;
    }
    if (decimals > 0 && !seenDot && ch === ".") {
      out += ch;
      seenDot = true;
    }
  }
  return out;
}
