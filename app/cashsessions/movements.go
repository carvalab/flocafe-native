package cashsessions

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"app/flows"
	"app/perm"
	"app/store"
)

const maxMovementReasonLength = 500

// Movement is one cash_drawer_movements row with the users' names, like
// FloCafe main/routes/cash-closures.ts:231 listCashDrawerMovements.
type Movement struct {
	ID            int64   `json:"id"`
	BusinessDate  string  `json:"business_date"`
	MovementType  string  `json:"movement_type"`
	AmountCents   int64   `json:"amount_cents"`
	Reason        *string `json:"reason"`
	CreatedBy     string  `json:"created_by"`
	CreatedAt     string  `json:"created_at"`
	VoidedAt      *string `json:"voided_at"`
	VoidedBy      *string `json:"voided_by"`
	VoidReason    *string `json:"void_reason"`
	CashSessionID *int64  `json:"cash_session_id"`
	CreatedByName *string `json:"created_by_name"`
	VoidedByName  *string `json:"voided_by_name"`
}

type MovementList struct {
	BusinessDate string     `json:"businessDate"`
	Movements    []Movement `json:"movements"`
}

const movementSelect = `SELECT m.id, m.business_date, m.movement_type, m.amount_cents, m.reason,
	m.created_by, m.created_at, m.voided_at, m.voided_by, m.void_reason, m.cash_session_id,
	cu.name, vu.name
	FROM cash_drawer_movements m
	LEFT JOIN users cu ON cu.id = m.created_by
	LEFT JOIN users vu ON vu.id = m.voided_by`

func scanMovement(sc rowScanner) (Movement, error) {
	var m Movement
	var reason, voidedAt, voidedBy, voidReason, createdByName, voidedByName sql.NullString
	var sessionID sql.NullInt64
	if err := sc.Scan(&m.ID, &m.BusinessDate, &m.MovementType, &m.AmountCents, &reason,
		&m.CreatedBy, &m.CreatedAt, &voidedAt, &voidedBy, &voidReason, &sessionID,
		&createdByName, &voidedByName); err != nil {
		return m, err
	}
	if reason.Valid {
		m.Reason = &reason.String
	}
	if voidedAt.Valid {
		m.VoidedAt = &voidedAt.String
	}
	if voidedBy.Valid {
		m.VoidedBy = &voidedBy.String
	}
	if voidReason.Valid {
		m.VoidReason = &voidReason.String
	}
	if sessionID.Valid {
		m.CashSessionID = &sessionID.Int64
	}
	if createdByName.Valid {
		m.CreatedByName = &createdByName.String
	}
	if voidedByName.Valid {
		m.VoidedByName = &voidedByName.String
	}
	return m, nil
}

func loadMovement(q interface {
	QueryRow(string, ...any) *sql.Row
}, id int64) (Movement, error) {
	return scanMovement(q.QueryRow(movementSelect+` WHERE m.id = ?`, id))
}

// ListMovements mirrors GET /api/cash-closures/movements
// (main/routes/cash-closures.ts:1177): newest first, voided rows included.
func ListMovements(actorID, businessDate string) (MovementList, error) {
	if _, err := perm.Require(actorID, "cash.movements.manage"); err != nil {
		return MovementList{}, err
	}
	db, err := store.Open()
	if err != nil {
		return MovementList{}, err
	}
	defer db.Close()
	if err := EnsureSchemaFull(db); err != nil {
		return MovementList{}, err
	}
	m, err := store.ReadSettings(db)
	if err != nil {
		return MovementList{}, err
	}
	date, err := validateBusinessDate(m, businessDate)
	if err != nil {
		return MovementList{}, err
	}
	rows, err := db.Query(movementSelect+` WHERE m.business_date = ? ORDER BY m.created_at DESC, m.id DESC`, date)
	if err != nil {
		return MovementList{}, err
	}
	defer rows.Close()
	out := []Movement{}
	for rows.Next() {
		row, err := scanMovement(rows)
		if err != nil {
			return MovementList{}, err
		}
		out = append(out, row)
	}
	return MovementList{BusinessDate: date, Movements: out}, rows.Err()
}

func validateBusinessDate(m map[string]string, raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if len(raw) != 10 || raw[4] != '-' || raw[7] != '-' {
		return "", errors.New("business_date must use YYYY-MM-DD format")
	}
	t, err := time.Parse("2006-01-02", raw)
	if err != nil || t.Format("2006-01-02") != raw {
		return "", errors.New("business_date is not a real calendar date")
	}
	if raw > tenantBusinessDate(m, time.Now()) {
		return "", errors.New("business_date cannot be in the future")
	}
	return raw, nil
}

