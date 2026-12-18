package whatsapp

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode"

	"github.com/nyaruka/phonenumbers/v2"

	"app/store"
	"app/tax"
)

type billInfo struct {
	ID              int64
	OrderID         int64
	BillNumber      string
	CustomerID      string
	OrderCustomerID string
	PaymentStatus   string
	Total           float64
	PaidAt          string
	CreatedAt       string
	PaymentDetails  string
}

func loadBill(db *sql.DB, billID int64) (*billInfo, error) {
	var b billInfo
	var billNo, cust, paidAt, created, customerID sql.NullString
	var orderID sql.NullInt64
	var total sql.NullFloat64
	err := db.QueryRow(`SELECT b.id, b.order_id, b.bill_number, b.customer_id, b.payment_status,
		COALESCE(b.total, 0), b.paid_at, b.created_at, b.payment_details, o.customer_id
		FROM bills b LEFT JOIN orders o ON CAST(o.id AS TEXT) = CAST(b.order_id AS TEXT)
		WHERE b.id = ?`, billID).Scan(&b.ID, &orderID, &billNo, &customerID, &b.PaymentStatus,
		&total, &paidAt, &created, &b.PaymentDetails, &cust)
	if err != nil {
		return nil, err
	}
	b.OrderID = orderID.Int64
	b.BillNumber = billNo.String
	b.CustomerID = customerID.String
	b.OrderCustomerID = cust.String
	b.Total = total.Float64
	b.PaidAt = paidAt.String
	b.CreatedAt = created.String
	return &b, nil
}

