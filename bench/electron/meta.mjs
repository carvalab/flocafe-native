#!/usr/bin/env node
// Writes benchmark metadata (app commit, versions) to stdout as JSON.
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import path from 'node:path';

const appDir = process.env.FLO_APP_DIR;
if (!appDir) {
  console.error('FLO_APP_DIR is required');
  process.exit(2);
}

function git(args) {
  try {
    return execFileSync('git', ['-C', appDir, ...args], { encoding: 'utf8' }).trim();
  } catch {
    return null;
  }
}

function readJson(file) {
  try {
    return JSON.parse(readFileSync(file, 'utf8'));
  } catch {
    return null;
  }
}

const pkg = readJson(path.join(appDir, 'package.json'));
const electronPkg = readJson(path.join(appDir, 'node_modules/electron/package.json'))
  ? readJson(path.join(appDir, 'node_modules/electron/package.json'))
  : null;
const status = git(['status', '--porcelain']);

const meta = {
  app: 'FloCafe',
  commit: git(['rev-parse', 'HEAD']),
  app_version: pkg?.version || null,
  electron_version: electronPkg?.version || null,
  node_version: process.version,
  build: 'production (npm run build:frontend && npm run build)',
  worktree_dirty: Boolean(status),
};
process.stdout.write(JSON.stringify(meta, null, 2) + '\n');
