package settings

import (
	"strings"
	"testing"

	"app/store"
)

const (
	ownerID   = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"
	managerID = "user-demo-manager"
)

// activateManager turns on the demo manager row; the demo store seeds it inactive.
func activateManager(t *testing.T) {
	t.Helper()
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE users SET is_active = 1 WHERE id = ?`, managerID); err != nil {
		t.Fatal(err)
	}
}

func TestAppearanceDefaultsAndRoundTrip(t *testing.T) {
	copyDB(t)
	got, err := GetAppearance()
	if err != nil {
		t.Fatal(err)
	}
	want := Appearance{ThemeMode: "system", OrdersLayout: "split", PosCategorySort: "saved", PosItemSort: "saved"}
	if got != want {
		t.Fatalf("defaults = %+v, want %+v", got, want)
	}
	saved, err := SaveAppearanceAs(ownerID, Appearance{
		ThemeMode: "dark", OrdersLayout: "cards", PosCategorySort: "name", PosItemSort: "price_asc",
	})
	if err != nil {
		t.Fatal(err)
	}
	if saved.ThemeMode != "dark" || saved.OrdersLayout != "cards" || saved.PosCategorySort != "name" || saved.PosItemSort != "price_asc" {
		t.Fatalf("saved = %+v", saved)
	}
}

func TestAppearanceRejectsBadEnums(t *testing.T) {
	copyDB(t)
	bad := []Appearance{
		{ThemeMode: "blue", OrdersLayout: "split", PosCategorySort: "saved", PosItemSort: "saved"},
		{ThemeMode: "dark", OrdersLayout: "grid", PosCategorySort: "saved", PosItemSort: "saved"},
		{ThemeMode: "dark", OrdersLayout: "split", PosCategorySort: "price", PosItemSort: "saved"},
		{ThemeMode: "dark", OrdersLayout: "split", PosCategorySort: "saved", PosItemSort: "cheap"},
	}
	for _, a := range bad {
		if _, err := SaveAppearance(a); err == nil {
			t.Errorf("SaveAppearance(%+v) accepted a bad enum", a)
		}
	}
}

func TestAppearanceSaveNeedsSettingsManage(t *testing.T) {
	copyDB(t)
	activateManager(t)
	if _, err := SaveAppearanceAs("user-demo-chef", Appearance{ThemeMode: "dark", OrdersLayout: "split", PosCategorySort: "saved", PosItemSort: "saved"}); err == nil {
		t.Fatal("chef saved appearance settings")
	}
}

func TestOrderFlowDefaultsAndEffectiveDateFlags(t *testing.T) {
	copyDB(t)
	got, err := GetOrderFlow()
	if err != nil {
		t.Fatal(err)
	}
	if got.OrderNumberPrefix != "ORD" || got.InvoiceNumberPrefix != "INV" ||
		got.InvoiceNumberResetPeriod != "daily" || got.BusinessDayStartTime != "00:00" ||
		!got.OrderNumberResetDaily || !got.OrderNumberIncludeDate || !got.InvoiceNumberIncludePeriod {
		t.Fatalf("defaults = %+v", got)
	}
	// A series that restarts daily must keep its date even when the user turns it off.
	saved, err := SaveOrderFlow(OrderFlow{
		OrderNumberPrefix: "A1", OrderNumberResetDaily: true, OrderNumberIncludeDate: false,
		InvoiceNumberPrefix: "B2", InvoiceNumberResetPeriod: "daily", InvoiceNumberIncludePeriod: false,
		InvoiceFinancialYearStartMonth: 7, InvoiceFinancialYearStartDay: 1, BusinessDayStartTime: "04:30",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !saved.OrderNumberIncludeDate || !saved.InvoiceNumberIncludePeriod {
		t.Fatalf("effective date flags = %+v, want both true", saved)
	}
	if saved.OrderNumberPrefix != "A1" || saved.InvoiceNumberPrefix != "B2" || saved.BusinessDayStartTime != "04:30" {
		t.Fatalf("saved = %+v", saved)
	}
}

func TestOrderFlowRejectsBadValues(t *testing.T) {
	copyDB(t)
	good := OrderFlow{
		OrderNumberPrefix: "ORD", OrderNumberResetDaily: true, InvoiceNumberPrefix: "INV",
		InvoiceNumberResetPeriod: "daily", InvoiceNumberIncludePeriod: true,
		InvoiceFinancialYearStartMonth: 4, InvoiceFinancialYearStartDay: 1, BusinessDayStartTime: "00:00",
	}
	cases := []struct {
		name string
		edit func(*OrderFlow)
		want string
	}{
		{"order prefix", func(o *OrderFlow) { o.OrderNumberPrefix = "A-1" }, "order_number_prefix"},
		{"invoice prefix", func(o *OrderFlow) { o.InvoiceNumberPrefix = strings.Repeat("X", 13) }, "invoice_number_prefix"},
		{"reset period", func(o *OrderFlow) { o.InvoiceNumberResetPeriod = "weekly" }, "invoice_number_reset_period"},
		{"month", func(o *OrderFlow) { o.InvoiceFinancialYearStartMonth = 13 }, "invoice_financial_year_start_month"},
		{"day", func(o *OrderFlow) { o.InvoiceFinancialYearStartDay = 0 }, "invoice_financial_year_start_day"},
		{"day start", func(o *OrderFlow) { o.BusinessDayStartTime = "12:00" }, "business_day_start_time"},
	}
	for _, tc := range cases {
		o := good
		tc.edit(&o)
		_, err := SaveOrderFlow(o)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want mention of %s", tc.name, err, tc.want)
		}
	}
}

func TestPosWorkflowRefundPolicyIsOwnerOnly(t *testing.T) {
	copyDB(t)
	activateManager(t)
	cur, err := GetPosWorkflow()
	if err != nil {
		t.Fatal(err)
	}
	if cur.AutoLockMinutes != "0" || !cur.RefundManagerEnabled || cur.RefundManagerWindow != "1h" {
		t.Fatalf("defaults = %+v", cur)
	}
	// A manager may change auto-lock but not the refund policy.
	next := cur
	next.AutoLockMinutes = "5"
	if _, err := SavePosWorkflowAs(managerID, next); err != nil {
		t.Fatalf("manager auto-lock: %v", err)
	}
	next.RefundManagerEnabled = false
	if _, err := SavePosWorkflowAs(managerID, next); err == nil {
		t.Fatal("manager changed the refund policy")
	}
	if _, err := SavePosWorkflowAs(ownerID, next); err != nil {
		t.Fatalf("owner refund policy: %v", err)
	}
}

func TestPosWorkflowRejectsBadValues(t *testing.T) {
	copyDB(t)
	cur, _ := GetPosWorkflow()
	badMinutes := cur
	badMinutes.AutoLockMinutes = "7"
	if _, err := SavePosWorkflow(badMinutes); err == nil {
		t.Error("auto_lock_minutes 7 accepted")
	}
	badWindow := cur
	badWindow.RefundManagerWindow = "1d"
	if _, err := SavePosWorkflow(badWindow); err == nil {
		t.Error("refund_manager_window 1d accepted")
	}
}

func TestDiscountsRoundTripAndLimits(t *testing.T) {
	copyDB(t)
	got, err := GetDiscounts()
	if err != nil {
		t.Fatal(err)
	}
	if got.MaxPercentage != 25 || got.MaxAmount != 0 || got.Mode != "percentage" || got.RequiresApproval {
		t.Fatalf("defaults = %+v", got)
	}
	saved, err := SaveDiscounts(Discounts{MaxPercentage: 40, MaxAmount: 1500, Mode: "both", RequiresApproval: true})
	if err != nil {
		t.Fatal(err)
	}
	if saved.MaxPercentage != 40 || saved.MaxAmount != 1500 || saved.Mode != "both" || !saved.RequiresApproval {
		t.Fatalf("saved = %+v", saved)
	}
	for _, d := range []Discounts{
		{MaxPercentage: 0, MaxAmount: 0, Mode: "both"},
		{MaxPercentage: 101, MaxAmount: 0, Mode: "both"},
		{MaxPercentage: 25, MaxAmount: -1, Mode: "both"},
		{MaxPercentage: 25, MaxAmount: 0, Mode: "free"},
	} {
		if _, err := SaveDiscounts(d); err == nil {
			t.Errorf("SaveDiscounts(%+v) accepted bad values", d)
		}
	}
}

func TestPrivacyRoundTripWritesConsentKeys(t *testing.T) {
	copyDB(t)
	got, err := GetPrivacy()
	if err != nil {
		t.Fatal(err)
	}
	// The demo store enabled telemetry and finished onboarding, so FloCafe
	// reads the sharing level as anonymous until the owner chooses.
	if got.AnalyticsLevel != "anonymous" {
		t.Fatalf("default level = %q, want anonymous", got.AnalyticsLevel)
	}
	saved, err := SavePrivacy(Privacy{AnalyticsLevel: "anonymous", DiagnosticsConsent: true})
	if err != nil {
		t.Fatal(err)
	}
	if saved.AnalyticsLevel != "anonymous" || !saved.DiagnosticsConsent {
		t.Fatalf("saved = %+v", saved)
	}
	m, err := readMap()
	if err != nil {
		t.Fatal(err)
	}
	if m["product_analytics_level"] != "anonymous" || m["telemetry_enabled"] != "true" ||
		m["anonymous_data_consent"] != "true" || m["product_analytics_answered_at"] == "" {
		t.Fatalf("settings rows = %v", m)
	}
	if _, err := SavePrivacy(Privacy{AnalyticsLevel: "off", DiagnosticsConsent: false}); err != nil {
		t.Fatal(err)
	}
	m, _ = readMap()
	if m["telemetry_enabled"] != "false" || m["anonymous_data_consent"] != "false" || m["diagnostics_consent"] != "false" {
		t.Fatalf("off rows = %v", m)
	}
	if _, err := SavePrivacy(Privacy{AnalyticsLevel: "fullish"}); err == nil {
		t.Error("bad analytics level accepted")
	}
}

func TestCountersOwnerOnlyAndToggle(t *testing.T) {
	copyDB(t)
	activateManager(t)
	st, err := GetCounters()
	if err != nil {
		t.Fatal(err)
	}
	if st.Enabled || !st.Supported || len(st.Counters) != 0 {
		t.Fatalf("initial state = %+v", st)
	}
	if _, err := SetMultiCounterAs(managerID, true); err == nil {
		t.Fatal("manager toggled multi-counter")
	}
	st, err = SetMultiCounterAs(ownerID, true)
	if err != nil || !st.Enabled {
		t.Fatalf("owner toggle: %+v %v", st, err)
	}
	st, err = SaveCounterAs(ownerID, Counter{Name: "Counter 1", Role: "ordering", IsActive: true, SortOrder: 10})
	if err != nil || len(st.Counters) != 1 || st.Counters[0].ID == "" {
		t.Fatalf("create = %+v %v", st, err)
	}
	c := st.Counters[0]
	c.Name = "Till 1"
	c.Role = "combined"
	st, err = SaveCounterAs(ownerID, c)
	if err != nil || st.Counters[0].Name != "Till 1" || st.Counters[0].Role != "combined" {
		t.Fatalf("update = %+v %v", st, err)
	}
	if _, err := SaveCounterAs(ownerID, Counter{Name: " ", Role: "ordering"}); err == nil {
		t.Error("blank counter name accepted")
	}
	if _, err := SaveCounterAs(ownerID, Counter{Name: "X", Role: "cashier"}); err == nil {
		t.Error("bad counter role accepted")
	}
	if _, err := SaveCounterAs(managerID, Counter{Name: "Nope", Role: "ordering"}); err == nil {
		t.Fatal("manager created a counter")
	}
	st, err = DeleteCounterAs(ownerID, c.ID)
	if err != nil || len(st.Counters) != 0 {
		t.Fatalf("delete = %+v %v", st, err)
	}
	if err := DeleteCounter(c.ID); err == nil {
		t.Error("deleting a missing counter did not fail")
	}
}

func TestLoyaltyDefaultsAndRoundTrip(t *testing.T) {
	copyDB(t)
	got, err := GetLoyalty()
	if err != nil {
		t.Fatal(err)
	}
	if !got.LoyaltyEnabled || got.GlobalCashbackPercent != 0 {
		t.Fatalf("defaults = %+v", got)
	}
	saved, err := SaveLoyalty(Loyalty{LoyaltyEnabled: false, GlobalCashbackPercent: 7.5})
	if err != nil {
		t.Fatal(err)
	}
	if saved.LoyaltyEnabled || saved.GlobalCashbackPercent != 7.5 {
		t.Fatalf("saved = %+v", saved)
	}
	m, err := readMap()
	if err != nil {
		t.Fatal(err)
	}
	if m["loyalty_enabled"] != "false" || m["global_cashback_percent"] != "7.5" {
		t.Fatalf("settings rows = %v", m)
	}
	if _, err := SaveLoyalty(Loyalty{LoyaltyEnabled: true, GlobalCashbackPercent: 100.1}); err == nil ||
		!strings.Contains(err.Error(), "between 0 and 100") {
		t.Fatalf("100.1 err = %v", err)
	}
	if _, err := SaveLoyalty(Loyalty{LoyaltyEnabled: true, GlobalCashbackPercent: -1}); err == nil {
		t.Fatal("-1 percent accepted")
	}
}

func TestLoyaltyApplyGlobalRateUsesCatalogManage(t *testing.T) {
	copyDB(t)
	activateManager(t)
	n, err := GlobalRateCandidates()
	if err != nil {
		t.Fatal(err)
	}
	if n != 8 {
		t.Fatalf("candidates = %d, want 8 zero-rate demo products", n)
	}
	if _, err := ApplyGlobalRateAs("user-demo-chef"); err == nil {
		t.Fatal("chef applied the global rate without catalog.manage")
	}
	updated, err := ApplyGlobalRateAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if updated != 8 {
		t.Fatalf("updated = %d, want 8", updated)
	}
	n, _ = GlobalRateCandidates()
	if n != 0 {
		t.Fatalf("candidates after apply = %d, want 0", n)
	}
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var nulls int
	if err := db.QueryRow(`SELECT COUNT(*) FROM products WHERE cb_percent IS NULL`).Scan(&nulls); err != nil {
		t.Fatal(err)
	}
	if nulls != 8 {
		t.Fatalf("null cb_percent rows = %d, want 8", nulls)
	}
}
