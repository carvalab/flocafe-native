// Makes a fresh FloCafe test DB at the newest schema for a clean FloCafe clone, using
// FloCafe's own initDatabase and demo seed. Writes to FLO_E2E_DB_PATH.
// Usage (from the FloCafe checkout):
//   FLOCAFE_DIR=<flocafe> FLO_E2E_DB_PATH=<flocafe>/flo.db npx tsx <repo>/app/scripts/flocafe-make-db.ts
// app/scripts/copy-db.sh then copies it, migrates it with FloCafe's code and
// sets Demo Owner PIN 1234.
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const target = process.env.FLO_E2E_DB_PATH;
if (!target) throw new Error('FLO_E2E_DB_PATH is required');
for (const suffix of ['', '-wal', '-shm']) fs.rmSync(target + suffix, { force: true });
const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'flo-make-db-'));

const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => scratch, getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

const OWNER_ID = 'f6b9ae83-0e5e-49aa-acf9-d867be72185f';
const TABLE_ID = 'tbl-1c27b5d3';

function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const db = setup.initTestDb();
  const { seedSetupProfile } = require(path.join(FLO, 'main/routes/auth'));
  const now = '2026-01-01 00:00:00';
  seedSetupProfile(db, 'demo', 'finedine', 'en', 'IN');
  // The demo seed adds four tbl-demo-* tables; the oracle scripts and tests
  // use FloCafe's one-table demo layout.
  db.prepare("DELETE FROM tables WHERE id LIKE 'tbl-demo-%'").run();
  db.prepare(
    `INSERT OR IGNORE INTO users (id, name, email, password, role, is_active, created_at, updated_at)
     VALUES (?, 'Demo Owner', 'owner@demo.local', ?, 'owner', 1, ?, ?)`,
  ).run(OWNER_ID, require(path.join(FLO, 'node_modules/bcryptjs')).hashSync('demo-owner-pass', 10), now, now);
  db.prepare(
    `INSERT OR IGNORE INTO tables (id, number, capacity, status, created_at, updated_at)
     VALUES (?, '1', 4, 'available', ?, ?)`,
  ).run(TABLE_ID, now, now);
  const set = db.prepare(
    'INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value, updated_at=excluded.updated_at',
  );
  for (const [k, v] of [
    ['business_name', 'Demo Cafe'],
    ['business_type', 'restaurant'],
    ['country', 'IN'],
    ['currency', 'INR'],
    ['currency_symbol', '₹'],
    ['timezone', 'Asia/Kolkata'],
    ['service_model', 'qsr'],
    ['onboarding_completed', 'true'],
    ['setup_profile', 'demo'],
    ['email', 'owner@demo.local'],
    ['billing_type', 'prepaid'],
    ['tables_required', 'true'],
    ['taxes_enabled', 'false'],
  ]) {
    set.run(k, v, now);
  }
  const { getLatestSupportedSchemaVersion } = require(path.join(FLO, 'main/db'));
  const latest = getLatestSupportedSchemaVersion();
  const got = db.pragma('user_version', { simple: true });
  if (got !== latest) throw new Error(`FloCafe is at schema v${got}, want v${latest}`);
  db.pragma('wal_checkpoint(TRUNCATE)');
  setup.closeDatabase();
  console.log(`made ${target} at schema v${got}`);
}

try {
  main();
} finally {
  fs.rmSync(scratch, { recursive: true, force: true });
}
