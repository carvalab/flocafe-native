// Compares the MVP expected cash for one open session with FloCafe's own
// GET /api/cash-sessions/current route on the same 1-year DB copy.
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
const step = JSON.parse(fs.readFileSync(scratch, 'utf8'));
const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => path.dirname(scratch), getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

async function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const { cashSessionRoutes } = require(path.join(FLO, 'main/routes/cash-sessions'));
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({ '/api/cash-sessions': cashSessionRoutes });
  const { baseUrl, server } = await setup.startServer(app);
  try {
    const res = await setup.api(baseUrl, '/api/cash-sessions/current', { headers: owner.authHeader });
    if (res.status !== 200 || !res.data) {
      throw new Error(`GET /current -> ${res.status} ${JSON.stringify(res.data)}`);
    }
    const got = Number(res.data.expected_cash_cents);
    if (got !== Number(step.expectedCashCents)) {
      throw new Error(`session ${step.sessionId}: FloCafe expected_cash_cents ${got}, MVP ${step.expectedCashCents}`);
    }
    console.log(`  ok session ${step.sessionId}: FloCafe and MVP expected cash both ${got}`);
  } finally {
    server.close();
  }
}
main().catch((err) => {
  console.error('FloCafe cash golden FAILED:', err.message || err);
  process.exit(1);
});
