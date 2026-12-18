#!/usr/bin/env node
// Generic desktop-app measurement driver. Linux only: reads /proc for PSS, CPU
// ticks and context switches. No app-specific knowledge lives here.
import { spawn, spawnSync } from 'node:child_process';
import {
  existsSync,
  mkdirSync,
  openSync,
  closeSync,
  readFileSync,
  renameSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import os from 'node:os';
import path from 'node:path';

function usage(message) {
  if (message) console.error(message);
  console.error('Usage: bench/measure.sh <name> -- <start command>');
  process.exit(2);
}

function parseArgs(argv) {
  const sep = argv.indexOf('--');
  if (sep < 1 || sep === argv.length - 1) usage();
  const name = argv[0];
  const startCmd = argv.slice(sep + 1).join(' ');
  if (!name || name.startsWith('-')) usage('Missing benchmark name before --');
  return { name, startCmd };
}

const { name, startCmd } = parseArgs(process.argv.slice(2));
const probeCmd = process.env.BENCH_PROBE;
if (!probeCmd) usage('Set BENCH_PROBE to a command that exits 0 when the app is ready');

const runs = Number(process.env.BENCH_RUNS || 7);
const readyTimeoutMs = Number(process.env.BENCH_READY_TIMEOUT_MS || 90_000);
const settleMs = Number(process.env.BENCH_SETTLE_MS || 10_000);
const idleMs = Number(process.env.BENCH_IDLE_MS || 30_000);
const flowTimeoutMs = Number(process.env.BENCH_FLOW_TIMEOUT_MS || 180_000);
const prepareCmd = process.env.BENCH_PREPARE || '';
const flowCmd = process.env.BENCH_FLOW || '';
const workRoot = path.resolve(process.env.BENCH_WORK_ROOT || 'bench/data/work');
const outFile = path.resolve(process.env.BENCH_OUT || `bench/results/${name}.json`);
const keepRuns = process.env.BENCH_KEEP_RUNS === '1';

const clkTick = (() => {
  const r = spawnSync('getconf', ['CLK_TCK'], { encoding: 'utf8' });
  const n = Number(String(r.stdout || '').trim());
  return Number.isFinite(n) && n > 0 ? n : 100;
})();

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

function readJsonMaybe(file) {
  try {
    return JSON.parse(readFileSync(file, 'utf8'));
  } catch {
    return null;
  }
}

function tail(file, lines = 20) {
  try {
    return readFileSync(file, 'utf8').split('\n').slice(-lines).join('\n').trim();
  } catch {
    return '';
  }
}

function readChildren(pid) {
  try {
    const text = readFileSync(`/proc/${pid}/task/${pid}/children`, 'utf8').trim();
    return text ? text.split(/\s+/).map(Number) : [];
  } catch {
    return [];
  }
}

function treePids(rootPid) {
  const seen = new Set();
  const out = [];
  const walk = (pid) => {
    if (!Number.isInteger(pid) || seen.has(pid) || pid <= 1) return;
    if (!existsSync(`/proc/${pid}`)) return;
    seen.add(pid);
    out.push(pid);
    for (const child of readChildren(pid)) walk(child);
  };
  walk(rootPid);
  return out;
}

function pssKb(pid) {
  try {
    const text = readFileSync(`/proc/${pid}/smaps_rollup`, 'utf8');
    const m = /^Pss:\s+(\d+)\s+kB/m.exec(text);
    return m ? Number(m[1]) : 0;
  } catch {
    return 0;
  }
}

function memSnapshot(rootPid) {
  const pids = treePids(rootPid);
  let total = 0;
  for (const pid of pids) total += pssKb(pid);
  return { pss_kb: total, processes: pids.length, pids };
}

function procCounters(pid) {
  let ticks = 0;
  let wakeups = 0;
  try {
    const stat = readFileSync(`/proc/${pid}/stat`, 'utf8');
    const rest = stat.slice(stat.lastIndexOf(')') + 2).split(' ');
    ticks = Number(rest[11]) + Number(rest[12]); // utime + stime
  } catch {
    /* process exited */
  }
  try {
    const status = readFileSync(`/proc/${pid}/status`, 'utf8');
    const v = /^voluntary_ctxt_switches:\s+(\d+)/m.exec(status);
    const n = /^nonvoluntary_ctxt_switches:\s+(\d+)/m.exec(status);
    wakeups = Number(v?.[1] || 0) + Number(n?.[1] || 0);
  } catch {
    /* process exited */
  }
  return { ticks, wakeups };
}

function cpuSnapshot(rootPid) {
  const pids = treePids(rootPid);
  const per = new Map();
  let ticks = 0;
  let wakeups = 0;
  for (const pid of pids) {
    const c = procCounters(pid);
    per.set(pid, c);
    ticks += c.ticks;
    wakeups += c.wakeups;
  }
  return { ticks, wakeups, per, processes: pids.length };
}

function cpuDelta(before, after, seconds) {
  let ticks = 0;
  let wakeups = 0;
  for (const [pid, end] of after.per) {
    const start = before.per.get(pid) || { ticks: 0, wakeups: 0 };
    ticks += Math.max(0, end.ticks - start.ticks);
    wakeups += Math.max(0, end.wakeups - start.wakeups);
  }
  return {
    cpu_pct: (ticks / clkTick / seconds) * 100,
    wakeups,
    wakeups_per_s: wakeups / seconds,
  };
}

function killTree(rootPid) {
  const pids = treePids(rootPid);
  // Children first so the app cannot respawn them while we signal.
  for (const pid of [...pids].reverse()) {
    try {
      process.kill(pid, 'SIGTERM');
    } catch {
      /* gone */
    }
  }
  return pids;
}

async function waitTreeGone(rootPid, timeoutMs) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (treePids(rootPid).length === 0) return true;
    await sleep(100);
  }
  return treePids(rootPid).length === 0;
}

