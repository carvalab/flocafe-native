// Settings, tax pack, staff, catalog, customers and summary writer for the
// deterministic FloCafe seed. Imported by seed/generate.ts inside the
// read-only FloCafe source copy.
import fs from 'node:fs';
import path from 'node:path';
import crypto from 'node:crypto';
import bcrypt from 'bcryptjs';
import { upsertSettings, getDatabase } from './main/db';
import { recordAudit } from './main/services/audit-log';

export interface Row {
  [key: string]: any;
}

export const OWNER_ID = 'usr-owner';
export const MANAGER_ID = 'usr-manager';

export interface CafeSetup {
  customMethodName: string;
  customMethodId: number;
  staffDefs: Array<{ id: string; name: string; email: string; role: string; pin: string }>;
  categoryDefs: Array<[string, string, string, string, number, number]>;
  customerIds: string[];
}

export function setupCafe(
  db: ReturnType<typeof getDatabase>,
  rng: () => number,
  fmt: (ms: number) => string,
  setupAt: string,
  START_DAY_MS: number,
  END_DAY_MS: number,
  DAY_MS: number,
): CafeSetup {
  // ── Settings, tax pack, staff, catalog, customers ────────────────────────────
  const chargeDefs = [
    {
      id: 'service_charge',
      name: 'Service Charge',
      type: 'percentage',
      value: 10,
      calculation_basis: 'net',
      order_types: ['dine_in'],
      is_optional: false,
      is_default_active: true,
      tax_category_id: 'service_charge',
      is_active: true,
    },
    {
      id: 'packaging_charge',
      name: 'Takeaway Packaging',
      type: 'fixed',
      value: 0.5,
      calculation_basis: 'net',
      order_types: ['takeaway'],
      is_optional: true,
      is_default_active: true,
      tax_category_id: 'packaging',
      is_active: true,
    },
  ];

  upsertSettings({
    business_name: 'Maple Street Cafe',
    business_type: 'restaurant',
    country: 'US',
    currency: 'USD',
    currency_symbol: '$',
    timezone: 'UTC',
    language: 'en',
    business_address: '214 Maple Street, Portland, OR',
    business_phone: '+15035550142',
    address: '214 Maple Street, Portland, OR',
    phone: '+15035550142',
    email: 'owner@demo.local',
    setup_profile: 'demo',
    service_model: 'finedine',
    onboarding_completed: 'true',
    billing_type: 'postpaid',
    tables_required: 'true',
    taxes_enabled: 'true',
    tax_registered: 'true',
    tax_registration_number: '12-3456789',
    tax_scheme: 'regular',
    split_checks_enabled: 'true',
    discount_requires_approval: 'false',
    card_transaction_id_required: 'false',
    kds_enabled: 'true',
    require_kitchen_delivered_before_settlement: 'false',
    require_open_shift: 'false',
    one_shift_per_staff: 'false',
    loyalty_enabled: 'false',
    global_cashback_percent: '0',
    custom_charges: JSON.stringify(chargeDefs),
    anonymous_data_consent: 'false',
    telemetry_enabled: 'false',
    diagnostics_consent: 'false',
    cloud_sync_enabled: '0',
    cloud_connected: 'false',
  });

  const packJsonText = fs.readFileSync(
    path.resolve(process.cwd(), 'main/tax-packs/community-united-states.json'),
    'utf8',
  );
  const packDef = JSON.parse(packJsonText);
  const packVersionId = `${packDef.id}@${packDef.version}`;
  db.prepare(
    `INSERT INTO country_packs (id, publisher, country, jurisdiction, active_version_id, status,
       disclaimer_acknowledged_at, disclaimer_acknowledged_by, created_at, updated_at)
     VALUES (?, ?, ?, ?, ?, 'active', ?, ?, ?, ?)`,
  ).run(
    packDef.id,
    packDef.publisher,
    packDef.country,
    packDef.jurisdiction,
    packVersionId,
    setupAt,
    OWNER_ID,
    setupAt,
    setupAt,
  );
  db.prepare("UPDATE country_packs SET status = 'installed', updated_at = ? WHERE id = 'local-generic'").run(
    setupAt,
  );
  db.prepare(
    `INSERT INTO country_pack_versions (id, pack_id, version, schema_version, manifest_json, pack_json,
       digest, signature, effective_from, effective_to, min_flo_version, published_at, status, created_at)
     VALUES (?, ?, ?, ?, ?, ?, ?, NULL, ?, NULL, ?, ?, 'active', ?)`,
  ).run(
    packVersionId,
    packDef.id,
    packDef.version,
    packDef.schemaVersion,
    JSON.stringify({ packId: packDef.id, version: packDef.version }),
    packJsonText,
    crypto.createHash('sha256').update(packJsonText).digest('hex'),
    packDef.effectiveFrom,
    packDef.minFloVersion,
    packDef.publishedAt,
    setupAt,
  );
  for (const c of packDef.categories) {
    db.prepare(
      `INSERT INTO tax_categories (id, pack_version_id, category_id, label, default_behavior, definition_json, created_at)
       VALUES (?, ?, ?, ?, ?, ?, ?)`,
    ).run(`${packVersionId}:category:${c.id}`, packVersionId, c.id, c.label, c.defaultBehavior || null, JSON.stringify(c), setupAt);
  }
  for (const r of packDef.rules) {
    db.prepare(
      `INSERT INTO tax_rules (id, pack_version_id, rule_id, label, calculation_type, rate, amount,
         applies_per, base_rule_ids, definition_json, created_at)
       VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
    ).run(
      `${packVersionId}:rule:${r.id}`,
      packVersionId,
      r.id,
      r.label,
      r.type,
      r.rate || null,
      r.amount || null,
      r.appliesPer || null,
      JSON.stringify(r.baseRuleIds || []),
      JSON.stringify(r),
      setupAt,
    );
  }
  for (const kind of ['packaging', 'service_charge']) {
    db.prepare(
      `INSERT INTO tax_overrides (id, pack_version_id, entity_type, entity_id, field_name, value_json,
         created_by_user_id, created_at, updated_at)
       VALUES (?, ?, ?, NULL, 'tax_category_id', ?, ?, ?, ?)`,
    ).run(`taxovr-${kind}`, packVersionId, kind, JSON.stringify({ categoryId: kind }), OWNER_ID, setupAt, setupAt);
  }
  db.prepare(
    `INSERT INTO tax_config_audit (action, pack_id, pack_version_id, override_id, actor_user_id, details_json, created_at)
     VALUES ('install_pack', ?, ?, NULL, ?, ?, ?)`,
  ).run(packDef.id, packVersionId, OWNER_ID, JSON.stringify({ version: packDef.version }), setupAt);

  const customMethodName = 'Meal Voucher';
  const pmRun = db
    .prepare('INSERT INTO payment_methods (name, is_active, sort_order, created_at, updated_at) VALUES (?, 1, 10, ?, ?)')
    .run(customMethodName, setupAt, setupAt);
  const customMethodId = Number(pmRun.lastInsertRowid);
  recordAudit({
    action: 'payment_method.created',
    entityId: customMethodId,
    entityName: customMethodName,
    actor: { type: 'staff', id: OWNER_ID },
    source: 'pos',
    db,
  });

  const staffDefs = [
    { id: OWNER_ID, name: 'Maya Thompson', email: 'owner@demo.local', role: 'owner', pin: '4321' },
    { id: MANAGER_ID, name: 'Daniel Ruiz', email: 'manager@demo.local', role: 'manager', pin: '2468' },
    { id: 'usr-cashier', name: 'Sofia Chen', email: 'cashier@demo.local', role: 'cashier', pin: '1357' },
    { id: 'usr-server', name: 'Liam Patel', email: 'server@demo.local', role: 'server', pin: '8642' },
    { id: 'usr-chef', name: 'Noah Kim', email: 'chef@demo.local', role: 'chef', pin: '9753' },
  ];
  const passwordHash = bcrypt.hashSync('bench-pass-123', 10);
  for (const s of staffDefs) {
    db.prepare(
      `INSERT INTO users (id, name, email, password, role, pin, pin_hash, is_active, terms_accepted_at,
         station_assignments_configured, created_at, updated_at)
       VALUES (?, ?, ?, ?, ?, NULL, ?, 1, ?, 0, ?, ?)`,
    ).run(s.id, s.name, s.email, passwordHash, s.role, bcrypt.hashSync(s.pin, 10), setupAt, setupAt, setupAt);
  }

  for (let i = 0; i < 15; i += 1) {
    const floor = i < 8 ? 'Main' : 'Patio';
    db.prepare(
      `INSERT INTO tables (id, number, capacity, status, floor, is_active, created_at, updated_at)
       VALUES (?, ?, ?, 'available', ?, 1, ?, ?)`,
    ).run(`tbl-${String(i + 1).padStart(2, '0')}`, String(i + 1), [2, 4, 4, 6][i % 4], floor, setupAt, setupAt);
  }

  const firstNames = ['Alex', 'Jordan', 'Taylor', 'Morgan', 'Casey', 'Riley', 'Jamie', 'Avery', 'Quinn', 'Parker',
    'Emma', 'Liam', 'Olivia', 'Noah', 'Ava', 'Ethan', 'Sophia', 'Mason', 'Isabella', 'Lucas',
    'Mia', 'Logan', 'Amelia', 'Elijah', 'Harper'];
  const lastNames = ['Smith', 'Johnson', 'Brown', 'Garcia', 'Miller', 'Davis', 'Rodriguez', 'Martinez', 'Hernandez', 'Lopez',
    'Gonzalez', 'Wilson', 'Anderson', 'Thomas', 'Taylor', 'Moore', 'Jackson', 'Martin', 'Lee', 'Perez',
    'Thompson', 'White', 'Harris', 'Sanchez', 'Clark', 'Ramirez', 'Lewis', 'Robinson', 'Walker', 'Young',
    'Allen', 'King'];
  const customerIds: string[] = [];
  for (let i = 0; i < 800; i += 1) {
    const id = `cust-${String(i + 1).padStart(4, '0')}`;
    customerIds.push(id);
    const first = firstNames[i % 25];
    const last = lastNames[Math.floor(i / 25) % 32];
    const createdMs = START_DAY_MS + Math.floor(rng() * (END_DAY_MS - START_DAY_MS + DAY_MS));
    const created = fmt(Math.min(createdMs, END_DAY_MS + 12 * 3600_000));
    db.prepare(
      `INSERT INTO customers (id, name, email, phone, country_code, is_active, created_at, updated_at)
       VALUES (?, ?, ?, ?, '+1', 1, ?, ?)`,
    ).run(id, `${first} ${last}`, `${first.toLowerCase()}.${last.toLowerCase()}${i + 1}@example.com`, `+1503${String(1000000 + i * 7919).slice(-7)}`, created, created);
  }

  const categoryDefs: Array<[string, string, string, string, number, number]> = [
    ['cat-coffee', 'Coffee', '#6F4E37', 'coffee', 3.0, 3.0],
    ['cat-tea', 'Tea & Chai', '#8FBC8F', 'leaf', 2.5, 1.2],
    ['cat-cold', 'Cold Drinks', '#4FA3D1', 'cup-soda', 2.0, 2.0],
    ['cat-breakfast', 'Breakfast', '#F4A261', 'sunrise', 5.0, 2.6],
    ['cat-sandwiches', 'Sandwiches', '#E9C46A', 'sandwich', 7.0, 2.2],
    ['cat-salads', 'Salads', '#2A9D8F', 'salad', 8.0, 1.1],
    ['cat-mains', 'Mains', '#E76F51', 'utensils', 10.0, 1.3],
    ['cat-sides', 'Sides', '#D4A373', 'fries', 3.0, 1.5],
    ['cat-desserts', 'Desserts', '#B5838D', 'cake', 4.0, 1.1],
    ['cat-bakery', 'Bakery', '#BC6C25', 'croissant', 3.0, 1.8],
  ];
  const namesByCategory: Record<string, string[]> = {
    'cat-coffee': ['Espresso', 'Doppio', 'Americano', 'Latte', 'Cappuccino', 'Flat White', 'Mocha', 'Macchiato', 'Cortado', 'Cold Brew', 'Affogato', 'Irish Coffee'],
    'cat-tea': ['English Breakfast', 'Earl Grey', 'Green Tea', 'Chamomile', 'Mint Tea', 'Chai Latte', 'Dirty Chai', 'Matcha Latte', 'Iced Tea', 'Peach Iced Tea', 'Lemon Ginger Tea', 'Rooibos'],
    'cat-cold': ['Still Water', 'Sparkling Water', 'Cola', 'Diet Cola', 'Lemonade', 'Orange Juice', 'Apple Juice', 'Iced Latte', 'Iced Mocha', 'Fruit Smoothie', 'Milkshake', 'Energy Drink'],
    'cat-breakfast': ['Croissant', 'Almond Croissant', 'Pain au Chocolat', 'Bagel with Cream Cheese', 'Avocado Toast', 'Eggs Benedict', 'Breakfast Burrito', 'Pancakes', 'French Toast', 'Oatmeal Bowl', 'Granola Parfait', 'Breakfast Sandwich'],
    'cat-sandwiches': ['BLT', 'Turkey Club', 'Tuna Melt', 'Grilled Cheese', 'Chicken Pesto', 'Caprese Panini', 'Reuben', 'Egg Salad', 'Falafel Wrap', 'Chicken Caesar Wrap', 'Steak Sandwich', 'Veggie Hummus Wrap'],
    'cat-salads': ['Garden Salad', 'Caesar Salad', 'Greek Salad', 'Cobb Salad', 'Quinoa Bowl', 'Kale & Apple', 'Chicken Caesar', 'Tuna Nicoise', 'Caprese Salad', 'Asian Slaw', 'Lentil Salad', 'Warm Goat Cheese'],
    'cat-mains': ['Margherita Pizza', 'Pepperoni Pizza', 'Veggie Burger', 'Beef Burger', 'Chicken Burger', 'Fish & Chips', 'Pasta Alfredo', 'Penne Arrabbiata', 'Lasagna', 'Chicken Curry', 'Beef Stir Fry', 'Mushroom Risotto'],
    'cat-sides': ['French Fries', 'Sweet Potato Fries', 'Onion Rings', 'Side Salad', 'Coleslaw', 'Garlic Bread', 'Mac & Cheese', 'Mashed Potatoes', 'Steamed Broccoli', 'Rice Pilaf', 'Corn on the Cob', 'Pickles'],
    'cat-desserts': ['Chocolate Brownie', 'Cheesecake', 'Tiramisu', 'Apple Pie', 'Lemon Tart', 'Carrot Cake', 'Ice Cream', 'Gelato', 'Fruit Crumble', 'Panna Cotta', 'Churros', 'Brownie Sundae'],
    'cat-bakery': ['Sourdough Loaf', 'Baguette', 'Focaccia', 'Ciabatta Roll', 'Whole Wheat Roll', 'Rye Bread', 'Pretzel', 'Cinnamon Roll', 'Blueberry Muffin', 'Banana Bread', 'Scone', 'Cookie'],
  };
  categoryDefs.forEach(([id, name, color, icon, sort, _weight], ci) => {
    db.prepare(
      `INSERT INTO categories (id, name, color, icon, sort_order, is_active, created_at, updated_at)
       VALUES (?, ?, ?, ?, ?, 1, ?, ?)`,
    ).run(id, name, color, icon, ci + 1, setupAt, setupAt);
    const requiresKitchen = ['cat-cold', 'cat-bakery'].includes(id) ? 0 : 1;
    const names = namesByCategory[id];
    names.forEach((pname, pi) => {
      const pid = `prod-${String(ci * 12 + pi + 1).padStart(3, '0')}`;
      const base = categoryDefs[ci][4];
      const price = Number((base + (pi % 5) * 0.75 + Math.floor(pi / 5) * 0.5).toFixed(2));
      const track = id === 'cat-bakery' ? 1 : 0;
      db.prepare(
        `INSERT INTO products (id, category_id, name, description, price, cost, sku, is_active, sort_order,
           track_inventory, stock_quantity, low_stock_threshold, tax_type, tax_rate, tax_category_id,
           tax_behavior, requires_kitchen, created_at, updated_at)
         VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, ?, ?, 20, 'exclusive', 0, 'standard', 'country_default', ?, ?, ?)`,
      ).run(
        pid, id, pname, `${pname} from Maple Street Cafe`, price, Number((price * 0.35).toFixed(2)),
        `SKU-${String(ci + 1).padStart(2, '0')}${String(pi + 1).padStart(2, '0')}`,
        pi + 1, track, track ? 500000 : 0, requiresKitchen, setupAt, setupAt,
      );
      const hasVariants = (['cat-coffee', 'cat-tea', 'cat-cold'].includes(id) && pi < 8);
      if (hasVariants) {
        const sizes = [['Small', 0], ['Medium', 0.75], ['Large', 1.5]] as const;
        sizes.forEach(([label, delta], vi) => {
          db.prepare(
            `INSERT INTO product_variants (id, product_id, name, sku, price, track_inventory, stock_quantity,
               is_active, sort_order, created_at, updated_at)
             VALUES (?, ?, ?, ?, ?, 0, 0, 1, ?, ?, ?)`,
          ).run(`${pid}-var-${vi + 1}`, pid, label, `SKU-${String(ci + 1).padStart(2, '0')}${String(pi + 1).padStart(2, '0')}-${vi + 1}`, Number((price + delta).toFixed(2)), vi + 1, setupAt, setupAt);
        });
      }
    });
  });

  const addonGroupDefs: Array<{ id: string; name: string; categories: string[]; addons: Array<[string, number]> }> = [
    { id: 'ag-milk', name: 'Milk & Extras', categories: ['cat-coffee', 'cat-tea', 'cat-cold'], addons: [['Oat Milk', 0.75], ['Almond Milk', 0.75], ['Extra Shot', 1.0], ['Whipped Cream', 0.5]] },
    { id: 'ag-syrup', name: 'Syrups', categories: ['cat-coffee', 'cat-cold'], addons: [['Vanilla Syrup', 0.6], ['Caramel Syrup', 0.6], ['Hazelnut Syrup', 0.6]] },
    { id: 'ag-sandwich', name: 'Sandwich Add-ons', categories: ['cat-sandwiches', 'cat-breakfast'], addons: [['Avocado', 1.5], ['Bacon', 1.25], ['Extra Cheese', 0.75]] },
    { id: 'ag-sides', name: 'Sides & Sauces', categories: ['cat-mains', 'cat-sandwiches'], addons: [['Extra Fries', 2.5], ['Side Salad', 3.0], ['Ranch Dressing', 0.5]] },
  ];
  addonGroupDefs.forEach((g, gi) => {
    db.prepare(
      `INSERT INTO addon_groups (id, name, description, is_required, min_selection, max_selection, allow_multiple_quantities,
         is_active, sort_order, created_at, updated_at)
       VALUES (?, ?, ?, 0, 0, 2, 0, 1, ?, ?, ?)`,
    ).run(g.id, g.name, g.name, gi + 1, setupAt, setupAt);
    g.categories.forEach((cid) => {
      db.prepare('INSERT INTO category_addon_groups (category_id, addon_group_id) VALUES (?, ?)').run(cid, g.id);
    });
    g.addons.forEach(([aname, price], ai) => {
      db.prepare(
        `INSERT INTO addons (id, addon_group_id, name, price, max_quantity, tax_category_id, tax_behavior,
           inherit_parent_tax_category, is_active, sort_order, track_inventory, stock_quantity, low_stock_threshold,
           created_at, updated_at)
         VALUES (?, ?, ?, ?, NULL, 'addon', 'country_default', 1, 1, ?, 0, 0, 0, ?, ?)`,
      ).run(`${g.id}-a${ai + 1}`, g.id, aname, price, ai + 1, setupAt, setupAt);
    });
    if (g.id === 'ag-sides') {
      db.prepare('INSERT INTO addon_group_product (product_id, addon_group_id) VALUES (?, ?)').run('prod-073', g.id);
    }
  });

  return {
    customMethodName,
    customMethodId,
    staffDefs,
    categoryDefs,
    customerIds,
  };
}

export interface SummaryInput {
  db: ReturnType<typeof getDatabase>;
  summaryPath: string;
  dbPath: string;
  buildStartMs: number;
  realNowMs: number;
  version: number;
  floCommit: string;
  floAppVersion: string;
  days: number;
  totalOrders: number;
  totalCancelled: number;
  dayStats: Array<{ date: string; orders: number; revenue: number }>;
  peakRssBytes: number;
  currency: string;
}

export function writeSummary(args: SummaryInput): { dbSize: number; seconds: number } {
  const { db, summaryPath, dbPath, buildStartMs, days, dayStats } = args;
  const rowCounts: Record<string, number> = {};
  const shadowSuffix = /_fts_(config|data|docsize|idx)$/;
  for (const t of db
    .prepare("SELECT name FROM sqlite_master WHERE type IN ('table','view') AND name NOT LIKE 'sqlite_%' ORDER BY name")
    .all() as Array<{ name: string }>) {
    if (shadowSuffix.test(t.name)) continue;
    try {
      rowCounts[t.name] = Number(
        (db.prepare(`SELECT COUNT(*) AS c FROM "${t.name.replace(/"/g, '""')}"`).get() as { c: number }).c,
      );
    } catch {
      rowCounts[t.name] = 0;
    }
  }
  const totals = db
    .prepare(`
      SELECT
        (SELECT ROUND(COALESCE(SUM(total), 0), 2) FROM orders WHERE status != 'cancelled') AS order_revenue,
        (SELECT ROUND(COALESCE(SUM(total), 0), 2) FROM bills) AS billed_revenue,
        (SELECT ROUND(COALESCE(SUM(paid_amount), 0), 2) FROM bills) AS collected,
        (SELECT ROUND(COALESCE(SUM(amount_cents), 0) / 100.0, 2) FROM refunds) AS refunded
    `)
    .get() as { order_revenue: number; billed_revenue: number; collected: number; refunded: number };
  const taxTotal = db
    .prepare('SELECT ROUND(COALESCE(SUM(tax_amount), 0), 2) AS t FROM orders WHERE status != ?')
    .get('cancelled') as { t: number };
  db.pragma('wal_checkpoint(TRUNCATE)');
  const dbSize = fs.statSync(dbPath).size;
  const ordersPerDay = dayStats.map((d) => d.orders);
  const seconds = Number(((REAL_NOW(args.realNowMs) - buildStartMs) / 1000).toFixed(2));
  const summary = {
    schema_version: args.version,
    flo_cafe: { commit: args.floCommit, app_version: args.floAppVersion, source: 'FLOCAFE_DIR (read-only copy)' },
    generated_at: new Date(args.realNowMs).toISOString(),
    db_path: 'bench/data/flo-1y.db',
    db_size_bytes: dbSize,
    build_seconds: seconds,
    date_range: { start: '2025-12-16', end: '2026-12-15', days },
    peak_rss_bytes: args.peakRssBytes,
    orders: {
      total: args.totalOrders,
      cancelled: args.totalCancelled,
      per_day_avg: Number((args.totalOrders / days).toFixed(2)),
      per_day_min: Math.min(...ordersPerDay),
      per_day_max: Math.max(...ordersPerDay),
    },
    revenue: {
      currency: args.currency,
      order_revenue_non_cancelled: totals.order_revenue,
      billed_revenue: totals.billed_revenue,
      collected: totals.collected,
      refunded: totals.refunded,
      net_collected: Number((totals.collected - totals.refunded).toFixed(2)),
      tax_total: taxTotal.t,
    },
    profile: {
      categories: rowCounts.categories,
      products: rowCounts.products,
      product_variants: rowCounts.product_variants,
      addon_groups: rowCounts.addon_groups,
      addons: rowCounts.addons,
      staff: rowCounts.users,
      tables: rowCounts.tables,
      customers: rowCounts.customers,
      payment_methods: rowCounts.payment_methods,
      orders: rowCounts.orders,
      bills: rowCounts.bills,
      refunds: rowCounts.refunds,
      cash_sessions: rowCounts.cash_sessions,
      cash_closures: rowCounts.cash_closures,
      print_logs: rowCounts.print_logs,
      audit_log: rowCounts.audit_log,
      integration_events: rowCounts.integration_events,
    },
    row_counts: rowCounts,
  };
  fs.mkdirSync(path.dirname(summaryPath), { recursive: true });
  fs.writeFileSync(summaryPath, JSON.stringify(summary, null, 2) + '\n');
  return { dbSize, seconds };
}

