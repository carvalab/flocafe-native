package expenses

import (
	"database/sql"
	"fmt"
	"strings"
)

// All SQL for the expenses package lives in this file.

var expenseSchema = []string{
	`CREATE TABLE IF NOT EXISTS expense_categories (id TEXT PRIMARY KEY, name TEXT NOT NULL,
		name_key TEXT NOT NULL, is_active INTEGER NOT NULL DEFAULT 1 CHECK (is_active IN (0, 1)),
		created_by TEXT NOT NULL REFERENCES users(id), updated_by TEXT NOT NULL REFERENCES users(id),
		created_at TEXT NOT NULL, updated_at TEXT NOT NULL)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_expense_categories_name_key ON expense_categories(name_key)`,
	`CREATE TABLE IF NOT EXISTS expenses (id TEXT PRIMARY KEY,
		category_id TEXT NOT NULL REFERENCES expense_categories(id), category_name TEXT NOT NULL,
		description TEXT NOT NULL, payee TEXT, notes TEXT,
		amount_minor INTEGER NOT NULL CHECK (amount_minor > 0),
		currency_code TEXT NOT NULL CHECK (length(currency_code) = 3),
		incurred_on TEXT NOT NULL CHECK (incurred_on GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
		created_by TEXT NOT NULL REFERENCES users(id), created_at TEXT NOT NULL,
		replaces_expense_id TEXT REFERENCES expenses(id), voided_at TEXT,
		voided_by TEXT REFERENCES users(id), void_reason TEXT)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_expenses_replaces_unique ON expenses(replaces_expense_id) WHERE replaces_expense_id IS NOT NULL`,
	`CREATE INDEX IF NOT EXISTS idx_expenses_incurred ON expenses(incurred_on, id)`,
	`CREATE INDEX IF NOT EXISTS idx_expenses_category ON expenses(category_id, incurred_on, id)`,
	`CREATE TABLE IF NOT EXISTS expense_payments (id TEXT PRIMARY KEY,
		expense_id TEXT NOT NULL REFERENCES expenses(id),
		amount_minor INTEGER NOT NULL CHECK (amount_minor > 0),
		method TEXT NOT NULL CHECK (method IN ('cash', 'card', 'bank_transfer', 'other')),
		business_date TEXT NOT NULL CHECK (business_date GLOB '[0-9][0-9][0-9][0-9]-[0-9][0-9]-[0-9][0-9]'),
		reversal_of TEXT REFERENCES expense_payments(id), reason TEXT, cash_movement_id INTEGER,
		created_by TEXT NOT NULL REFERENCES users(id), created_at TEXT NOT NULL, reference TEXT,
		CHECK ((reversal_of IS NULL AND reason IS NULL) OR (reversal_of IS NOT NULL AND reason IS NOT NULL)))`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_expense_payments_reversal_unique ON expense_payments(reversal_of) WHERE reversal_of IS NOT NULL`,
	`CREATE UNIQUE INDEX IF NOT EXISTS idx_expense_payments_cash_movement ON expense_payments(cash_movement_id) WHERE cash_movement_id IS NOT NULL`,
	`CREATE INDEX IF NOT EXISTS idx_expense_payments_expense ON expense_payments(expense_id, created_at, id)`,
	`CREATE TABLE IF NOT EXISTS expense_mutations (actor_user_id TEXT NOT NULL REFERENCES users(id),
		idempotency_key TEXT NOT NULL, operation TEXT NOT NULL, resource_id TEXT NOT NULL,
		request_hash TEXT NOT NULL, response_json TEXT NOT NULL, created_at TEXT NOT NULL,
		PRIMARY KEY (actor_user_id, idempotency_key))`,
}

// EnsureSchema adds FloCafe's expense tables to an older DB (v80 has none).
func EnsureSchema(db *sql.DB) error {
	var one int
	err := db.QueryRow(`SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = 'expense_categories'`).Scan(&one)
	if err == nil {
		cols := map[string]bool{}
		rows, qerr := db.Query(`PRAGMA table_info(expense_payments)`)
		if qerr == nil {
			for rows.Next() {
				var cid, notnull, pk int
				var name, typ string
				var dflt sql.NullString
				if rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk) == nil {
					cols[name] = true
				}
			}
			rows.Close()
		}
		if !cols["reference"] {
			_, err = db.Exec(`ALTER TABLE expense_payments ADD COLUMN reference TEXT`)
		}
		return err
	}
	if err != sql.ErrNoRows {
		return err
	}
	for _, stmt := range expenseSchema {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("expenses schema: %w", err)
		}
	}
	return nil
}

func defaultActorID(db *sql.DB) (string, error) {
	var id string
	err := db.QueryRow(`SELECT id FROM users ORDER BY CASE WHEN role = 'owner' THEN 0 ELSE 1 END, created_at, id LIMIT 1`).Scan(&id)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("No staff user exists for expense writes")
	}
	return id, err
}

// --- Categories ---

const categoryCols = `id, name, name_key, is_active, created_by, updated_by, created_at, updated_at`

func getCategoryRow(q interface {
	QueryRow(string, ...any) *sql.Row
}, id string) (Category, error) {
	c, err := scanCategory(q.QueryRow(`SELECT `+categoryCols+` FROM expense_categories WHERE id = ?`, id))
	if err == sql.ErrNoRows {
		return Category{}, fmt.Errorf("Expense category not found")
	}
	return c, err
}

func listCategoryRows(db *sql.DB, includeInactive bool) ([]Category, bool, error) {
	where := ""
	if !includeInactive {
		where = "WHERE is_active = 1"
	}
	rows, err := db.Query(`SELECT ` + categoryCols + ` FROM expense_categories ` + where +
		` ORDER BY is_active DESC, name COLLATE NOCASE, id LIMIT 501`)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	out := []Category{}
	for rows.Next() {
		c, err := scanCategory(rows)
		if err != nil {
			return nil, false, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	if len(out) > 500 {
		return out[:500], true, nil
	}
	return out, false, nil
}

func categoryNameTaken(db *sql.DB, nameKey, excludeID string) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM expense_categories WHERE name_key = ? AND id != ? LIMIT 1`, nameKey, excludeID).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func insertCategory(q interface {
	Exec(string, ...any) (sql.Result, error)
}, id, name, nameKey, actor, now string, active bool) error {
	_, err := q.Exec(`INSERT INTO expense_categories (id, name, name_key, is_active, created_by, updated_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`, id, name, nameKey, boolInt(active), actor, actor, now, now)
	return err
}