function runSyncLogged(cmd, env, logFile) {
  const fd = openSync(logFile, 'w');
  const res = spawnSync('bash', ['-c', cmd], { env, stdio: ['ignore', fd, fd] });
  closeSync(fd);
  if (res.status !== 0) {
    throw new Error(`command failed (exit ${res.status}): ${cmd}\n${tail(logFile)}`);
  }
}

function runLogged(cmd, env, logFile, timeoutMs) {
  return new Promise((resolve) => {
    const fd = openSync(logFile, 'w');
    const child = spawn('bash', ['-c', cmd], {
      env,
      stdio: ['ignore', fd, fd],
      detached: true,
    });
    let timedOut = false;
    const timer = setTimeout(() => {
      timedOut = true;
      try {
        process.kill(-child.pid, 'SIGKILL');
      } catch {
        /* gone */
      }
    }, Math.max(1000, timeoutMs));
    child.on('exit', (code, signal) => {
      clearTimeout(timer);
      closeSync(fd);
      resolve({ code, signal, timedOut });
    });
  });
}

function stats(values) {
  const nums = values.filter((v) => typeof v === 'number' && Number.isFinite(v));
  if (nums.length === 0) return null;
  const sorted = [...nums].sort((a, b) => a - b);
  const mid = Math.floor(sorted.length / 2);
  const median =
    sorted.length % 2 === 1 ? sorted[mid] : (sorted[mid - 1] + sorted[mid]) / 2;
  const round = (n) => Math.round(n * 100) / 100;
  return {
    n: nums.length,
    median: round(median),
    min: round(sorted[0]),
    max: round(sorted[sorted.length - 1]),
    mean: round(nums.reduce((a, b) => a + b, 0) / nums.length),
  };
}

