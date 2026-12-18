#!/usr/bin/env node
// FloCafe POS flow: open a table, add 10 items, pay (cash).
// Hidden Electron windows throttle Playwright's rAF-based actionability checks,
// so the flow dispatches DOM clicks and polls with a fixed timer. That measures
// the app's handler, render and API time, not Playwright's stability waits.
// Writes { steps: { name: ms }, total_ms } to BENCH_FLOW_OUT.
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
const baseUrl = `http://localhost:${appPort}`;
const outFile = process.env.BENCH_FLOW_OUT;

const { chromium } = createRequire(path.join(appDir, 'frontend/package.json'))('playwright');

const steps = {};
const flowStart = Date.now();
const poll = { polling: 10 };

async function waitFor(page, fn, arg, timeout = 10_000) {
  await page.waitForFunction(fn, arg, { ...poll, timeout });
}

try {
  const browser = await chromium.connectOverCDP(`http://127.0.0.1:${cdpPort}`, { timeout: 10_000 });
  const pages = browser.contexts().flatMap((c) => c.pages());
  const page = pages.find((p) => p.url().startsWith(baseUrl));
  if (!page) throw new Error('app page not found over CDP');
  await waitFor(
    page,
    () => Boolean(document.querySelector('[data-testid="pos-product-grid"]')),
    null,
    10_000,
  );

  // 1. Open a table through the POS table picker.
  let t = Date.now();
  await page.evaluate(() =>
    document.querySelector('[data-testid="cart-table-button"]')?.click(),
  );
  await waitFor(page, () => Boolean(document.querySelector('[data-tour="pos-table-picker"]')));
  await page.evaluate(() =>
    document.querySelector('[data-tour="pos-table-picker"] .grid button')?.click(),
  );
  await waitFor(page, () => {
    const label = document
      .querySelector('[data-testid="cart-table-button"]')
      ?.getAttribute('aria-label');
    return (
      !document.querySelector('[data-tour="pos-table-picker"]') &&
      typeof label === 'string' &&
      label.startsWith('Table:')
    );
  });
  steps.open_table_ms = Date.now() - t;

  // 2. Add 10 units of the first product.
  t = Date.now();
  for (let i = 1; i <= 10; i += 1) {
    await page.evaluate(() =>
      document.querySelectorAll('[data-testid="pos-product-card"]')[0]?.click(),
    );
    await waitFor(
      page,
      (expected) => {
        const el = document.querySelector('[data-testid="cart-item-qty"]');
        return Boolean(el && el.textContent && el.textContent.trim() === String(expected));
      },
      i,
    );
  }
  steps.add_10_items_ms = Date.now() - t;

  // 3. Pay: open checkout, pick Cash, confirm, wait for the recorded state.
  t = Date.now();
  await page.evaluate(() => document.querySelector('[data-tour="pos-place-order"]')?.click());
  await waitFor(page, () => Boolean(document.querySelector('[data-tour="pos-pay"]')));
  const tOpen = Date.now();
  steps.pay_open_modal_ms = tOpen - t;

  // Wait for the tax preview (the confirm label carries the amount once loaded).
  await waitFor(page, () => {
    const pay = document.querySelector('[data-tour="pos-pay"]');
    const cash = document.querySelector('button[title="Cash"]');
    return Boolean(pay && cash && /\d/.test(pay.textContent || ''));
  });
  await page.evaluate(() => {
    const modal = document.querySelector('[data-testid="prepaid-checkout-modal"]');
    const button = modal?.querySelector('button[title="Cash"]');
    button?.click();
  });
  await waitFor(page, () => {
    const input = document.querySelector('input[aria-label="Cash amount"]');
    const pay = document.querySelector('[data-tour="pos-pay"]');
    return Boolean(
      input && Number(input.value) > 0 && pay && !(pay).disabled,
    );
  });
  const tCash = Date.now();
  steps.pay_select_cash_ms = tCash - tOpen;

  await page.evaluate(() => document.querySelector('[data-tour="pos-pay"]')?.click());
  await waitFor(
    page,
    () => {
      const modal = document.querySelector('[data-testid="prepaid-checkout-modal"]');
      return Boolean(modal && (modal.textContent || '').includes('Payment recorded!'));
    },
    null,
    60_000,
  );
  steps.pay_confirm_ms = Date.now() - tCash;
  steps.pay_ms = Date.now() - t;
  steps.total_ms = Date.now() - flowStart;

  if (outFile) {
    writeFileSync(outFile, JSON.stringify({ steps, total_ms: steps.total_ms }, null, 2));
  }
  console.log(`flow ok: ${JSON.stringify(steps)}`);
  process.exit(0);
} catch (error) {
  if (outFile) {
    writeFileSync(
      outFile,
      JSON.stringify({ steps, total_ms: Date.now() - flowStart, error: String(error) }, null, 2),
    );
  }
  console.error(`flow failed: ${error && error.stack ? error.stack : error}`);
  process.exit(1);
}
