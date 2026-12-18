package refunds

import (
	"database/sql"
	"errors"
	"math"
	"regexp"
	"strings"
	"sync"
	"time"

	"app/auth"
	"app/money"
	"app/perm"
	"app/store"
	"app/tax"
)

func ensureRefundSchema(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS refunds (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		bill_id INTEGER NOT NULL,
		order_item_id INTEGER,
		amount_cents INTEGER NOT NULL,
		method TEXT NOT NULL,
		reason TEXT,
		shift_id TEXT,
		approved_by TEXT NOT NULL,
		created_by TEXT NOT NULL,
		created_at TEXT NOT NULL
	)`); err != nil {
		return err
	}
	var name string
	if db.QueryRow(`SELECT name FROM sqlite_master WHERE type = 'table' AND name = 'order_audit_log'`).Scan(&name) != nil {
		if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS order_audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			order_id INTEGER NOT NULL,
			order_item_id INTEGER,
			actor_user_id TEXT NOT NULL,
			action TEXT NOT NULL,
			details_json TEXT,
			created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		)`); err != nil {
			return err
		}
	}
	return nil
}

func readSetting(db *sql.DB, key, fallback string) string {
	m, err := store.ReadSettings(db)
	if err != nil {
		return fallback
	}
	if v, ok := m[key]; ok && strings.TrimSpace(v) != "" {
		return v
	}
	return fallback
}

func openSessionID(db *sql.DB, actorID string) int64 {
	perStaff := readSetting(db, "one_shift_per_staff", "false") == "true"
	query := `SELECT id FROM cash_sessions WHERE status = 'open'`
	args := []any{}
	if perStaff {
		query += ` AND opened_by = ?`
		args = append(args, actorID)
	}
	query += ` ORDER BY opened_at ASC, id ASC LIMIT 1`
	var id int64
	if db.QueryRow(query, args...).Scan(&id) != nil {
		return 0
	}
	return id
}

func isCashMethod(db *sql.DB, method string) bool {
	if strings.EqualFold(method, "cash") {
		return true
	}
	if strings.EqualFold(method, "card") || strings.EqualFold(method, "wallet") {
		return false
	}
	var name string
	if db.QueryRow(`SELECT name FROM payment_methods WHERE lower(name) = lower(?) AND is_active = 1`, method).Scan(&name) == nil {
		return strings.EqualFold(name, "cash")
	}
	return false
}

// refundWindowMs maps FloCafe's fixed refund manager windows
// (main/services/refund.ts:42-49).
var refundWindowMs = map[string]time.Duration{
	"30m": 30 * time.Minute, "1h": time.Hour, "2h": 2 * time.Hour, "4h": 4 * time.Hour,
}

// parseDBTimestamp parses a store timestamp the way parseDbTimestamp does
// (main/db.ts:12451-12457): a space form is UTC.
func parseDBTimestamp(ts string) (time.Time, error) {
	if ts == "" {
		return time.Time{}, errors.New("Order creation time is invalid")
	}
	if len(ts) > 10 && ts[10] == ' ' {
		for _, layout := range []string{"2006-01-02 15:04:05.999999999", "2006-01-02 15:04:05"} {
			if t, err := time.ParseInLocation(layout, ts, time.UTC); err == nil {
				return t, nil
			}
		}
	}
	for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, ts); err == nil {
			return t, nil
		}
	}
	return time.Time{}, errors.New("Order creation time is invalid")
}

var businessDayStartRE = regexp.MustCompile(`^(0[0-9]|1[01]):[0-5][0-9]$`)

// businessDayEnd returns the instant the anchor's business day ends
// (shared/business-date.ts:177-199: localDateInTimezone then dayBoundsInTimezone).
func businessDayEnd(anchor time.Time, loc *time.Location, startTime string) time.Time {
	if !businessDayStartRE.MatchString(startTime) {
		startTime = "00:00"
	}
	hh := int(startTime[0]-'0')*10 + int(startTime[1]-'0')
	mm := int(startTime[3]-'0')*10 + int(startTime[4]-'0')
	local := anchor.In(loc)
	y, m, d := local.Date()
	if hh != 0 || mm != 0 {
		start := time.Date(y, m, d, hh, mm, 0, 0, loc)
		if anchor.Before(start) {
			d--
		}
	}
	return time.Date(y, m, d+1, hh, mm, 0, 0, loc)
}