// BuildTemplateContext ports buildWhatsAppTemplateContext
// (main/services/whatsapp.ts:2885-3103).
func BuildTemplateContext(billID int64, customerID string, pointsEarned *float64) map[string]string {
	db, err := openDB()
	if err != nil {
		return map[string]string{}
	}
	defer db.Close()
	settings, _ := store.ReadSettings(db)
	config := loadConfig(db)
	currency := settings["currency"]
	country := settings["country"]
	digits := tax.CurrencyDecimals(currency)
	ctx := map[string]string{
		"customer_name":   "Guest",
		"customer_phone":  "",
		"visit_count":     "0",
		"last_visit_date": "",
		"total_spent":     formatMoney(0, currency, digits),
		"bill_no":         "",
		"order_date":      "",
		"order_items":     "",
		"total":           formatMoney(0, currency, digits),
		"payment_method":  "",
		"points_earned":   "0",
		"points_balance":  "0",
		"points_value":    formatMoney(0, currency, digits),
		"store_name":      store.FirstNonEmpty(settings["business_name"], "Store"),
		"store_phone":     store.FirstNonEmpty(settings["business_phone"], settings["phone"]),
		"feedback_link":   config.Safety.FeedbackLink,
		"instagram":       instagramHandle(settings["instagram_handle"]),
	}
	resolvedCustomer := customerID
	if billID > 0 {
		if bill, err := loadBill(db, billID); err == nil {
			if resolvedCustomer == "" {
				resolvedCustomer = store.FirstNonEmpty(bill.CustomerID, bill.OrderCustomerID)
			}
			ctx["bill_no"] = store.FirstNonEmpty(bill.BillNumber, fmt.Sprintf("%d", bill.ID))
			ctx["order_date"] = formatDate(store.FirstNonEmpty(bill.PaidAt, bill.CreatedAt), settings["timezone"], true)
			ctx["total"] = formatMoney(bill.Total, currency, digits)
			if bill.OrderID > 0 {
				ctx["order_items"] = orderItemsLines(db, bill, currency, digits)
			}
			ctx["payment_method"] = paymentMethods(bill)
			if pointsEarned == nil {
				var earned float64
				_ = db.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM loyalty_ledger WHERE bill_id = ? AND type = 'credit'`, bill.ID).Scan(&earned)
				ctx["points_earned"] = trimFloat(roundLoyalty(earned, digits))
			} else {
				ctx["points_earned"] = trimFloat(roundLoyalty(*pointsEarned, digits))
			}
		}
	}
	if resolvedCustomer != "" {
		var name, phone, custCountry string
		var active int
		if err := db.QueryRow(`SELECT name, COALESCE(phone, ''), COALESCE(country_code, ''), COALESCE(is_active, 1)
			FROM customers WHERE id = ?`, resolvedCustomer).Scan(&name, &phone, &custCountry, &active); err == nil {
			ctx["customer_name"] = store.FirstNonEmpty(name, "Guest")
			if phone != "" {
				if e164, ok := parseE164(phone, store.FirstNonEmpty(country, custCountry)); ok {
					ctx["customer_phone"] = e164
				} else {
					ctx["customer_phone"] = phone
				}
			}
			var visits int
			var spent float64
			var lastVisit sql.NullString
			_ = db.QueryRow(`SELECT COUNT(DISTINCT b.order_id), COALESCE(SUM(b.total), 0), MAX(COALESCE(b.paid_at, b.created_at))
				FROM bills b LEFT JOIN orders o ON CAST(o.id AS TEXT) = CAST(b.order_id AS TEXT)
				WHERE COALESCE(b.customer_id, o.customer_id) = ? AND b.payment_status = 'paid'`,
				resolvedCustomer).Scan(&visits, &spent, &lastVisit)
			ctx["visit_count"] = fmt.Sprintf("%d", visits)
			ctx["total_spent"] = formatMoney(spent, currency, digits)
			if lastVisit.Valid {
				ctx["last_visit_date"] = formatDate(lastVisit.String, settings["timezone"], false)
			}
			var balance float64
			_ = db.QueryRow(`SELECT COALESCE(SUM(CASE WHEN type = 'credit' THEN amount ELSE 0 END), 0) -
				COALESCE(SUM(CASE WHEN type = 'debit' THEN amount ELSE 0 END), 0)
				FROM loyalty_ledger WHERE customer_id = ?`, resolvedCustomer).Scan(&balance)
			balance = math.Max(0, roundLoyalty(balance, digits))
			ctx["points_balance"] = trimFloat(balance)
			ctx["points_value"] = formatMoney(balance, currency, digits)
		}
	}
	return ctx
}

func orderItemsLines(db *sql.DB, bill *billInfo, currency string, digits int) string {
	var lines []string
	hasBillItems := false
	var one int
	if err := db.QueryRow(`SELECT 1 FROM bill_items WHERE bill_id = ? LIMIT 1`, bill.ID).Scan(&one); err == nil {
		hasBillItems = true
	}
	var rows *sql.Rows
	var err error
	if hasBillItems {
		rows, err = db.Query(`SELECT oi.product_name, bi.quantity,
			CASE WHEN oi.quantity > 0 THEN oi.total * bi.quantity / oi.quantity ELSE oi.total END
			FROM bill_items bi JOIN order_items oi ON oi.id = bi.order_item_id
			WHERE bi.bill_id = ? AND bi.quantity > 0
			AND (oi.status IS NULL OR oi.status NOT IN ('cancelled', 'voided', 'void_adjustment', 'refunded'))
			ORDER BY oi.id`, bill.ID)
	} else {
		rows, err = db.Query(`SELECT product_name, quantity, total FROM order_items
			WHERE order_id = ? AND (status IS NULL OR status NOT IN ('cancelled', 'voided', 'void_adjustment', 'refunded'))
			ORDER BY id`, bill.OrderID)
	}
	if err != nil || rows == nil {
		return ""
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		var qty, total float64
		if err := rows.Scan(&name, &qty, &total); err != nil {
			continue
		}
		lines = append(lines, fmt.Sprintf("%sx %s - %s", trimFloat(qty), name, formatMoney(total, currency, digits)))
	}
	return strings.Join(lines, "\n")
}

func paymentMethods(bill *billInfo) string {
	if bill.PaymentDetails == "" {
		if bill.PaymentStatus == "paid" {
			return "Paid"
		}
		return ""
	}
	var parsed any
	if err := json.Unmarshal([]byte(bill.PaymentDetails), &parsed); err != nil {
		return "Paid"
	}
	lines, ok := parsed.([]any)
	if !ok {
		lines = []any{parsed}
	}
	seen := map[string]bool{}
	var methods []string
	for _, raw := range lines {
		line, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		m := strings.TrimSpace(fmt.Sprintf("%v", line["method"]))
		if m == "" || m == "<nil>" {
			continue
		}
		m = strings.ToUpper(m[:1]) + m[1:]
		if !seen[m] {
			seen[m] = true
			methods = append(methods, m)
		}
	}
	if len(methods) == 0 {
		return "Paid"
	}
	return strings.Join(methods, ", ")
}

func instagramHandle(raw string) string {
	h := strings.TrimSpace(raw)
	if h == "" {
		return ""
	}
	h = strings.TrimPrefix(h, "@")
	return "@" + h
}

func roundLoyalty(v float64, digits int) float64 {
	factor := math.Pow(10, float64(digits))
	if factor <= 0 {
		factor = 1
	}
	return math.Round(v*factor) / factor
}

func trimFloat(v float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", v), "0"), ".")
}

func formatMoney(amount float64, currency string, digits int) string {
	symbol := map[string]string{"USD": "$", "EUR": "€", "GBP": "£", "INR": "₹", "BRL": "R$", "ARS": "$", "MXN": "$"}[currency]
	if symbol == "" {
		symbol = currency + " "
	}
	neg := amount < 0
	if neg {
		amount = -amount
	}
	whole := int64(math.Floor(amount))
	frac := math.Round((amount - float64(whole)) * math.Pow(10, float64(digits)))
	if frac >= math.Pow(10, float64(digits)) {
		whole++
		frac = 0
	}
	wholeStr := fmt.Sprintf("%d", whole)
	for i := len(wholeStr) - 3; i > 0; i -= 3 {
		wholeStr = wholeStr[:i] + "," + wholeStr[i:]
	}
	out := symbol
	if neg {
		out = "-" + out
	}
	if digits > 0 {
		return out + wholeStr + "." + fmt.Sprintf("%0*d", digits, int64(frac))
	}
	return out + wholeStr
}

func formatDate(raw, timezone string, withTime bool) string {
	if raw == "" {
		return ""
	}
	layout := "2006-01-02 15:04:05"
	if strings.Contains(raw, "T") {
		layout = time.RFC3339
	}
	t, err := time.Parse(layout, raw)
	if err != nil {
		return raw
	}
	loc := time.UTC
	if timezone != "" {
		if l, err := time.LoadLocation(timezone); err == nil {
			loc = l
		}
	}
	t = t.In(loc)
	if withTime {
		return t.Format("Jan 2, 2006, 3:04 PM")
	}
	return t.Format("Jan 2, 2006")
}

// parseE164 normalizes a phone with libphonenumber like FloCafe's
// parsePhoneE164 (main/lib/phone.ts).
func parseE164(raw, defaultCountry string) (string, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false
	}
	if strings.ContainsFunc(raw, unicode.IsLetter) {
		return "", false
	}
	region := strings.ToUpper(strings.TrimSpace(defaultCountry))
	if region != "" && !phonenumbers.GetSupportedRegions()[region] {
		return "", false
	}
	if region == "" && !strings.HasPrefix(raw, "+") {
		return "", false
	}
	num, err := phonenumbers.Parse(raw, region)
	if err != nil || !phonenumbers.IsValidNumber(num) {
		return "", false
	}
	return phonenumbers.Format(num, phonenumbers.E164), true
}

func hasRuleMessageForBill(db *sql.DB, billID int64, ruleUser string) bool {
	var one int
	return db.QueryRow(`SELECT 1 FROM whatsapp_messages
		WHERE bill_id = ? AND created_by_user_id = ? AND status != 'failed' LIMIT 1`, billID, ruleUser).Scan(&one) == nil
}

func hasNthVisitMessage(db *sql.DB, billID, orderID int64, customerID string) bool {
	if hasRuleMessageForBill(db, billID, "rule:nth_visit") {
		return true
	}
	var one int
	return db.QueryRow(`SELECT 1 FROM whatsapp_messages wm
		LEFT JOIN bills b ON b.id = wm.bill_id
		WHERE wm.created_by_user_id = 'rule:nth_visit' AND wm.status != 'failed'
		AND wm.customer_id = ? AND wm.bill_id IS NOT NULL
		AND (wm.bill_id = ? OR b.order_id = ?) LIMIT 1`, customerID, billID, orderID).Scan(&one) == nil
}

// TriggerResult is the reply of triggerBillPaidAutomation
// (main/services/whatsapp.ts:3161-3357).
type TriggerResult struct {
	Triggered []string              `json:"triggered"`
	Results   map[string]SendResult `json:"results"`
}

// TriggerBillPaidAutomation sends the after_payment, points_threshold and
// nth_visit rule messages for a paid bill.
func (s *Service) TriggerBillPaidAutomation(ctx context.Context, billID int64, pointsEarned *float64) TriggerResult {
	out := TriggerResult{Triggered: []string{}, Results: map[string]SendResult{}}
	db, err := openDB()
	if err != nil {
		return out
	}
	defer db.Close()
	s.mu.Lock()
	_ = s.loadLocked(db)
	enabled := s.enabled
	s.mu.Unlock()
	if !enabled {
		return out
	}
	bill, err := loadBill(db, billID)
	if err != nil || bill.PaymentStatus != "paid" {
		return out
	}
	customerID := store.FirstNonEmpty(bill.CustomerID, bill.OrderCustomerID)
	if customerID == "" {
		return out
	}
	var name, phone, custCountry string
	var active int
	if err := db.QueryRow(`SELECT name, COALESCE(phone, ''), COALESCE(country_code, ''), COALESCE(is_active, 1)
		FROM customers WHERE id = ?`, customerID).Scan(&name, &phone, &custCountry, &active); err != nil {
		return out
	}
	if phone == "" || active == 0 {
		return out
	}
	settings, _ := store.ReadSettings(db)
	tenantCountry := store.FirstNonEmpty(settings["country"], custCountry)
	e164, ok := parseE164(phone, tenantCountry)
	if !ok {
		return out
	}
	config := loadConfig(db)
	templates := map[string]Template{}
	for _, t := range config.Templates {
		templates[t.ID] = t
	}
	ctxMap := BuildTemplateContext(billID, customerID, pointsEarned)
	findRule := func(trigger string) *Rule {
		for i := range config.Rules {
			if config.Rules[i].Trigger == trigger {
				return &config.Rules[i]
			}
		}
		return nil
	}
	sendRule := func(trigger string, rule *Rule, fallbackTpl, kind string, body string) {
		res := s.Send(ctx, SendRequest{
			PhoneE164: e164, Body: body, BillID: &billID, CustomerID: customerID,
			Kind: kind, UserID: "rule:" + trigger,
		})
		out.Results[trigger] = res
		if res.OK {
			out.Triggered = append(out.Triggered, trigger)
		}
	}

	// 1. After payment receipt (main/services/whatsapp.ts:3241-3260).
	if rule := findRule("after_payment"); rule != nil && rule.Enabled && !hasRuleMessageForBill(db, billID, "rule:after_payment") {
		tpl, ok := templates[rule.TemplateID]
		if !ok {
			tpl = templates["receipt"]
		}
		if body := RenderTemplate(tpl.Body, ctxMap); body != "" {
			sendRule("after_payment", rule, "receipt", "bill_receipt", body)
		}
	}
	// 2. Points threshold (main/services/whatsapp.ts:3262-3310).
	if rule := findRule("points_threshold"); rule != nil && rule.Enabled && !hasRuleMessageForBill(db, billID, "rule:points_threshold") {
		threshold := float64(IntOr(rule.PointsThresh, 100))
		balance, _ := parseFloat(ctxMap["points_balance"])
		earned, _ := parseFloat(ctxMap["points_earned"])
		var redeemed float64
		_ = db.QueryRow(`SELECT COALESCE(SUM(amount), 0) FROM loyalty_ledger WHERE bill_id = ? AND type = 'debit'`, billID).Scan(&redeemed)
		prev := balance - earned + redeemed
		sevenDaysAgo := s.nowTime().Add(-7 * 24 * time.Hour).UTC().Format("2006-01-02 15:04:05")
		var one int
		recent := db.QueryRow(`SELECT 1 FROM whatsapp_messages WHERE phone_e164 = ?
			AND created_by_user_id = 'rule:points_threshold' AND status != 'failed' AND queued_at >= ? LIMIT 1`,
			e164, sevenDaysAgo).Scan(&one) == nil
		if balance >= threshold && (prev < threshold || !recent) {
			tpl, ok := templates[rule.TemplateID]
			if !ok {
				tpl = templates["loyalty_milestone"]
			}
			if body := RenderTemplate(tpl.Body, ctxMap); body != "" {
				sendRule("points_threshold", rule, "loyalty_milestone", "auto_followup", body)
			}
		}
	}
	// 3. Nth visit milestone (main/services/whatsapp.ts:3312-3355).
	if rule := findRule("nth_visit"); rule != nil && rule.Enabled && !hasNthVisitMessage(db, billID, bill.OrderID, customerID) {
		nth := IntOr(rule.NthVisit, 5)
		visits, _ := parseInt(ctxMap["visit_count"])
		if visits > 0 && visits%nth == 0 {
			tpl, ok := templates[rule.TemplateID]
			if !ok {
				tpl = templates["visit_milestone"]
			}
			if body := RenderTemplate(tpl.Body, ctxMap); body != "" {
				sendRule("nth_visit", rule, "visit_milestone", "auto_followup", body)
			}
		}
	}
	return out
}

func parseFloat(v string) (float64, bool) {
	var f float64
	_, err := fmt.Sscanf(strings.TrimSpace(v), "%g", &f)
	return f, err == nil
}

func parseInt(v string) (int, bool) {
	var n int
	_, err := fmt.Sscanf(strings.TrimSpace(v), "%d", &n)
	return n, err == nil
}