function summarize(records) {
  const keys = [
    'ready_ms',
    'pss_ready_kb',
    'pss_settled_kb',
    'processes_ready',
    'processes_settled',
    'idle_cpu_pct',
    'idle_wakeups',
    'idle_wakeups_per_s',
    'pss_after_flow_kb',
    'processes_after_flow',
  ];
  const summary = {};
  for (const key of keys) {
    const values = records.map((r) => r[key]);
    if (values.some((v) => typeof v === 'number')) summary[key] = stats(values);
  }
  const flowStepNames = new Set();
  for (const r of records) {
    const steps = r.flow && r.flow.steps;
    if (steps && typeof steps === 'object') for (const k of Object.keys(steps)) flowStepNames.add(k);
  }
  if (flowStepNames.size > 0) {
    summary.flow_steps = {};
    for (const step of [...flowStepNames].sort()) {
      const values = records.map((r) => r.flow?.steps?.[step]);
      if (values.some((v) => typeof v === 'number')) summary.flow_steps[step] = stats(values);
    }
  }
  return summary;
}

function writeOutput(data) {
  mkdirSync(path.dirname(outFile), { recursive: true });
  const tmp = `${outFile}.tmp`;
  writeFileSync(tmp, JSON.stringify(data, null, 2) + '\n');
  renameSync(tmp, outFile);
}

function readMeta() {
  const file = process.env.BENCH_META_FILE;
  if (file) {
    const parsed = readJsonMaybe(file);
    if (parsed) return parsed;
  }
  if (process.env.BENCH_META) {
    try {
      return JSON.parse(process.env.BENCH_META);
    } catch {
      /* ignore */
    }
  }
  return {};
}

const result = {
  name,
  timestamp: new Date().toISOString(),
  machine: {
    platform: process.platform,
    kernel: os.release(),
    arch: process.arch,
    cpu_model: os.cpus()[0]?.model || 'unknown',
    cpu_count: os.cpus().length,
    total_mem_kb: Math.round(os.totalmem() / 1024),
    node_version: process.version,
  },
  meta: readMeta(),
  config: {
    runs,
    ready_timeout_ms: readyTimeoutMs,
    settle_ms: settleMs,
    idle_ms: idleMs,
    clk_tick: clkTick,
    start_command: startCmd,
    probe_command: probeCmd,
    prepare_command: prepareCmd || null,
    flow_command: flowCmd || null,
  },
  runs: [],
  summary: {},
};

let activeRootPid = null;

async function cleanupActive() {
  if (!activeRootPid) return;
  const pid = activeRootPid;
  activeRootPid = null;
  killTree(pid);
  if (!(await waitTreeGone(pid, 8000))) {
    for (const p of treePids(pid)) {
      try {
        process.kill(p, 'SIGKILL');
      } catch {
        /* gone */
      }
    }
    await waitTreeGone(pid, 3000);
  }
}

for (const sig of ['SIGINT', 'SIGTERM']) {
  process.on(sig, async () => {
    await cleanupActive();
    process.exit(130);
  });
}

console.log(`[measure] ${name}: ${runs} runs, output ${outFile}`);

