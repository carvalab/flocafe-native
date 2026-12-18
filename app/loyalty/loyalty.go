// Package loyalty ports FloCafe's loyalty points: cashback earned on a paid
// bill, wallet redemption, balances and the points printed on a receipt.
// Points are 1:1 with currency units (main/routes/bills.ts:544-546).
package loyalty

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Rate is LOYALTY_REDEMPTION_RATE (main/routes/bills.ts:546).
const Rate = 1.0

// DB is the query surface shared by *sql.DB and *sql.Tx.
type DB interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

func setting(q DB, key string) string {
	var v string
	if err := q.QueryRow(`SELECT COALESCE(value, '') FROM settings WHERE key = ?`, key).Scan(&v); err != nil {
		return ""
	}
	return v
}

// Enabled matches FloCafe's ['true', '1'].includes(loyalty_enabled).
func Enabled(q DB) bool {
	v := setting(q, "loyalty_enabled")
	return v == "true" || v == "1"
}

func globalRate(q DB) float64 {
	v, err := strconv.ParseFloat(setting(q, "global_cashback_percent"), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

// Balance ports getWalletBalance (main/routes/customers.ts:72-97).
func Balance(q DB, customerID string) float64 {
	if customerID == "" {
		return 0
	}
	var credits, debits float64
	_ = q.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM loyalty_ledger WHERE customer_id = ? AND type = 'credit'`, customerID).Scan(&credits)
	_ = q.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM loyalty_ledger WHERE customer_id = ? AND type = 'debit'`, customerID).Scan(&debits)
	return math.Max(0, credits-debits)
}

// SpendableBalance is the wallet validation query (main/routes/bills.ts:2978-2989).
func SpendableBalance(q DB, customerID string) float64 {
	if customerID == "" {
		return 0
	}
	var credits, debits float64
	_ = q.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM loyalty_ledger
		WHERE customer_id = ? AND type = 'credit' AND (expires_at IS NULL OR expires_at > datetime('now'))`, customerID).Scan(&credits)
	_ = q.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM loyalty_ledger WHERE customer_id = ? AND type = 'debit'`, customerID).Scan(&debits)
	return math.Max(0, credits-debits)
}

