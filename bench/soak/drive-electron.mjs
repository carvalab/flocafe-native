#!/usr/bin/env node
// Scripted shift for the FloCafe Electron app: for the given minutes, loop
// [open a table, sell 3-5 items, pay cash, order history, dashboard, back to POS].
// The app is already signed in and on /pos (bench/electron/probe.mjs did that).
// Hidden windows throttle Playwright actionability checks, so clicks are DOM
// clicks and waits poll on a 10 ms timer, as in bench/electron/flow.mjs.
// Writes {loops, errors, ...} to SOAK_OUT after every loop.
import { createRequire } from 'node:module';
import { renameSync, writeFileSync } from 'node:fs';
import path from 'node:path';

const appDir = process.env.FLO_APP_DIR;
if (!appDir) {
  console.error('FLO_APP_DIR is required');
  process.exit(2);
}
const cdpPort = process.env.BENCH_CDP_PORT || '9611';
const appPort = process.env.BENCH_APP_PORT || '3611';
const baseUrl = `http://localhost:${appPort}`;
const minutes = Number(process.env.SOAK_MINUTES || 3);
const outFile = process.env.SOAK_OUT || 'soak-electron.json';

const { chromium } = createRequire(path.join(appDir, 'frontend/package.json'))('playwright');
const poll = { polling: 10 };
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

const out = {
  app: 'electron',
  minutes,
  started_at: new Date().toISOString(),
  started_epoch: Date.now(),
  loops: 0,
  errors: 0,
  error_samples: [],
  done: false,
};

function save() {
  const tmp = `${outFile}.tmp`;
  writeFileSync(tmp, JSON.stringify(out, null, 2) + '\n');
  renameSync(tmp, outFile);
}

function fail(error) {
  out.errors += 1;
  if (out.error_samples.length < 50) {
    const text = String(error && error.message ? error.message : error);
    out.error_samples.push(text.slice(0, 400));
  }
}

async function tryWait(page, fn, arg, timeout) {
  try {
    await page.waitForFunction(fn, arg, { ...poll, timeout });
    return true;
  } catch {
    return false;
  }
}

async function click(page, selector) {
  return page.evaluate((sel) => Boolean(document.querySelector(sel)?.click?.() ?? false), selector);
}

async function posReady(page) {
  return tryWait(
    page,
    () => location.pathname.replace(/\/+$/, '') === '/pos' && Boolean(document.querySelector('[data-testid="pos-product-grid"]')),
    null,
    20_000,
  );
}

let stage = 'start';

