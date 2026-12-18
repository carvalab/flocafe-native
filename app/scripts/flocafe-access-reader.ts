// Reads the Server App settings through FloCafe's own settings routes on a
// migrated DB copy, compares them with the values the MVP wrote, then writes
// them back through FloCafe so the MVP can read them.
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/flocafe-access-reader.ts <dir>
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-access-reader.ts <dir>');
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
  const { settingsRoutes } = require(path.join(FLO, 'main/routes/settings'));
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({ '/api/settings': settingsRoutes });
  const { baseUrl, server } = await setup.startServer(app);
  const get = async (url: string) => {
    const res = await setup.api(baseUrl, url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };
  const put = async (url: string, value: string) => {
    const res = await setup.api(baseUrl, url, {
      method: 'PUT',
      headers: owner.authHeader,
      body: { value },
    });
    if (res.status !== 200) throw new Error(`PUT ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };

  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (actual !== expected) failures.push(`${label}: FloCafe read ${JSON.stringify(actual)}, MVP saved ${JSON.stringify(expected)}`);
    else console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
  };

  try {
    const want = mvp.serverApp;
    const enabled = await get('/api/settings/server_app_enabled');
    check('server_app_enabled', enabled.setting.value, String(want.enabled));
    const printing = await get('/api/settings/server_app_bill_printing_enabled');
    check('server_app_bill_printing_enabled', printing.setting.value, String(want.billPrinting));
    // Write the opposite values through FloCafe for the reverse check.
    await put('/api/settings/server_app_enabled', 'true');
    await put('/api/settings/server_app_bill_printing_enabled', 'false');
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe access round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe access round-trip passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
