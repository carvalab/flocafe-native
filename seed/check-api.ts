// Schema health + HTTP oracle check on a throwaway copy of the seed DB.
// Copied into the FloCafe source copy by seed/check.sh and run with tsx.
import fs from 'node:fs';

const dbCopy = process.argv[2];
const shimDir = process.argv[3];
if (!dbCopy || !shimDir) throw new Error('usage: check-api.ts <db-copy> <shim-dir>');
fs.mkdirSync(shimDir, { recursive: true });
const port = 35000 + (process.pid % 1000);
process.env.FLO_E2E_DB_PATH = dbCopy;
process.env.FLO_SHIM_USER_DATA = shimDir;
process.env.PORT = String(port);
process.env.JWT_SECRET = 'seed-check-local-secret';
process.env.FLO_E2E_SKIP_OPTIONAL_NETWORK = '1';
process.env.FLO_MATRIX_OFFLINE = '1';

async function main() {
  const { initDatabase, getDatabase, getCurrentSchemaVersion, MIGRATIONS } = await import('./main/db');
  const { runHealthCheck } = await import('./main/services/schema-health');
  const { startServer, stopServer } = await import('./main/server');

  function assert(cond: unknown, message: string): void {
    if (!cond) throw new Error(`check failed: ${message}`);
  }
  function round2(n: number): number {
    return Math.round((Number(n) || 0) * 100) / 100;
  }
  function near(a: number, b: number, label: string): void {
    assert(Math.abs(round2(a) - round2(b)) <= 0.011, `${label}: api=${a} sql=${b}`);
  }

  initDatabase();
  const db = getDatabase();
  const liveVersion = getCurrentSchemaVersion();
  const targetVersion = (MIGRATIONS as Array<{ version: number }>)[MIGRATIONS.length - 1].version;
  assert(liveVersion === targetVersion, `user_version ${liveVersion} != FloCafe target ${targetVersion}`);
  const health = runHealthCheck(db);
  if (health.findings.length > 0) {
    console.error(JSON.stringify(health.findings.slice(0, 5), null, 2));
    throw new Error(`schema health found ${health.findings.length} issue(s)`);
  }
  console.log(`[check] schema health ok at v${liveVersion} (${health.findings.length} findings)`);

  await startServer();
  const base = `http://127.0.0.1:${port}`;
  try {
    const healthRes = await fetch(`${base}/api/health`);
    assert(healthRes.ok, `/api/health returned ${healthRes.status}`);
    const loginRes = await fetch(`${base}/api/auth/login`, {
      method: 'POST',
      headers: { 'content-type': 'application/json' },
      body: JSON.stringify({ email: 'owner@demo.local', password: 'bench-pass-123', rememberMe: false }),
    });
    assert(loginRes.ok, `login returned ${loginRes.status}: `);
    const login = (await loginRes.json()) as { access_token?: string };
    assert(login.access_token, 'login returned no token');
    const headers = { authorization: `Bearer ${login.access_token}` };

    const dates = (db
      .prepare("SELECT substr(created_at, 1, 10) AS d FROM orders WHERE status != 'cancelled' GROUP BY d ORDER BY d")
      .all() as Array<{ d: string }>).map((r) => r.d);
    assert(dates.length >= 2, 'need at least two dates with orders');
    const testDates = [dates[0], dates[dates.length - 1]];

    for (const date of testDates) {
      const dayStart = `${date} 00:00:00`;
      const next = new Date(`${date}T00:00:00Z`);
      next.setUTCDate(next.getUTCDate() + 1);
      const dayEnd = `${next.toISOString().slice(0, 10)} 00:00:00`;

      // Orders endpoint: all orders of the day.
      const ordRes = await fetch(`${base}/api/orders?start_date=${date}&end_date=${date}&per_page=500`, { headers });
      assert(ordRes.ok, `orders ${date} returned ${ordRes.status}: `);
      const ordJson = (await ordRes.json()) as { orders: Array<{ id: number; total: number }> };
      const sqlOrders = db
        .prepare('SELECT COUNT(*) AS c, COALESCE(SUM(total), 0) AS t FROM orders WHERE created_at >= ? AND created_at < ?')
        .get(dayStart, dayEnd) as { c: number; t: number };
      assert(ordJson.orders.length === sqlOrders.c, `orders count ${date}: api=${ordJson.orders.length} sql=${sqlOrders.c}`);
      const apiOrderSum = ordJson.orders.reduce((s, o) => s + Number(o.total || 0), 0);
      near(apiOrderSum, sqlOrders.t, `orders total ${date}`);

      // Reports summary endpoint.
      const sumRes = await fetch(`${base}/api/reports/summary?date=${date}`, { headers });
      assert(sumRes.ok, `reports/summary ${date} returned ${sumRes.status}: `);
      const sumJson = (await sumRes.json()) as any;
      const sqlSummaryOrders = db
        .prepare(
          "SELECT COUNT(*) AS c, COALESCE(SUM(total), 0) AS t FROM orders WHERE created_at >= ? AND created_at < ? AND status != 'cancelled'",
        )
        .get(dayStart, dayEnd) as { c: number; t: number };
      assert(sumJson.summary.orders.count === sqlSummaryOrders.c, `summary orders count ${date}: api=${sumJson.summary.orders.count} sql=${sqlSummaryOrders.c}`);
      near(sumJson.summary.orders.total, sqlSummaryOrders.t, `summary orders total ${date}`);
      const sqlBills = db
        .prepare(
          `SELECT COUNT(*) AS c, COALESCE(SUM(b.total), 0) AS t,
            COALESCE((SELECT SUM(b2.paid_amount) FROM bills b2 JOIN orders o2 ON o2.id = b2.order_id
              WHERE b2.paid_at >= ? AND b2.paid_at < ? AND o2.status != 'cancelled'), 0)
            - COALESCE((SELECT SUM(CAST(r.amount_cents AS REAL)) / 100.0 FROM refunds r
              JOIN bills b3 ON b3.id = r.bill_id JOIN orders o3 ON o3.id = b3.order_id
              WHERE r.created_at >= ? AND r.created_at < ? AND o3.status != 'cancelled'), 0) AS collected
           FROM bills b JOIN orders o ON o.id = b.order_id
           WHERE b.created_at >= ? AND b.created_at < ? AND o.status != 'cancelled'`,
        )
        .get(dayStart, dayEnd, dayStart, dayEnd, dayStart, dayEnd) as { c: number; t: number; collected: number };
      assert(sumJson.summary.bills.count === sqlBills.c, `summary bills count ${date}: api=${sumJson.summary.bills.count} sql=${sqlBills.c}`);
      near(sumJson.summary.bills.total, sqlBills.t, `summary bills total ${date}`);
      near(sumJson.summary.bills.collected, sqlBills.collected, `summary collected ${date}`);

      // Sales report endpoint: daily series and order types.
      const salesRes = await fetch(`${base}/api/reports/sales?start_date=${date}&end_date=${date}`, { headers });
      assert(salesRes.ok, `reports/sales ${date} returned ${salesRes.status}: `);
      const salesJson = (await salesRes.json()) as any;
      const dayRow = salesJson.sales.dailySales.find((r: any) => r.date === date) || { orders: 0, sales: 0 };
      assert(dayRow.orders === sqlSummaryOrders.c, `sales orders count ${date}: api=${dayRow.orders} sql=${sqlSummaryOrders.c}`);
      near(dayRow.sales, sqlSummaryOrders.t, `sales total ${date}`);
      const sqlTypes = db
        .prepare("SELECT type, COUNT(*) AS c, COALESCE(SUM(total),0) AS t FROM orders WHERE created_at >= ? AND created_at < ? AND status != 'cancelled' GROUP BY type")
        .all(dayStart, dayEnd) as Array<{ type: string; c: number; t: number }>;
      const apiTypes = salesJson.sales.byOrderType as Array<{ type: string; count: number; total: number }>;
      assert(apiTypes.length === sqlTypes.length, `sales order types length ${date}`);
      for (const row of sqlTypes) {
        const match = apiTypes.find((r) => r.type === row.type);
        assert(!!match, `sales order type missing ${date} ${row.type}`);
        assert(match!.count === row.c, `sales order type count ${date} ${row.type}`);
        near(match!.total, row.t, `sales order type total ${date} ${row.type}`);
      }
      console.log(`[check] ${date}: orders=${sqlOrders.c} total=${round2(sqlOrders.t)} bills=${sqlBills.c} collected=${round2(sqlBills.collected)}`);
    }
  } finally {
    await stopServer();
  }
  process.exit(0);
}
main().catch((error) => {
  console.error(error);
  process.exit(1);
});
