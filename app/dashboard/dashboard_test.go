package dashboard

import (
	"app/internal/testdb"
	"database/sql"
	"math"
	"os"
	"strconv"
	"testing"
	"time"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func insertOrder(t *testing.T, db *sql.DB, orderNo, product string, qty int, unit, itemDiscount, tax, discount, total float64, method, at string) {
	t.Helper()
	subtotal := unit * float64(qty)
	res, err := db.Exec(`INSERT INTO orders (order_number, table_id, type, status, subtotal, tax_amount,
		tax_breakdown, discount_amount, total, created_at, updated_at)
		VALUES (?, 'tbl-1c27b5d3', 'dine_in', 'completed', ?, ?, '[]', ?, ?, ?, ?)`,
		orderNo, subtotal, tax, discount, total, at, at)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	if _, err := db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, product_sku,
		unit_price, quantity, subtotal, tax_amount, tax_type, discount_amount, total, status, created_at, updated_at)
		VALUES (?, ?, ?, '', ?, ?, ?, ?, 'none', ?, ?, 'served', ?, ?)`,
		orderID, "prod-"+product, product, unit, qty, subtotal, tax, itemDiscount, total, at, at); err != nil {
		t.Fatal(err)
	}
	details := `[{"method":"` + method + `","amount":` + strconv.FormatFloat(total, 'f', -1, 64) + `,"timestamp":"` + at + `"}]`
	if _, err := db.Exec(`INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown,
		discount_amount, total, paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, '[]', ?, ?, ?, 0, 'paid', ?, ?, ?, ?)`,
		"INV-"+orderNo, orderID, subtotal, tax, discount, total, total, details, at, at, at); err != nil {
		t.Fatal(err)
	}
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.000001 }

func TestTodayStatsMatchFloCafeDefinitions(t *testing.T) {
	copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	insertOrder(t, db, "ORD-1", "Butter Chicken", 2, 320, 20, 40, 100, 640, "cash", now)
	insertOrder(t, db, "ORD-2", "Paneer Tikka", 3, 80, 0, 10, 0, 250, "card", now)
	old := time.Now().UTC().AddDate(0, 0, -40).Format("2006-01-02 15:04:05")
	insertOrder(t, db, "ORD-3", "Butter Chicken", 5, 320, 0, 0, 0, 1600, "cash", old)

	s, err := Get("today", "")
	if err != nil {
		t.Fatal(err)
	}
	if s.OrdersCount != 2 || !near(s.OrdersTotal, 890) {
		t.Errorf("orders = %d %.2f, want 2 890", s.OrdersCount, s.OrdersTotal)
	}
	if s.PaidOrders != 2 || s.BillCount != 2 || !near(s.Gross, 890) || !near(s.Net, 890) || !near(s.Refunded, 0) {
		t.Errorf("collections = %+v", s)
	}
	if !near(s.AverageTicket, 445) {
		t.Errorf("average ticket = %.2f, want 445", s.AverageTicket)
	}
	if !near(s.Tax, 50) {
		t.Errorf("tax = %.2f, want 50", s.Tax)
	}
	if !near(s.Discounts, 120) {
		t.Errorf("discounts = %.2f, want 120", s.Discounts)
	}
	methods := map[string]float64{}
	for _, p := range s.Payments {
		methods[p.Method] = p.Total
	}
	if !near(methods["cash"], 640) || !near(methods["card"], 250) || len(methods) != 2 {
		t.Errorf("payments = %+v", s.Payments)
	}
	if len(s.TopProducts) != 2 || s.TopProducts[0].ProductName != "Paneer Tikka" || s.TopProducts[0].Quantity != 3 || s.TopProducts[1].ProductName != "Butter Chicken" {
		t.Errorf("top products = %+v", s.TopProducts)
	}
	if len(s.SalesByHour) != 24 {
		t.Fatalf("hours = %d, want 24", len(s.SalesByHour))
	}
	orders, sales := 0, 0.0
	best, bestCount := -1, 0
	for _, h := range s.SalesByHour {
		orders += h.Orders
		sales += h.Sales
		if h.Orders > bestCount {
			best, bestCount = h.Hour, h.Orders
		}
	}
	if orders != 2 || !near(sales, 890) || bestCount != 2 || best < 0 {
		t.Errorf("hourly orders=%d sales=%.2f best=%d/%d", orders, sales, best, bestCount)
	}
}

func TestRangeStatsAndEmptyRange(t *testing.T) {
	copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	day := "2026-10-15 12:00:00"
	insertOrder(t, db, "ORD-P", "Butter Chicken", 1, 320, 0, 20, 0, 320, "cash", day)

	s, err := Get("2026-10-01", "2026-10-31")
	if err != nil {
		t.Fatal(err)
	}
	if s.OrdersCount != 1 || !near(s.Gross, 320) || !near(s.Tax, 20) || s.StartDate != "2026-10-01" || s.EndDate != "2026-10-31" {
		t.Errorf("october stats = %+v", s)
	}
	empty, err := Get("2026-09-01", "2026-09-30")
	if err != nil {
		t.Fatal(err)
	}
	if empty.OrdersCount != 0 || empty.Gross != 0 || empty.Payments == nil || empty.TopProducts == nil || len(empty.SalesByHour) != 24 {
		t.Errorf("empty stats = %+v", empty)
	}
	week, err := Get("7d", "")
	if err != nil {
		t.Fatal(err)
	}
	if week.StartDate == "" || week.EndDate == "" || len(week.SalesByHour) != 24 {
		t.Errorf("7d stats = %+v", week)
	}
}