// checkLateRefund ports FloCafe's checkIsLateRefund
// (main/services/refund.ts:418-460): a refund is late when manager approval is
// off, the refund manager window has passed, or the order's business day ended.
func checkLateRefund(db *sql.DB, billID int64, now time.Time) (bool, error) {
	var orderID int64
	err := db.QueryRow(`SELECT order_id FROM bills WHERE id = ?`, billID).Scan(&orderID)
	if err == sql.ErrNoRows {
		return false, errors.New("Bill not found")
	}
	if err != nil {
		return false, err
	}
	releaseExpr, releasedExpr := "''", "''"
	if cols, cerr := store.ColumnSet(db, "orders"); cerr == nil {
		if cols["release_status"] {
			releaseExpr = "COALESCE(release_status, '')"
		}
		if cols["released_at"] {
			releasedExpr = "COALESCE(released_at, '')"
		}
	}
	var createdAt, releaseStatus, releasedAt string
	err = db.QueryRow(`SELECT COALESCE(created_at, ''), `+releaseExpr+`, `+releasedExpr+` FROM orders WHERE id = ?`, orderID).
		Scan(&createdAt, &releaseStatus, &releasedAt)
	if err == sql.ErrNoRows {
		return false, errors.New("Order not found")
	}
	if err != nil {
		return false, err
	}
	if readSetting(db, "refund_manager_enabled", "true") == "false" {
		return true, nil
	}
	if releaseStatus != "" && releaseStatus != "released" {
		return false, nil
	}
	anchorText := releasedAt
	if anchorText == "" {
		anchorText = createdAt
	}
	anchor, err := parseDBTimestamp(anchorText)
	if err != nil {
		return false, err
	}
	window := readSetting(db, "refund_manager_window", "1h")
	if _, ok := refundWindowMs[window]; !ok && window != "same_business_day" {
		window = "1h"
	}
	if window != "same_business_day" && now.Sub(anchor) > refundWindowMs[window] {
		return true, nil
	}
	tz := readSetting(db, "timezone", "UTC")
	loc, terr := time.LoadLocation(tz)
	if terr != nil || tz == "" {
		loc = time.UTC
	}
	startTime := readSetting(db, "business_day_start_time", "00:00")
	if !now.Before(businessDayEnd(anchor, loc, startTime)) {
		return true, nil
	}
	return false, nil
}

const (
	pinMaxAttempts = 5
	pinWindow      = 15 * time.Minute
)

type pinAttemptEntry struct {
	count   int
	resetAt time.Time
}

var pinAttempts = struct {
	sync.Mutex
	entries map[string]pinAttemptEntry
}{entries: map[string]pinAttemptEntry{}}

// isPinRateLimited and recordPinFailure port FloCafe's shared manager PIN
// limiter (main/middleware/security.ts:280-313): five failures per key in a
// fifteen-minute window.
func isPinRateLimited(key string) bool {
	pinAttempts.Lock()
	defer pinAttempts.Unlock()
	entry, ok := pinAttempts.entries[key]
	if !ok {
		return false
	}
	if time.Now().After(entry.resetAt) {
		delete(pinAttempts.entries, key)
		return false
	}
	return entry.count >= pinMaxAttempts
}

func recordPinFailure(key string) bool {
	pinAttempts.Lock()
	defer pinAttempts.Unlock()
	now := time.Now()
	entry, ok := pinAttempts.entries[key]
	if !ok || now.After(entry.resetAt) {
		pinAttempts.entries[key] = pinAttemptEntry{count: 1, resetAt: now.Add(pinWindow)}
		return true
	}
	if entry.count >= pinMaxAttempts {
		return false
	}
	entry.count++
	pinAttempts.entries[key] = entry
	return true
}

func clearPinRateLimit(key string) {
	pinAttempts.Lock()
	defer pinAttempts.Unlock()
	delete(pinAttempts.entries, key)
}

// ResetPinRateLimitForTests clears the limiter between Go tests.
func ResetPinRateLimitForTests() {
	pinAttempts.Lock()
	defer pinAttempts.Unlock()
	pinAttempts.entries = map[string]pinAttemptEntry{}
}

// verifyApprover ports resolveRefundApprover (main/routes/refunds.ts:321-333):
// only the selected active owner/manager with a PIN may approve.
func verifyApprover(db *sql.DB, approverID, pin string, ownerOnly bool) (string, error) {
	roles := []string{"owner", "manager"}
	if ownerOnly {
		roles = []string{"owner"}
	}
	placeholders := strings.Join([]string{"?", "?"}[:len(roles)], ",")
	var hash string
	var role string
	var active int
	err := db.QueryRow(`SELECT pin_hash, role, is_active FROM users WHERE id = ? AND pin_hash IS NOT NULL
		AND role IN (`+placeholders+`) AND is_active = 1`, append([]any{approverID}, stringArgs(roles)...)...).Scan(&hash, &role, &active)
	if err != nil || active != 1 || !auth.VerifyPin(hash, pin) {
		return "", pinError(ownerOnly)
	}
	return approverID, nil
}