async function shift(page, loop) {
  stage = 'open table';
  // 1. Open a table through the POS table picker (retry if the grid is not painted yet).
  let tableOk = false;
  for (let attempt = 0; attempt < 4 && !tableOk; attempt += 1) {
    if (!(await tryWait(page, () => Boolean(document.querySelector('[data-tour="pos-table-picker"]')), null, 1000))) {
      await click(page, '[data-testid="cart-table-button"]');
    }
    if (!(await tryWait(page, () => Boolean(document.querySelector('[data-tour="pos-table-picker"] .grid button')), null, 5000))) {
      continue;
    }
    await page.evaluate(() =>
      document.querySelector('[data-tour="pos-table-picker"] .grid button')?.click(),
    );
    tableOk = await tryWait(
      page,
      () => {
        const label = document.querySelector('[data-testid="cart-table-button"]')?.getAttribute('aria-label');
        return (
          !document.querySelector('[data-tour="pos-table-picker"]') &&
          typeof label === 'string' &&
          label.startsWith('Table:')
        );
      },
      null,
      2500,
    );
  }
  if (!tableOk) throw new Error('table was not selected');

  stage = 'add items';
  // 2. Sell 3 to 5 items: 3 to 5 units of the first product card that adds
  // directly to the cart. Cards with variants or add-ons open a modal instead;
  // Escape closes it and the next card (then the next category) is tried.
  const want = 3 + (loop % 3);
  let added = false;
  const catCount = await page.evaluate(
    () => document.querySelectorAll('[data-testid="pos-category-row"] button').length,
  );
  for (let c = 0; c < Math.max(1, catCount) && !added; c += 1) {
    if (c > 0) {
      await page.evaluate(
        (i) => document.querySelectorAll('[data-testid="pos-category-row"] button')[i]?.click(),
        c,
      );
      await sleep(400);
    }
    const cards = await page.evaluate(() => document.querySelectorAll('[data-testid="pos-product-card"]').length);
    let chosen = -1;
    for (let i = 0; i < cards && chosen < 0; i += 1) {
      await page.evaluate((idx) => document.querySelectorAll('[data-testid="pos-product-card"]')[idx]?.click(), i);
      const got = await tryWait(page, () => Boolean(document.querySelector('[data-testid="cart-item-qty"]')), null, 900);
      if (got) chosen = i;
      else {
        await page.keyboard.press('Escape').catch(() => {});
        await sleep(150);
      }
    }
    if (chosen < 0) continue;
    for (let q = 1; q <= want; q += 1) {
      if (q > 1) {
        await page.evaluate((idx) => document.querySelectorAll('[data-testid="pos-product-card"]')[idx]?.click(), chosen);
      }
      const ok = await tryWait(
        page,
        (expected) => {
          const el = document.querySelector('[data-testid="cart-item-qty"]');
          return Boolean(el && el.textContent && el.textContent.trim() === String(expected));
        },
        q,
        5000,
      );
      if (!ok) throw new Error(`cart qty did not reach ${q}`);
    }
    added = true;
  }
  if (!added) throw new Error('no product card added directly to the cart');

  stage = 'pay cash';
  // 3. Pay cash through the prepaid checkout modal.
  await click(page, '[data-tour="pos-place-order"]');
  if (!(await tryWait(page, () => Boolean(document.querySelector('[data-tour="pos-pay"]')), null, 10_000))) {
    throw new Error('checkout modal did not open');
  }
  if (
    !(await tryWait(
      page,
      () => {
        const pay = document.querySelector('[data-tour="pos-pay"]');
        const cash = document.querySelector('button[title="Cash"]');
        return Boolean(pay && cash && /\d/.test(pay.textContent || ''));
      },
      null,
      10_000,
    ))
  ) {
    throw new Error('checkout preview did not load');
  }
  await page.evaluate(() => {
    const modal = document.querySelector('[data-testid="prepaid-checkout-modal"]');
    modal?.querySelector('button[title="Cash"]')?.click();
  });
  if (
    !(await tryWait(
      page,
      () => {
        const input = document.querySelector('input[aria-label="Cash amount"]');
        const pay = document.querySelector('[data-tour="pos-pay"]');
        return Boolean(input && Number(input.value) > 0 && pay && !pay.disabled);
      },
      null,
      10_000,
    ))
  ) {
    throw new Error('cash amount not ready');
  }
  await click(page, '[data-tour="pos-pay"]');
  if (
    !(await tryWait(
      page,
      () => {
        const modal = document.querySelector('[data-testid="prepaid-checkout-modal"]');
        return Boolean(modal && (modal.textContent || '').includes('Payment recorded!'));
      },
      null,
      60_000,
    ))
  ) {
    throw new Error('payment was not recorded');
  }
  await page.evaluate(() => {
    const modal = document.querySelector('[data-testid="prepaid-checkout-modal"]');
    if (!modal) return;
    const done = [...modal.querySelectorAll('button')].find((b) =>
      /^Done$/i.test((b.textContent || '').trim()),
    );
    (done || modal.querySelector('button'))?.click();
  });
  if (
    !(await tryWait(page, () => !document.querySelector('[data-testid="prepaid-checkout-modal"]'), null, 10_000))
  ) {
    throw new Error('checkout modal did not close');
  }

  stage = 'order history';
  // 4. Order history.
  await click(page, 'a[data-tour="nav-orders"]');
  const onOrders =
    (await tryWait(
      page,
      () =>
        location.pathname.replace(/\/+$/, '') === '/orders' &&
        Boolean(document.querySelector('[data-testid="orders-master-pane"]')),
      null,
      15_000,
    )) ||
    (await tryWait(
      page,
      () => location.pathname.replace(/\/+$/, '') === '/orders' && document.body.innerText.length > 100,
      null,
      5000,
    ));
  if (!onOrders) throw new Error('orders page did not open');
  await sleep(800);

  stage = 'dashboard';
  // 5. Dashboard.
  await click(page, 'a[data-tour="nav-dashboard"]');
  const onDash = await tryWait(
    page,
    () => location.pathname.replace(/\/+$/, '') === '/dashboard' && document.body.innerText.length > 100,
    null,
    15_000,
  );
  if (!onDash) throw new Error('dashboard page did not open');
  await sleep(800);

  stage = 'back to pos';
  // 6. Back to POS.
  await click(page, 'a[data-tour="nav-pos"]');
  if (!(await posReady(page))) throw new Error('POS did not reopen');
}

try {
  const browser = await chromium.connectOverCDP(`http://127.0.0.1:${cdpPort}`, { timeout: 15_000 });
  const pages = browser.contexts().flatMap((c) => c.pages());
  const page = pages.find((p) => p.url().startsWith(baseUrl));
  if (!page) throw new Error('app page not found over CDP');
  save();

  const endAt = out.started_epoch + minutes * 60_000;
  let loop = 0;
  let consecutive = 0;
  while (Date.now() < endAt) {
    try {
      await shift(page, loop);
      out.loops += 1;
      consecutive = 0;
    } catch (error) {
      fail(new Error(`${stage}: ${error && error.message ? error.message : error}`));
      consecutive += 1;
      try {
        await click(page, 'a[data-tour="nav-pos"]');
        await page.keyboard.press('Escape').catch(() => {});
        if (!(await posReady(page))) {
          await page.goto(`${baseUrl}/pos/`, { waitUntil: 'domcontentloaded', timeout: 15_000 });
          await posReady(page);
        }
      } catch {
        /* the next loop records the error */
      }
      if (consecutive >= 3) break;
      if (await page.evaluate(() => !document.querySelector('[data-testid="pos-product-grid"]')).catch(() => true)) {
        break;
      }
    }
    loop += 1;
    out.elapsed_s = Math.round((Date.now() - out.started_epoch) / 1000);
    save();
  }
  out.ended_at = new Date().toISOString();
  out.ended_epoch = Date.now();
  out.done = true;
  save();
  console.log(`electron soak: loops=${out.loops} errors=${out.errors}`);
  process.exit(0);
} catch (error) {
  fail(error);
  out.ended_at = new Date().toISOString();
  out.ended_epoch = Date.now();
  out.done = false;
  save();
  console.error(`electron soak failed: ${error && error.stack ? error.stack : error}`);
  process.exit(1);
}