// birthdayMultiplier ports birthdayCashbackMultiplier (main/services/customer-profile.ts:229-238),
// getBirthdayPerk (main/services/birthday-perk.ts:17-25) and upcomingBirthdays(db, 0).
func birthdayMultiplier(q DB, customerID string) float64 {
	if customerID == "" {
		return 1
	}
	mult := 1.0
	var raw string
	if err := q.QueryRow(`SELECT COALESCE(value, '') FROM settings WHERE key = 'birthday_perk'`).Scan(&raw); err == nil {
		var cfg map[string]any
		if json.Unmarshal([]byte(raw), &cfg) == nil {
			if v, ok := cfg["multiplier"].(float64); ok && v >= 1 && v <= 5 {
				mult = v
			}
		}
	}
	if mult == 1 {
		return 1
	}
	var birthday string
	if err := q.QueryRow(`SELECT COALESCE(birthday, '') FROM customers WHERE id = ?`, customerID).Scan(&birthday); err != nil || len(birthday) < 5 {
		return 1
	}
	tz := setting(q, "timezone")
	if tz == "" {
		tz = "UTC"
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	today := time.Now().In(loc)
	month := atoi(birthday[len(birthday)-5 : len(birthday)-3])
	day := atoi(birthday[len(birthday)-2:])
	for _, year := range []int{today.Year(), today.Year() + 1} {
		at := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
		if at.Month() != time.Month(month) || at.Day() != day {
			continue
		}
		start := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
		if at.Equal(start) {
			return mult
		}
	}
	return 1
}

func atoi(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}

// CalculateCashback ports calculateCashback (main/routes/bills.ts:3005-3046).
func CalculateCashback(q DB, billID int64, customerID string) (float64, error) {
	if customerID == "" || !Enabled(q) {
		return 0, nil
	}
	rate := globalRate(q)
	var orderID int64
	var billSubtotal float64
	var splitGroup sql.NullString
	if err := q.QueryRow(`SELECT order_id, COALESCE(subtotal, 0), split_group_id FROM bills WHERE id = ?`, billID).
		Scan(&orderID, &billSubtotal, &splitGroup); err != nil {
		return 0, err
	}
	var orderSubtotal, discountAmount float64
	_ = q.QueryRow(`SELECT COALESCE(subtotal, 0), COALESCE(discount_amount, 0) FROM orders WHERE id = ?`, orderID).
		Scan(&orderSubtotal, &discountAmount)
	rows, err := q.Query(`SELECT oi.subtotal, p.cb_percent FROM order_items oi
		JOIN products p ON p.id = oi.product_id
		WHERE oi.order_id = ? AND oi.status NOT IN ('cancelled', 'voided', 'void_adjustment', 'refunded')`, orderID)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	full := 0.0
	for rows.Next() {
		var subtotal float64
		var cb sql.NullFloat64
		if err := rows.Scan(&subtotal, &cb); err != nil {
			return 0, err
		}
		discountShare := 0.0
		if discountAmount > 0 && orderSubtotal > 0 {
			discountShare = discountAmount * subtotal / orderSubtotal
		}
		itemRate := rate
		if cb.Valid {
			itemRate = cb.Float64
		}
		if itemRate > 0 {
			full += math.Floor(math.Max(0, subtotal-discountShare)*itemRate/100) * Rate
		}
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	splitRatio := 1.0
	if orderSubtotal > 0 && splitGroup.Valid && splitGroup.String != "" {
		splitRatio = math.Min(1, billSubtotal/orderSubtotal)
	}
	return math.Floor(full * splitRatio * birthdayMultiplier(q, customerID)), nil
}

type paymentLine struct {
	Method string  `json:"method"`
	Amount float64 `json:"amount"`
}

// EarnOnPaid credits cashback once per bill, reduced by the wallet share of
// the payment (main/routes/bills.ts:3270-3304, 3457-3492, 3611-3643).
func EarnOnPaid(q DB, billID int64, customerID string, factor float64, at string) (float64, error) {
	cashback, err := CalculateCashback(q, billID, customerID)
	if err != nil || cashback <= 0 {
		return 0, err
	}
	var existing int64
	if q.QueryRow(`SELECT COALESCE(id, 0) FROM loyalty_ledger WHERE bill_id = ? AND type = 'credit' LIMIT 1`, billID).Scan(&existing) == nil {
		return 0, nil
	}
	var billNumber, details string
	var total float64
	if err := q.QueryRow(`SELECT COALESCE(bill_number, ''), COALESCE(total, 0), COALESCE(payment_details, '') FROM bills WHERE id = ?`, billID).
		Scan(&billNumber, &total, &details); err != nil {
		return 0, err
	}
	var lines []paymentLine
	_ = json.Unmarshal([]byte(details), &lines)
	walletCents := 0.0
	for _, l := range lines {
		if l.Method == "wallet" {
			walletCents += math.Round(l.Amount * factor)
		}
	}
	totalCents := math.Round(total * factor)
	final := math.Floor(cashback * (1 - math.Min(1, walletCents/math.Max(1, totalCents))))
	if final <= 0 {
		return 0, nil
	}
	if _, err := q.Exec(`INSERT INTO loyalty_ledger (customer_id, bill_id, type, amount, description, created_at, updated_at)
		VALUES (?, ?, 'credit', ?, ?, ?, ?)`, customerID, billID, final, "Cashback on bill "+billNumber, at, at); err != nil {
		return 0, err
	}
	return final, nil
}

func jsNum(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// RedeemWallet validates the balance and writes the debit row
// (main/routes/bills.ts:2973-3002, 3542-3556).
func RedeemWallet(q DB, customerID string, billID int64, billNumber string, amountCents int64, factor float64, at string) (float64, error) {
	if customerID == "" {
		return 0, fmt.Errorf("Wallet payment requires a customer associated with the bill")
	}
	points := (float64(amountCents) / factor) * Rate
	if points <= 0 {
		return 0, nil
	}
	available := SpendableBalance(q, customerID)
	if available < points {
		return 0, fmt.Errorf("Insufficient wallet balance. Available: %s points, Required: %s", jsNum(available), jsNum(points))
	}
	if _, err := q.Exec(`INSERT INTO loyalty_ledger (customer_id, bill_id, type, amount, description, created_at, updated_at)
		VALUES (?, ?, 'debit', ?, ?, ?, ?)`, customerID, billID, points, "Payment for bill "+billNumber, at, at); err != nil {
		return 0, err
	}
	return points, nil
}

// BillPoints ports addBillLoyaltyFields (main/routes/bills.ts:438-475).
func BillPoints(q DB, billID int64) (earned, redeemed float64, balance *float64, err error) {
	var customerID string
	if err := q.QueryRow(`SELECT COALESCE(customer_id, '') FROM bills WHERE id = ?`, billID).Scan(&customerID); err != nil {
		return 0, 0, nil, err
	}
	if customerID == "" {
		return 0, 0, nil, nil
	}
	_ = q.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM loyalty_ledger WHERE bill_id = ? AND type = 'credit'`, billID).Scan(&earned)
	_ = q.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM loyalty_ledger WHERE bill_id = ? AND type = 'debit'`, billID).Scan(&redeemed)
	if Enabled(q) {
		b := Balance(q, customerID)
		balance = &b
	}
	return earned, redeemed, balance, nil
}
