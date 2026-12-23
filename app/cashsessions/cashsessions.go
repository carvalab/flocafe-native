package cashsessions

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"app/flows"
	"app/machine"
	"app/perm"
	"app/store"
)

type Session struct {
	ID                int64  `json:"id"`
	OpenedBy          string `json:"openedBy"`
	OpenedByName      string `json:"openedByName"`
	OpenedAt          string `json:"openedAt"`
	OpeningFloatCents int64  `json:"openingFloatCents"`
	Status            string `json:"status"`
	ClosedAt          string `json:"closedAt"`
	ClosedBy          string `json:"closedBy"`
	ClosureID         int64  `json:"closureId"`
	ExpectedCashCents int64  `json:"expectedCashCents"`
}

type CloseResult struct {
	SessionID         int64  `json:"sessionId"`
	ClosureID         int64  `json:"closureId"`
	ExpectedCashCents int64  `json:"expectedCashCents"`
	CountedCashCents  int64  `json:"countedCashCents"`
	VarianceCents     int64  `json:"varianceCents"`
	VarianceFlag      string `json:"varianceFlag"` // over, short or ""
	ZNumber           int64  `json:"zNumber"`
}

// queryRower fits both *sql.DB and *sql.Tx.
type queryRower interface {
	QueryRow(query string, args ...any) *sql.Row
}

func openSessionRow(db queryRower, actorID string, m map[string]string) (Session, error) {
	if perStaff(m) {
		s, err := scanSession(db.QueryRow(`SELECT id, opened_by, opened_by_name, opened_at, opening_float_cents,
			status, closed_at, closed_by, closure_id FROM cash_sessions WHERE status = 'open' AND opened_by = ? ORDER BY id LIMIT 1`, actorID))
		if err == sql.ErrNoRows {
			return Session{}, errors.New("No open shift")
		}
		return s, err
	}
	s, err := scanSession(db.QueryRow(`SELECT id, opened_by, opened_by_name, opened_at, opening_float_cents,
		status, closed_at, closed_by, closure_id FROM cash_sessions WHERE status = 'open' ORDER BY opened_at ASC, id ASC LIMIT 1`))
	if err == sql.ErrNoRows {
		return Session{}, errors.New("No open shift")
	}
	return s, err
}

// OpenSessionID returns the id of the open shift, or 0 when none is open.
func OpenSessionID(db *sql.DB, actorID string) int64 {
	m, err := store.ReadSettings(db)
	if err != nil {
		return 0
	}
	s, err := openSessionRow(db, actorID, m)
	if err != nil {
		return 0
	}
	return s.ID
}

