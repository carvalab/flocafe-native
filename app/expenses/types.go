package expenses

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"app/store"
	"app/tax"
)

type Category struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	NameKey   string `json:"nameKey"`
	Active    bool   `json:"active"`
	CreatedBy string `json:"createdBy"`
	UpdatedBy string `json:"updatedBy"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

type CategoryInput struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

type CategoryList struct {
	Categories []Category `json:"categories"`
	Truncated  bool       `json:"truncated"`
}

type Expense struct {
	ID                string  `json:"id"`
	CategoryID        string  `json:"categoryID"`
	CategoryName      string  `json:"categoryName"`
	Description       string  `json:"description"`
	Payee             string  `json:"payee"`
	Notes             string  `json:"notes"`
	AmountMinor       int64   `json:"amountMinor"`
	CurrencyCode      string  `json:"currencyCode"`
	IncurredOn        string  `json:"incurredOn"`
	CreatedBy         string  `json:"createdBy"`
	CreatedAt         string  `json:"createdAt"`
	ReplacesExpenseID *string `json:"replacesExpenseID"`
	VoidedAt          *string `json:"voidedAt"`
	VoidedBy          *string `json:"voidedBy"`
	VoidReason        *string `json:"voidReason"`
	Status            string  `json:"status"`
	PaidMinor         int64   `json:"paidMinor"`
	DueMinor          *int64  `json:"dueMinor"`
}

type ExpenseInput struct {
	ID          string `json:"id"`
	CategoryID  string `json:"categoryID"`
	Description string `json:"description"`
	Amount      string `json:"amount"`
	Currency    string `json:"currency"`
	IncurredOn  string `json:"incurredOn"`
	Payee       string `json:"payee"`
	Notes       string `json:"notes"`
	Reason      string `json:"reason"`
}

type ExpensePayment struct {
	ID             string  `json:"id"`
	ExpenseID      string  `json:"expenseID"`
	AmountMinor    int64   `json:"amountMinor"`
	Method         string  `json:"method"`
	BusinessDate   string  `json:"businessDate"`
	ReversalOf     *string `json:"reversalOf"`
	Reason         string  `json:"reason"`
	Reference      string  `json:"reference"`
	CashMovementID *int64  `json:"cashMovementID"`
	CreatedBy      string  `json:"createdBy"`
	CreatedAt      string  `json:"createdAt"`
}

type PaymentInput struct {
	ExpenseID string `json:"expenseID"`
	Amount    string `json:"amount"`
	Method    string `json:"method"`
	Reference string `json:"reference"`
	Currency  string `json:"currency"`
}

type PaymentResult struct {
	Expense Expense        `json:"expense"`
	Payment ExpensePayment `json:"payment"`
}

type ExpenseFilter struct {
	From       string `json:"from"`
	To         string `json:"to"`
	CategoryID string `json:"categoryID"`
	Status     string `json:"status"`
	Limit      int    `json:"limit"`
	Cursor     string `json:"cursor"`
}

type ExpensePage struct {
	Expenses   []Expense `json:"expenses"`
	NextCursor string    `json:"nextCursor"`
	Limit      int       `json:"limit"`
}

type SummaryGroup struct {
	CurrencyCode string `json:"currencyCode"`
	CategoryID   string `json:"categoryID"`
	CategoryName string `json:"categoryName"`
	Count        int64  `json:"expenseCount"`
	Incurred     int64  `json:"incurredMinor"`
	NetPaid      int64  `json:"netPaidMinor"`
	Due          int64  `json:"dueMinor"`
}

type SummaryTotal struct {
	CurrencyCode string `json:"currencyCode"`
	Count        int64  `json:"expenseCount"`
	Incurred     int64  `json:"incurredMinor"`
	NetPaid      int64  `json:"netPaidMinor"`
	Due          int64  `json:"dueMinor"`
}

type Summary struct {
	From   string         `json:"from"`
	To     string         `json:"to"`
	Groups []SummaryGroup `json:"groups"`
	Totals []SummaryTotal `json:"totals"`
}

type Context struct {
	CurrencyCode   string `json:"currencyCode"`
	CurrencySymbol string `json:"currencySymbol"`
	Decimals       int    `json:"decimals"`
	BusinessDate   string `json:"businessDate"`
	MonthStart     string `json:"monthStart"`
	WeekStart      string `json:"weekStart"`
}

const (
	maxCategoryName      = 80
	maxDescription       = 200
	maxPayee             = 200
	maxNotes             = 500
	maxReason            = 500
	maxReference         = 200
	maxMovementReasonLen = 500
)

func newID(prefix string) string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return prefix + hex.EncodeToString(b[:8]) + "-" + hex.EncodeToString(b[8:12]) + "-" + hex.EncodeToString(b[12:])
}

func storeSettings(db *sql.DB) (currency, symbol, timezone, dayStart string, decimals int) {
	m, err := store.ReadSettings(db)
	if err != nil {
		m = map[string]string{}
	}
	currency = strings.ToUpper(strings.TrimSpace(m["currency"]))
	if currency == "" {
		currency = "INR"
	}
	symbol = m["currency_symbol"]
	timezone = strings.TrimSpace(m["timezone"])
	if timezone == "" {
		timezone = "UTC"
	}
	dayStart = m["business_day_start_time"]
	if len(dayStart) != 5 || dayStart[2] != ':' {
		dayStart = "00:00"
	}
	return currency, symbol, timezone, dayStart, tax.CurrencyDecimals(currency)
}

// businessDate matches FloCafe's currentBusinessDate: the store-local date,
// moved back one day before the business day start time.
func businessDate(timezone, dayStart string) string {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)
	hh := int(dayStart[0]-'0')*10 + int(dayStart[1]-'0')
	mm := int(dayStart[3]-'0')*10 + int(dayStart[4]-'0')
	if now.Hour()*60+now.Minute() < hh*60+mm {
		now = now.AddDate(0, 0, -1)
	}
	return now.Format("2006-01-02")
}

// ValidDate checks the calendar, not only the YYYY-MM-DD shape.
func ValidDate(v string) bool {
	if len(v) != 10 || v[4] != '-' || v[7] != '-' {
		return false
	}
	t, err := time.Parse("2006-01-02", v)
	return err == nil && t.Format("2006-01-02") == v
}

func encodeCursor(parts []string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strings.Join(parts, "|")))
}

func decodeCursor(cursor string) ([]string, error) {
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(string(raw), "|")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("bad cursor")
	}
	return parts, nil
}

func requireText(value, field string, max int) (string, error) {
	text := strings.TrimSpace(value)
	if text == "" {
		return "", fmt.Errorf("%s is required", field)
	}
	if len(text) > max {
		return "", fmt.Errorf("%s must be at most %d characters", field, max)
	}
	return text, nil
}

func optionalText(value, field string, max int) (string, error) {
	text := strings.TrimSpace(value)
	if len(text) > max {
		return "", fmt.Errorf("%s must be at most %d characters", field, max)
	}
	return text, nil
}
func scanCategory(sc interface{ Scan(...any) error }) (Category, error) {
	var c Category
	var active int
	err := sc.Scan(&c.ID, &c.Name, &c.NameKey, &active, &c.CreatedBy, &c.UpdatedBy, &c.CreatedAt, &c.UpdatedAt)
	c.Active = active != 0
	return c, err
}

func scanExpense(sc interface{ Scan(...any) error }) (Expense, error) {
	var e Expense
	var payee, notes, replaces, voidedAt, voidedBy, voidReason sql.NullString
	var status string
	var netPaid int64
	err := sc.Scan(&e.ID, &e.CategoryID, &e.CategoryName, &e.Description, &payee, &notes, &e.AmountMinor,
		&e.CurrencyCode, &e.IncurredOn, &e.CreatedBy, &e.CreatedAt, &replaces, &voidedAt, &voidedBy,
		&voidReason, &status, &netPaid)
	if err != nil {
		return Expense{}, err
	}
	e.PaidMinor = netPaid
	due := e.AmountMinor - netPaid
	e.DueMinor = &due
	e.Status = status
	e.Payee = payee.String
	e.Notes = notes.String
	e.ReplacesExpenseID = nullStrPtr(replaces)
	e.VoidedAt = nullStrPtr(voidedAt)
	e.VoidedBy = nullStrPtr(voidedBy)
	e.VoidReason = nullStrPtr(voidReason)
	return e, nil
}

type filterSQL struct {
	where  string
	args   []any
	from   string
	to     string
	catID  string
	status string
}

type SummaryAggregate struct {
	CurrencyCode string
	CategoryID   string
	CategoryName string
	Count        int64
	Incurred     int64
	NetPaid      int64
}

func nullStr(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullStrPtr(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	v := s.String
	return &v
}

func scanPayment(sc interface{ Scan(...any) error }) (ExpensePayment, error) {
	var p ExpensePayment
	var reversalOf, reason, reference sql.NullString
	var cashMovementID sql.NullInt64
	err := sc.Scan(&p.ID, &p.ExpenseID, &p.AmountMinor, &p.Method, &p.BusinessDate,
		&reversalOf, &reason, &reference, &cashMovementID, &p.CreatedBy, &p.CreatedAt)
	if err != nil {
		return ExpensePayment{}, err
	}
	p.ReversalOf = nullStrPtr(reversalOf)
	p.Reason = reason.String
	p.Reference = reference.String
	if cashMovementID.Valid {
		id := cashMovementID.Int64
		p.CashMovementID = &id
	}
	return p, nil
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}