for (let i = 1; i <= runs; i += 1) {
  const runDir = path.join(workRoot, `run-${i}`);
  rmSync(runDir, { recursive: true, force: true });
  mkdirSync(runDir, { recursive: true });
  const env = {
    ...process.env,
    BENCH_RUN_INDEX: String(i),
    BENCH_RUN_DIR: runDir,
  };
  const appLog = path.join(runDir, 'app.log');
  const probeLog = path.join(runDir, 'probe.log');
  const preparedLog = path.join(runDir, 'prepare.log');
  const readyFile = path.join(runDir, 'ready.ms');
  let rootPid = null;

  try {
    if (prepareCmd) runSyncLogged(prepareCmd, env, preparedLog);

    // Start the app. The start command should exec the app process so the
    // spawned pid is the app root (documented in docs/bench.md).
    const t0 = Date.now();
    const deadline = t0 + readyTimeoutMs;
    env.BENCH_START_MS = String(t0);
    env.BENCH_READY_FILE = readyFile;
    env.BENCH_DEADLINE_MS = String(deadline);

    const appFd = openSync(appLog, 'w');
    const appChild = spawn('bash', ['-c', startCmd], {
      env,
      stdio: ['ignore', appFd, appFd],
    });
    closeSync(appFd);
    rootPid = appChild.pid;
    activeRootPid = rootPid;
    let appExit = null;
    appChild.on('exit', (code, signal) => {
      appExit = { code, signal };
    });

    // Probe: blocks until ready, exits 0 on ready.
    const probeFd = openSync(probeLog, 'w');
    const probeChild = spawn('bash', ['-c', probeCmd], {
      env,
      stdio: ['ignore', probeFd, probeFd],
      detached: true,
    });
    closeSync(probeFd);
    const probeExited = new Promise((resolve) => {
      probeChild.on('exit', (code, signal) => resolve({ code, signal }));
    });

    let probeTimer = null;
    const timeoutReached = new Promise((resolve) => {
      probeTimer = setTimeout(() => resolve({ timeout: true }), Math.max(0, deadline - Date.now()) + 2000);
    });
    const appExitedPromise = new Promise((resolve) => {
      const poll = setInterval(() => {
        if (appExit) {
          clearInterval(poll);
          resolve({ appExited: appExit });
        }
      }, 50);
      probeExited.then(() => clearInterval(poll));
    });
    const outcome = await Promise.race([probeExited, timeoutReached, appExitedPromise]);
    clearTimeout(probeTimer);
    try {
      process.kill(-probeChild.pid, 'SIGKILL');
    } catch {
      /* probe already done */
    }

    if (outcome.timeout) {
      throw new Error(`probe timed out after ${readyTimeoutMs} ms\nprobe log:\n${tail(probeLog)}`);
    }
    if (outcome.appExited) {
      throw new Error(
        `app exited before ready (code ${outcome.appExited.code}, signal ${outcome.appExited.signal})\napp log:\n${tail(appLog)}\nprobe log:\n${tail(probeLog)}`,
      );
    }
    if (outcome.code !== 0) {
      if (appExit) {
        throw new Error(
          `app exited during probe (code ${appExit.code}, signal ${appExit.signal})\napp log:\n${tail(appLog)}`,
        );
      }
      throw new Error(`probe exited ${outcome.code}\nprobe log:\n${tail(probeLog)}`);
    }

    let readyMs;
    if (existsSync(readyFile)) {
      const readyEpoch = Number(readFileSync(readyFile, 'utf8').trim());
      if (Number.isFinite(readyEpoch) && readyEpoch >= t0) readyMs = readyEpoch - t0;
    }
    if (readyMs === undefined) readyMs = Date.now() - t0;

    const memReady = memSnapshot(rootPid);
    await sleep(settleMs);
    const memSettled = memSnapshot(rootPid);

    const idleStart = cpuSnapshot(rootPid);
    const idleStartWall = Date.now();
    await sleep(idleMs);
    const idleEndWall = Date.now();
    const idleEnd = cpuSnapshot(rootPid);
    const idleSec = (idleEndWall - idleStartWall) / 1000;
    const idle = cpuDelta(idleStart, idleEnd, idleSec);

    const record = {
      run: i,
      ready_ms: readinessRound(readyMs),
      pss_ready_kb: memReady.pss_kb,
      processes_ready: memReady.processes,
      pss_settled_kb: memSettled.pss_kb,
      processes_settled: memSettled.processes,
      idle_cpu_pct: round2(idle.cpu_pct),
      idle_wakeups: idle.wakeups,
      idle_wakeups_per_s: round2(idle.wakeups_per_s),
      idle_seconds: round2(idleSec),
      processes_idle_start: idleStart.processes,
      processes_idle_end: idleEnd.processes,
    };

    if (flowCmd) {
      const flowOut = path.join(runDir, 'flow.json');
      const flowLog = path.join(runDir, 'flow.log');
      const flowEnv = {
        ...env,
        BENCH_FLOW_OUT: flowOut,
        BENCH_APP_ROOT_PID: String(rootPid),
      };
      const flowStartWall = Date.now();
      const flowRes = await runLogged(flowCmd, flowEnv, flowLog, flowTimeoutMs);
      const flowWallMs = Date.now() - flowStartWall;
      const flowData = readJsonMaybe(flowOut);
      if (flowRes.code === 0 && flowData) {
        const steps = {};
        const rawSteps = flowData.steps || {};
        for (const [k, v] of Object.entries(rawSteps)) {
          if (typeof v === 'number' && Number.isFinite(v)) steps[k] = round2(v);
        }
        record.flow = {
          ok: true,
          wall_ms: round2(flowWallMs),
          steps,
          total_ms: typeof flowData.total_ms === 'number' ? round2(flowData.total_ms) : null,
        };
        const memAfter = memSnapshot(rootPid);
        record.pss_after_flow_kb = memAfter.pss_kb;
        record.processes_after_flow = memAfter.processes;
      } else {
        record.flow = {
          ok: false,
          wall_ms: round2(flowWallMs),
          error: flowRes.timedOut
            ? `flow timed out after ${flowTimeoutMs} ms`
            : `flow exited ${flowRes.code}${flowRes.signal ? ` (${flowRes.signal})` : ''}`,
          log_tail: tail(flowLog, 15),
        };
      }
    }

    result.runs.push(record);
    result.summary = summarize(result.runs);
    writeOutput(result);
    console.log(formatRun(record));
  } catch (error) {
    result.runs.push({ run: i, error: String(error && error.message ? error.message : error) });
    result.summary = summarize(result.runs.filter((r) => !r.error));
    result.errors = (result.errors || 0) + 1;
    writeOutput(result);
    console.error(`[measure] run ${i} failed: ${error && error.message ? error.message : error}`);
    if (rootPid) await stopRoot(rootPid);
    activeRootPid = null;
    console.error(`[measure] kept failed run logs in ${runDir}`);
    process.exit(1);
  }

  if (rootPid) await stopRoot(rootPid);
  activeRootPid = null;
  if (!keepRuns) rmSync(runDir, { recursive: true, force: true });
}

