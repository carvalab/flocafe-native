#!/usr/bin/env node
// Sizes for the NSGo MVP: release binary and dist folder, the NSGo Linux
// package build (installers on, 10 min cap), and Windows/macOS cross builds
// with CGO_ENABLED=0. Writes JSON to BENCH_SIZE_OUT.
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

const root = process.env.BENCH_MVP_ROOT;
if (!root) {
  console.error('BENCH_MVP_ROOT is required');
  process.exit(2);
}
const buildDir = process.env.BENCH_MVP_BUILD_DIR || path.join(root, 'bench/data/mvp-build');
const appDir = path.join(buildDir, 'app');
const outFile = path.resolve(process.env.BENCH_SIZE_OUT || 'bench/results/mvp-install-size.json');
const pkgTimeoutMs = Number(process.env.BENCH_PKG_TIMEOUT_MS || 600_000);

function listFiles(dir, files = []) {
  if (!existsSync(dir)) return files;
  for (const name of readdirSync(dir)) {
    const p = path.join(dir, name);
    let st;
    try {
      st = lstatSync(p);
    } catch {
      continue;
    }
    if (st.isSymbolicLink()) continue;
    if (st.isDirectory()) listFiles(p, files);
    else if (st.isFile()) files.push(p);
  }
  return files;
}

function bytesOf(dir) {
  let total = 0;
  for (const f of listFiles(dir)) total += lstatSync(f).size;
  return total;
}

function bytesOfFile(f) {
  try {
    return lstatSync(f).size;
  } catch {
    return 0;
  }
}

const result = {
  timestamp: new Date().toISOString(),
  release_binary: {},
  dist_folder: {},
  linux_package: {},
  cross_builds: {},
};

const bin = process.env.BENCH_APP_BIN || '';
result.release_binary.path = bin;
result.release_binary.bytes = bytesOfFile(bin);
result.release_binary.mb = Math.round((result.release_binary.bytes / 1048576) * 100) / 100;

const distDir = path.dirname(path.dirname(bin)); // dist/<name>-<version>-linux_x64
result.dist_folder.path = distDir;
result.dist_folder.bytes = bytesOf(distDir);
result.dist_folder.mb = Math.round((result.dist_folder.bytes / 1048576) * 100) / 100;
result.dist_folder.files = listFiles(distDir).map((f) => ({
  name: path.relative(distDir, f),
  bytes: bytesOfFile(f),
}));

function runLogged(cmd, args, opts, logFile, timeoutMs) {
  mkdirSync(path.dirname(logFile), { recursive: true });
  const fd = openSync(logFile, 'w');
  const started = Date.now();
  return new Promise((resolve) => {
    const child = spawn(cmd, args, { ...opts, stdio: ['ignore', fd, fd] });
    let timedOut = false;
    const timer = setTimeout(() => {
      timedOut = true;
      try {
        child.kill('SIGKILL');
      } catch {
        /* gone */
      }
    }, timeoutMs);
    child.on('error', (err) => {
      clearTimeout(timer);
      closeSync(fd);
      resolve({ code: null, error: String(err), timedOut, elapsed_ms: Date.now() - started });
    });
    child.on('exit', (code, signal) => {
      clearTimeout(timer);
      closeSync(fd);
      resolve({ code, signal, timedOut, elapsed_ms: Date.now() - started });
    });
  });
}

// NSGo Linux package build with installers on.
async function linuxPackage() {
  const log = path.join(root, 'bench/results/mvp-package.log');
  const env = { ...process.env, CGO_ENABLED: '0' };
  const res = await runLogged(
    'go',
    ['tool', 'nsgo', 'build', '-target', 'linux_x64'],
    { cwd: appDir, env },
    log,
    pkgTimeoutMs,
  );
  const releases = path.join(appDir, 'dist/releases');
  const files = existsSync(releases)
    ? listFiles(releases).map((f) => ({
        name: path.relative(releases, f),
        bytes: bytesOfFile(f),
        mb: Math.round((bytesOfFile(f) / 1048576) * 100) / 100,
      }))
    : [];
  result.linux_package = {
    command: 'CGO_ENABLED=0 go tool nsgo build -target linux_x64',
    status: res.timedOut ? 'timeout' : res.code === 0 ? 'ok' : 'failed',
    exit_code: res.code,
    error: res.error || null,
    elapsed_ms: res.elapsed_ms,
    timeout_ms: pkgTimeoutMs,
    release_files: files,
    log: path.relative(root, log),
    log_tail: readFileSync(log, 'utf8').split('\n').slice(-12).join('\n').trim(),
  };
}

// Plain Go cross builds with CGO_ENABLED=0 (the fallback build command).
function cross(name, goos, goarch) {
  const out = path.join(buildDir, `cross-${goos}-${goarch}${goos === 'windows' ? '.exe' : ''}`);
  const log = path.join(root, `bench/results/mvp-cross-${name}.log`);
  const res = spawnSync('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', out, '.'], {
    cwd: appDir,
    env: { ...process.env, CGO_ENABLED: '0', GOOS: goos, GOARCH: goarch },
    encoding: 'utf8',
    timeout: 300_000,
  });
  mkdirSync(path.dirname(log), { recursive: true });
  writeFileSync(log, `$ GOOS=${goos} GOARCH=${goarch} CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o ${out} .\n${res.stdout || ''}${res.stderr || ''}`);
  const bytes = bytesOfFile(out);
  result.cross_builds[name] = {
    goos,
    goarch,
    cgo_enabled: '0',
    command: `GOOS=${goos} GOARCH=${goarch} CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o ${path.relative(root, out)} .`,
    status: res.status === 0 ? 'ok' : 'failed',
    exit_code: res.status,
    error: String(res.stderr || '').trim() || null,
    bytes,
    mb: Math.round((bytes / 1048576) * 100) / 100,
  };
}

cross('windows_amd64', 'windows', 'amd64');
cross('darwin_arm64', 'darwin', 'arm64');

// Package build rewrites dist; do it last so the dir sizes were read first.
await linuxPackage();

mkdirSync(path.dirname(outFile), { recursive: true });
writeFileSync(outFile, JSON.stringify(result, null, 2) + '\n');
console.log(
  `mvp sizes: binary ${result.release_binary.mb} MB, dist ${result.dist_folder.mb} MB, ` +
    `package ${result.linux_package.status}` +
    (result.linux_package.release_files.length
      ? ` (${result.linux_package.release_files.map((f) => `${f.name} ${f.mb} MB`).join(', ')})`
      : '') +
    `, cross windows/amd64 ${result.cross_builds.windows_amd64.status} ${result.cross_builds.windows_amd64.mb} MB, ` +
    `darwin/arm64 ${result.cross_builds.darwin_arm64.status} ${result.cross_builds.darwin_arm64.mb} MB`,
);