// Open opens a shift with an opening float in minor units.
func Open(actorID string, openingFloatCents int64) (Session, error) {
	if _, err := perm.Require(actorID, "cash.shifts.open"); err != nil {
		return Session{}, err
	}
	if openingFloatCents < 0 {
		return Session{}, errors.New("opening_float_cents must be an integer number of cents >= 0")
	}
	db, err := store.Open()
	if err != nil {
		return Session{}, err
	}
	defer db.Close()
	if err := EnsureSchemaFull(db); err != nil {
		return Session{}, err
	}
	m, err := store.ReadSettings(db)
	if err != nil {
		return Session{}, err
	}
	now := time.Now().UTC()
	businessDate := tenantBusinessDate(m, now)
	var name string
	_ = db.QueryRow(`SELECT name FROM users WHERE id = ?`, actorID).Scan(&name)
	nowStr := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return Session{}, err
	}
	defer flows.Rollback(tx)
	if err := autoCloseStale(tx, m, actorID); err != nil {
		return Session{}, err
	}
	if _, err := openSessionRow(tx, actorID, m); err == nil {
		if perStaff(m) {
			return Session{}, errors.New("You already have an open shift")
		}
		return Session{}, errors.New("A shift is already open")
	}
	var closed int
	if tx.QueryRow(`SELECT id FROM cash_closures WHERE business_date = ? AND scope = 'day' LIMIT 1`, businessDate).Scan(&closed) == nil {
		return Session{}, errors.New("This day is already closed")
	}
	res, err := tx.Exec(`INSERT INTO cash_sessions (opened_by, opened_by_name, opened_at, opening_float_cents)
		VALUES (?, ?, ?, ?)`, actorID, name, nowStr, openingFloatCents)
	if err != nil {
		return Session{}, err
	}
	sessionID, _ := res.LastInsertId()
	if err := flows.Init(context.Background(), tx, flows.CashSessionFlow, sessionID); err != nil {
		return Session{}, err
	}
	if openingFloatCents > 0 {
		var existingID int64
		var existingAmount int64
		err := tx.QueryRow(`SELECT id, amount_cents FROM cash_drawer_movements
			WHERE business_date = ? AND movement_type = 'opening_float' AND voided_at IS NULL LIMIT 1`, businessDate).
			Scan(&existingID, &existingAmount)
		if err == sql.ErrNoRows {
			if _, err := tx.Exec(`INSERT INTO cash_drawer_movements
				(business_date, movement_type, amount_cents, reason, created_by, created_at, cash_session_id)
				VALUES (?, 'opening_float', ?, 'Shift opening float', ?, ?, ?)`,
				businessDate, openingFloatCents, actorID, nowStr, sessionID); err != nil {
				return Session{}, err
			}
		} else if err == nil && perStaff(m) {
			if _, err := tx.Exec(`UPDATE cash_drawer_movements SET amount_cents = amount_cents + ? WHERE id = ?`,
				openingFloatCents, existingID); err != nil {
				return Session{}, err
			}
		}
	}
	if err := flows.Commit(tx); err != nil {
		return Session{}, err
	}
	s, err := scanSession(db.QueryRow(`SELECT id, opened_by, opened_by_name, opened_at, opening_float_cents,
		status, closed_at, closed_by, closure_id FROM cash_sessions WHERE id = ?`, sessionID))
	if err != nil {
		return Session{}, err
	}
	m2, _ := store.ReadSettings(db)
	s.ExpectedCashCents, _ = ExpectedCash(db, s, store.NowDB(), m2)
	return s, nil
}

