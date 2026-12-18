package settings

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"

	"app/perm"
	"app/store"
)

// readMap returns every settings row of the store database.
func readMap() (map[string]string, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return store.ReadSettings(db)
}

// writeKeys upserts each key in one transaction, like FloCafe upsertSettings.
func writeKeys(entries map[string]string) error {
	db, err := store.Open()
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := store.NowDB()
	for k, v := range entries {
		if err := upsertSetting(tx, k, v, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func oneOf(v string, allowed ...string) bool {
	for _, a := range allowed {
		if v == a {
			return true
		}
	}
	return false
}

// ─── Appearance (AppearanceSettingsTab.tsx) ────────────────────────────────

type Appearance struct {
	ThemeMode       string `json:"themeMode"`       // light, dark, system
	OrdersLayout    string `json:"ordersLayout"`    // split, cards
	PosCategorySort string `json:"posCategorySort"` // saved, name
	PosItemSort     string `json:"posItemSort"`     // saved, name, price_asc, price_desc
}

// GetAppearance reads the four tenant-wide display settings with FloCafe's
// defaults (main/routes/settings.ts:207-212).
func GetAppearance() (Appearance, error) {
	m, err := readMap()
	if err != nil {
		return Appearance{}, err
	}
	a := Appearance{ThemeMode: "system", OrdersLayout: "split", PosCategorySort: "saved", PosItemSort: "saved"}
	if oneOf(m["theme_mode"], "light", "dark", "system") {
		a.ThemeMode = m["theme_mode"]
	}
	if m["orders_layout"] == "split" || m["orders_layout"] == "cards" {
		a.OrdersLayout = m["orders_layout"]
	}
	if m["pos_category_sort"] == "saved" || m["pos_category_sort"] == "name" {
		a.PosCategorySort = m["pos_category_sort"]
	}
	if oneOf(m["pos_item_sort"], "saved", "name", "price_asc", "price_desc") {
		a.PosItemSort = m["pos_item_sort"]
	}
	return a, nil
}

// SaveAppearance validates each enum like PUT /api/settings/:key
// (main/routes/settings.ts:2734-2746).
func SaveAppearance(a Appearance) (Appearance, error) {
	if !oneOf(a.ThemeMode, "light", "dark", "system") {
		return Appearance{}, fmt.Errorf("theme_mode must be light, dark or system")
	}
	if a.OrdersLayout != "split" && a.OrdersLayout != "cards" {
		return Appearance{}, fmt.Errorf(`orders_layout must be "split" or "cards"`)
	}
	if a.PosCategorySort != "saved" && a.PosCategorySort != "name" {
		return Appearance{}, fmt.Errorf(`pos_category_sort must be "saved" or "name"`)
	}
	if !oneOf(a.PosItemSort, "saved", "name", "price_asc", "price_desc") {
		return Appearance{}, fmt.Errorf(`pos_item_sort must be "saved", "name", "price_asc" or "price_desc"`)
	}
	err := writeKeys(map[string]string{
		"theme_mode":        a.ThemeMode,
		"orders_layout":     a.OrdersLayout,
		"pos_category_sort": a.PosCategorySort,
		"pos_item_sort":     a.PosItemSort,
	})
	if err != nil {
		return Appearance{}, err
	}
	return GetAppearance()
}

// ─── Store details: order numbering and business day (GeneralSettingsTab.tsx) ─

type OrderFlow struct {
	OrderNumberPrefix              string `json:"orderNumberPrefix"`
	OrderNumberIncludeDate         bool   `json:"orderNumberIncludeDate"`
	OrderNumberResetDaily          bool   `json:"orderNumberResetDaily"`
	InvoiceNumberPrefix            string `json:"invoiceNumberPrefix"`
	InvoiceNumberIncludePeriod     bool   `json:"invoiceNumberIncludePeriod"`
	InvoiceNumberResetPeriod       string `json:"invoiceNumberResetPeriod"`
	InvoiceFinancialYearStartMonth int    `json:"invoiceFinancialYearStartMonth"`
	InvoiceFinancialYearStartDay   int    `json:"invoiceFinancialYearStartDay"`
	BusinessDayStartTime           string `json:"businessDayStartTime"`
}

var (
	numberPrefixPattern = regexp.MustCompile(`^[A-Za-z0-9]{0,12}$`)
	dayStartPattern     = regexp.MustCompile(`^(0[0-9]|1[01]):[0-5][0-9]$`)
)

// GetOrderFlow reads order and invoice numbering (main/routes/settings.ts:1010)
// and the business day start (main/routes/settings.ts:283).
func GetOrderFlow() (OrderFlow, error) {
	m, err := readMap()
	if err != nil {
		return OrderFlow{}, err
	}
	o := OrderFlow{
		OrderNumberPrefix:              store.FirstNonEmpty(m["order_number_prefix"], "ORD"),
		OrderNumberResetDaily:          m["order_number_reset_daily"] != "false",
		InvoiceNumberPrefix:            store.FirstNonEmpty(m["invoice_number_prefix"], "INV"),
		InvoiceNumberResetPeriod:       m["invoice_number_reset_period"],
		InvoiceFinancialYearStartMonth: 4,
		InvoiceFinancialYearStartDay:   1,
		BusinessDayStartTime:           store.FirstNonEmpty(m["business_day_start_time"], "00:00"),
	}
	if !oneOf(o.InvoiceNumberResetPeriod, "never", "daily", "monthly", "financial_year") {
		o.InvoiceNumberResetPeriod = "daily"
	}
	// A series that restarts every day or period must carry its date or period
	// (main/db.ts:12161-12168).
	o.OrderNumberIncludeDate = m["order_number_include_date"] != "false" || o.OrderNumberResetDaily
	o.InvoiceNumberIncludePeriod = m["invoice_number_include_period"] != "false" || o.InvoiceNumberResetPeriod != "never"
	if v, err := strconv.Atoi(m["invoice_financial_year_start_month"]); err == nil && v >= 1 && v <= 12 {
		o.InvoiceFinancialYearStartMonth = v
	}
	if v, err := strconv.Atoi(m["invoice_financial_year_start_day"]); err == nil && v >= 1 && v <= 31 {
		o.InvoiceFinancialYearStartDay = v
	}
	if !dayStartPattern.MatchString(o.BusinessDayStartTime) {
		o.BusinessDayStartTime = "00:00"
	}
	return o, nil
}

// SaveOrderFlow validates like PUT /api/settings/order-numbering
// (main/routes/settings.ts:1073-1117) and PUT /api/settings/business
// (main/routes/settings.ts:464-470), then stores the effective date flags.
func SaveOrderFlow(o OrderFlow) (OrderFlow, error) {
	if !numberPrefixPattern.MatchString(o.OrderNumberPrefix) {
		return OrderFlow{}, fmt.Errorf("order_number_prefix must be up to 12 letters and numbers only")
	}
	if !numberPrefixPattern.MatchString(o.InvoiceNumberPrefix) {
		return OrderFlow{}, fmt.Errorf("invoice_number_prefix must be up to 12 letters and numbers only")
	}
	if !oneOf(o.InvoiceNumberResetPeriod, "never", "daily", "monthly", "financial_year") {
		return OrderFlow{}, fmt.Errorf("invoice_number_reset_period must be one of never, daily, monthly, financial_year")
	}
	if o.InvoiceFinancialYearStartMonth < 1 || o.InvoiceFinancialYearStartMonth > 12 {
		return OrderFlow{}, fmt.Errorf("invoice_financial_year_start_month must be a whole number between 1 and 12")
	}
	if o.InvoiceFinancialYearStartDay < 1 || o.InvoiceFinancialYearStartDay > 31 {
		return OrderFlow{}, fmt.Errorf("invoice_financial_year_start_day must be a whole number between 1 and 31")
	}
	dayStart := strings.TrimSpace(o.BusinessDayStartTime)
	if !dayStartPattern.MatchString(dayStart) {
		return OrderFlow{}, fmt.Errorf("Invalid business_day_start_time format (must be HH:mm between 00:00 and 11:59)")
	}
	includeDate := o.OrderNumberIncludeDate || o.OrderNumberResetDaily
	includePeriod := o.InvoiceNumberIncludePeriod || o.InvoiceNumberResetPeriod != "never"
	err := writeKeys(map[string]string{
		"order_number_prefix":                o.OrderNumberPrefix,
		"order_number_include_date":          boolString(includeDate),
		"order_number_reset_daily":           boolString(o.OrderNumberResetDaily),
		"invoice_number_prefix":              o.InvoiceNumberPrefix,
		"invoice_number_include_period":      boolString(includePeriod),
		"invoice_number_reset_period":        o.InvoiceNumberResetPeriod,
		"invoice_financial_year_start_month": strconv.Itoa(o.InvoiceFinancialYearStartMonth),
		"invoice_financial_year_start_day":   strconv.Itoa(o.InvoiceFinancialYearStartDay),
		"business_day_start_time":            dayStart,
	})
	if err != nil {
		return OrderFlow{}, err
	}
	return GetOrderFlow()
}

// ─── POS workflow (PosWorkflowSettingsTab.tsx) ─────────────────────────────

type PosWorkflow struct {
	AutoLockMinutes        string `json:"autoLockMinutes"` // 0, 1, 5, 15, 30
	ScheduledOrdersEnabled bool   `json:"scheduledOrdersEnabled"`
	RefundManagerEnabled   bool   `json:"refundManagerEnabled"`
	RefundManagerWindow    string `json:"refundManagerWindow"` // 30m, 1h, 2h, 4h, same_business_day
}

var autoLockValues = []string{"0", "1", "5", "15", "30"}
var refundWindows = []string{"30m", "1h", "2h", "4h", "same_business_day"}

// GetPosWorkflow reads the settings of the POS tab (main/routes/settings.ts:207-222).
func GetPosWorkflow() (PosWorkflow, error) {
	m, err := readMap()
	if err != nil {
		return PosWorkflow{}, err
	}
	p := PosWorkflow{
		AutoLockMinutes:        "0",
		ScheduledOrdersEnabled: m["scheduled_orders_enabled"] == "true",
		RefundManagerEnabled:   m["refund_manager_enabled"] != "false",
		RefundManagerWindow:    store.FirstNonEmpty(m["refund_manager_window"], "1h"),
	}
	if oneOf(m["auto_lock_minutes"], autoLockValues...) {
		p.AutoLockMinutes = m["auto_lock_minutes"]
	}
	if !oneOf(p.RefundManagerWindow, refundWindows...) {
		p.RefundManagerWindow = "1h"
	}
	return p, nil
}

// SavePosWorkflow validates like PUT /api/settings/:key (main/routes/settings.ts:2747-2790).
// The refund policy keys stay owner-only.
func SavePosWorkflow(p PosWorkflow) (PosWorkflow, error) {
	if !oneOf(p.AutoLockMinutes, autoLockValues...) {
		return PosWorkflow{}, fmt.Errorf("auto_lock_minutes must be 0, 1, 5, 15, or 30")
	}
	if !oneOf(p.RefundManagerWindow, refundWindows...) {
		return PosWorkflow{}, fmt.Errorf("refund_manager_window must be 30m, 1h, 2h, 4h, or same_business_day")
	}
	err := writeKeys(map[string]string{
		"auto_lock_minutes":        p.AutoLockMinutes,
		"scheduled_orders_enabled": boolString(p.ScheduledOrdersEnabled),
		"refund_manager_enabled":   boolString(p.RefundManagerEnabled),
		"refund_manager_window":    p.RefundManagerWindow,
	})
	if err != nil {
		return PosWorkflow{}, err
	}
	return GetPosWorkflow()
}

// refundPolicyChanged reports whether a POS workflow save touches the two
// owner-only refund keys.
func refundPolicyChanged(p PosWorkflow) bool {
	cur, err := GetPosWorkflow()
	if err != nil {
		return true
	}
	return cur.RefundManagerEnabled != p.RefundManagerEnabled || cur.RefundManagerWindow != p.RefundManagerWindow
}

// ─── Discounts (DiscountsSettingsTab.tsx) ──────────────────────────────────

type Discounts struct {
	MaxPercentage    float64 `json:"maxPercentage"`
	MaxAmount        float64 `json:"maxAmount"`
	Mode             string  `json:"mode"` // percentage, flat, both, none
	RequiresApproval bool    `json:"requiresApproval"`
}

// GetDiscounts reads the discount limits with FloCafe's defaults
// (main/routes/settings.ts:713-719).
func GetDiscounts() (Discounts, error) {
	m, err := readMap()
	if err != nil {
		return Discounts{}, err
	}
	d := Discounts{MaxPercentage: 25, MaxAmount: 0, Mode: "percentage"}
	if v, err := strconv.ParseFloat(m["discount_max_percentage"], 64); err == nil {
		d.MaxPercentage = v
	}
	if v, err := strconv.ParseFloat(m["discount_max_amount"], 64); err == nil {
		d.MaxAmount = v
	}
	if oneOf(m["discount_mode"], "percentage", "flat", "both", "none") {
		d.Mode = m["discount_mode"]
	}
	d.RequiresApproval = m["discount_requires_approval"] == "true" || m["discount_requires_approval"] == "1"
	return d, nil
}

// SaveDiscounts validates like PUT /api/settings/discount (main/routes/settings.ts:735-771).
func SaveDiscounts(d Discounts) (Discounts, error) {
	if math.IsNaN(d.MaxPercentage) || math.IsInf(d.MaxPercentage, 0) || d.MaxPercentage < 1 || d.MaxPercentage > 100 {
		return Discounts{}, fmt.Errorf("discount_max_percentage must be a number between 1 and 100")
	}
	if math.IsNaN(d.MaxAmount) || math.IsInf(d.MaxAmount, 0) || d.MaxAmount < 0 || d.MaxAmount > 999999 {
		return Discounts{}, fmt.Errorf("discount_max_amount must be a number between 0 and 999999")
	}
	if !oneOf(d.Mode, "percentage", "flat", "both", "none") {
		return Discounts{}, fmt.Errorf(`discount_mode must be "percentage", "flat", "both", or "none"`)
	}
	num := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	err := writeKeys(map[string]string{
		"discount_max_percentage":    num(d.MaxPercentage),
		"discount_max_amount":        num(d.MaxAmount),
		"discount_mode":              d.Mode,
		"discount_requires_approval": boolString(d.RequiresApproval),
	})
	if err != nil {
		return Discounts{}, err
	}
	return GetDiscounts()
}

// ─── Privacy (PrivacySettingsTab.tsx) ──────────────────────────────────────

type Privacy struct {
	AnalyticsLevel     string `json:"analyticsLevel"` // full, anonymous, off
	DiagnosticsConsent bool   `json:"diagnosticsConsent"`
}

// GetPrivacy reads the sharing level the way readProductAnalyticsLevel does
// (main/services/posthog-identity.ts:97-103) and the diagnostics consent
// (main/db.ts:2621-2623).
func GetPrivacy() (Privacy, error) {
	m, err := readMap()
	if err != nil {
		return Privacy{}, err
	}
	level := "off"
	if m["telemetry_enabled"] == "true" {
		stored := m["product_analytics_level"]
		if stored == "full" {
			level = "full"
		} else if stored != "" || m["onboarding_completed"] == "true" {
			level = "anonymous"
		}
	}
	return Privacy{AnalyticsLevel: level, DiagnosticsConsent: m["diagnostics_consent"] != "false"}, nil
}

// SavePrivacy stores the sharing answer like saveAnswer
// (main/services/product-analytics-choice.ts:60-70): the level, telemetry_enabled
// and anonymous_data_consent together, plus the answer date.
func SavePrivacy(p Privacy) (Privacy, error) {
	if !oneOf(p.AnalyticsLevel, "full", "anonymous", "off") {
		return Privacy{}, fmt.Errorf(`level must be "full", "anonymous" or "off"`)
	}
	telemetry := "true"
	if p.AnalyticsLevel == "off" {
		telemetry = "false"
	}
	err := writeKeys(map[string]string{
		"product_analytics_level":       p.AnalyticsLevel,
		"telemetry_enabled":             telemetry,
		"anonymous_data_consent":        telemetry,
		"product_analytics_answered_at": store.NowDB(),
		"diagnostics_consent":           boolString(p.DiagnosticsConsent),
	})
	if err != nil {
		return Privacy{}, err
	}
	return GetPrivacy()
}

// ─── Loyalty (LoyaltySettingsTab.tsx) ──────────────────────────────────────

type Loyalty struct {
	LoyaltyEnabled        bool    `json:"loyaltyEnabled"`
	GlobalCashbackPercent float64 `json:"globalCashbackPercent"`
}

// GetLoyalty reads GET /api/settings/loyalty (main/routes/settings.ts:656-667).
func GetLoyalty() (Loyalty, error) {
	m, err := readMap()
	if err != nil {
		return Loyalty{}, err
	}
	l := Loyalty{LoyaltyEnabled: m["loyalty_enabled"] == "true" || m["loyalty_enabled"] == "1"}
	if v, err := strconv.ParseFloat(m["global_cashback_percent"], 64); err == nil && !math.IsNaN(v) && !math.IsInf(v, 0) {
		l.GlobalCashbackPercent = v
	}
	return l, nil
}

// SaveLoyalty validates like PUT /api/settings/loyalty (main/routes/settings.ts:670-703).
func SaveLoyalty(l Loyalty) (Loyalty, error) {
	if math.IsNaN(l.GlobalCashbackPercent) || math.IsInf(l.GlobalCashbackPercent, 0) || l.GlobalCashbackPercent < 0 || l.GlobalCashbackPercent > 100 {
		return Loyalty{}, fmt.Errorf("Global cashback percent must be a number between 0 and 100")
	}
	err := writeKeys(map[string]string{
		"loyalty_enabled":         boolString(l.LoyaltyEnabled),
		"global_cashback_percent": strconv.FormatFloat(l.GlobalCashbackPercent, 'f', -1, 64),
	})
	if err != nil {
		return Loyalty{}, err
	}
	return GetLoyalty()
}

// GlobalRateCandidates counts products that earn no loyalty, like
// GET /api/products/loyalty/global-rate-candidates (main/routes/products.ts:2453-2467).
func GlobalRateCandidates() (int, error) {
	db, err := store.OpenRead()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM products WHERE cb_percent = 0 AND deleted_at IS NULL`).Scan(&count)
	return count, err
}

// ApplyGlobalRate switches zero-rate products to the global rate, like
// POST /api/products/loyalty/apply-global-rate (main/routes/products.ts:2469-2495).
func ApplyGlobalRate() (int64, error) {
	db, err := store.Open()
	if err != nil {
		return 0, err
	}
	defer db.Close()
	res, err := db.Exec(`UPDATE products SET cb_percent = NULL, updated_at = ? WHERE cb_percent = 0 AND deleted_at IS NULL`, store.NowDB())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// ─── Guards ────────────────────────────────────────────────────────────────

func GetAppearanceAs(actorID string) (Appearance, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return Appearance{}, err
	}
	return GetAppearance()
}

func SaveAppearanceAs(actorID string, a Appearance) (Appearance, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return Appearance{}, err
	}
	return SaveAppearance(a)
}

func GetOrderFlowAs(actorID string) (OrderFlow, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return OrderFlow{}, err
	}
	return GetOrderFlow()
}

func SaveOrderFlowAs(actorID string, o OrderFlow) (OrderFlow, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return OrderFlow{}, err
	}
	return SaveOrderFlow(o)
}

func GetPosWorkflowAs(actorID string) (PosWorkflow, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return PosWorkflow{}, err
	}
	return GetPosWorkflow()
}

func SavePosWorkflowAs(actorID string, p PosWorkflow) (PosWorkflow, error) {
	a, err := perm.Require(actorID, "settings.manage")
	if err != nil {
		return PosWorkflow{}, err
	}
	if a.Role != "owner" && refundPolicyChanged(p) {
		return PosWorkflow{}, fmt.Errorf("Only the store owner can modify refund policy")
	}
	return SavePosWorkflow(p)
}

func GetDiscountsAs(actorID string) (Discounts, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return Discounts{}, err
	}
	return GetDiscounts()
}

func SaveDiscountsAs(actorID string, d Discounts) (Discounts, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return Discounts{}, err
	}
	return SaveDiscounts(d)
}

func GetPrivacyAs(actorID string) (Privacy, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return Privacy{}, err
	}
	return GetPrivacy()
}

func SavePrivacyAs(actorID string, p Privacy) (Privacy, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return Privacy{}, err
	}
	return SavePrivacy(p)
}

func GetLoyaltyAs(actorID string) (Loyalty, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return Loyalty{}, err
	}
	return GetLoyalty()
}

func SaveLoyaltyAs(actorID string, l Loyalty) (Loyalty, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return Loyalty{}, err
	}
	return SaveLoyalty(l)
}

func GlobalRateCandidatesAs(actorID string) (int, error) {
	if _, err := perm.Require(actorID, "catalog.manage"); err != nil {
		return 0, err
	}
	return GlobalRateCandidates()
}

func ApplyGlobalRateAs(actorID string) (int64, error) {
	if _, err := perm.Require(actorID, "catalog.manage"); err != nil {
		return 0, err
	}
	return ApplyGlobalRate()
}
