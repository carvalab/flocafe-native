// Reads staff, customers, PIN login and auth audit rows through FloCafe's own
// API routes on the same migrated DB copy and compares them with the values
// the MVP packages wrote.
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/flocafe-staff-customers-reader.ts <dir>
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-staff-customers-reader.ts <dir>');
const mvp = JSON.parse(fs.readFileSync(path.join(scratch, 'mvp.json'), 'utf8'));
const mvpAudit = JSON.parse(fs.readFileSync(path.join(scratch, 'mvp-audit.json'), 'utf8'));

const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => scratch, getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

function sameJSON(a: unknown, b: unknown): boolean {
  const norm = (v: any): any => {
    if (Array.isArray(v)) return v.map(norm);
    if (v && typeof v === 'object') {
      return Object.fromEntries(Object.keys(v).sort().map((k) => [k, norm(v[k])]));
    }
    return v;
  };
  return JSON.stringify(norm(a)) === JSON.stringify(norm(b));
}

async function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const { authRoutes } = require(path.join(FLO, 'main/routes/auth'));
  const { staffRoutes } = require(path.join(FLO, 'main/routes/staff'));
  const { customerRoutes } = require(path.join(FLO, 'main/routes/customers'));

  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({
    '/api/auth': authRoutes,
    '/api/staff': staffRoutes,
    '/api/customers': customerRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);
  const get = async (url: string) => {
    const res = await setup.api(baseUrl, url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };

  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (!sameJSON(actual, expected)) {
      failures.push(`${label}: FloCafe read ${JSON.stringify(actual)}, MVP saved ${JSON.stringify(expected)}`);
    } else {
      console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
    }
  };

  try {
    // ── Staff ────────────────────────────────────────────────────────────────
    const staffList: any[] = (await get('/api/staff')).staff || [];
    const byId = (id: string) => staffList.find((s) => s.id === id);
    const created = byId(mvp.staff.id);
    check('staff listed', Boolean(created), true);
    if (created) {
      check('staff name', created.name, mvp.staff.name);
      check('staff email', created.email, mvp.staff.email);
      check('staff role', created.role, mvp.staff.role);
      check('staff has_pin', created.has_pin, 1);
      check('staff is_active', created.is_active, 1);
    }
    const deactivated = byId(mvp.deactivated.id);
    check('deactivated staff listed', Boolean(deactivated), true);
    if (deactivated) check('deactivated staff is_active', deactivated.is_active, 0);

    // FloCafe's own PIN login accepts the edited PIN on the active staff member.
    const pinLogin = await setup.api(baseUrl, '/api/auth/pin-login', {
      method: 'POST',
      body: { user_id: mvp.staff.id, pin: '13579' },
    });
    check('FloCafe PIN login status', pinLogin.status, 200);
    if (pinLogin.status === 200) {
      check('FloCafe PIN login user', pinLogin.data.user.id, mvp.staff.id);
      check('FloCafe PIN login role', pinLogin.data.user.role, mvp.staff.role);
    }

    // ── Customers ────────────────────────────────────────────────────────────
    const customers: any[] = (await get('/api/customers?search=Roundtrip')).data || [];
    const custById = (id: string) => customers.find((c) => c.id === id);
    const listedIds = customers.map((c) => c.id).sort();
    check('customer search lists both ids', listedIds, [...mvp.searchIDs].sort());
    const c1 = custById(mvp.customer.id);
    check('customer listed', Boolean(c1), true);
    if (c1) {
      check('customer name', c1.name, mvp.customer.name);
      check('customer phone', c1.phone, mvp.customer.phone);
      check('customer country_code', c1.country_code, mvp.customer.countryCode);
      check('customer email', c1.email, mvp.customer.email);
      check('customer address', c1.address || '', mvp.customer.address);
      check('customer notes', c1.notes || '', mvp.customer.notes);
      check('customer visits_count', c1.visits_count, mvp.detail.visits);
      check('customer total_spent', c1.total_spent, mvp.detail.totalSpent);
      check('customer wallet_balance', c1.wallet_balance, mvp.detail.walletBalance);
    }
    const c2 = custById(mvp.secondCustomer.id);
    check('second customer listed', Boolean(c2), true);
    if (c2) {
      check('second customer name', c2.name, mvp.secondCustomer.name);
      check('second customer phone', c2.phone, mvp.secondCustomer.phone);
    }

    const detail = (await get(`/api/customers/${mvp.customer.id}`)).customer;
    check('customer detail walletBalance', detail.walletBalance, mvp.detail.walletBalance);
    check('customer detail recentOrders count', (detail.recentOrders || []).length, mvp.detail.recentOrders.length);
    if ((detail.recentOrders || []).length > 0) {
      check('customer detail recent order number', detail.recentOrders[0].order_number, mvp.detail.recentOrders[0].orderNumber);
      check('customer detail recent order total', detail.recentOrders[0].total, mvp.detail.recentOrders[0].total);
    }
    check('customer detail loyaltyHistory count', (detail.loyaltyHistory || []).length, mvp.detail.loyaltyHistory.length);

    // ── Lockout and audit rows ───────────────────────────────────────────────
    const statuses: number[] = [];
    const remaining: number[] = [];
    let fifth: any = null;
    let sixth: any = null;
    for (let i = 0; i < 6; i++) {
      const res = await setup.api(baseUrl, '/api/auth/pin-login', {
        method: 'POST',
        body: { user_id: mvp.lockoutStaff.id, pin: '0000' },
      });
      statuses.push(res.status);
      remaining.push(res.data.attempts_remaining);
      if (i === 4) fifth = res;
      if (i === 5) sixth = res;
    }
    check('lockout statuses', statuses, [401, 401, 401, 401, 401, 429]);
    const mvpRemaining = mvpAudit.rows
      .filter((r: any) => r.outcome === 'failure')
      .map((r: any) => r.details.attempts_remaining);
    check('lockout attempts_remaining sequence', remaining.slice(0, 5), mvpRemaining);
    check('fifth attempt lockout_minutes', fifth?.data?.lockout_minutes, 15);
    check('locked attempt message', String(sixth?.data?.error || ''), mvpAudit.attemptErrs[5]);

    const floRows = (
      db
        .prepare(
          `SELECT user_id, event_type, outcome, ip_address, details_json
           FROM auth_audit_log WHERE user_id = ? ORDER BY id DESC LIMIT 6`,
        )
        .all(mvp.lockoutStaff.id) as any[]
    ).reverse();
    check('audit row count', floRows.length, mvpAudit.rows.length);
    for (let i = 0; i < Math.min(floRows.length, mvpAudit.rows.length); i++) {
      const flo = floRows[i];
      const mine = mvpAudit.rows[i];
      check(`audit row ${i} user_id`, flo.user_id, mine.user_id);
      check(`audit row ${i} event_type`, flo.event_type, 'pin_login');
      check(`audit row ${i} outcome`, flo.outcome, mine.outcome);
      check(`audit row ${i} details`, JSON.parse(flo.details_json || '{}'), mine.details);
      check(`audit row ${i} has ip`, Boolean(flo.ip_address), Boolean(mine.ip_address));
    }
    const successRow = db
      .prepare(
        `SELECT user_id, event_type, outcome, ip_address, details_json
         FROM auth_audit_log WHERE user_id = ? ORDER BY id DESC LIMIT 1`,
      )
      .get(mvp.staff.id) as any;
    check('success audit outcome', successRow?.outcome, mvpAudit.successRow.outcome);
    check('success audit details', JSON.parse(successRow?.details_json || '{}'), mvpAudit.successRow.details);
    check('success audit has ip', Boolean(successRow?.ip_address), Boolean(mvpAudit.successRow.ip_address));
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe staff/customers round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe staff/customers round-trip passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