func Current(actorID string, sessionID int64) (Session, error) {
	if _, err := perm.Require(actorID, "cash.shifts.view"); err != nil {
		return Session{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Session{}, err
	}
	defer db.Close()
	if err := EnsureSchemaFull(db); err != nil {
		return Session{}, err
	}
	m, err := store.ReadSettings(db)
	if err != nil {
		return Session{}, err
	}
	actor, _ := perm.Lookup(actorID)
	var s Session
	if sessionID > 0 {
		s, err = scanSession(db.QueryRow(`SELECT id, opened_by, opened_by_name, opened_at, opening_float_cents,
			status, closed_at, closed_by, closure_id FROM cash_sessions WHERE id = ? AND status = 'open'`, sessionID))
		if err != nil {
			return Session{}, errors.New("No open shift")
		}
		if actor.Role != "owner" && actor.Role != "manager" && s.OpenedBy != actorID {
			return Session{}, errors.New("Cashiers can only view their own shift")
		}
	} else {
		s, err = openSessionRow(db, actorID, m)
		if err == sql.ErrNoRows || (err != nil && err.Error() == "No open shift") {
			return Session{ExpectedCashCents: -1}, nil
		}
		if err != nil {
			return Session{}, err
		}
	}
	s.ExpectedCashCents, err = ExpectedCash(db, s, store.NowDB(), m)
	return s, err
}

// Close counts the drawer, stores a scope='session' closure row and marks the
// session closed, like POST /api/cash-sessions/:id/close.
func Close(actorID string, sessionID, countedCashCents int64, notes string) (CloseResult, error) {
	if _, err := perm.Require(actorID, "cash.shifts.close"); err != nil {
		return CloseResult{}, err
	}
	if countedCashCents < 0 {
		return CloseResult{}, errors.New("counted_cash_cents must be an integer number of cents >= 0")
	}
	if len(notes) > 500 {
		notes = notes[:500]
	}
	actor, err := perm.Lookup(actorID)
	if err != nil {
		return CloseResult{}, err
	}
	db, err := store.Open()
	if err != nil {
		return CloseResult{}, err
	}
	defer db.Close()
	if err := EnsureSchemaFull(db); err != nil {
		return CloseResult{}, err
	}
	m, err := store.ReadSettings(db)
	if err != nil {
		return CloseResult{}, err
	}
	session, err := scanSession(db.QueryRow(`SELECT id, opened_by, opened_by_name, opened_at, opening_float_cents,
		status, closed_at, closed_by, closure_id FROM cash_sessions WHERE id = ?`, sessionID))
	if err == sql.ErrNoRows {
		return CloseResult{}, errors.New("Shift not found")
	}
	if err != nil {
		return CloseResult{}, err
	}
	if session.Status != "open" {
		return CloseResult{}, errors.New("Shift is already closed")
	}
	if actor.Role != "owner" && actor.Role != "manager" && session.OpenedBy != actorID {
		return CloseResult{}, errors.New("Cashiers can only close their own shift")
	}
	tx, err := db.Begin()
	if err != nil {
		return CloseResult{}, err
	}
	defer flows.Rollback(tx)
	// close has no guard; the auto_close facts (Stale, HasActivity) stay false here.
	res, err := closeSessionTx(tx, m, session, countedCashCents, actorID, notes, "close", flows.CashSessionCtx{})
	if err != nil {
		return CloseResult{}, err
	}
	if err := flows.Commit(tx); err != nil {
		return CloseResult{}, err
	}
	return res, nil
}

// autoCloseStale mirrors FloCafe's stale auto-close on open
// (main/routes/cash-sessions.ts:220-264): an open session older than
// stale_session_days with no store activity since the cutoff is closed with
// zero counted cash and a manager-review note so a new shift can open.
func autoCloseStale(tx *sql.Tx, m map[string]string, openerID string) error {
	days := parseLeadingInt(m["stale_session_days"])
	if days == 0 {
		days = 7
	}
	if days < 1 {
		days = 1
	}
	cutoff := time.Now().UTC().Add(-time.Duration(days) * 24 * time.Hour).Format("2006-01-02 15:04:05")
	rows, err := tx.Query(`SELECT id, opened_by, opened_by_name, opened_at, opening_float_cents,
		status, closed_at, closed_by, closure_id FROM cash_sessions
		WHERE status = 'open' AND opened_at < ? ORDER BY id`, cutoff)
	if err != nil {
		return err
	}
	var stale []Session
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			rows.Close()
			return err
		}
		stale = append(stale, s)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	if len(stale) == 0 {
		return nil
	}
	var active int
	err = tx.QueryRow(`SELECT
			EXISTS(SELECT 1 FROM bills WHERE paid_at >= ?)
			OR EXISTS(
				SELECT 1 FROM bills b
				JOIN json_each(CASE
					WHEN json_valid(b.payment_details) AND json_type(b.payment_details) = 'array' THEN b.payment_details
					WHEN json_valid(b.payment_details) THEN json_array(b.payment_details)
					ELSE '[]'
				END) je
				WHERE json_type(je.value) = 'object'
					AND datetime(COALESCE(NULLIF(json_extract(je.value, '$.timestamp'), ''), b.paid_at, b.created_at)) >= datetime(?)
			)
			OR EXISTS(SELECT 1 FROM cash_drawer_movements WHERE created_at >= ?)
			OR EXISTS(SELECT 1 FROM refunds WHERE created_at >= ?)`, cutoff, cutoff, cutoff, cutoff).Scan(&active)
	if err != nil {
		return err
	}
	if active != 0 {
		return nil
	}
	for _, s := range stale {
		if _, err := closeSessionTx(tx, m, s, 0, openerID,
			"System auto-close: stale session, flagged for manager review",
			"auto_close", flows.CashSessionCtx{Stale: true, HasActivity: false}); err != nil {
			return err
		}
	}
	return nil
}

// sessionOpenedTime parses a DB timestamp as UTC like FloCafe parseDbTimestamp
// (main/db.ts:12451-12457); an unreadable value falls back to now.
func sessionOpenedTime(openedAt string) time.Time {
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(openedAt), time.UTC); err == nil {
		return t
	}
	return time.Now().UTC()
}

// parseLeadingInt mirrors JS parseInt(raw, 10): leading spaces, sign and digits.
func parseLeadingInt(raw string) int {
	s := strings.TrimSpace(raw)
	sign := 1
	if strings.HasPrefix(s, "-") {
		sign = -1
		s = s[1:]
	} else if strings.HasPrefix(s, "+") {
		s = s[1:]
	}
	n := 0
	for i := 0; i < len(s) && s[i] >= '0' && s[i] <= '9'; i++ {
		n = n*10 + int(s[i]-'0')
	}
	return sign * n
}