result.summary = summarize(result.runs.filter((r) => !r.error));
writeOutput(result);
console.log('\nSummary (median / min-max):');
for (const [key, s] of Object.entries(result.summary)) {
  if (!s || key === 'flow_steps') continue;
  console.log(`  ${key}: ${s.median} (${s.min} - ${s.max}) n=${s.n}`);
}
if (result.summary.flow_steps) {
  console.log('  flow steps (ms):');
  for (const [key, s] of Object.entries(result.summary.flow_steps)) {
    console.log(`    ${key}: ${s.median} (${s.min} - ${s.max}) n=${s.n}`);
  }
}

async function stopRoot(pid) {
  const pids = killTree(pid);
  if (pids.length === 0) return;
  if (!(await waitTreeGone(pid, 8000))) {
    for (const p of treePids(pid)) {
      try {
        process.kill(p, 'SIGKILL');
      } catch {
        /* gone */
      }
    }
    await waitTreeGone(pid, 3000);
  }
  await sleep(150);
}

function round2(n) {
  return Math.round(n * 100) / 100;
}

function readinessRound(n) {
  return Math.round(n);
}

function formatRun(r) {
  const parts = [
    `run ${r.run}: ready=${r.ready_ms}ms`,
    `pss=${r.pss_ready_kb}->${r.pss_settled_kb}kB`,
    `procs=${r.processes_ready}`,
    `idle=${r.idle_cpu_pct}%`,
    `wakeups=${r.idle_wakeups}`,
  ];
  if (r.flow) {
    parts.push(r.flow.ok ? `flow=${r.flow.total_ms ?? r.flow.wall_ms}ms` : `flow=FAILED`);
    if (r.pss_after_flow_kb) parts.push(`pss_after_flow=${r.pss_after_flow_kb}kB`);
  }
  return `[measure] ${parts.join(' ')}`;
}
