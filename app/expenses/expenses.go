// Package expenses manages FloCafe expense categories and immutable expense
// records (create, replace on edit, void on delete) plus the summary totals the
// expenses screen shows for a date range.
package expenses

import (
	"database/sql"
	"fmt"
	"math"
	"strings"

	"github.com/shopspring/decimal"

	"app/cashsessions"
	"app/flows"
	"app/machine"
	"app/store"
)

// ListExpenses returns one page of expenses ordered by incurred date, newest first.
func ListExpenses(f ExpenseFilter) (ExpensePage, error) {
	db, err := store.Open()
	if err != nil {
		return ExpensePage{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return ExpensePage{}, err
	}
	rows, limit, err := listExpenseRows(db, f)
	if err != nil {
		return ExpensePage{}, err
	}
	page := ExpensePage{Expenses: rows, Limit: limit}
	if len(rows) > limit {
		page.Expenses = rows[:limit]
		last := page.Expenses[len(page.Expenses)-1]
		page.NextCursor = encodeCursor([]string{last.IncurredOn, last.ID})
	}
	return page, nil
}

// GetExpense reads one expense with its paid/due projection.
func GetExpense(id string) (Expense, error) {
	db, err := store.Open()
	if err != nil {
		return Expense{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return Expense{}, err
	}
	return getExpenseRow(db, id)
}

type validated struct {
	categoryID, categoryName, description, currency, incurredOn, payee, notes string
	amountMinor                                                               int64
}

func parseAmountMinor(amount string, decimals int) (int64, error) {
	text := strings.TrimSpace(amount)
	if text == "" {
		return 0, fmt.Errorf("amount_minor must be a positive integer number of minor units")
	}
	d, err := decimal.NewFromString(text)
	if err != nil || !d.IsPositive() {
		return 0, fmt.Errorf("amount_minor must be a positive integer number of minor units")
	}
	scaled := d.Shift(int32(decimals))
	if !scaled.Equal(scaled.Truncate(0)) {
		return 0, fmt.Errorf("amount must have at most %d decimal places", decimals)
	}
	minor := scaled.IntPart()
	if minor <= 0 || minor > math.MaxInt64/2 {
		return 0, fmt.Errorf("amount_minor must be a positive integer number of minor units")
	}
	return minor, nil
}

func validate(db *sql.DB, in ExpenseInput) (validated, error) {
	catID, err := requireText(in.CategoryID, "category_id", 128)
	if err != nil {
		return validated{}, err
	}
	cat, err := getCategoryRow(db, catID)
	if err != nil {
		return validated{}, err
	}
	if !cat.Active {
		return validated{}, fmt.Errorf("Expense category is inactive")
	}
	desc, err := requireText(in.Description, "description", maxDescription)
	if err != nil {
		return validated{}, err
	}
	currency, _, tz, dayStart, decimals := storeSettings(db)
	minor, err := parseAmountMinor(in.Amount, decimals)
	if err != nil {
		return validated{}, err
	}
	requested := strings.ToUpper(strings.TrimSpace(in.Currency))
	if requested != "" && requested != currency {
		return validated{}, fmt.Errorf("currency_code must match the store currency (%s)", currency)
	}
	day := strings.TrimSpace(in.IncurredOn)
	if !ValidDate(day) {
		return validated{}, fmt.Errorf("incurred_on must be a valid YYYY-MM-DD date")
	}
	if day > businessDate(tz, dayStart) {
		return validated{}, fmt.Errorf("incurred_on cannot be in the future")
	}
	payee, err := optionalText(in.Payee, "payee", maxPayee)
	if err != nil {
		return validated{}, err
	}
	notes, err := optionalText(in.Notes, "notes", maxNotes)
	if err != nil {
		return validated{}, err
	}
	return validated{catID, cat.Name, desc, currency, day, payee, notes, minor}, nil
}

func activeTotalGuard(q interface {
	QueryRow(string, ...any) *sql.Row
}, currency string, amountMinor int64, replacedID string) error {
	query := `SELECT COALESCE(SUM(amount_minor), 0) FROM expenses WHERE voided_at IS NULL AND currency_code = ?`
	args := []any{currency}
	if replacedID != "" {
		query += ` AND id != ?`
		args = append(args, replacedID)
	}
	var current int64
	if err := q.QueryRow(query, args...).Scan(&current); err != nil {
		return err
	}
	if current > math.MaxInt64-amountMinor {
		return fmt.Errorf("Expense incurred total exceeds the supported amount range")
	}
	return nil
}

func requireActiveUnpaid(db *sql.DB, id, event string) error {
	e, err := getExpenseRow(db, id)
	if err != nil {
		return err
	}
	if e.Status == "replaced" {
		return fmt.Errorf("Expense was already replaced")
	}
	if e.VoidedAt != nil {
		return fmt.Errorf("Expense is already voided")
	}
	paid, err := netPaidMinor(db, id)
	if err != nil {
		return err
	}
	if _, _, _, err := flows.Expense.Apply(e.Status, flows.ExpenseCtx{HasPayments: paid != 0}, machine.Event{Name: event}); err != nil {
		return flows.ExplainRefusal(err)
	}
	return nil
}

// SaveExpense creates an expense when ID is empty, and replaces an existing one
// (voiding it and linking the replacement) when ID is set.
func SaveExpense(in ExpenseInput) (Expense, error) {
	db, err := store.Open()
	if err != nil {
		return Expense{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return Expense{}, err
	}
	actor, err := defaultActorID(db)
	if err != nil {
		return Expense{}, err
	}
	now := store.NowDB()
	if in.ID == "" {
		v, err := validate(db, in)
		if err != nil {
			return Expense{}, err
		}
		if err := activeTotalGuard(db, v.currency, v.amountMinor, ""); err != nil {
			return Expense{}, err
		}
		id := newID("exp_")
		if err := insertExpenseRow(db, id, v.categoryID, v.categoryName, v.description, v.payee, v.notes, v.currency, v.incurredOn, actor, now, v.amountMinor, nil); err != nil {
			return Expense{}, err
		}
		return getExpenseRow(db, id)
	}
	reason, err := requireText(in.Reason, "reason", maxReason)
	if err != nil {
		return Expense{}, err
	}
	if err := requireActiveUnpaid(db, in.ID, "replace"); err != nil {
		return Expense{}, err
	}
	v, err := validate(db, in)
	if err != nil {
		return Expense{}, err
	}
	tx, err := db.Begin()
	if err != nil {
		return Expense{}, err
	}
	defer tx.Rollback()
	if err := activeTotalGuard(tx, v.currency, v.amountMinor, in.ID); err != nil {
		return Expense{}, err
	}
	newExpenseID := newID("exp_")
	source := in.ID
	if err := insertExpenseRow(tx, newExpenseID, v.categoryID, v.categoryName, v.description, v.payee, v.notes, v.currency, v.incurredOn, actor, now, v.amountMinor, &source); err != nil {
		return Expense{}, err
	}
	if err := voidExpenseRow(tx, in.ID, actor, reason, now); err != nil {
		return Expense{}, err
	}
	if err := tx.Commit(); err != nil {
		return Expense{}, err
	}
	return getExpenseRow(db, newExpenseID)
}

// VoidExpense voids an unpaid active expense; the row stays for the audit trail.
func VoidExpense(id, reasonText string) (Expense, error) {
	reason, err := requireText(reasonText, "reason", maxReason)
	if err != nil {
		return Expense{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Expense{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return Expense{}, err
	}
	actor, err := defaultActorID(db)
	if err != nil {
		return Expense{}, err
	}
	if err := requireActiveUnpaid(db, id, "void"); err != nil {
		return Expense{}, err
	}
	if err := voidExpenseRow(db, id, actor, reason, store.NowDB()); err != nil {
		return Expense{}, err
	}
	return getExpenseRow(db, id)
}

// RecordExpensePayment records a payment against an active expense, like
// FloCafe main/services/expenses.ts:1254. A cash payment also writes one linked
// pay_out drawer movement and needs an open shift.
func RecordExpensePayment(in PaymentInput) (PaymentResult, error) {
	db, err := store.Open()
	if err != nil {
		return PaymentResult{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return PaymentResult{}, err
	}
	actor, err := defaultActorID(db)
	if err != nil {
		return PaymentResult{}, err
	}
	return recordExpensePaymentWithActor(db, actor, in)
}

func recordExpensePaymentWithActor(db *sql.DB, actorID string, in PaymentInput) (PaymentResult, error) {
	e, err := getExpenseRow(db, in.ExpenseID)
	if err != nil {
		return PaymentResult{}, err
	}
	if e.Status == "replaced" {
		return PaymentResult{}, fmt.Errorf("Expense was already replaced")
	}
	if e.VoidedAt != nil {
		return PaymentResult{}, fmt.Errorf("Expense is already voided")
	}
	currency, _, tz, dayStart, decimals := storeSettings(db)
	minor, err := parseAmountMinor(in.Amount, decimals)
	if err != nil {
		return PaymentResult{}, err
	}
	if in.Method != "cash" && in.Method != "card" && in.Method != "bank_transfer" && in.Method != "other" {
		return PaymentResult{}, fmt.Errorf("method must be one of: cash, card, bank_transfer, other")
	}
	reference, err := optionalText(in.Reference, "reference", maxReference)
	if err != nil {
		return PaymentResult{}, err
	}
	if e.CurrencyCode != currency {
		return PaymentResult{}, fmt.Errorf("Expense settlements require the expense currency to match the store currency (%s)", currency)
	}
	requested := strings.ToUpper(strings.TrimSpace(in.Currency))
	if requested != "" {
		if len(requested) != 3 || strings.Trim(requested, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
			return PaymentResult{}, fmt.Errorf("currency_code must be a three-letter currency code")
		}
		if requested != e.CurrencyCode {
			return PaymentResult{}, fmt.Errorf("currency_code must match the expense currency (%s)", e.CurrencyCode)
		}
	}
	paid, err := netPaidMinor(db, in.ExpenseID)
	if err != nil {
		return PaymentResult{}, err
	}
	due := e.AmountMinor - paid
	if _, _, _, err := flows.Expense.Apply(e.Status, flows.ExpenseCtx{HasPayments: paid != 0},
		machine.Event{Name: "pay", Data: flows.ExpensePayData{AmountMinor: minor, DueMinor: due}}); err != nil {
		return PaymentResult{}, flows.ExplainRefusal(err)
	}
	businessDay := businessDate(tz, dayStart)
	var sessionID int64
	if in.Method == "cash" {
		if err := cashsessions.EnsureSchemaFull(db); err != nil {
			return PaymentResult{}, err
		}
		sessionID = cashsessions.OpenSessionID(db, actorID)
		if sessionID == 0 {
			return PaymentResult{}, fmt.Errorf("No open cash session: open a shift before moving drawer money for an expense")
		}
		closed, err := closedDayExists(db, businessDay)
		if err != nil {
			return PaymentResult{}, err
		}
		if closed {
			return PaymentResult{}, fmt.Errorf("This day is already closed")
		}
	}
	now := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return PaymentResult{}, err
	}
	defer tx.Rollback()
	var cashMovement any
	if in.Method == "cash" {
		reason := "Expense payment: " + e.Description
		if runes := []rune(reason); len(runes) > maxMovementReasonLen {
			reason = string(runes[:maxMovementReasonLen])
		}
		id, err := insertCashMovement(tx, businessDay, minor, reason, actorID, now, sessionID)
		if err != nil {
			return PaymentResult{}, err
		}
		cashMovement = id
	}
	paymentID := newID("exppay_")
	if err := insertPaymentRow(tx, paymentID, in.ExpenseID, minor, in.Method, businessDay, nullStr(reference), cashMovement, actorID, now); err != nil {
		return PaymentResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return PaymentResult{}, err
	}
	expense, err := getExpenseRow(db, in.ExpenseID)
	if err != nil {
		return PaymentResult{}, err
	}
	payment, err := getPaymentRow(db, in.ExpenseID, paymentID)
	if err != nil {
		return PaymentResult{}, err
	}
	return PaymentResult{Expense: expense, Payment: payment}, nil
}

// ListExpensePayments returns the payment ledger rows for one expense, newest first.
func ListExpensePayments(expenseID string) ([]ExpensePayment, error) {
	db, err := store.OpenRead()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return listPaymentRows(db, expenseID)
}

// SummarizeExpenses totals active expenses incurred in the filter range.
func SummarizeExpenses(f ExpenseFilter) (Summary, error) {
	f.Status = "active"
	db, err := store.Open()
	if err != nil {
		return Summary{}, err
	}
	defer db.Close()
	if err := EnsureSchema(db); err != nil {
		return Summary{}, err
	}
	flt, err := buildFilter(f)
	if err != nil {
		return Summary{}, err
	}
	groups, err := aggregateRows(db, flt, true)
	if err != nil {
		return Summary{}, err
	}
	totals, err := aggregateRows(db, flt, false)
	if err != nil {
		return Summary{}, err
	}
	out := Summary{From: flt.from, To: flt.to, Groups: []SummaryGroup{}, Totals: []SummaryTotal{}}
	for _, g := range groups {
		out.Groups = append(out.Groups, SummaryGroup{g.CurrencyCode, g.CategoryID, g.CategoryName, g.Count, g.Incurred, g.NetPaid, g.Incurred - g.NetPaid})
	}
	for _, t := range totals {
		out.Totals = append(out.Totals, SummaryTotal{t.CurrencyCode, t.Count, t.Incurred, t.NetPaid, t.Incurred - t.NetPaid})
	}
	return out, nil
}