func pinError(ownerOnly bool) error {
	if ownerOnly {
		return errors.New("Invalid owner PIN")
	}
	return errors.New("Invalid manager PIN")
}

func stringArgs(vals []string) []any {
	out := make([]any, len(vals))
	for i, v := range vals {
		out[i] = v
	}
	return out
}

func itemStatusEligible(status string) bool {
	switch status {
	case "preparing", "ready", "served", "completed":
		return true
	}
	return false
}

// Create records a full or partial refund on a paid bill, with an approver PIN.

func itemRefundAllocation(db *sql.DB, billID, orderID int64, split bool, itemID int64, billTotal, factor float64) (int64, error) {
	type row struct {
		id     int64
		weight float64
	}
	var rows []row
	var q string
	var args []any
	if split {
		q = `SELECT oi.id, COALESCE(oi.total,0) * CAST(SUM(bi.quantity) AS REAL) / CASE WHEN oi.quantity > 0 THEN oi.quantity ELSE 1 END
			FROM bill_items bi JOIN order_items oi ON oi.id = bi.order_item_id
			WHERE bi.bill_id = ? AND oi.status NOT IN ('cancelled','voided','void_adjustment','refunded')
			GROUP BY oi.id ORDER BY oi.id`
		args = []any{billID}
	} else {
		q = `SELECT id, COALESCE(total,0) FROM order_items WHERE order_id = ?
			AND status NOT IN ('cancelled','voided','void_adjustment','refunded') ORDER BY id`
		args = []any{orderID}
	}
	rs, err := db.Query(q, args...)
	if err != nil {
		return 0, err
	}
	defer rs.Close()
	for rs.Next() {
		var r row
		if err := rs.Scan(&r.id, &r.weight); err != nil {
			return 0, err
		}
		rows = append(rows, r)
	}
	if len(rows) == 0 {
		return 0, errors.New("Item does not belong to this bill's order")
	}
	weights := make([]float64, len(rows))
	var totalWeight float64
	for i, r := range rows {
		if r.weight < 0 {
			r.weight = 0
		}
		weights[i] = r.weight
		totalWeight += r.weight
	}
	pool := int64(math.Round(billTotal * factor))
	if pool < 0 {
		pool = 0
	}
	if totalWeight <= 0 || pool <= 0 {
		return 0, nil
	}
	alloc := money.AllocateMinorUnits(pool, weights)
	for i, r := range rows {
		if r.id == itemID {
			return alloc[i], nil
		}
	}
	return 0, errors.New("Item does not belong to this bill's order")
}

func tableExists(db *sql.DB, table string) bool {
	var name string
	return db.QueryRow(`SELECT name FROM sqlite_master WHERE type='table' AND name = ?`, table).Scan(&name) == nil
}

func nullString(s string) any {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return s
}

func writeAudit(tx *sql.Tx, orderID, itemID int64, actorID, action string, details map[string]any) error {
	var raw any
	if len(details) > 0 {
		b, _ := jsonMarshal(details)
		raw = string(b)
	}
	var item any
	if itemID > 0 {
		item = itemID
	}
	_, err := tx.Exec(`INSERT INTO order_audit_log (order_id, order_item_id, actor_user_id, action, details_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`, orderID, item, actorID, action, raw, store.NowDB())
	return err
}

// ListByBill returns a bill's refunds for the Orders detail screen.
func ListByBill(actorID string, billID int64) ([]Refund, error) {
	if _, err := perm.Require(actorID, "refunds.view"); err != nil {
		return nil, err
	}
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	m, _ := store.ReadSettings(db)
	factor := math.Pow(10, float64(tax.CurrencyDecimals(store.FirstNonEmpty(m["currency"], "USD"))))
	rows, err := db.Query(`SELECT id, bill_id, order_item_id, amount_cents, method, COALESCE(reason,''),
		approved_by, created_by, created_at, cash_session_id FROM refunds WHERE bill_id = ? ORDER BY created_at DESC, id DESC`, billID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Refund{}
	for rows.Next() {
		var r Refund
		var item, session sql.NullInt64
		if err := rows.Scan(&r.ID, &r.BillID, &item, &r.AmountCents, &r.Method, &r.Reason, &r.ApprovedBy, &r.CreatedBy, &r.CreatedAt, &session); err != nil {
			return nil, err
		}
		if item.Valid {
			r.OrderItemID = item.Int64
		}
		if session.Valid {
			r.CashSessionID = session.Int64
		}
		r.Amount = float64(r.AmountCents) / factor
		out = append(out, r)
	}
	return out, rows.Err()
}
