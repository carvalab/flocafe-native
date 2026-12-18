// Produces a PIN hash with FloCafe's own bcryptjs (the format users.pin_hash stores).
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/pin-hash-from-flocafe.ts 1234
import { createRequire } from 'node:module';
import path from 'node:path';

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const require = createRequire(path.join(FLO, 'package.json'));
const bcrypt = require('bcryptjs');
const pin = String(process.argv[2] || '1234');
const hash = bcrypt.hashSync(pin, 10);
if (!bcrypt.compareSync(pin, hash)) throw new Error('bcrypt self-check failed');
console.log(hash);
