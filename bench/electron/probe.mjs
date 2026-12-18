#!/usr/bin/env node
// FloCafe readiness probe: exits 0 when the POS screen is rendered in the
// app's own (hidden) Electron window. Writes the ready epoch ms to BENCH_READY_FILE.
import { createRequire } from 'node:module';
import { writeFileSync } from 'node:fs';
import path from 'node:path';

const appDir = process.env.FLO_APP_DIR;
if (!appDir) {
  console.error('FLO_APP_DIR is required');
  process.exit(2);
}
const cdpPort = process.env.BENCH_CDP_PORT || '9411';
const appPort = process.env.BENCH_APP_PORT || '3411';
const email = process.env.FLO_BENCH_EMAIL || 'owner@demo.local';
const password = process.env.FLO_BENCH_PASSWORD || 'bench-pass-123';
const deadline = Number(process.env.BENCH_DEADLINE_MS || Date.now() + 90_000);
const readyFile = process.env.BENCH_READY_FILE;
const baseUrl = `http://localhost:${appPort}`;

const { chromium } = createRequire(path.join(appDir, 'frontend/package.json'))('playwright');
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

async function waitForPageTarget() {
  while (Date.now() < deadline) {
    try {
      const res = await fetch(`http://127.0.0.1:${cdpPort}/json/list`);
      const targets = await res.json();
      const page = targets.find(
        (t) => t.type === 'page' && typeof t.url === 'string' && t.url.startsWith(baseUrl),
      );
      if (page) return;
    } catch {
      /* CDP not up yet */
    }
    await sleep(50);
  }
  throw new Error('timed out waiting for the Electron page on CDP');
}

async function waitForHealth() {
  while (Date.now() < deadline) {
    try {
      const res = await fetch(`http://127.0.0.1:${appPort}/api/health`);
      if (res.ok) return;
    } catch {
      /* server not up yet */
    }
    await sleep(50);
  }
  throw new Error('timed out waiting for /api/health');
}

async function login() {
  while (Date.now() < deadline) {
    try {
      const res = await fetch(`http://127.0.0.1:${appPort}/api/auth/login`, {
        method: 'POST',
        headers: { 'content-type': 'application/json' },
        body: JSON.stringify({ email, password, rememberMe: false }),
      });
      if (res.ok) {
        const data = await res.json();
        if (!data.access_token) throw new Error('login returned no access_token');
        return data;
      }
      if (res.status >= 400 && res.status < 500 && res.status !== 404) {
        throw new Error(`login failed: HTTP ${res.status} ${await res.text()}`);
      }
    } catch (error) {
      if (String(error && error.message).startsWith('login failed')) throw error;
    }
    await sleep(100);
  }
  throw new Error('timed out waiting for login');
}

try {
  await waitForPageTarget();
  const browser = await chromium.connectOverCDP(`http://127.0.0.1:${cdpPort}`, { timeout: 5000 });
  let page = null;
  while (!page && Date.now() < deadline) {
    const pages = browser.contexts().flatMap((c) => c.pages());
    page = pages.find((p) => p.url().startsWith(baseUrl)) || null;
    if (!page) await sleep(50);
  }
  if (!page) throw new Error('Electron window page not found over CDP');
  await page.waitForLoadState('domcontentloaded', { timeout: Math.max(1000, deadline - Date.now()) });
  await waitForHealth();
  const data = await login();
  const tenant = Array.isArray(data.tenants) && data.tenants.length === 1 ? data.tenants[0] : null;
  await page.evaluate(
    ({ token, tenant }) => {
      localStorage.setItem('token', token);
      if (tenant) localStorage.setItem('tenant', JSON.stringify(tenant));
    },
    { token: data.access_token, tenant },
  );
  await page.goto(`${baseUrl}/pos/`, {
    waitUntil: 'domcontentloaded',
    timeout: Math.max(1000, deadline - Date.now()),
  });
  const remaining = Math.max(1000, deadline - Date.now());
  await page.waitForSelector('[data-testid="pos-product-grid"]', {
    state: 'visible',
    timeout: remaining,
  });
  await page.waitForSelector('[data-testid="cart-shell"]', { state: 'visible', timeout: 5000 });
  const readyEpoch = Date.now();
  if (readyFile) writeFileSync(readyFile, String(readyEpoch));
  console.log(`ready at ${readyEpoch} (${page.url()})`);
  process.exit(0);
} catch (error) {
  console.error(`probe failed: ${error && error.stack ? error.stack : error}`);
  process.exit(1);
}
