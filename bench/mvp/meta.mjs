#!/usr/bin/env node
// Writes benchmark metadata (app commit, NSGo version, build command) to stdout as JSON.
import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import path from 'node:path';

const root = process.env.BENCH_MVP_ROOT;
if (!root) {
  console.error('BENCH_MVP_ROOT is required');
  process.exit(2);
}

function git(args) {
  try {
    return execFileSync('git', ['-C', root, ...args], { encoding: 'utf8' }).trim();
  } catch {
    return null;
  }
}

function readText(file) {
  try {
    return readFileSync(file, 'utf8');
  } catch {
    return null;
  }
}

const yaml = readText(path.join(root, 'app/nsgo.yaml')) || '';
const version = /^version:\s*(\S+)/m.exec(yaml)?.[1] || null;
const name = /^name:\s*(\S+)/m.exec(yaml)?.[1] || null;
const id = /^id:\s*(\S+)/m.exec(yaml)?.[1] || null;

const meta = {
  app: 'FloCafe POS MVP (NSGo TSX)',
  commit: git(['rev-parse', 'HEAD']),
  app_version: version,
  app_name: name,
  app_id: id,
  build:
    'nsgo build -target linux_x64 -installers=false, run on a scratch copy of app/ and printer/ with licenses.unknown: warn (flocafe-nsgo/printer is a local module with no license text)',
  worktree_dirty: Boolean(git(['status', '--porcelain'])),
  window: 'Xvfb 1280x1024x24, no window manager, GDK_BACKEND=x11 (software GL, MESA llvmpipe)',
  readiness: 'bench/mvp/probe.py: Xvfb framebuffer shows the Tables heading and the first table row',
  flow: 'not measured: the release binary has no automation agent (nsgo dev -automation is dev-only)',
};
process.stdout.write(JSON.stringify(meta, null, 2) + '\n');
