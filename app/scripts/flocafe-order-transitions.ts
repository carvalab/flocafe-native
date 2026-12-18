// Reads FloCafe's VALID_TRANSITIONS literal in main/routes/orders.ts and writes
// it to app/flows/testdata/flocafe-order-transitions.json.
// Run from the repo root: node app/scripts/flocafe-order-transitions.ts
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const flo = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const srcPath = path.join(flo, 'main/routes/orders.ts');
const src = fs.readFileSync(srcPath, 'utf8');
const block = src.match(/const VALID_TRANSITIONS:\s*Record<string,\s*string\[\]>\s*=\s*\{([\s\S]*?)\n\s*\};/);
if (!block) throw new Error(`VALID_TRANSITIONS not found in ${srcPath}`);

const raw: Record<string, string[]> = {};
const entry = /(\w+):\s*\[([^\]]*)\]/g;
let m: RegExpExecArray | null;
while ((m = entry.exec(block[1])) !== null) {
  const targets = m[2]
    .split(',')
    .map((s) => s.trim().replace(/^['"]|['"]$/g, ''))
    .filter(Boolean);
  raw[m[1]] = targets;
}
if (!Object.keys(raw).length) throw new Error('VALID_TRANSITIONS parsed empty');

const sorted: Record<string, string[]> = {};
for (const key of Object.keys(raw).sort()) sorted[key] = raw[key];

const here = path.dirname(fileURLToPath(import.meta.url));
const outPath = path.join(here, '..', 'flows', 'testdata', 'flocafe-order-transitions.json');
fs.mkdirSync(path.dirname(outPath), { recursive: true });
fs.writeFileSync(outPath, JSON.stringify(sorted, null, 2) + '\n');
console.log(`wrote ${outPath} (${Object.keys(sorted).length} states)`);
