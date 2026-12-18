#!/usr/bin/env node
// Wait until the hidden FloCafe Electron window has loaded a real page (not
// the bare root URL). On the 807 MB DB the app's first-run cache clear can
// restart Chromium's network service while the first page loads, leaving the
// window stuck at "/" with no mounted document; CDP connectOverCDP then hangs
// and blanks the page. When the page stays at the root, navigate it once over
// raw CDP (Page.navigate answers even when Playwright's connect hangs).
const cdp = `http://127.0.0.1:${process.env.BENCH_CDP_PORT || '9611'}`;
const base = `http://localhost:${process.env.BENCH_APP_PORT || '3611'}`;
const sleep = (ms) => new Promise((r) => setTimeout(r, ms));

async function pageTarget() {
  try {
    const list = await (await fetch(`${cdp}/json/list`)).json();
    return list.find((t) => t.type === 'page') || null;
  } catch {
    return null;
  }
}

function loaded(url) {
  if (typeof url !== 'string' || !url.startsWith(base)) return false;
  return url.slice(base.length).replace(/\/+$/, '') !== '';
}

let t = null;
const appear = Date.now() + 120000;
while (Date.now() < appear) {
  t = await pageTarget();
  if (t) break;
  await sleep(250);
}
if (!t) {
  console.error('no page target appeared');
  process.exit(1);
}

const settle = Date.now() + 25000;
while (Date.now() < settle) {
  t = await pageTarget();
  if (t && loaded(t.url)) {
    console.log(`page loaded at ${t.url}`);
    process.exit(0);
  }
  await sleep(250);
}

console.error(`page stuck at ${JSON.stringify(t && t.url)}; navigating to /auth/login/`);
try {
  const ws = new WebSocket(t.webSocketDebuggerUrl);
  await new Promise((res, rej) => {
    ws.onopen = res;
    ws.onerror = () => rej(new Error('cdp ws error'));
  });
  ws.send(JSON.stringify({ id: 1, method: 'Page.navigate', params: { url: `${base}/auth/login/` } }));
  await sleep(3000);
  const again = Date.now() + 30000;
  while (Date.now() < again) {
    t = await pageTarget();
    if (t && loaded(t.url)) {
      console.log(`page loaded after navigate at ${t.url}`);
      ws.close();
      process.exit(0);
    }
    await sleep(250);
  }
  console.error(`page still ${JSON.stringify(t && t.url)} after navigate`);
  ws.close();
} catch (e) {
  console.error(`navigate failed: ${e && e.message}`);
}
process.exit(1);
