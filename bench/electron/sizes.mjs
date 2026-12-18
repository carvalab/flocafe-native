#!/usr/bin/env node
// Install-size measurement for the FloCafe Electron build:
// 1. size of the folder that would ship (app + prod node_modules + Electron)
// 2. electron-builder --linux dir output, if it finishes under 10 minutes.
// Writes JSON to BENCH_SIZE_OUT (default bench/results/electron-install-size.json).
import { spawn, spawnSync } from 'node:child_process';
import {
  existsSync,
  lstatSync,
  mkdirSync,
  openSync,
  closeSync,
  readdirSync,
  readFileSync,
  writeFileSync,
} from 'node:fs';
import path from 'node:path';

const appDir = process.env.FLO_APP_DIR;
if (!appDir) {
  console.error('FLO_APP_DIR is required');
  process.exit(2);
}
const outFile = path.resolve(
  process.env.BENCH_SIZE_OUT || 'bench/results/electron-install-size.json',
);
const builderTimeoutMs = Number(process.env.BENCH_BUILDER_TIMEOUT_MS || 600_000);

function listFiles(dir, walked = new Set(), files = new Set()) {
  if (!existsSync(dir)) return files;
  const real = path.resolve(dir);
  if (walked.has(real)) return files;
  walked.add(real);
  for (const name of readdirSync(dir)) {
    const p = path.join(dir, name);
    let stat;
    try {
      stat = lstatSync(p);
    } catch {
      continue;
    }
    if (stat.isSymbolicLink()) continue;
    if (stat.isDirectory()) listFiles(p, walked, files);
    else if (stat.isFile()) files.add(p);
  }
  return files;
}

function bytesOfFiles(files) {
  let total = 0;
  for (const f of files) {
    try {
      total += lstatSync(f).size;
    } catch {
      /* vanished */
    }
  }
  return total;
}

function bytesOfDir(dir) {
  return bytesOfFiles(listFiles(dir));
}

function mb(bytes) {
  return Math.round((bytes / (1024 * 1024)) * 100) / 100;
}

function prodNodeModulesFiles() {
  const res = spawnSync('npm', ['ls', '--omit=dev', '--parseable', '--all'], {
    cwd: appDir,
    encoding: 'utf8',
    maxBuffer: 64 * 1024 * 1024,
  });
  const dirs = String(res.stdout || '')
    .split('\n')
    .map((s) => s.trim())
    .filter((s) => s && s !== appDir && s.includes(`${path.sep}node_modules${path.sep}`));
  const files = new Set();
  const walked = new Set();
  for (const dir of dirs) listFiles(dir, walked, files);
  return files;
}

const parts = {
  dist: bytesOfDir(path.join(appDir, 'dist')),
  frontend_out: bytesOfDir(path.join(appDir, 'frontend/out')),
  assets: bytesOfDir(path.join(appDir, 'assets')),
  prod_node_modules: bytesOfFiles(prodNodeModulesFiles()),
  electron_dist: bytesOfDir(path.join(appDir, 'node_modules/electron/dist')),
};
try {
  parts.package_json = lstatSync(path.join(appDir, 'package.json')).size;
} catch {
  parts.package_json = 0;
}
const shippingTotal = Object.values(parts).reduce((a, b) => a + b, 0);

const result = {
  timestamp: new Date().toISOString(),
  app_dir: appDir,
  shipping_folder: {
    method:
      'sum of file bytes: dist + frontend/out + assets + package.json + production node_modules (npm ls --omit=dev) + node_modules/electron/dist',
    total_bytes: shippingTotal,
    total_mb: mb(shippingTotal),
    parts_bytes: parts,
    parts_mb: Object.fromEntries(Object.entries(parts).map(([k, v]) => [k, mb(v)])),
  },
  electron_builder_dir: {
    command: 'electron-builder --linux dir --publish never',
    timeout_ms: builderTimeoutMs,
  },
};

async function runBuilder() {
  const logFile = path.join(path.dirname(outFile), 'electron-builder.log');
  mkdirSync(path.dirname(outFile), { recursive: true });
  const fd = openSync(logFile, 'w');
  const started = Date.now();
  const res = await new Promise((resolve) => {
    const child = spawn(
      path.join(appDir, 'node_modules/.bin/electron-builder'),
      ['--linux', 'dir', '--publish', 'never'],
      {
        cwd: appDir,
        env: { ...process.env, CSC_IDENTITY_AUTO_DISCOVERY: 'false' },
        stdio: ['ignore', fd, fd],
      },
    );
    let timedOut = false;
    const timer = setTimeout(() => {
      timedOut = true;
      try {
        child.kill('SIGKILL');
      } catch {
        /* gone */
      }
    }, builderTimeoutMs);
    child.on('exit', (code, signal) => {
      clearTimeout(timer);
      closeSync(fd);
      resolve({ code, signal, timedOut });
    });
  });
  const elapsedMs = Date.now() - started;
  const out = {
    status: res.timedOut ? 'timeout' : res.code === 0 ? 'ok' : 'failed',
    exit_code: res.code,
    signal: res.signal,
    elapsed_ms: elapsedMs,
    log_tail: readFileSync(logFile, 'utf8').split('\n').slice(-15).join('\n').trim(),
  };
  const unpacked = path.join(appDir, 'release/linux-unpacked');
  if (res.code === 0 && existsSync(unpacked)) {
    const bytes = bytesOfDir(unpacked);
    out.output_dir = 'release/linux-unpacked';
    out.total_bytes = bytes;
    out.total_mb = mb(bytes);
    const top = {};
    for (const name of readdirSync(unpacked)) {
      const p = path.join(unpacked, name);
      const st = lstatSync(p);
      top[name] = mb(st.isDirectory() ? bytesOfDir(p) : st.size);
    }
    out.top_level_mb = top;
  }
  result.electron_builder_dir = { ...result.electron_builder_dir, ...out };
}

await runBuilder();
mkdirSync(path.dirname(outFile), { recursive: true });
writeFileSync(outFile, JSON.stringify(result, null, 2) + '\n');
console.log(
  `install size: shipping ${result.shipping_folder.total_mb} MB; builder: ${result.electron_builder_dir.status}${result.electron_builder_dir.total_mb ? ` ${result.electron_builder_dir.total_mb} MB` : ''}`,
);