func updateCategoryRow(db *sql.DB, id, name, nameKey, actor, now string, active bool, rename bool) error {
	if rename {
		_, err := db.Exec(`UPDATE expense_categories SET name = ?, name_key = ?, is_active = ?, updated_by = ?, updated_at = ? WHERE id = ?`,
			name, nameKey, boolInt(active), actor, now, id)
		return err
	}
	_, err := db.Exec(`UPDATE expense_categories SET is_active = ?, updated_by = ?, updated_at = ? WHERE id = ?`,
		boolInt(active), actor, now, id)
	return err
}

// --- Expenses ---

const expenseProjection = `
	e.*,
	CASE
		WHEN e.voided_at IS NULL THEN 'active'
		WHEN EXISTS (SELECT 1 FROM expenses r WHERE r.replaces_expense_id = e.id) THEN 'replaced'
		ELSE 'voided'
	END AS status,
	COALESCE((
		SELECT SUM(CASE WHEN p.reversal_of IS NULL THEN p.amount_minor ELSE -p.amount_minor END)
		FROM expense_payments p WHERE p.expense_id = e.id
	), 0) AS net_paid_minor`

func getExpenseRow(db *sql.DB, id string) (Expense, error) {
	e, err := scanExpense(db.QueryRow(`SELECT `+expenseProjection+` FROM expenses e WHERE e.id = ?`, id))
	if err == sql.ErrNoRows {
		return Expense{}, fmt.Errorf("Expense not found")
	}
	return e, err
}

func netPaidMinor(q interface {
	QueryRow(string, ...any) *sql.Row
}, id string) (int64, error) {
	var total int64
	err := q.QueryRow(`SELECT COALESCE(SUM(CASE WHEN reversal_of IS NULL THEN amount_minor ELSE -amount_minor END), 0)
		FROM expense_payments WHERE expense_id = ?`, id).Scan(&total)
	return total, err
}