function REAL_NOW(ms: number): number {
  return ms;
}

export function detUuid(rng: () => number): string {
  const hex = '0123456789abcdef';
  let out = '';
  for (let i = 0; i < 32; i += 1) out += hex[Math.floor(rng() * 16)];
  return `${out.slice(0, 8)}-${out.slice(8, 12)}-4${out.slice(13, 16)}-a${out.slice(17, 20)}-${out.slice(20, 32)}`;
}
export function allocateMinor(totalMinor: number, weights: number[]): number[] {
  const sum = weights.reduce((a, b) => a + b, 0);
  if (sum <= 0) return weights.map((_, i) => (i === 0 ? totalMinor : 0));
  const sign = totalMinor < 0 ? -1 : 1;
  const mag = Math.abs(totalMinor);
  const raw = weights.map((w) => (mag * w) / sum);
  const out = raw.map((v) => Math.floor(v));
  let rem = mag - out.reduce((a, b) => a + b, 0);
  const order = raw
    .map((v, i) => ({ i, frac: v - Math.floor(v) }))
    .sort((a, b) => b.frac - a.frac || a.i - b.i);
  for (let k = 0; k < rem; k += 1) out[order[k % order.length].i] += 1;
  return out.map((v) => v * sign);
}
export function scaleBreakdown(raw: any, weights: number[]): string[] {
  let parsed: any;
  try {
    parsed = typeof raw === 'string' ? JSON.parse(raw) : raw;
  } catch {
    return weights.map(() => JSON.stringify([]));
  }
  if (!Array.isArray(parsed)) return weights.map(() => JSON.stringify([]));
  const flat = Array.isArray(parsed[0]) ? parsed.flat() : parsed;
  const perCheck: any[][] = weights.map(() => []);
  for (const comp of flat) {
    if (!comp || typeof comp !== 'object') continue;
    const amtMinor = Math.round(Number(comp.amount || 0) * 100);
    const alloc = allocateMinor(amtMinor, weights);
    alloc.forEach((minor, idx) => {
      if (minor !== 0) perCheck[idx].push({ ...comp, amount: minor / 100 });
    });
  }
  return perCheck.map((comps) => JSON.stringify(comps.length ? [comps] : []));
}
