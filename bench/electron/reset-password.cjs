'use strict';
// Sets a known owner password in the throwaway flo.db copy so the probe can log in.
const path = require('node:path');
const { createRequire } = require('node:module');

const appDir = process.env.FLO_APP_DIR;
if (!appDir || !process.env.BENCH_RUN_DIR) {
  throw new Error('FLO_APP_DIR and BENCH_RUN_DIR are required');
}
const req = createRequire(path.join(appDir, 'package.json'));
const bcrypt = req('bcryptjs');
const Database = req('better-sqlite3');

const dbPath = path.join(process.env.BENCH_RUN_DIR, 'flo.db');
const email = process.env.FLO_BENCH_EMAIL || 'owner@demo.local';
const password = process.env.FLO_BENCH_PASSWORD || 'bench-pass-123';
const db = new Database(dbPath);
try {
  const hash = bcrypt.hashSync(password, 10);
  const change = db
    .prepare("UPDATE users SET password = ?, tokens_valid_after = NULL WHERE email = ?")
    .run(hash, email);
  if (change.changes !== 1) {
    throw new Error(`expected one user for ${email}, updated ${change.changes}`);
  }
} finally {
  db.close();
}
