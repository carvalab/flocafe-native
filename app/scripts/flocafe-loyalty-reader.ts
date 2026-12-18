// Runs FloCafe's own bill payment route on the same loyalty DB and compares
// the ledger and points earned with the MVP values.
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-loyalty-reader.ts <dir>');
const mvp = JSON.parse(fs.readFileSync(path.join(scratch, 'mvp.json'), 'utf8'));
const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => scratch, getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

async function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const { billRoutes } = require(path.join(FLO, 'main/routes/bills'));
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({ '/api/bills': billRoutes });
  const { baseUrl, server } = await setup.startServer(app);
  const post = (url: string, body: unknown) =>
    setup.api(baseUrl, url, { method: 'POST', body, headers: owner.authHeader });
  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (JSON.stringify(actual) !== JSON.stringify(expected)) {
      failures.push(`${label}: FloCafe ${JSON.stringify(actual)}, MVP ${JSON.stringify(expected)}`);
    } else console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
  };
  try {
    const cash = await post(`/api/bills/${mvp.cashBillId}/payment`, {
      method: 'cash', amount: 120, customer_id: 'cust-loy-rt',
    });
    if (cash.status !== 200) throw new Error(`cash payment -> ${cash.status} ${JSON.stringify(cash.data)}`);
    check('cash points earned', cash.data.loyaltyPointsEarned, mvp.cashEarned);
    check('cash bill status', cash.data.bill.payment_status, mvp.cashStatus);
    const wallet = await post(`/api/bills/${mvp.walletBillId}/payment`, {
      method: 'wallet', amount: 120,
    });
    if (wallet.status !== 200) throw new Error(`wallet payment -> ${wallet.status} ${JSON.stringify(wallet.data)}`);
    check('wallet points earned', wallet.data.loyaltyPointsEarned, mvp.walletEarned);
    check('wallet bill status', wallet.data.bill.payment_status, mvp.walletStatus);
    const rows = db
      .prepare('SELECT customer_id, bill_id, type, amount, COALESCE(description, \'\') AS description FROM loyalty_ledger ORDER BY id')
      .all();
    check('ledger', rows, mvp.ledger);
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe loyalty round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe loyalty round-trip passed');
}
main().catch((err) => { console.error(err); process.exit(1); });
