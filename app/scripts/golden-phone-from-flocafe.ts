// Run from the FloCafe checkout (FLOCAFE_DIR):
//   APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-phone-from-flocafe.ts
// Runs FloCafe's own shared/phone.ts and main/lib/phone.ts (libphonenumber-js)
// and writes testdata/golden-phone.json.
import fs from 'node:fs';
import path from 'node:path';

type Case = { input: string; country: string };

const CASES: Case[] = [
  // India: national with and without trunk 0, E.164 and formatted forms.
  { input: '9876543210', country: 'IN' },
  { input: '09876543210', country: 'IN' },
  { input: '+919876543210', country: 'IN' },
  { input: '+91 987-654-3210', country: 'IN' },
  { input: '+91 (987) 654 3210', country: 'IN' },
  { input: '+91 98765 43210', country: '' },
  { input: '9876543210', country: '' },
  { input: '12345', country: 'IN' },
  { input: '+91 5555555555', country: 'IN' },
  // United States / NANP.
  { input: '(408) 996-1010', country: 'US' },
  // NANPA toll-free area codes: 800, 888, 877, 866, 855, 844, 833.
  { input: '18005551234', country: 'US' },
  { input: '+1 800 555 1234', country: 'US' },
  { input: '(888) 555-1234', country: 'US' },
  { input: '1-877-555-1234', country: 'US' },
  { input: '8665551234', country: 'US' },
  { input: '855 555 1234', country: 'US' },
  { input: '+1 844 555 1234', country: 'US' },
  { input: '8335551234', country: 'US' },
  { input: '+18005551234', country: 'IN' },
  { input: '8005551234', country: 'IN' },
  { input: '4089961010', country: 'US' },
  { input: '+14155552671', country: 'US' },
  { input: '+1 650 253 0000', country: 'US' },
  { input: '+1 (555) 123-4567', country: 'US' },
  { input: '+1 555', country: 'US' },
  // United Kingdom.
  { input: '+44 20 7946 0958', country: 'GB' },
  { input: '020 7946 0958', country: 'GB' },
  { input: '2079460958', country: 'GB' },
  { input: '+44 7911 123456', country: 'GB' },
  // Argentina: trunk 0 and the 15 mobile prefix are tricky.
  { input: '1145678901', country: 'AR' },
  { input: '011 4567-8901', country: 'AR' },
  { input: '+54 11 4321 0000', country: 'AR' },
  { input: '+54 9 11 2345-6789', country: 'AR' },
  // Brazil: trunk 0, 9-digit mobile, formatted.
  { input: '11987654321', country: 'BR' },
  { input: '011 98765-4321', country: 'BR' },
  { input: '+55 11 98765-4321', country: 'BR' },
  // Germany: variable lengths and leading zero.
  { input: '030 12345678', country: 'DE' },
  { input: '3012345678', country: 'DE' },
  { input: '+49 30 12345678', country: 'DE' },
  { input: '+49 151 23456789', country: 'DE' },
  // United Arab Emirates.
  { input: '050 123 4567', country: 'AE' },
  { input: '501234567', country: 'AE' },
  { input: '+971 50 123 4567', country: 'AE' },
  { input: '+971501234567', country: 'AE' },
  // Japan.
  { input: '03 1234 5678', country: 'JP' },
  { input: '090 1234 5678', country: 'JP' },
  { input: '+81 3 1234 5678', country: 'JP' },
  { input: '+81 90 1234 5678', country: 'JP' },
  // A number whose country differs from the store country.
  { input: '+14155552671', country: 'IN' },
  { input: '+44 20 7946 0958', country: 'IN' },
  { input: '+54 11 4321 0000', country: 'US' },
  { input: '+81 3 1234 5678', country: 'GB' },
  // Letters, symbols, empty and wrong lengths.
  { input: 'not-a-phone', country: 'US' },
  { input: 'abc1234567', country: 'IN' },
  { input: '1-800-FLOWERS', country: 'US' },
  { input: '', country: 'IN' },
  { input: '   ', country: 'IN' },
  { input: '123', country: 'IN' },
  { input: '0000', country: 'IN' },
  { input: '+999123456789', country: 'IN' },
  { input: '12345678901234567890', country: 'US' },
  // Unknown or odd store country.
  { input: '9876543210', country: 'ZZ' },
  { input: '+919876543210', country: 'ZZ' },
];

async function main() {
  const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
  const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
  const shared = await import(`${FLO}/shared/phone.ts`);
  const lib = await import(`${FLO}/main/lib/phone.ts`);

  const out = CASES.map((c) => {
    const e164 = lib.parsePhoneE164(c.input, c.country);
    // parsePhoneParts without allowE164WithoutDefaultCountry is the base parser.
    const strict = shared.parsePhoneParts(c.input, c.country);
    return {
      input: c.input,
      country: c.country,
      ok: e164 !== null,
      e164: e164 ? e164.e164 : '',
      countryCode: e164 ? e164.countryCode : '',
      strictOk: strict !== null,
      strictE164: strict ? strict.e164 : '',
    };
  });
  const dialCodes = ['IN', 'US', 'GB', 'AR', 'BR', 'DE', 'AE', 'JP', 'TH', 'ZZ', ''].map(
    (code) => ({ code, dialCode: shared.dialCodeFor(code) }),
  );
  const golden = {
    source: 'FloCafe shared/phone.ts and main/lib/phone.ts (libphonenumber-js) via app/scripts/golden-phone-from-flocafe.ts',
    cases: out,
    dialCodes,
  };
  fs.mkdirSync(path.join(APP, 'testdata'), { recursive: true });
  fs.writeFileSync(path.join(APP, 'testdata/golden-phone.json'), JSON.stringify(golden, null, 2) + '\n');
  console.log(`phone cases: ${out.length}, ok: ${out.filter((c) => c.ok).length}`);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
