// Creates or restores a backup through FloCafe's own main/db code.
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const [mode, target] = process.argv.slice(2);
if (!mode || !target) throw new Error('usage: flocafe-backup-roundtrip.ts create <target> | restore <path>');
const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const scratch = fs.mkdtempSync(path.join(os.tmpdir(), 'flo-backup-rt-'));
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
  setup.initTestDb();
  const db = require(path.join(FLO, 'main/db'));
  if (mode === 'create') {
    const res = await db.createBackup(target);
    console.log(JSON.stringify(res));
    if (!res.schemaVersion) process.exit(1);
    return;
  }
  if (mode === 'restore') {
    const res = db.restoreBackup(target, true);
    console.log(JSON.stringify(res));
    if (!res.success) process.exit(1);
    return;
  }
  throw new Error('unknown mode ' + mode);
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