func validateMovementType(raw string) error {
	switch raw {
	case "opening_float", "pay_in", "pay_out", "safe_drop":
		return nil
	}
	return errors.New("movement_type is invalid")
}

func validateMovementReason(raw string, required bool) (*string, error) {
	reason := strings.TrimSpace(raw)
	if required && reason == "" {
		return nil, errors.New("reason is required")
	}
	if len(reason) > maxMovementReasonLength {
		return nil, errors.New("reason is too long")
	}
	if reason == "" {
		return nil, nil
	}
	return &reason, nil
}

// RecordMovement inserts a drawer movement like POST /api/cash-closures/movements
// (main/routes/cash-closures.ts:1198).
func RecordMovement(actorID, businessDate, movementType string, amountCents int64, reason string, cashSessionID int64) (Movement, error) {
	actor, err := perm.Require(actorID, "cash.movements.manage")
	if err != nil {
		return Movement{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Movement{}, err
	}
	defer db.Close()
	if err := EnsureSchemaFull(db); err != nil {
		return Movement{}, err
	}
	m, err := store.ReadSettings(db)
	if err != nil {
		return Movement{}, err
	}
	date, err := validateBusinessDate(m, businessDate)
	if err != nil {
		return Movement{}, err
	}
	if err := validateMovementType(movementType); err != nil {
		return Movement{}, err
	}
	if amountCents < 0 || (amountCents == 0 && movementType != "opening_float") {
		limit := int64(0)
		if movementType != "opening_float" {
			limit = 1
		}
		return Movement{}, errors.New("amount_cents must be >= " + itoa64(limit))
	}
	reasonPtr, err := validateMovementReason(reason, movementType != "opening_float")
	if err != nil {
		return Movement{}, err
	}
	now := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return Movement{}, err
	}
	defer flows.Rollback(tx)
	var targetSessionID int64
	if cashSessionID > 0 {
		var openedBy, status string
		err := tx.QueryRow(`SELECT opened_by, status FROM cash_sessions WHERE id = ?`, cashSessionID).Scan(&openedBy, &status)
		if err == sql.ErrNoRows {
			return Movement{}, errors.New("Open shift not found")
		}
		if err != nil {
			return Movement{}, err
		}
		if status != "open" {
			return Movement{}, errors.New("Shift is already closed")
		}
		if actor.Role != "owner" && actor.Role != "manager" && openedBy != actorID {
			return Movement{}, errors.New("Only an owner or manager can record movements for another staff shift")
		}
		targetSessionID = cashSessionID
	} else {
		if err := requireOpenSessionForCash(tx, m, actorID); err != nil {
			return Movement{}, err
		}
		targetSessionID, _ = openSessionIDTx(tx, m, actorID)
	}
	var closed int
	if tx.QueryRow(`SELECT id FROM cash_closures WHERE business_date = ? AND scope = 'day' LIMIT 1`, date).Scan(&closed) == nil {
		return Movement{}, errors.New("This day is already closed")
	}
	var reasonVal any
	if reasonPtr != nil {
		reasonVal = *reasonPtr
	}
	res, err := tx.Exec(`INSERT INTO cash_drawer_movements
		(business_date, movement_type, amount_cents, reason, created_by, created_at, cash_session_id)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		date, movementType, amountCents, reasonVal, actorID, now, targetSessionID)
	if err != nil {
		if strings.Contains(err.Error(), "cash_drawer_one_opening_float") {
			return Movement{}, errors.New("An opening float is already recorded for this day")
		}
		return Movement{}, err
	}
	id, _ := res.LastInsertId()
	if err := flows.Commit(tx); err != nil {
		return Movement{}, err
	}
	return loadMovement(db, id)
}

func itoa64(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

type queryRowerTx interface {
	QueryRow(string, ...any) *sql.Row
}

// requireOpenSessionForCash mirrors main/services/shift-session-gate.ts:115:
// only the require_open_shift opt-in gates cash movements.
func requireOpenSessionForCash(q queryRowerTx, m map[string]string, actorID string) error {
	if m["require_open_shift"] != "true" {
		return nil
	}
	if id, _ := openSessionIDTx(q, m, actorID); id > 0 {
		return nil
	}
	return errors.New("No open shift: open a shift before taking cash")
}

func openSessionIDTx(q queryRowerTx, m map[string]string, actorID string) (int64, bool) {
	s, err := openSessionRow(q, actorID, m)
	if err != nil {
		return 0, false
	}
	return s.ID, true
}

func ledgerOwnedMovementError(tx *sql.Tx, id int64) (string, error) {
	var one int
	if tableExistsTx(tx, "expense_payments") {
		if err := tx.QueryRow(`SELECT 1 FROM expense_payments WHERE cash_movement_id = ? LIMIT 1`, id).Scan(&one); err == nil {
			return "This movement belongs to an expense payment; reverse the payment from the expense ledger instead", nil
		} else if err != sql.ErrNoRows {
			return "", err
		}
	}
	if tableExistsTx(tx, "partner_rider_cash_movements") {
		if err := tx.QueryRow(`SELECT 1 FROM partner_rider_cash_movements WHERE cash_movement_id = ?`, id).Scan(&one); err == nil {
			return "This movement is rider cash; change the amount on the delivery order instead", nil
		} else if err != sql.ErrNoRows {
			return "", err
		}
	}
	return "", nil
}

func tableExistsTx(tx *sql.Tx, name string) bool {
	var found string
	return tx.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&found) == nil
}

// VoidMovement marks one movement void like POST /api/cash-closures/movements/:id/void
// (main/routes/cash-closures.ts:1337).
func VoidMovement(actorID string, id int64, reason string) (Movement, error) {
	if _, err := perm.Require(actorID, "cash.movements.void"); err != nil {
		return Movement{}, err
	}
	if id <= 0 {
		return Movement{}, errors.New("id must be a positive integer")
	}
	reasonPtr, err := validateMovementReason(reason, true)
	if err != nil {
		return Movement{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Movement{}, err
	}
	defer db.Close()
	if err := EnsureSchemaFull(db); err != nil {
		return Movement{}, err
	}
	now := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return Movement{}, err
	}
	defer flows.Rollback(tx)
	var businessDate string
	var voidedAt sql.NullString
	var sessionID sql.NullInt64
	err = tx.QueryRow(`SELECT business_date, voided_at, cash_session_id FROM cash_drawer_movements WHERE id = ?`, id).
		Scan(&businessDate, &voidedAt, &sessionID)
	if err == sql.ErrNoRows {
		return Movement{}, errors.New("Cash movement not found")
	}
	if err != nil {
		return Movement{}, err
	}
	if voidedAt.Valid && voidedAt.String != "" {
		return Movement{}, errors.New("Cash movement is already voided")
	}
	var closed int
	if tx.QueryRow(`SELECT id FROM cash_closures WHERE business_date = ? AND scope = 'day' LIMIT 1`, businessDate).Scan(&closed) == nil {
		return Movement{}, errors.New("This day is already closed")
	}
	if sessionID.Valid && sessionID.Int64 > 0 {
		var status string
		err := tx.QueryRow(`SELECT status FROM cash_sessions WHERE id = ?`, sessionID.Int64).Scan(&status)
		if err == sql.ErrNoRows || (err == nil && status != "open") {
			return Movement{}, errors.New("Shift is already closed")
		}
		if err != nil && err != sql.ErrNoRows {
			return Movement{}, err
		}
	}
	if owned, err := ledgerOwnedMovementError(tx, id); err != nil {
		return Movement{}, err
	} else if owned != "" {
		return Movement{}, errors.New(owned)
	}
	if _, err := tx.Exec(`UPDATE cash_drawer_movements SET voided_at = ?, voided_by = ?, void_reason = ?
		WHERE id = ? AND voided_at IS NULL`, now, actorID, *reasonPtr, id); err != nil {
		return Movement{}, err
	}
	if err := flows.Commit(tx); err != nil {
		return Movement{}, err
	}
	return loadMovement(db, id)
}

// BusinessToday returns the tenant business date used by the movement sheet.
func BusinessToday(actorID string) (string, error) {
	if _, err := perm.Require(actorID, "cash.movements.manage"); err != nil {
		return "", err
	}
	db, err := store.Open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	m, err := store.ReadSettings(db)
	if err != nil {
		return "", err
	}
	return tenantBusinessDate(m, time.Now()), nil
}

// RecordMovementAs is the actor-checked registration wrapper.
func RecordMovementAs(actorID, businessDate, movementType string, amountCents int64, reason string, cashSessionID int64) (Movement, error) {
	return RecordMovement(actorID, businessDate, movementType, amountCents, reason, cashSessionID)
}

var _ = context.Background