// closeSessionTx is the shared close used by Close and by stale auto-close:
// it writes the scope='session' closure row and moves the session status
// through the CashSession flow.
func closeSessionTx(tx *sql.Tx, m map[string]string, session Session, countedCashCents int64,
	closerID, notes, event string, ctx flows.CashSessionCtx) (CloseResult, error) {
	closedAt := store.NowDB()
	expected, err := ExpectedCash(tx, session, closedAt, m)
	if err != nil {
		return CloseResult{}, err
	}
	variance := countedCashCents - expected
	// The closure belongs to the business date of the shift's own opened_at,
	// not today (FloCafe closeSessionTxn main/routes/cash-sessions.ts:130,
	// sessionBusinessDate main/services/cash-day-close-guards.ts:25-34).
	businessDate := tenantBusinessDate(m, sessionOpenedTime(session.OpenedAt))
	zNumber, err := nextZNumber(tx)
	if err != nil {
		return CloseResult{}, err
	}
	agg, err := sessionFinancials(tx, session, closedAt, currencyFactor(m))
	if err != nil {
		return CloseResult{}, err
	}
	payIn, payOut, safeDrop, err := movementTotals(tx, session, closedAt)
	if err != nil {
		return CloseResult{}, err
	}
	// FloCafe stores the session's staff sales, GST components, drawer movements
	// and report extras on the closure row (main/routes/cash-sessions.ts:121-198).
	staffSalesJSON, taxComponentsJSON, cashMovementsJSON, extrasJSON, err :=
		sessionClosureColumns(tx, session, closedAt, currencyMinorFactor(m))
	if err != nil {
		return CloseResult{}, err
	}
	systemClosed := event == "auto_close"
	flag := varianceFlag(m, variance, systemClosed)
	var flagVal, toleranceVal any
	if flag != "" {
		flagVal = flag
	}
	if tolerance, ok := varianceTolerance(m); ok {
		toleranceVal = tolerance
	}
	var notesVal any
	if strings.TrimSpace(notes) != "" {
		notesVal = notes
	}
	res, err := tx.Exec(`INSERT INTO cash_closures (
		scope, business_date, period_start, period_end,
		opening_float_cents, expected_cash_cents, counted_cash_cents, variance_cents,
		gross_collected_cents, refunded_cents, net_collected_cents,
		bill_count, refund_count,
		payment_methods_json, staff_sales_json, tax_components_json,
		pay_in_cents, pay_out_cents, safe_drop_cents, cash_movements_json,
		z_number, closed_by, notes, created_at, extras_json,
		variance_flag, variance_tolerance_cents, system_closed
	) VALUES ('session', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		businessDate, session.OpenedAt, closedAt, session.OpeningFloatCents, expected, countedCashCents, variance,
		agg.gross, agg.refunded, agg.gross-agg.refunded, agg.billCount, agg.refundCount, agg.methodsJSON,
		staffSalesJSON, taxComponentsJSON, payIn, payOut, safeDrop, cashMovementsJSON,
		zNumber, closerID, notesVal, closedAt, extrasJSON,
		flagVal, toleranceVal, systemClosed)
	if err != nil {
		return CloseResult{}, err
	}
	closureID, _ := res.LastInsertId()
	if _, _, err := flows.Move(context.Background(), tx, flows.CashSessionFlow, session.ID,
		ctx, machine.Event{Name: event}); err != nil {
		return CloseResult{}, flows.ExplainRefusal(err)
	}
	if _, err := tx.Exec(`UPDATE cash_sessions SET closed_at = ?, closed_by = ?, closure_id = ? WHERE id = ?`,
		closedAt, closerID, closureID, session.ID); err != nil {
		return CloseResult{}, err
	}
	return CloseResult{SessionID: session.ID, ClosureID: closureID, ExpectedCashCents: expected,
		CountedCashCents: countedCashCents, VarianceCents: variance, VarianceFlag: flag, ZNumber: zNumber}, nil
}
