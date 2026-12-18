package cashsessions

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"time"

	"app/tax"
)

func currencyFactor(m map[string]string) float64 {
	return math.Pow(10, float64(tax.CurrencyDecimals(settingValue(m, "currency", "USD"))))
}

func perStaff(m map[string]string) bool {
	return settingValue(m, "one_shift_per_staff", "false") == "true"
}

func tenantBusinessDate(m map[string]string, at time.Time) string {
	loc, err := time.LoadLocation(tenantTimezone(m))
	if err != nil {
		loc = time.UTC
	}
	start := settingValue(m, "business_day_start_time", "00:00")
	var hh, mm int
	if _, err := fmt.Sscanf(start, "%d:%d", &hh, &mm); err != nil {
		hh, mm = 0, 0
	}
	local := at.In(loc).Add(-time.Duration(hh)*time.Hour - time.Duration(mm)*time.Minute)
	return local.Format("2006-01-02")
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanSession(row rowScanner) (Session, error) {
	var s Session
	var closedAt, closedBy sql.NullString
	var closureID sql.NullInt64
	err := row.Scan(&s.ID, &s.OpenedBy, &s.OpenedByName, &s.OpenedAt, &s.OpeningFloatCents,
		&s.Status, &closedAt, &closedBy, &closureID)
	if err != nil {
		return s, err
	}
	s.ClosedAt = closedAt.String
	s.ClosedBy = closedBy.String
	s.ClosureID = closureID.Int64
	return s, nil
}

const legacyPaymentLineTimeSQL = `(
	CASE
		WHEN json_valid(b.payment_details)
			AND json_type(b.payment_details) = 'array'
			AND CAST(je.key AS INTEGER) < json_array_length(b.payment_details) - 1
		THEN COALESCE(
			datetime(NULLIF(json_extract(je.value, '$.timestamp'), '')),
			datetime(NULLIF(b.created_at, ''))
		)
		ELSE COALESCE(
			datetime(NULLIF(json_extract(je.value, '$.timestamp'), '')),
			datetime(NULLIF(b.paid_at, '')),
			datetime(NULLIF(b.created_at, ''))
		)
	END
)`

// ExpectedCash is FloCafe's sessionExpectedCash: opening float, cash sales
// minus cash refunds for this session, plus pay-ins, minus pay-outs and safe drops.
func ExpectedCash(db queryRower, session Session, end string, m map[string]string) (int64, error) {
	start := session.OpenedAt
	if start == "" {
		start = end
	}
	factor := currencyFactor(m)
	var payIn, payOut, safeDrop int64
	err := db.QueryRow(`SELECT
		COALESCE(SUM(CASE WHEN movement_type = 'pay_in' THEN amount_cents ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN movement_type = 'pay_out' THEN amount_cents ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN movement_type = 'safe_drop' THEN amount_cents ELSE 0 END), 0)
		FROM cash_drawer_movements
		WHERE voided_at IS NULL AND (cash_session_id = ? OR (cash_session_id IS NULL AND created_at >= ? AND created_at < ?))`,
		session.ID, start, end).Scan(&payIn, &payOut, &safeDrop)
	if err != nil {
		return 0, err
	}
	var salesCents, refundsCents float64
	err = db.QueryRow(`
		WITH payment_lines AS (
			SELECT
				CAST(json_extract(je.value, '$.amount') AS REAL) AS amount,
				COALESCE(NULLIF(json_extract(je.value, '$.method'), ''), '') AS method,
				CAST(json_extract(je.value, '$.payment_method_id') AS INTEGER) AS payment_method_id,
				CAST(json_extract(je.value, '$.cash_session_id') AS INTEGER) AS line_session,
				`+legacyPaymentLineTimeSQL+` AS line_time
			FROM bills b
			JOIN json_each(
				CASE
					WHEN json_valid(b.payment_details) AND json_type(b.payment_details) = 'array' THEN b.payment_details
					WHEN json_valid(b.payment_details) THEN json_array(b.payment_details)
					ELSE '[]'
				END
			) je
			WHERE json_type(je.value) = 'object'
		),
		cash_sales AS (
			SELECT COALESCE(SUM(pl.amount * ?), 0) AS sales_cents
			FROM payment_lines pl
			LEFT JOIN payment_methods pm ON pm.id = pl.payment_method_id AND lower(pm.name) = 'cash'
			WHERE (
				pl.line_session = ?
				OR (pl.line_session IS NULL AND pl.line_time >= datetime(?) AND pl.line_time < datetime(?))
			)
			AND (lower(pl.method) = 'cash' OR pm.id IS NOT NULL)
		),
		cash_refunds AS (
			SELECT COALESCE(SUM(amount_cents), 0) AS refunds_cents
			FROM refunds
			WHERE lower(method) = 'cash'
			AND (
				cash_session_id = ?
				OR (cash_session_id IS NULL AND created_at >= ? AND created_at < ?)
			)
		)
		SELECT (SELECT sales_cents FROM cash_sales), (SELECT refunds_cents FROM cash_refunds)`,
		factor, session.ID, start, end, session.ID, start, end).Scan(&salesCents, &refundsCents)
	if err != nil {
		return 0, err
	}
	return session.OpeningFloatCents + int64(math.Round(salesCents)) + payIn - payOut - safeDrop - int64(math.Round(refundsCents)), nil
}

// Current returns the open shift and its expected cash, or a zero session when none is open.

func nextZNumber(tx *sql.Tx) (int64, error) {
	var current int64
	err := tx.QueryRow(`SELECT current_value FROM sequences WHERE name = 'z_report' AND date = 'ALL'`).Scan(&current)
	if err == sql.ErrNoRows {
		current = 1
		if _, err := tx.Exec(`INSERT INTO sequences (name, date, current_value) VALUES ('z_report', 'ALL', 1)`); err != nil {
			return 0, err
		}
		return current, nil
	}
	if err != nil {
		return 0, err
	}
	current++
	if _, err := tx.Exec(`UPDATE sequences SET current_value = ? WHERE name = 'z_report' AND date = 'ALL'`, current); err != nil {
		return 0, err
	}
	return current, nil
}

type financialAgg struct {
	billCount   int
	refundCount int
	gross       int64
	refunded    int64
	methodsJSON string
}

func sessionFinancials(tx *sql.Tx, session Session, end string, factor float64) (financialAgg, error) {
	var agg financialAgg
	row := tx.QueryRow(`
		WITH payment_lines AS (
			SELECT b.id AS bill_id,
				CAST(ROUND(CAST(json_extract(je.value, '$.amount') AS REAL) * ?) AS INTEGER) AS amount_cents,
				COALESCE(NULLIF(json_extract(je.value, '$.method'), ''), 'unknown') AS method,
				CAST(json_extract(je.value, '$.cash_session_id') AS INTEGER) AS line_session,
				`+legacyPaymentLineTimeSQL+` AS line_time
			FROM bills b
			JOIN json_each(CASE
				WHEN json_valid(b.payment_details) AND json_type(b.payment_details) = 'array' THEN b.payment_details
				WHEN json_valid(b.payment_details) THEN json_array(b.payment_details)
				ELSE '[]' END) je
			WHERE json_type(je.value) = 'object'
		),
		owned_payments AS (
			SELECT bill_id, amount_cents, method FROM payment_lines
			WHERE line_session = ? OR (line_session IS NULL AND line_time >= datetime(?) AND line_time < datetime(?))
		),
		owned_refunds AS (
			SELECT amount_cents, method FROM refunds
			WHERE cash_session_id = ? OR (cash_session_id IS NULL AND created_at >= ? AND created_at < ?)
		),
		method_totals AS (
			SELECT method, COUNT(*) AS count, SUM(amount_cents) AS total_cents
			FROM (
				SELECT method, amount_cents FROM owned_payments
				UNION ALL
				SELECT method, -amount_cents FROM owned_refunds
			) GROUP BY method
		)
		SELECT
			(SELECT COUNT(DISTINCT bill_id) FROM owned_payments),
			(SELECT COUNT(*) FROM owned_refunds),
			(SELECT COALESCE(SUM(amount_cents), 0) FROM owned_payments),
			(SELECT COALESCE(SUM(amount_cents), 0) FROM owned_refunds),
			(SELECT COALESCE(json_group_array(json_object('method', method, 'count', count, 'total_cents', total_cents)), '[]')
				FROM method_totals)`,
		factor, session.ID, session.OpenedAt, end, session.ID, session.OpenedAt, end).
		Scan(&agg.billCount, &agg.refundCount, &agg.gross, &agg.refunded, &agg.methodsJSON)
	if agg.methodsJSON == "" {
		agg.methodsJSON = "[]"
	}
	return agg, row
}

func movementTotals(tx *sql.Tx, session Session, end string) (int64, int64, int64, error) {
	var payIn, payOut, safeDrop int64
	err := tx.QueryRow(`SELECT
		COALESCE(SUM(CASE WHEN movement_type = 'pay_in' THEN amount_cents ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN movement_type = 'pay_out' THEN amount_cents ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN movement_type = 'safe_drop' THEN amount_cents ELSE 0 END), 0)
		FROM cash_drawer_movements
		WHERE voided_at IS NULL AND (cash_session_id = ? OR (cash_session_id IS NULL AND created_at >= ? AND created_at < ?))`,
		session.ID, session.OpenedAt, end).Scan(&payIn, &payOut, &safeDrop)
	return payIn, payOut, safeDrop, err
}

var (
	_ = json.Marshal
	_ = EnsureSchema
)
