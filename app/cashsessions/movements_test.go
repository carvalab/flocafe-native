package cashsessions_test

import (
	"database/sql"
	"strings"
	"testing"
	"time"

	"app/cashsessions"
	"app/pos"
)

func tenantToday(t *testing.T, dbFile string) string {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var tz string
	_ = db.QueryRow(`SELECT value FROM settings WHERE key = 'timezone'`).Scan(&tz)
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	return time.Now().In(loc).Format("2006-01-02")
}

// FloCafe main/routes/cash-closures.ts:1198,1337: pay-in, pay-out and safe
// drop count in expected cash and a void with a reason removes the movement.
func TestCashDrawerMovementsAndVoid(t *testing.T) {
	dbFile := copyDB(t)
	today := tenantToday(t, dbFile)
	session, err := cashsessions.Open(ownerID, 100000)
	if err != nil {
		t.Fatal(err)
	}
	out, err := cashsessions.RecordMovement(ownerID, today, "pay_out", 2500, "Milk delivery", 0)
	if err != nil {
		t.Fatal(err)
	}
	if out.CashSessionID == nil || *out.CashSessionID != session.ID {
		t.Fatalf("movement session = %v, want %d", out.CashSessionID, session.ID)
	}
	if out.Reason == nil || *out.Reason != "Milk delivery" || out.CreatedByName == nil || *out.CreatedByName == "" {
		t.Fatalf("movement row = %+v", out)
	}
	if _, err := cashsessions.RecordMovement(ownerID, today, "pay_in", 5000, "float top up", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := cashsessions.RecordMovement(ownerID, today, "safe_drop", 10000, "evening safe", 0); err != nil {
		t.Fatal(err)
	}
	current, err := cashsessions.Current(ownerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	// 100000 float + 5000 pay-in - 2500 pay-out - 10000 safe drop.
	if current.ExpectedCashCents != 92500 {
		t.Fatalf("expected cash = %d, want 92500", current.ExpectedCashCents)
	}
	list, err := cashsessions.ListMovements(ownerID, today)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Movements) != 4 || list.Movements[0].MovementType != "safe_drop" {
		t.Fatalf("movements = %+v", list.Movements)
	}
	if _, err := cashsessions.RecordMovement(ownerID, today, "pay_in", 100, "   ", 0); err == nil ||
		!strings.Contains(err.Error(), "reason is required") {
		t.Fatalf("blank reason error = %v", err)
	}
	if _, err := cashsessions.RecordMovement(ownerID, today, "bogus", 100, "x", 0); err == nil {
		t.Fatal("expected invalid movement_type error")
	}
	if _, err := cashsessions.VoidMovement(ownerID, out.ID, " "); err == nil ||
		!strings.Contains(err.Error(), "reason is required") {
		t.Fatalf("void blank reason error = %v", err)
	}
	voided, err := cashsessions.VoidMovement(ownerID, out.ID, "wrong amount")
	if err != nil {
		t.Fatal(err)
	}
	if voided.VoidedAt == nil || voided.VoidReason == nil || *voided.VoidReason != "wrong amount" {
		t.Fatalf("voided = %+v", voided)
	}
	current, err = cashsessions.Current(ownerID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if current.ExpectedCashCents != 95000 {
		t.Fatalf("expected cash after void = %d, want 95000", current.ExpectedCashCents)
	}
	if _, err := cashsessions.VoidMovement(ownerID, out.ID, "again"); err == nil ||
		!strings.Contains(err.Error(), "already voided") {
		t.Fatalf("double void error = %v", err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO cash_closures (scope, business_date, period_start, period_end,
		opening_float_cents, expected_cash_cents, counted_cash_cents, variance_cents,
		gross_collected_cents, refunded_cents, net_collected_cents, bill_count, refund_count,
		z_number, closed_by)
		VALUES ('day', ?, ?, ?, 0, 0, 0, 0, 0, 0, 0, 0, 0, 99, ?)`,
		today, today+" 00:00:00", today+" 23:59:59", ownerID); err != nil {
		t.Fatal(err)
	}
	if _, err := cashsessions.RecordMovement(ownerID, today, "pay_in", 100, "late", 0); err == nil ||
		!strings.Contains(err.Error(), "This day is already closed") {
		t.Fatalf("closed day movement error = %v", err)
	}
	if _, err := cashsessions.VoidMovement(ownerID, out.ID+1, "late"); err == nil ||
		!strings.Contains(err.Error(), "This day is already closed") {
		t.Fatalf("closed day void error = %v", err)
	}
}

// FloCafe main/routes/cash-closures.ts:743,1092: a shift close stores the
// drawer movements, the per-staff sales and the tax components.
func TestCloseStoresSessionBreakdowns(t *testing.T) {
	dbFile := copyDB(t)
	today := tenantToday(t, dbFile)
	session, err := cashsessions.Open(ownerID, 100000)
	if err != nil {
		t.Fatal(err)
	}
	itemBreakdown := `[{"title":"GST","rate":10,"amount":36}]`
	created, err := pos.CreateOrderAs(ownerID, pos.CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", Subtotal: 360, TaxAmount: 36, Total: 396, PayableTotal: 396,
		TaxBreakdownJSON: `[[{"title":"GST","rate":10,"amount":36}]]`, TaxSnapshotJSON: "null",
		Items: []pos.OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken",
			UnitPrice: 360, Quantity: 1, Subtotal: 360, TaxAmount: 36, TaxBreakdownJSON: itemBreakdown,
			TaxType: "exclusive", Total: 396}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pos.PayBillAs(ownerID, created.BillID, 396); err != nil {
		t.Fatal(err)
	}
	if _, err := cashsessions.RecordMovement(ownerID, today, "pay_out", 2500, "Milk delivery", 0); err != nil {
		t.Fatal(err)
	}
	closed, err := cashsessions.Close(ownerID, session.ID, 135000, "day close")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var staffSales, taxComponents, movements, extras string
	if err := db.QueryRow(`SELECT staff_sales_json, tax_components_json, cash_movements_json, extras_json
		FROM cash_closures WHERE id = ?`, closed.ClosureID).Scan(&staffSales, &taxComponents, &movements, &extras); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(staffSales, `"revenue_cents":39600`) || !strings.Contains(staffSales, `"orderCount":1`) ||
		!strings.Contains(staffSales, `"name":"`) {
		t.Fatalf("staff_sales_json = %s", staffSales)
	}
	if !strings.Contains(taxComponents, `"title":"GST"`) || !strings.Contains(taxComponents, `"amount":36`) {
		t.Fatalf("tax_components_json = %s", taxComponents)
	}
	if !strings.Contains(movements, `"movement_type":"pay_out"`) || !strings.Contains(movements, `"reason":"Milk delivery"`) ||
		!strings.Contains(movements, `"movement_type":"opening_float"`) {
		t.Fatalf("cash_movements_json = %s", movements)
	}
	if extras == "" || extras == "{}" || !strings.Contains(extras, "salesByOrderType") {
		t.Fatalf("extras_json = %s", extras)
	}
}
