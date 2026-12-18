// Migrates an existing FloCafe DB in place with FloCafe's own initDatabase,
// the way the app upgrades its DB on start. Run from the FloCafe checkout (FLOCAFE_DIR) with
// FLO_E2E_DB_PATH set (see scripts/copy-db.sh and scripts/golden-cash-sessions-1y.sh).
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const target = process.env.FLO_E2E_DB_PATH;
if (!target) throw new Error('FLO_E2E_DB_PATH is required');
const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'flo-migrate-db-'));

const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => scratch, getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const db = setup.initTestDb();
  const { getLatestSupportedSchemaVersion } = require(path.join(FLO, 'main/db'));
  const latest = getLatestSupportedSchemaVersion();
  const got = db.pragma('user_version', { simple: true });
  if (got !== latest) throw new Error(`FloCafe migrated to schema v${got}, want v${latest}`);
  db.pragma('wal_checkpoint(TRUNCATE)');
  setup.closeDatabase();
  console.log(`migrated ${target} to schema v${got}`);
}

try {
  main();
} finally {
  fs.rmSync(scratch, { recursive: true, force: true });
}
