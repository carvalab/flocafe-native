// Deterministic one-year FloCafe seed generator.
// build.sh copies this file into a read-only copy of the FloCafe source tree
// and runs it with tsx, so the imports below are FloCafe's real money, tax,
// audit and sequence code.
import fs from 'node:fs';
import path from 'node:path';

import {
  initDatabase,
  getDatabase,
  upsertSettings,
  withTxn,
  generateOrderNumber,
  generateBillNumber,
  recordOrderAudit,
  insertOrderItemAddons,
  releaseTableIfUnoccupied,
} from './main/db';
import { seedSetupProfile } from './main/setup/seed-data';
import { setupCafe, writeSummary, OWNER_ID, MANAGER_ID, detUuid, allocateMinor, scaleBreakdown, type Row } from './cafe-setup';
import { makeClosures } from './cafe-closures';
import {
  calculateDocumentTaxes,
  combineItemAndChargeTaxes,
  getActiveCountryPack,
  getConfiguredChargeTaxCategories,
} from './main/services/tax';
import { calculateOrderTotals, recomputeOrderTotals } from './main/services/orders';
import { buildAppliedCharges, serializeAppliedCharges } from './main/services/charges';
import { applyPayableRounding } from './main/services/tax-engine';
import { adjustProductStock } from './main/services/inventory';
import { recordAudit } from './main/services/audit-log';
import { emitDomainEvent } from './main/services/domain-events';
import { allocateTaxSnapshots, reconcileOrderSettlement } from './main/routes/bills';
import { getCurrencyFractionDigits, getCurrencyMinorUnitFactor } from './main/countries';
// ── Deterministic clock + RNG ────────────────────────────────────────────────
const REAL_DATE = Date;
let FAKE_MS = 0;
function setTime(ms: number): void {
  FAKE_MS = ms;
}
class FakeDate extends REAL_DATE {
  constructor(...args: any[]) {
    if (args.length === 0) super(FAKE_MS);
    else super(...(args as [any]));
  }
  static now(): number {
    return FAKE_MS;
  }
}
(globalThis as any).Date = FakeDate;
// Domain-event dispatch is not needed for the seed; retention is pruned below.
(globalThis as any).setImmediate = () => 0;
function fmt(ms: number): string {
  return new REAL_DATE(ms).toISOString().replace('T', ' ').replace(/\..*$/, '');
}
function mulberry32(seed: number) {
  let a = seed >>> 0;
  return () => {
    a = (a + 0x6d2b79f5) >>> 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}
const rng = mulberry32(20261215);
const randInt = (min: number, max: number) => min + Math.floor(rng() * (max - min + 1));
const pick = <T>(list: readonly T[]): T => list[Math.floor(rng() * list.length)];
function weighted<T>(list: readonly { value: T; weight: number }[]): T {
  const total = list.reduce((s, x) => s + x.weight, 0);
  let r = rng() * total;
  for (const x of list) {
    r -= x.weight;
    if (r <= 0) return x.value;
  }
  return list[list.length - 1].value;
}

// ── Inputs / paths ───────────────────────────────────────────────────────────
const dbPath = process.env.FLO_E2E_DB_PATH;
const summaryPath = process.env.SEED_SUMMARY_PATH;
const buildStartMs = Number(process.env.BUILD_START_MS || REAL_DATE.now());
if (!dbPath || !summaryPath) throw new Error('FLO_E2E_DB_PATH and SEED_SUMMARY_PATH are required');
for (const suffix of ['', '-wal', '-shm']) {
  if (fs.existsSync(dbPath + suffix)) fs.rmSync(dbPath + suffix, { force: true });
}

const START_DAY_MS = REAL_DATE.UTC(2025, 11, 16);
const DAYS = Number(process.env.SEED_DAYS || 365);
const DAY_MS = 86400_000;
const END_DAY_MS = START_DAY_MS + (DAYS - 1) * DAY_MS;

setTime(START_DAY_MS - DAY_MS + 12 * 3600_000);
initDatabase();
const db = getDatabase();
const version = db.pragma('user_version', { simple: true }) as number;
const floCommit = process.env.FLO_SOURCE_COMMIT || '78635ea7';
const floAppVersion = JSON.parse(
  fs.readFileSync(path.resolve(process.cwd(), 'package.json'), 'utf8'),
).version;

// FloCafe's own setup seed for a cafe profile, then replaced by the medium-cafe catalog.
seedSetupProfile(db, 'demo', 'finedine', 'en', 'US');
db.prepare("DELETE FROM products WHERE id LIKE 'prod-demo-%'").run();
db.prepare("DELETE FROM categories WHERE id LIKE 'cat-demo-%'").run();
db.prepare("DELETE FROM tables WHERE id LIKE 'tbl-demo-%'").run();
db.prepare("DELETE FROM customers WHERE id LIKE 'cust-demo-%'").run();
db.prepare("DELETE FROM users WHERE id LIKE 'user-demo-%'").run();


const setup = withTxn(() => setupCafe(db, rng, fmt, fmt(FAKE_MS), START_DAY_MS, END_DAY_MS, DAY_MS));
const { customMethodName, customMethodId, staffDefs, categoryDefs, customerIds } = setup;
// ── Preload catalog rows for order picking ───────────────────────────────────
const allProducts = db.prepare('SELECT * FROM products WHERE deleted_at IS NULL').all() as Row[];
const catWeights: Record<string, number> = Object.fromEntries(categoryDefs.map((c) => [c[0], c[5]]));
const productWeights = allProducts.map((p) => ({ value: p, weight: catWeights[p.category_id] || 1 }));
const variantsByProduct = new Map<string, Row[]>();
for (const v of db.prepare('SELECT * FROM product_variants WHERE is_active = 1 ORDER BY sort_order').all() as Row[]) {
  if (!variantsByProduct.has(v.product_id)) variantsByProduct.set(v.product_id, []);
  variantsByProduct.get(v.product_id)!.push(v);
}
const addonsByCategory = new Map<string, Row[]>();
for (const row of db
  .prepare(`SELECT DISTINCT cag.category_id, a.* FROM addons a
    JOIN category_addon_groups cag ON cag.addon_group_id = a.addon_group_id WHERE a.is_active = 1`)
  .all() as Row[]) {
  if (!addonsByCategory.has(row.category_id)) addonsByCategory.set(row.category_id, []);
  addonsByCategory.get(row.category_id)!.push(row);
}
const addonsByProduct = new Map<string, Row[]>();
for (const row of db
  .prepare(`SELECT agp.product_id, a.* FROM addons a
    JOIN addon_group_product agp ON agp.addon_group_id = a.addon_group_id WHERE a.is_active = 1`)
  .all() as Row[]) {
  if (!addonsByProduct.has(row.product_id)) addonsByProduct.set(row.product_id, []);
  addonsByProduct.get(row.product_id)!.push(row);
}


// Reuse prepared statements for the whole run. FloCafe's route code prepares
// short-lived statements per call; on a one-year bulk load that churns native
// memory and CPU. Statements are used sequentially, so one cached copy is safe.
const rawPrepare = (Object.getPrototypeOf(db) as any).prepare.bind(db);
const stmtCache = new Map<string, any>();
let suppressEvents = false;
const noopStmt = {
  run: () => ({ changes: 0, lastInsertRowid: 0 }),
  get: () => undefined,
  all: () => [],
} as any;
(db as any).prepare = (sql: string) => {
  if (suppressEvents && sql.includes('INSERT INTO integration_events')) return noopStmt;
  let stmt = stmtCache.get(sql);
  if (!stmt) {
    stmt = rawPrepare(sql);
    stmtCache.set(sql, stmt);
  }
  return stmt;
};
db.pragma('cache_size = -65536');

// Bulk-load mode: drop secondary indexes and triggers during the insert loop,
// then recreate the exact DDL and rebuild the FTS tables once at the end.
const savedTriggers = db
  .prepare("SELECT name, sql FROM sqlite_master WHERE type = 'trigger' AND sql IS NOT NULL")
  .all() as Array<{ name: string; sql: string }>;
// Keep lookup indexes on orders/bills/items during the load: without them
// FloCafe's per-order queries scan the growing tables (O(n^2) reads). Only
// append-mostly log tables drop their secondary indexes for the bulk load.
const bulkLogTables = new Set([
  'audit_log', 'integration_events', 'order_audit_log', 'print_logs',
  'inventory_movements', 'auth_audit_log', 'refunds', 'cash_closures', 'cash_drawer_movements',
]);
const droppedIndexes = (db
  .prepare("SELECT name, sql, tbl_name FROM sqlite_master WHERE type = 'index' AND sql IS NOT NULL")
  .all() as Array<{ name: string; sql: string; tbl_name: string }>)
  .filter((row) => bulkLogTables.has(row.tbl_name));
db.pragma('foreign_keys = OFF');
for (const t of savedTriggers) db.exec(`DROP TRIGGER IF EXISTS "${t.name}"`);
for (const i of droppedIndexes) db.exec(`DROP INDEX IF EXISTS "${i.name}"`);

// ── Helpers ──────────────────────────────────────────────────────────────────
const CURRENCY = 'USD';
const DECIMALS = getCurrencyFractionDigits(CURRENCY);
const MINOR_FACTOR = getCurrencyMinorUnitFactor(CURRENCY);
const pack = getActiveCountryPack('US');
const tenantInfo = {
  country: 'US',
  business_type: 'restaurant',
  state_code: '',
  currency: CURRENCY,
  taxes_enabled: true,
};
const chargeCategories = getConfiguredChargeTaxCategories('US');
const chargeContextBase = {
  packaging_tax_category_id: chargeCategories.packaging?.categoryId || null,
  delivery_tax_category_id: chargeCategories.delivery?.categoryId || null,
  service_charge_tax_category_id: chargeCategories.service_charge?.categoryId || null,
};
const staffRoles: Record<string, string> = Object.fromEntries(staffDefs.map((s) => [s.id, s.role]));
const orderStaff = [
  { value: 'usr-owner', weight: 0.1 },
  { value: 'usr-manager', weight: 0.15 },
  { value: 'usr-cashier', weight: 0.4 },
  { value: 'usr-server', weight: 0.35 },
];
const shiftStaff = ['usr-cashier', 'usr-server', 'usr-cashier', 'usr-server', 'usr-manager'];
const auditActor = (id: string) => ({ type: 'staff' as const, id, role: staffRoles[id] || 'staff' });
const { insertSession, closeSession, closeDay } = makeClosures({
  db, DAY_MS, MINOR_FACTOR, staffDefs, rng, pick, setTime, fmt, auditActor,
});
const insertOrderStmt = db.prepare(`
  INSERT INTO orders (order_number, table_id, customer_id, user_id, type, guest_count, special_instructions,
    packaging_charge, delivery_charge, packaging_tax_category_id, delivery_tax_category_id,
    service_charge, service_charge_tax_category_id, release_status, checkout_stage, dispatch_policy,
    status, created_at, updated_at)
  VALUES (?, ?, ?, ?, ?, ?, ?, 0, 0, ?, NULL, 0, ?, 'released', 'paid', 'immediate', 'pending', ?, ?)
`);
const insertItemStmt = db.prepare(`
  INSERT INTO order_items (order_id, product_id, variant_id, product_name, product_sku, unit_price, quantity,
    inventory_deducted_quantity, inventory_product_id, inventory_variant_id, subtotal, tax_amount,
    tax_breakdown, tax_snapshot, tax_type, discount_amount, total, variant_selection, modifier_selection,
    special_instructions, recipe_snapshot, ingredient_cost, ingredient_cost_known, status, created_at,
    updated_at, requires_kitchen)
  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, NULL, NULL, 0, ?, ?, ?, ?)
`);
const insertBillStmt = db.prepare(`
  INSERT INTO bills (bill_number, order_id, customer_id, subtotal, tax_amount, tax_breakdown, tax_snapshot,
    discount_amount, discount_type, discount_value, discount_reason, delivery_charge, packaging_charge,
    service_charge, charges_breakdown, round_off, total, paid_amount, balance, payment_status, created_at,
    updated_at, split_group_id, split_label)
  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, 0, ?, 'unpaid', ?, ?, ?, ?)
`);
let txCounter = 0;
const nextTxId = (prefix: string) => `${prefix}-${String(++txCounter).padStart(8, '0')}`;
function pickLineItems(): Array<{ product: Row; variant: Row | null; quantity: number; addons: Row[] }> {
  const lineCount = weighted([
    { value: 1, weight: 0.18 },
    { value: 2, weight: 0.32 },
    { value: 3, weight: 0.28 },
    { value: 4, weight: 0.16 },
    { value: 5, weight: 0.06 },
  ]);
  const lines: Array<{ product: Row; variant: Row | null; quantity: number; addons: Row[] }> = [];
  for (let i = 0; i < lineCount; i += 1) {
    const product = weighted(productWeights);
    const variants = variantsByProduct.get(product.id) || [];
    const variant = variants.length > 0 ? pick(variants) : null;
    const quantity = weighted([
      { value: 1, weight: 0.8 },
      { value: 2, weight: 0.15 },
      { value: 3, weight: 0.05 },
    ]);
    const addonPool = [
      ...(addonsByCategory.get(product.category_id) || []),
      ...(addonsByProduct.get(product.id) || []),
    ].filter((a, idx, arr) => arr.findIndex((x) => x.id === a.id) === idx);
    const addons: Row[] = [];
    if (addonPool.length > 0 && rng() < 0.32) {
      const first = pick(addonPool);
      addons.push(first);
      if (rng() < 0.25) {
        const second = pick(addonPool);
        if (second.id !== first.id) addons.push(second);
      }
    }
    lines.push({ product, variant, quantity, addons });
  }
  return lines;
}
function createOrder(createMs: number, table: Row | null, staffId: string) {
  setTime(createMs);
  const createdAt = fmt(createMs);
  const type = table ? 'dine_in' : 'takeaway';
  const orderNumber = generateOrderNumber();
  const customerId = rng() < 0.35 ? pick(customerIds) : null;
  const guestCount = type === 'dine_in' ? randInt(1, 5) : null;
  const res = insertOrderStmt.run(
    orderNumber,
    table ? table.id : null,
    customerId,
    staffId,
    type,
    guestCount,
    null,
    chargeContextBase.packaging_tax_category_id,
    chargeContextBase.service_charge_tax_category_id,
    createdAt,
    createdAt,
  );
  const orderId = Number(res.lastInsertRowid);
  const lines = pickLineItems();
  const built = lines.map((line, idx) => {
    const unitPrice = line.variant ? Number(line.variant.price) : Number(line.product.price);
    const addons = line.addons.map((a) => ({ ...a, quantity: 1 }));
    const addonsTotal = addons.reduce((s, a) => s + Number(a.price) * line.quantity, 0);
    const itemSubtotal = Number((unitPrice * line.quantity + addonsTotal).toFixed(DECIMALS));
    const taxProduct = line.product;
    return {
      ...line,
      idx,
      unitPrice,
      addons,
      itemSubtotal,
      lineKey: `${line.product.id}#${idx + 1}`,
      taxProduct,
    };
  });
  const itemsSubtotal = Number(built.reduce((s, v) => s + v.itemSubtotal, 0).toFixed(DECIMALS));
  const resolvedCharges = buildAppliedCharges({
    currency: CURRENCY,
    orderType: type,
    subtotal: itemsSubtotal,
    discountAmount: 0,
  });
  const engineColumns = resolvedCharges.configured ? resolvedCharges.columns : null;
  const appliedServiceCharge = resolvedCharges.ownsServiceChargeColumn ? resolvedCharges.columns.service_charge : 0;
  const appliedPackagingCharge = resolvedCharges.ownsPackagingChargeColumn ? resolvedCharges.columns.packaging_charge : 0;
  const otherCharges = engineColumns ? engineColumns.other_charges : 0;
  const appliedChargeContext = {
    packaging_charge: appliedPackagingCharge,
    delivery_charge: 0,
    service_charge: appliedServiceCharge,
    ...chargeContextBase,
  };
  const customer = customerId ? (db.prepare('SELECT * FROM customers WHERE id = ?').get(customerId) as Row) : null;
  const { itemResults, chargeTaxes } = calculateDocumentTaxes(tenantInfo, {
    items: built.map((v) => ({
      lineId: `line-${String(v.idx + 1).padStart(4, '0')}:${v.lineKey}`,
      product: v.taxProduct,
      taxableAmount: v.itemSubtotal,
    })),
    chargeContext: appliedChargeContext,
    customer,
  });
  let subtotal = 0;
  let totalTax = 0;
  let exclusiveTax = 0;
  const allBreakdowns: any[] = [];
  const allSnapshots: (string | null)[] = [];
  const insertedItems: Array<{ id: number; row: Row; deduction: number; deductionProductId: string | null }> = [];
  built.forEach((v, idx) => {
    const taxResult = itemResults[idx];
    totalTax += taxResult.tax_amount;
    if (taxResult.tax_type !== 'inclusive') exclusiveTax += taxResult.tax_amount;
    if (taxResult.tax_breakdown) allBreakdowns.push(taxResult.tax_breakdown);
    const itemTaxSnapshotJson = taxResult.tax_snapshot ? JSON.stringify(taxResult.tax_snapshot) : null;
    allSnapshots.push(itemTaxSnapshotJson);
    const itemTotal = Number((v.itemSubtotal + (taxResult.tax_type === 'inclusive' ? 0 : taxResult.tax_amount)).toFixed(DECIMALS));
    subtotal += v.itemSubtotal;
    const requiresKitchen = Number(v.product.requires_kitchen) === 1 ? 1 : 0;
    const track = Number(v.product.track_inventory) === 1 && !v.variant;
    const deduction = track ? v.quantity : 0;
    const deductionProductId = track ? v.product.inventory_product_id || v.product.id : null;
    const variantSelection = v.variant
      ? JSON.stringify({ id: v.variant.id, name: v.variant.name, price: Number(v.variant.price), sku: v.variant.sku })
      : JSON.stringify(null);
    const modifierSelection = v.addons.length
      ? JSON.stringify(v.addons.map((a) => ({ addon_id: a.id, name: a.name, price: Number(a.price), quantity: 1 })))
      : JSON.stringify(null);
    const ins = insertItemStmt.run(
      orderId,
      v.product.id,
      v.variant ? v.variant.id : null,
      v.product.name,
      v.product.sku,
      v.unitPrice,
      v.quantity,
      deduction,
      deductionProductId,
      null,
      v.itemSubtotal,
      taxResult.tax_amount,
      JSON.stringify(taxResult.tax_breakdown),
      itemTaxSnapshotJson,
      taxResult.tax_type,
      itemTotal,
      variantSelection,
      modifierSelection,
      null,
      requiresKitchen ? 'pending' : 'served',
      createdAt,
      createdAt,
      requiresKitchen,
    );
    const itemId = Number(ins.lastInsertRowid);
    insertedItems.push({ id: itemId, row: db.prepare('SELECT * FROM order_items WHERE id = ?').get(itemId) as Row, deduction, deductionProductId });
    insertOrderItemAddons(db, itemId, v.addons, createdAt);
    if (deduction > 0 && deductionProductId) {
      adjustProductStock(db, {
        productId: deductionProductId,
        quantityDelta: -deduction,
        movementType: 'sale',
        referenceType: 'order_item',
        referenceId: String(itemId),
        actorUserId: staffId,
        createdAt,
      });
    }
  });
  const taxRollup = combineItemAndChargeTaxes({
    itemTaxAmount: totalTax,
    itemExclusiveTaxAmount: exclusiveTax,
    itemBreakdowns: allBreakdowns,
    itemSnapshots: allSnapshots,
    itemTaxRatio: 1,
    chargeTaxes,
    minorFactor: MINOR_FACTOR,
  });
  const total = Number(
    (subtotal + taxRollup.exclusiveTaxAmount + appliedPackagingCharge + appliedServiceCharge + otherCharges).toFixed(DECIMALS),
  );
  db.prepare(`
    UPDATE orders SET subtotal = ?, tax_amount = ?, tax_breakdown = ?, tax_snapshot = ?, total = ?,
      service_charge = ?, packaging_charge = ?, charges_breakdown = ?, round_off = 0, updated_at = ?
    WHERE id = ?
  `).run(
    Number(subtotal.toFixed(DECIMALS)),
    taxRollup.taxAmount,
    JSON.stringify(taxRollup.breakdowns),
    taxRollup.snapshotJson,
    total,
    appliedServiceCharge,
    appliedPackagingCharge,
    engineColumns ? serializeAppliedCharges(resolvedCharges.charges) : null,
    createdAt,
    orderId,
  );
  if (table) {
    db.prepare("UPDATE tables SET status = 'occupied', updated_at = ? WHERE id = ?").run(createdAt, table.id);
  }
  const order = db.prepare('SELECT * FROM orders WHERE id = ?').get(orderId) as Row;
  recordAudit({
    action: 'order.created',
    entityId: orderId,
    entityName: orderNumber,
    amount: order.total,
    details: { order_number: orderNumber, type, table_id: table ? table.id : null, release_status: 'released', item_count: insertedItems.length },
    eventData: { order_number: orderNumber, type, table_id: table ? table.id : null, release_status: 'released', item_count: insertedItems.length },
    actor: auditActor(staffId),
    source: 'pos',
    db,
  });
  if (table && type === 'dine_in') {
    emitDomainEvent('table.status_changed', {
      entity_type: 'table',
      entity_id: String(table.id),
      status: 'occupied',
    }, { db, actor: { type: 'staff', id: staffId, role: staffRoles[staffId] || 'staff' } });
  }
  return { order, items: insertedItems, customer, subtotal, total };
}
function cancelOrder(order: Row, items: Array<{ id: number; deduction: number; deductionProductId: string | null }>, cancelMs: number, staffId: string, reason: string) {
  setTime(cancelMs);
  const cancelAt = fmt(cancelMs);
  const row = db.prepare('SELECT * FROM order_items WHERE order_id = ? ORDER BY id').all(order.id) as Row[];
  for (const item of row) {
    if (item.inventory_deducted_quantity > 0 && item.inventory_product_id) {
      adjustProductStock(db, {
        productId: item.inventory_product_id,
        quantityDelta: Number(item.inventory_deducted_quantity),
        movementType: 'cancel_restore',
        referenceType: 'order_item',
        referenceId: `${item.id}:${order.created_at}`,
        reason,
        actorUserId: staffId,
        createdAt: cancelAt,
      });
    }
  }
  db.prepare("UPDATE order_items SET status = 'cancelled', updated_at = ? WHERE order_id = ?").run(cancelAt, order.id);
  db.prepare("UPDATE orders SET status = 'cancelled', cancelled_at = ?, cancellation_reason = ?, updated_at = ? WHERE id = ?").run(cancelAt, reason, cancelAt, order.id);
  if (order.table_id) releaseTableIfUnoccupied(db, order.table_id, cancelAt);
  recordOrderAudit(db, {
    orderId: order.id,
    actorUserId: staffId,
    action: 'status_changed',
    details: { from: 'pending', to: 'cancelled', reason },
  });
}
function createBillForOrder(order: Row, billCreatedMs: number, staffId: string) {
  setTime(billCreatedMs);
  const at = fmt(billCreatedMs);
  const billNumber = generateBillNumber();
  const { total: billTotal, adjustment: roundOff } = applyPayableRounding(Number(order.total || 0), pack, CURRENCY);
  const ins = insertBillStmt.run(
    billNumber,
    order.id,
    order.customer_id,
    order.subtotal,
    order.tax_amount,
    order.tax_breakdown,
    order.tax_snapshot,
    order.discount_amount || 0,
    order.discount_type || null,
    order.discount_value ?? null,
    order.discount_reason || null,
    order.packaging_charge || 0,
    order.service_charge || 0,
    order.charges_breakdown || null,
    roundOff,
    billTotal,
    billTotal,
    at,
    at,
    null,
    null,
  );
  const billId = Number(ins.lastInsertRowid);
  recordAudit({
    action: 'bill.generated',
    entityId: billId,
    entityName: billNumber,
    amount: billTotal,
    details: { order_id: order.id },
    eventData: { order_id: String(order.id), total: billTotal },
    actor: auditActor(staffId),
    source: 'pos',
    db,
  });
  return db.prepare('SELECT * FROM bills WHERE id = ?').get(billId) as Row;
}
function splitBill(sourceBill: Row, order: Row, orderItems: Row[], splitMs: number, staffId: string): Row[] {
  setTime(splitMs);
  const at = fmt(splitMs);
  const active = orderItems.filter((i) => !['cancelled', 'voided', 'void_adjustment', 'refunded'].includes(i.status));
  if (active.length === 0) return [sourceBill];
  const allocA = new Map<number, number>();
  const allocB = new Map<number, number>();
  if (active.length === 1) {
    const qty = Number(active[0].quantity);
    if (qty < 2) return [sourceBill];
    const a = Math.floor(qty / 2);
    allocA.set(active[0].id, a);
    allocB.set(active[0].id, qty - a);
  } else {
    active.forEach((item, idx) => {
      if (idx % 2 === 0) allocA.set(item.id, Number(item.quantity));
      else allocB.set(item.id, Number(item.quantity));
    });
    if (allocB.size === 0 || allocA.size === 0) return [sourceBill];
  }
  const checkItems = [allocA, allocB];
  const weights = checkItems.map((alloc) => {
    let w = 0;
    for (const item of active) {
      const q = alloc.get(item.id) || 0;
      if (q > 0) w += Number(item.total || item.subtotal || 0) * (q / Number(item.quantity));
    }
    return w;
  });
  if (weights.some((w) => w <= 0)) return [sourceBill];
  const fields = ['subtotal', 'tax_amount', 'discount_amount', 'packaging_charge', 'service_charge', 'round_off', 'total'] as const;
  const allocFields: Record<string, number[]> = {};
  for (const field of fields) {
    const totalMinor = Math.round(Number(sourceBill[field] || 0) * MINOR_FACTOR);
    allocFields[field] = allocateMinor(totalMinor, weights).map((m) => m / MINOR_FACTOR);
  }
  const breakdowns = scaleBreakdown(sourceBill.tax_breakdown, weights);
  let snapshots: (string | null)[] = [null, null];
  try {
    snapshots = allocateTaxSnapshots(sourceBill.tax_snapshot, weights, undefined, MINOR_FACTOR);
  } catch {
    snapshots = [sourceBill.tax_snapshot, sourceBill.tax_snapshot];
  }
  const groupId = detUuid(rng);
  const labels = ['Guest 1', 'Guest 2'];
  const billIds: number[] = [Number(sourceBill.id), 0];
  db.prepare(`
    UPDATE bills SET split_group_id = ?, split_label = ?, subtotal = ?, tax_amount = ?, tax_breakdown = ?,
      tax_snapshot = ?, discount_amount = ?, packaging_charge = ?, service_charge = ?, round_off = ?, total = ?,
      balance = ?, updated_at = ? WHERE id = ?
  `).run(
    groupId,
    labels[0],
    allocFields.subtotal[0],
    allocFields.tax_amount[0],
    breakdowns[0],
    snapshots[0],
    allocFields.discount_amount[0],
    allocFields.packaging_charge[0],
    allocFields.service_charge[0],
    allocFields.round_off[0],
    allocFields.total[0],
    allocFields.total[0],
    at,
    sourceBill.id,
  );
  const childNumber = generateBillNumber();
  const childIns = insertBillStmt.run(
    childNumber,
    order.id,
    order.customer_id,
    allocFields.subtotal[1],
    allocFields.tax_amount[1],
    breakdowns[1],
    snapshots[1],
    allocFields.discount_amount[1],
    sourceBill.discount_type || null,
    sourceBill.discount_value ?? null,
    sourceBill.discount_reason || null,
    allocFields.packaging_charge[1],
    allocFields.service_charge[1],
    sourceBill.charges_breakdown || null,
    allocFields.round_off[1],
    allocFields.total[1],
    allocFields.total[1],
    at,
    at,
    groupId,
    labels[1],
  );
  billIds[1] = Number(childIns.lastInsertRowid);
  db.prepare('DELETE FROM bill_items WHERE bill_id = ?').run(sourceBill.id);
  const insertBi = db.prepare('INSERT INTO bill_items (bill_id, order_item_id, quantity) VALUES (?, ?, ?)');
  billIds.forEach((bid, idx) => {
    for (const [orderItemId, qty] of checkItems[idx].entries()) insertBi.run(bid, orderItemId, qty);
  });
  recordAudit({
    action: 'bill.split',
    entityId: sourceBill.id,
    entityName: sourceBill.bill_number,
    amount: sourceBill.total,
    details: { order_id: order.id, bill_ids: billIds, split_group_id: groupId, check_count: 2 },
    eventData: { order_id: String(order.id), bill_ids: billIds },
    actor: auditActor(staffId),
    source: 'pos',
    db,
  });
  return billIds.map((id) => db.prepare('SELECT * FROM bills WHERE id = ?').get(id) as Row);
}

function payBill(bill: Row, payMs: number, sessionId: number, staffId: string) {
  setTime(payMs);
  const paidAt = fmt(payMs);
  const total = Number(bill.total || 0);
  const methodRoll = rng();
  let methodName: string;
  let paymentMethodId: number | undefined;
  let transactionId: string | undefined;
  if (methodRoll < 0.45) methodName = 'cash';
  else if (methodRoll < 0.9) {
    methodName = 'card';
    transactionId = nextTxId('CARD');
  } else {
    methodName = customMethodName;
    paymentMethodId = customMethodId;
    transactionId = nextTxId('VCH');
  }
  const line: Record<string, any> = {
    method: methodName,
    ...(paymentMethodId !== undefined ? { payment_method_id: paymentMethodId } : {}),
    ...(transactionId ? { transaction_id: transactionId } : {}),
    amount: total,
    requested_amount: total,
    amount_omitted: false,
    cash_session_id: sessionId,
    timestamp: paidAt,
  };
  if (methodName === 'cash') {
    const tendered = Math.ceil(total / 5) * 5;
    line.tendered_amount = Number(tendered.toFixed(DECIMALS));
    line.change_amount = Number((tendered - total).toFixed(DECIMALS));
  }
  db.prepare(`
    UPDATE bills SET paid_amount = ?, balance = 0, payment_status = 'paid', payment_details = ?,
      paid_at = ?, updated_at = ? WHERE id = ?
  `).run(total, JSON.stringify([line]), paidAt, paidAt, bill.id);
  if (transactionId) {
    db.prepare('INSERT INTO payment_transaction_refs (method, transaction_id, bill_id, created_at) VALUES (?, ?, ?, ?)')
      .run(paymentMethodId !== undefined ? `custom:${paymentMethodId}` : methodName, transactionId, bill.id, paidAt);
  }
  recordAudit({
    action: 'bill.payment_recorded',
    entityId: bill.id,
    entityName: bill.bill_number,
    amount: total,
    details: {
      order_id: bill.order_id,
      methods: [{ method: methodName, ...(paymentMethodId !== undefined ? { payment_method_id: paymentMethodId } : {}), amount: total }],
      payment_status: 'paid',
    },
    eventData: { order_id: String(bill.order_id), amount: total, payment_status: 'paid' },
    actor: auditActor(staffId),
    source: 'pos',
    db,
  });
  emitDomainEvent('bill.paid', {
    entity_type: 'bill',
    entity_id: String(bill.id),
    order_id: String(bill.order_id),
  }, { db, actor: { type: 'staff', id: staffId, role: staffRoles[staffId] || 'staff' } });
  return { methodName, total };
}

function recordRefund(bill: Row, order: Row, refundMs: number, sessionId: number, staffId: string, methodName: string) {
  setTime(refundMs);
  const createdAt = fmt(refundMs);
  const paidCents = Math.round(Number(bill.paid_amount || 0) * MINOR_FACTOR);
  const full = rng() < 0.6;
  const amountCents = full ? paidCents : Math.max(1, Math.floor(paidCents * 0.5));
  const approverId = rng() < 0.5 ? OWNER_ID : MANAGER_ID;
  const ins = db.prepare(`
    INSERT INTO refunds (bill_id, order_item_id, amount_cents, method, reason, shift_id, approved_by,
      created_by, created_at, cash_session_id)
    VALUES (?, NULL, ?, ?, ?, NULL, ?, ?, ?, ?)
  `).run(bill.id, amountCents, methodName, full ? 'Customer complaint' : 'Partial refund', approverId, staffId, createdAt, sessionId);
  const paymentStatus = amountCents >= paidCents ? 'refunded' : 'partially_refunded';
  db.prepare('UPDATE bills SET payment_status = ?, updated_at = ? WHERE id = ?').run(paymentStatus, createdAt, bill.id);
  recordOrderAudit(db, {
    orderId: order.id,
    actorUserId: staffId,
    action: 'refund_issued',
    details: {
      refundId: Number(ins.lastInsertRowid),
      billId: bill.id,
      amountCents,
      method: methodName,
      lateRefund: false,
      approvedBy: approverId,
      reason: full ? 'Customer complaint' : 'Partial refund',
    },
  });
}

function printBill(bill: Row, printMs: number, staffId: string) {
  setTime(printMs);
  const printedAt = fmt(printMs);
  db.prepare('INSERT INTO print_logs (bill_id, user_id, print_type, printed_at) VALUES (?, ?, ?, ?)').run(bill.id, staffId, 'receipt', printedAt);
  db.prepare('UPDATE bills SET printed_at = ?, updated_at = ? WHERE id = ?').run(printedAt, printedAt, bill.id);
}

async function run() {
  // ── Day loop ─────────────────────────────────────────────────────────────────
  const tableRows = db.prepare("SELECT * FROM tables WHERE is_active = 1 ORDER BY id").all() as Row[];
  const dayStats: Array<{ date: string; orders: number; revenue: number }> = [];
  let totalOrders = 0;
  let totalCancelled = 0;
  let peakRss = process.memoryUsage().rss;
  let totalBills = 0;
  let totalRefunds = 0;

  for (let day = 0; day < DAYS; day += 1) {
    const dayStartMs = START_DAY_MS + day * DAY_MS;
    suppressEvents = day < DAYS - 14;
    const dateStr = new Date(dayStartMs).toISOString().slice(0, 10);
    const weekday = new Date(dayStartMs).getUTCDay();
    const seasonal = 1 + 0.08 * Math.sin((2 * Math.PI * day) / 365);
    const base = weekday === 0 || weekday === 6 ? 180 : 138;
    const jitter = 0.92 + rng() * 0.16;
    const orderCount = Math.max(60, Math.round(base * seasonal * jitter));

    let dayOrders = 0;
    let dayRevenue = 0;

    withTxn(() => {
      // Opening sessions for the day (morning, evening) and the single day float movement.
      const openerMorning = shiftStaff[day % shiftStaff.length];
      const openerEvening = shiftStaff[(day + 1) % shiftStaff.length];
      const closerMorning = day % 2 === 0 ? 'usr-manager' : 'usr-owner';
      const closerEvening = day % 2 === 0 ? 'usr-owner' : 'usr-manager';
      const dayCloser = day % 2 === 0 ? 'usr-manager' : 'usr-owner';
      const sessionMorning = insertSession(openerMorning, dayStartMs + 7 * 3600_000, 20000);
      const sessionEvening = insertSession(openerEvening, dayStartMs + 15 * 3600_000, 20000);
      db.prepare(
        `INSERT INTO cash_drawer_movements (business_date, movement_type, amount_cents, reason, created_by, created_at, cash_session_id)
         VALUES (?, 'opening_float', 20000, 'Shift opening float', ?, ?, ?)`,
      ).run(dateStr, openerMorning, fmt(dayStartMs + 7 * 3600_000), sessionMorning.id);

      // Build order creation timestamps for the day.
      const hourWeights: Array<{ value: number; weight: number }> = [
        { value: 7, weight: 2 }, { value: 8, weight: 8 }, { value: 9, weight: 9 }, { value: 10, weight: 7 },
        { value: 11, weight: 4 }, { value: 12, weight: 8 }, { value: 13, weight: 9 }, { value: 14, weight: 5 },
        { value: 15, weight: 2 }, { value: 16, weight: 2 }, { value: 17, weight: 3 }, { value: 18, weight: 8 },
        { value: 19, weight: 9 }, { value: 20, weight: 8 }, { value: 21, weight: 4 }, { value: 22, weight: 1 },
      ];
      const times: number[] = [];
      for (let i = 0; i < orderCount; i += 1) {
        const hour = weighted(hourWeights);
        const maxMinute = hour === 22 ? 20 : 59;
        const minute = Math.min(maxMinute, Math.floor(rng() * 60));
        const second = Math.floor(rng() * 60);
        times.push(dayStartMs + hour * 3600_000 + minute * 60_000 + second * 1000);
      }
      times.sort((a, b) => a - b);

      for (const createMs of times) {
        const staffId = weighted(orderStaff);
        const table = rng() < 0.55 ? pick(tableRows) : null;
        const { order, items, customer } = createOrder(createMs, table, staffId);
        totalOrders += 1;
        dayOrders += 1;

        const cancelled = rng() < 0.03;
        if (cancelled) {
          const cancelMs = createMs + randInt(60, 240) * 1000;
          cancelOrder(order, items, cancelMs, staffId, 'Customer changed mind');
          totalCancelled += 1;
          continue;
        }

        const isDineIn = table !== null;
        const preppingMs = createMs + randInt(30, 120) * 1000;
        const readyMs = createMs + (isDineIn ? randInt(10, 18) : randInt(2, 4)) * 60_000;
        let servedMs = readyMs + randInt(30, 120) * 1000;
        const payDelayMin = isDineIn ? randInt(30, 55) : randInt(8, 16);
        let payMs = createMs + payDelayMin * 60_000 + randInt(0, 59) * 1000;
        const sessionEndMs = payMs < dayStartMs + 15 * 3600_000 ? dayStartMs + 15 * 3600_000 : dayStartMs + 23 * 3600_000;
        if (payMs > sessionEndMs - 30_000) payMs = sessionEndMs - 30_000;
        if (servedMs > payMs - 30_000) servedMs = Math.max(createMs + 60_000, payMs - 60_000);
        const readyMs2 = Math.max(createMs + 30_000, Math.min(readyMs, servedMs - 10_000));
        const preppingMs2 = Math.max(createMs + 10_000, Math.min(preppingMs, readyMs2 - 5_000));

        // Kitchen status transitions with order audit rows.
        db.prepare('UPDATE orders SET status = ?, cooking_started_at = ?, updated_at = ? WHERE id = ?')
          .run('preparing', fmt(preppingMs2), fmt(preppingMs2), order.id);
        setTime(preppingMs2);
        recordOrderAudit(db, { orderId: order.id, actorUserId: staffId, action: 'status_changed', details: { from: 'pending', to: 'preparing' } });
        db.prepare('UPDATE orders SET status = ?, ready_at = ?, updated_at = ? WHERE id = ?')
          .run('ready', fmt(readyMs2), fmt(readyMs2), order.id);
        setTime(readyMs2);
        recordOrderAudit(db, { orderId: order.id, actorUserId: staffId, action: 'status_changed', details: { from: 'preparing', to: 'ready' } });
        db.prepare("UPDATE order_items SET status = 'served', updated_at = ? WHERE order_id = ? AND requires_kitchen = 1 AND status = 'pending'")
          .run(fmt(servedMs), order.id);
        db.prepare('UPDATE orders SET status = ?, served_at = ?, updated_at = ? WHERE id = ?')
          .run('served', fmt(servedMs), fmt(servedMs), order.id);
        setTime(servedMs);
        recordOrderAudit(db, { orderId: order.id, actorUserId: staffId, action: 'status_changed', details: { from: 'ready', to: 'served' } });

        // 8% discounts applied to the order before billing.
        if (rng() < 0.08) {
          const discountType = rng() < 0.6 || Number(order.subtotal) < 8 ? 'percentage' : 'amount';
          const discountValue = discountType === 'percentage' ? 10 : 5;
          const discountReason = discountType === 'percentage' ? 'Loyalty discount' : 'Promo discount';
          const discountMs = servedMs + 5000;
          setTime(discountMs);
          const totals = calculateOrderTotals(db, order.id);
          const discountAmount = Number(
            (discountType === 'percentage'
              ? (totals.subtotal * discountValue) / 100
              : Math.min(discountValue, totals.subtotal)
            ).toFixed(DECIMALS),
          );
          const currentOrder = db.prepare('SELECT * FROM orders WHERE id = ?').get(order.id) as Row;
          const resolved = buildAppliedCharges({
            currency: CURRENCY,
            orderType: currentOrder.type,
            subtotal: totals.subtotal,
            discountAmount,
            existingBreakdown: currentOrder.charges_breakdown,
          });
          const recomputed = recomputeOrderTotals({
            tenantInfo,
            chargeContext: currentOrder,
            customer,
            totals,
            discountAmount,
            taxScaling: 'when-discounted',
            appliedCharges: resolved.charges,
            chargeColumnOverrides: {
              service_charge: resolved.columns.service_charge,
              packaging_charge: resolved.columns.packaging_charge,
            },
          });
          db.prepare(`
            UPDATE orders SET subtotal = ?, discount_amount = ?, discount_type = ?, discount_value = ?,
              discount_reason = ?, tax_amount = ?, tax_breakdown = ?, tax_snapshot = ?, total = ?,
              service_charge = ?, packaging_charge = ?, charges_breakdown = ?, round_off = ?, updated_at = ?
            WHERE id = ?
          `).run(
            totals.subtotal,
            discountAmount,
            discountType,
            discountValue,
            discountReason,
            recomputed.taxRollup.taxAmount,
            JSON.stringify(recomputed.taxRollup.breakdowns),
            recomputed.taxRollup.snapshotJson,
            recomputed.total,
            resolved.columns.service_charge,
            resolved.columns.packaging_charge,
            serializeAppliedCharges(resolved.charges),
            recomputed.roundOff,
            fmt(discountMs),
            order.id,
          );
          recordOrderAudit(db, {
            orderId: order.id,
            actorUserId: staffId,
            action: 'order_discount_applied',
            details: { discount_type: discountType, discount_value: discountValue },
          });
        }

        const refreshedOrder = db.prepare('SELECT * FROM orders WHERE id = ?').get(order.id) as Row;
        const billCreatedMs = Math.max(servedMs + 1000, payMs - 2000);
        let bills = [createBillForOrder(refreshedOrder, billCreatedMs, staffId)];
        totalBills += 1;

        // 5% of dine-in checks split into two guest checks before payment.
        if (isDineIn && rng() < 0.09) {
          const orderItems = db.prepare("SELECT * FROM order_items WHERE order_id = ? ORDER BY id").all(order.id) as Row[];
          const split = splitBill(bills[0], refreshedOrder, orderItems, billCreatedMs + 1000, staffId);
          if (split.length === 2) {
            bills = split;
            totalBills += 1;
          }
        }

        // Pay each bill; split checks are paid separately by their guest.
        let completedMs = payMs;
        const paidBills: Array<{ bill: Row; methodName: string; total: number }> = [];
        for (let bi = 0; bi < bills.length; bi += 1) {
          const thisPayMs = bills.length === 1 ? payMs : payMs + bi * 1000;
          const currentSessionId = thisPayMs < dayStartMs + 15 * 3600_000 ? sessionMorning.id : sessionEvening.id;
          const billRow = db.prepare('SELECT * FROM bills WHERE id = ?').get(bills[bi].id) as Row;
          const paid = payBill(billRow, thisPayMs, currentSessionId, staffId);
          paidBills.push({ bill: billRow, methodName: paid.methodName, total: paid.total });
          completedMs = Math.max(completedMs, thisPayMs);
        }
        setTime(completedMs);
        reconcileOrderSettlement(db, order.id, fmt(completedMs), staffId);

        for (const pb of paidBills) {
          const freshBill = db.prepare('SELECT * FROM bills WHERE id = ?').get(pb.bill.id) as Row;
          if (rng() < 0.75) {
            const printMs = Math.min(dayStartMs + DAY_MS - 3600_000, completedMs + 15_000 + rng() * 60_000);
            printBill(freshBill, printMs, staffId);
          }
          if (rng() < 0.02) {
            const offsetMin = randInt(5, 45);
            let refundMs = Math.min(dayStartMs + 23 * 3600_000 + 15 * 60_000, completedMs + offsetMin * 60_000);
            if (refundMs < completedMs + 1000) refundMs = completedMs + 1000;
            const refundSessionId = refundMs < dayStartMs + 15 * 3600_000 ? sessionMorning.id : sessionEvening.id;
            recordRefund(freshBill, refreshedOrder, refundMs, refundSessionId, staffId, pb.methodName);
            totalRefunds += 1;
          }
        }
        dayRevenue += Number(refreshedOrder.total || 0);
      }

      // Close both shifts and the day, with FloCafe's own aggregate math.
      closeSession(sessionMorning, dayStartMs + 15 * 3600_000, closerMorning);
      closeSession(sessionEvening, dayStartMs + 23 * 3600_000, closerEvening);
      closeDay(dateStr, dayStartMs + 23 * 3600_000 + 30 * 60_000, dayCloser, dayStartMs, [sessionMorning.id, sessionEvening.id]);
    });

    dayStats.push({ date: dateStr, orders: dayOrders, revenue: Number(dayRevenue.toFixed(2)) });
    if (typeof (globalThis as any).gc === 'function') (globalThis as any).gc();
    await new Promise((resolve) => setTimeout(resolve, 0));
    if (typeof (globalThis as any).gc === 'function') (globalThis as any).gc();
    await new Promise((resolve) => setTimeout(resolve, 0));
    const rss = process.memoryUsage().rss;
    if (rss > peakRss) peakRss = rss;
    if ((day + 1) % 30 === 0) {
      console.log(`[seed] day ${day + 1}/${DAYS} (${dateStr}) orders=${dayOrders} rss=${(rss / 1024 / 1024).toFixed(1)}MiB`);
    }
  }

  // Keep the last 14 days of domain events, like FloCafe's retention prune.
  const eventCutoff = fmt(END_DAY_MS + DAY_MS - 14 * DAY_MS);
  db.prepare('DELETE FROM integration_events WHERE occurred_at < ?').run(eventCutoff);
  db.prepare('DELETE FROM integration_events WHERE seq <= (SELECT COALESCE(MAX(seq), 0) FROM integration_events) - 20000').run();
  for (const t of ['orders_search_fts', 'customers_search_fts']) {
    try { db.exec(`INSERT INTO ${t}(${t}) VALUES('rebuild')`); } catch (error) { console.warn(`[seed] FTS rebuild failed for ${t}:`, error); }
  }
  // shortcut: index only recent audit rows for search speed, rebuild all if the bench needs old audit search.
  db.exec('INSERT INTO audit_log_fts(rowid, search_text) SELECT id, search_text FROM (SELECT id, search_text FROM audit_log ORDER BY id DESC LIMIT 2000)');
  for (const i of droppedIndexes) db.exec(i.sql);
  for (const t of savedTriggers) db.exec(t.sql);
  db.pragma('foreign_keys = ON');

  const realNowMs = REAL_DATE.now();
  const { dbSize, seconds } = writeSummary({
    db,
    summaryPath,
    dbPath,
    buildStartMs,
    realNowMs,
    version,
    floCommit,
    floAppVersion,
    days: DAYS,
    totalOrders,
    totalCancelled,
    dayStats,
    peakRssBytes: peakRss,
    currency: CURRENCY,
  });
  console.log(`[seed] done: ${dbPath} (${(dbSize / 1024 / 1024).toFixed(1)} MiB) in ${seconds}s`);
  process.exit(0);
}
run().catch((error) => {
  console.error(error);
  process.exit(1);
});