func buildFilter(f ExpenseFilter) (filterSQL, error) {
	conds := []string{}
	args := []any{}
	from := strings.TrimSpace(f.From)
	to := strings.TrimSpace(f.To)
	if from != "" {
		if !ValidDate(from) {
			return filterSQL{}, fmt.Errorf("from must be a valid YYYY-MM-DD date")
		}
		conds = append(conds, "e.incurred_on >= ?")
		args = append(args, from)
	}
	if to != "" {
		if !ValidDate(to) {
			return filterSQL{}, fmt.Errorf("to must be a valid YYYY-MM-DD date")
		}
		conds = append(conds, "e.incurred_on <= ?")
		args = append(args, to)
	}
	if from != "" && to != "" && from > to {
		return filterSQL{}, fmt.Errorf("from must not be after to")
	}
	catID := strings.TrimSpace(f.CategoryID)
	if catID != "" {
		conds = append(conds, "e.category_id = ?")
		args = append(args, catID)
	}
	status := strings.TrimSpace(f.Status)
	if status == "" {
		status = "active"
	}
	switch status {
	case "active":
		conds = append(conds, "e.voided_at IS NULL")
	case "voided":
		conds = append(conds, "e.voided_at IS NOT NULL AND NOT EXISTS (SELECT 1 FROM expenses r WHERE r.replaces_expense_id = e.id)")
	case "replaced":
		conds = append(conds, "e.voided_at IS NOT NULL AND EXISTS (SELECT 1 FROM expenses r WHERE r.replaces_expense_id = e.id)")
	case "all":
	default:
		return filterSQL{}, fmt.Errorf("status must be one of: active, voided, replaced, all")
	}
	where := ""
	if len(conds) > 0 {
		where = "WHERE " + strings.Join(conds, " AND ")
	}
	return filterSQL{where: where, args: args, from: from, to: to, catID: catID, status: status}, nil
}

