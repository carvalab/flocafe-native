package orders

import (
	"app/internal/testdb"
	"database/sql"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func copyDB(t *testing.T) string {
	t.Helper()
	dst := testdb.Copy(t)
	t.Setenv("FLO_PRINTER", "")
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	return dst
}

type fixture struct {
	OrderID   int64
	OrderNo   string
	BillID    int64
	CreatedAt string
}

func seed(t *testing.T, dbFile string, orderNo, status, createdAt string, total, tax, discount float64, paid bool) fixture {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	pending := "pending"
	if status == "completed" {
		pending = "served"
	}
	res, err := db.Exec(`INSERT INTO orders (order_number, table_id, type, status, subtotal, tax_amount,
		tax_breakdown, discount_amount, total, created_at, updated_at)
		VALUES (?, 'tbl-1c27b5d3', 'dine_in', ?, ?, ?, '[]', ?, ?, ?, ?)`,
		orderNo, status, total-discount, tax, discount, total, createdAt, createdAt)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	if _, err := db.Exec(`INSERT INTO order_items (order_id, product_id, product_name, product_sku,
		unit_price, quantity, subtotal, tax_amount, tax_type, discount_amount, total, status, created_at, updated_at)
		VALUES (?, 'prod-demo-butter-chicken', 'Butter Chicken', 'BC', 320, 2, 640, ?, 'none', 20, 640, ?, ?, ?)`,
		orderID, tax, pending, createdAt, createdAt); err != nil {
		t.Fatal(err)
	}
	billStatus, paidAmount, balance, details, paidAt := "unpaid", 0.0, total, "", any(nil)
	if paid {
		billStatus, paidAmount, balance = "paid", total, 0
		details = `[{"method":"cash","amount":` + strconv.FormatFloat(total, 'f', -1, 64) + `,"timestamp":"` + createdAt + `"}]`
		paidAt = createdAt
	}
	bres, err := db.Exec(`INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown,
		discount_amount, total, paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, '[]', ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		"INV-"+orderNo, orderID, total-discount, tax, discount, total, paidAmount, balance, billStatus, details, paidAt, createdAt, createdAt)
	if err != nil {
		t.Fatal(err)
	}
	billID, _ := bres.LastInsertId()
	return fixture{OrderID: orderID, OrderNo: orderNo, BillID: billID, CreatedAt: createdAt}
}

func TestListFiltersPagesAndShowsDetail(t *testing.T) {
	dbFile := copyDB(t)
	now := time.Now().UTC()
	recent := now.Format("2006-01-02 15:04:05")
	older := now.Add(-2 * time.Hour).Format("2006-01-02 15:04:05")
	ancient := now.AddDate(0, 0, -40).Format("2006-01-02 15:04:05")
	a := seed(t, dbFile, "ORD-A", "completed", recent, 640, 40, 100, true)
	b := seed(t, dbFile, "ORD-B", "pending", older, 250, 10, 0, false)
	seed(t, dbFile, "ORD-OLD", "completed", ancient, 320, 0, 0, true)

	start := now.AddDate(0, 0, -6).Format("2006-01-02")
	end := now.Format("2006-01-02")
	page, err := List(Filter{StartDate: start, EndDate: end, Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Orders) != 1 || page.Orders[0].ID != a.OrderID || page.NextCursor == "" {
		t.Fatalf("page 1 = %+v", page)
	}
	if page.Orders[0].Total != 640 || page.Orders[0].PaymentStatus != "paid" || page.Orders[0].BillID != a.BillID {
		t.Fatalf("row 1 = %+v", page.Orders[0])
	}
	page2, err := List(Filter{StartDate: start, EndDate: end, Limit: 1, Cursor: page.NextCursor})
	if err != nil {
		t.Fatal(err)
	}
	if len(page2.Orders) != 1 || page2.Orders[0].ID != b.OrderID || page2.NextCursor != "" {
		t.Fatalf("page 2 = %+v", page2)
	}

	todayPage, err := List(Filter{StartDate: "today"})
	if err != nil || len(todayPage.Orders) == 0 || todayPage.Orders[0].ID != a.OrderID {
		t.Fatalf("today preset = %+v err=%v", todayPage, err)
	}

	pending, err := List(Filter{StartDate: start, EndDate: end, Status: "pending"})
	if err != nil {
		t.Fatal(err)
	}
	if len(pending.Orders) != 1 || pending.Orders[0].ID != b.OrderID {
		t.Fatalf("status filter = %+v", pending.Orders)
	}
	byTable, err := List(Filter{StartDate: start, EndDate: end, TableID: "tbl-1c27b5d3"})
	if err != nil {
		t.Fatal(err)
	}
	if len(byTable.Orders) != 2 {
		t.Fatalf("table filter count = %d", len(byTable.Orders))
	}
	none, err := List(Filter{StartDate: start, EndDate: end, TableID: "missing"})
	if err != nil {
		t.Fatal(err)
	}
	if len(none.Orders) != 0 || none.Orders == nil {
		t.Fatalf("empty table filter = %+v", none.Orders)
	}

	d, err := Detail(a.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	if d.OrderNumber != "ORD-A" || d.Total != 640 || d.Bill.Status != "paid" || d.Bill.BillNumber != "INV-ORD-A" {
		t.Fatalf("detail = %+v", d)
	}
	if len(d.Items) != 1 || d.Items[0].ProductName != "Butter Chicken" || d.Items[0].Quantity != 2 || d.Items[0].Total != 640 {
		t.Fatalf("items = %+v", d.Items)
	}
}

func TestDetailPicksUnpaidBillLikeFloCafe(t *testing.T) {
	dbFile := copyDB(t)
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	a := seed(t, dbFile, "ORD-S", "completed", now, 640, 40, 0, true)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown,
		discount_amount, total, paid_amount, balance, payment_status, paid_at, created_at, updated_at)
		VALUES ('INV-ORD-S-2', ?, 320, 0, '[]', 0, 320, 0, 320, 'unpaid', NULL, ?, ?)`, a.OrderID, now, now); err != nil {
		t.Fatal(err)
	}
	db.Close()
	d, err := Detail(a.OrderID)
	if err != nil {
		t.Fatal(err)
	}
	if d.Bill.Status != "unpaid" || d.Bill.BillNumber != "INV-ORD-S-2" || d.Bill.Balance != 320 {
		t.Fatalf("detail bill = %+v, want first unpaid bill", d.Bill)
	}
	page, err := List(Filter{StartDate: "today"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Orders) == 0 || page.Orders[0].PaymentStatus != "unpaid" {
		t.Fatalf("list row = %+v, want unpaid primary bill", page.Orders)
	}
}

func TestReprintWritesTicketThroughExistingPath(t *testing.T) {
	dbFile := copyDB(t)
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	a := seed(t, dbFile, "ORD-R", "completed", now, 640, 40, 0, true)
	path, err := Reprint(a.BillID)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() == 0 {
		t.Fatalf("ticket file is empty: %s", path)
	}
	if want := "INV-ORD-R.bin"; filepath.Base(path) != want {
		t.Fatalf("ticket file = %s, want %s", path, want)
	}
}
