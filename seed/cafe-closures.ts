// Shift and day-close writers for the seed. Uses FloCafe's own closure
// aggregate functions so expected cash and Z-report snapshots reconcile.
import {
  getDatabase, nextZNumber, recordAuthAudit,
} from './main/db';
import { recordAudit } from './main/services/audit-log';
import {
  computeDayAggregates,
  computeSessionAggregates,
  expectedCashFromAggregates,
  sessionExpectedCash,
} from './main/routes/cash-closures';
import type { Row } from './cafe-setup';

export interface ClosureDeps {
  db: ReturnType<typeof getDatabase>;
  DAY_MS: number;
  MINOR_FACTOR: number;
  staffDefs: Array<{ id: string; name: string; role: string }>;
  rng: () => number;
  pick: <T>(list: readonly T[]) => T;
  setTime: (ms: number) => void;
  fmt: (ms: number) => string;
  auditActor: (id: string) => { type: 'staff'; id: string; role: string };
}

export function makeClosures(deps: ClosureDeps) {
  const { db, DAY_MS, MINOR_FACTOR, staffDefs, rng, pick, setTime, fmt, auditActor } = deps;
  function insertSession(openedBy: string, openedMs: number, floatCents: number) {
    setTime(openedMs);
    const openedAt = fmt(openedMs);
    const staff = staffDefs.find((s) => s.id === openedBy)!;
    const ins = db.prepare(
      `INSERT INTO cash_sessions (opened_by, opened_by_name, opened_at, opening_float_cents, status)
       VALUES (?, ?, ?, ?, 'open')`,
    ).run(openedBy, staff.name, openedAt, floatCents);
    const sessionId = Number(ins.lastInsertRowid);
    recordAuthAudit(db, {
      userId: openedBy,
      eventType: 'pin_login',
      outcome: 'success',
      ipAddress: '127.0.0.1',
      details: { service: 'pos' },
    });
    recordAudit({
      action: 'cash_session.opened',
      entityId: sessionId,
      entityName: staff.name,
      amount: floatCents / MINOR_FACTOR,
      details: { opening_float_cents: floatCents },
      actor: auditActor(openedBy),
      source: 'pos',
      db,
    });
    return { id: sessionId, opened_by: openedBy, opened_by_name: staff.name, opened_at: openedAt, opening_float_cents: floatCents, status: 'open' as const };
  }

  function closeSession(session: Row, closedMs: number, closerId: string) {
    setTime(closedMs);
    const closedAt = fmt(closedMs);
    const aggregates = computeSessionAggregates(db, session, closedAt);
    const expectedCashCents = sessionExpectedCash(db, session, closedAt, aggregates.cashMovements);
    const drift = rng() < 0.85 ? 0 : pick([-500, -100, 100, 500]);
    const countedCashCents = Math.max(0, expectedCashCents + drift);
    const varianceCents = countedCashCents - expectedCashCents;
    const zNumber = nextZNumber();
    const businessDate = session.opened_at.slice(0, 10);
    const closeIns = db.prepare(`
      INSERT INTO cash_closures (scope, business_date, period_start, period_end, opening_float_cents,
        expected_cash_cents, counted_cash_cents, variance_cents, gross_collected_cents, refunded_cents,
        net_collected_cents, bill_count, refund_count, payment_methods_json, staff_sales_json,
        tax_components_json, pay_in_cents, pay_out_cents, safe_drop_cents, cash_movements_json, z_number,
        closed_by, notes, created_at, extras_json)
      VALUES ('session', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `).run(
      businessDate,
      session.opened_at,
      closedAt,
      Number(session.opening_float_cents || 0),
      expectedCashCents,
      countedCashCents,
      varianceCents,
      aggregates.grossCollectedCents,
      aggregates.refundedCents,
      aggregates.netCollectedCents,
      aggregates.billCount,
      aggregates.refundCount,
      JSON.stringify(aggregates.paymentMethods),
      JSON.stringify(aggregates.staffSales),
      JSON.stringify(aggregates.taxComponents),
      aggregates.payInCents,
      aggregates.payOutCents,
      aggregates.safeDropCents,
      JSON.stringify(aggregates.cashMovements),
      zNumber,
      closerId,
      null,
      closedAt,
      JSON.stringify({}),
    );
    const closureId = Number(closeIns.lastInsertRowid);
    db.prepare(`UPDATE cash_sessions SET status = 'closed', closed_at = ?, closed_by = ?, closure_id = ? WHERE id = ?`)
      .run(closedAt, closerId, closureId, session.id);
    recordAudit({
      action: 'cash_session.closed',
      entityId: session.id,
      entityName: session.opened_by_name,
      amount: countedCashCents / MINOR_FACTOR,
      severity: varianceCents === 0 ? undefined : 'critical',
      details: { counted_cash_cents: countedCashCents, expected_cash_cents: expectedCashCents, variance_cents: varianceCents, note: null },
      eventData: { closure_id: closureId },
      actor: auditActor(closerId),
      source: 'pos',
      db,
    });
  }

  function closeDay(businessDate: string, closedMs: number, closedBy: string, dayStartMs: number, closingSessionIds: number[]) {
    setTime(closedMs);
    const createdAt = fmt(closedMs);
    const aggregates = computeDayAggregates(db, businessDate);
    const openingFloatCents = aggregates.openingFloatCents;
    const expectedCashCents = expectedCashFromAggregates(aggregates);
    const drift = rng() < 0.8 ? 0 : pick([-1000, -200, 200, 1000]);
    const countedCashCents = Math.max(0, expectedCashCents + drift);
    const varianceCents = countedCashCents - expectedCashCents;
    const zNumber = nextZNumber();
    const [periodStart, periodEnd] = [fmt(dayStartMs), fmt(dayStartMs + DAY_MS)];
    const closeIns = db.prepare(`
      INSERT INTO cash_closures (scope, business_date, period_start, period_end, opening_float_cents,
        expected_cash_cents, counted_cash_cents, variance_cents, gross_collected_cents, refunded_cents,
        net_collected_cents, bill_count, refund_count, payment_methods_json, staff_sales_json,
        tax_components_json, pay_in_cents, pay_out_cents, safe_drop_cents, cash_movements_json, z_number,
        closed_by, notes, created_at, extras_json)
      VALUES ('day', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `).run(
      businessDate,
      periodStart,
      periodEnd,
      openingFloatCents,
      expectedCashCents,
      countedCashCents,
      varianceCents,
      aggregates.grossCollectedCents,
      aggregates.refundedCents,
      aggregates.netCollectedCents,
      aggregates.billCount,
      aggregates.refundCount,
      JSON.stringify(aggregates.paymentMethods),
      JSON.stringify(aggregates.staffSales),
      JSON.stringify(aggregates.taxComponents),
      aggregates.payInCents,
      aggregates.payOutCents,
      aggregates.safeDropCents,
      JSON.stringify(aggregates.cashMovements),
      zNumber,
      closedBy,
      null,
      createdAt,
      JSON.stringify({}),
    );
    const closureId = Number(closeIns.lastInsertRowid);
    recordAudit({
      action: 'cash_day.closed',
      entityId: closureId,
      entityName: businessDate,
      amount: countedCashCents / MINOR_FACTOR,
      details: { z_number: zNumber, counted_cash_cents: countedCashCents, expected_cash_cents: expectedCashCents, variance_cents: varianceCents },
      eventData: { business_date: businessDate, z_number: zNumber },
      actor: auditActor(closedBy),
      source: 'pos',
      db,
    });
    return closingSessionIds;
  }
  return { insertSession, closeSession, closeDay };
}