func listExpenseRows(db *sql.DB, f ExpenseFilter) ([]Expense, int, error) {
	flt, err := buildFilter(f)
	if err != nil {
		return nil, 0, err
	}
	limit := f.Limit
	if limit == 0 {
		limit = 50
	}
	if limit < 0 {
		return nil, 0, fmt.Errorf("limit must be a positive integer")
	}
	if limit > 100 {
		limit = 100
	}
	where := flt.where
	args := append([]any{}, flt.args...)
	if f.Cursor != "" {
		parts, err := decodeCursor(f.Cursor)
		if err != nil || !ValidDate(parts[0]) {
			return nil, 0, fmt.Errorf("cursor is invalid")
		}
		if where == "" {
			where = "WHERE (e.incurred_on, e.id) < (?, ?)"
		} else {
			where += " AND (e.incurred_on, e.id) < (?, ?)"
		}
		args = append(args, parts[0], parts[1])
	}
	rows, err := db.Query(`SELECT `+expenseProjection+` FROM expenses e `+where+
		` ORDER BY e.incurred_on DESC, e.id DESC LIMIT ?`, append(args, limit+1)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []Expense{}
	for rows.Next() {
		e, err := scanExpense(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, e)
	}
	return out, limit, rows.Err()
}

func insertExpenseRow(q interface {
	Exec(string, ...any) (sql.Result, error)
}, id, categoryID, categoryName, description, payee, notes, currency, incurredOn, actor, now string, amountMinor int64, replaces *string) error {
	var replacesArg any
	if replaces != nil {
		replacesArg = *replaces
	}
	_, err := q.Exec(`INSERT INTO expenses (id, category_id, category_name, description, payee, notes,
		amount_minor, currency_code, incurred_on, created_by, created_at, replaces_expense_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, categoryID, categoryName, description, nullStr(payee), nullStr(notes),
		amountMinor, currency, incurredOn, actor, now, replacesArg)
	return err
}

func voidExpenseRow(q interface {
	Exec(string, ...any) (sql.Result, error)
}, id, actor, reason, now string) error {
	_, err := q.Exec(`UPDATE expenses SET voided_at = ?, voided_by = ?, void_reason = ? WHERE id = ?`, now, actor, reason, id)
	return err
}

const paymentCols = `id, expense_id, amount_minor, method, business_date, reversal_of, reason, reference,
	cash_movement_id, created_by, created_at`

func getPaymentRow(db *sql.DB, expenseID, paymentID string) (ExpensePayment, error) {
	p, err := scanPayment(db.QueryRow(`SELECT `+paymentCols+` FROM expense_payments WHERE id = ? AND expense_id = ?`,
		paymentID, expenseID))
	if err == sql.ErrNoRows {
		return ExpensePayment{}, fmt.Errorf("Expense payment not found")
	}
	return p, err
}

func listPaymentRows(db *sql.DB, expenseID string) ([]ExpensePayment, error) {
	rows, err := db.Query(`SELECT `+paymentCols+` FROM expense_payments WHERE expense_id = ?
		ORDER BY created_at DESC, id DESC LIMIT 100`, expenseID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ExpensePayment{}
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func insertPaymentRow(tx *sql.Tx, id, expenseID string, amountMinor int64, method, businessDate string,
	reference any, cashMovementID any, actor, now string) error {
	_, err := tx.Exec(`INSERT INTO expense_payments (id, expense_id, amount_minor, method, business_date,
		reversal_of, reason, reference, cash_movement_id, created_by, created_at)
		VALUES (?, ?, ?, ?, ?, NULL, NULL, ?, ?, ?, ?)`,
		id, expenseID, amountMinor, method, businessDate, reference, cashMovementID, actor, now)
	return err
}

func insertCashMovement(tx *sql.Tx, businessDate string, amountMinor int64, reason, actor, now string,
	sessionID int64) (int64, error) {
	res, err := tx.Exec(`INSERT INTO cash_drawer_movements (business_date, movement_type, amount_cents,
		reason, created_by, created_at, cash_session_id) VALUES (?, 'pay_out', ?, ?, ?, ?, ?)`,
		businessDate, amountMinor, reason, actor, now, sessionID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func closedDayExists(db *sql.DB, businessDate string) (bool, error) {
	var one int
	err := db.QueryRow(`SELECT 1 FROM cash_closures WHERE business_date = ? AND scope = 'day' LIMIT 1`, businessDate).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}

func aggregateRows(db *sql.DB, flt filterSQL, grouped bool) ([]SummaryAggregate, error) {
	catSelect := ""
	groupBy := "e.currency_code"
	orderBy := "e.currency_code"
	if grouped {
		catSelect = "e.category_id AS category_id, MAX(COALESCE(c.name, e.category_name)) AS category_name,"
		groupBy = "e.currency_code, e.category_id"
		orderBy = "e.currency_code, MAX(COALESCE(c.name, e.category_name)) COLLATE NOCASE"
	}
	rows, err := db.Query(`SELECT e.currency_code AS currency_code, `+catSelect+`
		COUNT(*) AS expense_count,
		COALESCE(SUM(e.amount_minor), 0) AS incurred_minor,
		COALESCE(SUM(COALESCE((
			SELECT SUM(CASE WHEN p.reversal_of IS NULL THEN p.amount_minor ELSE -p.amount_minor END)
			FROM expense_payments p WHERE p.expense_id = e.id
		), 0)), 0) AS net_paid_minor
		FROM expenses e
		LEFT JOIN expense_categories c ON c.id = e.category_id
		`+flt.where+`
		GROUP BY `+groupBy+`
		ORDER BY `+orderBy, flt.args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SummaryAggregate{}
	for rows.Next() {
		var a SummaryAggregate
		var catID, catName sql.NullString
		if grouped {
			if err := rows.Scan(&a.CurrencyCode, &catID, &catName, &a.Count, &a.Incurred, &a.NetPaid); err != nil {
				return nil, err
			}
			a.CategoryID = catID.String
			a.CategoryName = catName.String
		} else {
			if err := rows.Scan(&a.CurrencyCode, &a.Count, &a.Incurred, &a.NetPaid); err != nil {
				return nil, err
			}
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
