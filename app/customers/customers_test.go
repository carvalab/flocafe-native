package customers

import (
	"app/internal/testdb"
	"database/sql"
	"strings"
	"testing"
)

func copyDB(t *testing.T) string {
	t.Helper()
	return testdb.Copy(t)
}

func TestCreateEditSearchCustomer(t *testing.T) {
	dbPath := copyDB(t)
	c, err := SaveCustomer(Input{
		Name: "  Priya Sharma ", Phone: "+91 90000 00001", Email: "priya@example.com",
		Address: "12 Market Road", Notes: "no nuts",
	})
	if err != nil {
		t.Fatal(err)
	}
	if c.ID == "" || c.Name != "Priya Sharma" || c.Phone != "+919000000001" ||
		c.CountryCode != "+91" || c.Email != "priya@example.com" || !c.Active {
		t.Fatalf("created = %+v", c)
	}
	// Duplicate phone (same digits in another format) is refused like FloCafe.
	if _, err := SaveCustomer(Input{Name: "Other", Phone: "+91 90000 00001"}); err == nil ||
		!strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate phone err = %v", err)
	}
	if _, err := SaveCustomer(Input{Name: "Rahul Verma", Phone: "9123456780"}); err != nil {
		t.Fatalf("national phone with IN default: %v", err)
	}

	list, err := ListCustomers("priya")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].ID != c.ID || list[0].Phone != "+919000000001" {
		t.Fatalf("search name = %+v", list)
	}
	byPhone, err := ListCustomers("90000 00001")
	if err != nil {
		t.Fatal(err)
	}
	if len(byPhone) != 1 || byPhone[0].ID != c.ID {
		t.Fatalf("search phone = %+v", byPhone)
	}

	updated, err := SaveCustomer(Input{
		ID: c.ID, Name: "Priya S", Phone: "+91 90000 00002", Email: "priya.s@example.com",
		Address: "14 Market Road", Notes: "",
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "Priya S" || updated.Phone != "+919000000002" || updated.Address != "14 Market Road" {
		t.Fatalf("updated = %+v", updated)
	}
	old, err := ListCustomers("Priya Sharma")
	if err != nil || len(old) != 0 {
		t.Fatalf("old name search = %+v err=%v", old, err)
	}

	// Detail: stats, wallet balance and recent orders.
	db, err := sql.Open("sqlite3", "file:"+dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO orders (id, order_number, type, status, customer_id, total, created_at)
		VALUES (5001, 'ORD-5001', 'dine_in', 'completed', ?, 250, '2026-12-15 10:00:00')`, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO loyalty_ledger (customer_id, type, amount, created_at)
		VALUES (?, 'credit', 50, '2026-12-15 10:00:00'), (?, 'debit', 20, '2026-12-15 11:00:00')`, c.ID, c.ID); err != nil {
		t.Fatal(err)
	}
	db.Close()
	detail, err := GetCustomer(c.ID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Visits != 1 || detail.TotalSpent != 250 || detail.WalletBalance != 30 || len(detail.RecentOrders) != 1 {
		t.Fatalf("detail = %+v", detail)
	}
	if detail.RecentOrders[0].OrderNumber != "ORD-5001" || detail.RecentOrders[0].Total != 250 {
		t.Fatalf("recent orders = %+v", detail.RecentOrders)
	}
}

func TestCustomerValidation(t *testing.T) {
	copyDB(t)
	if _, err := SaveCustomer(Input{Name: "  "}); err == nil {
		t.Fatal("expected name error")
	}
	if _, err := SaveCustomer(Input{Name: "A", Phone: "12"}); err == nil {
		t.Fatal("expected invalid phone error")
	}
	if _, err := SaveCustomer(Input{Name: "A", Address: strings.Repeat("x", 301)}); err == nil ||
		!strings.Contains(err.Error(), "maximum length of 300") {
		t.Fatalf("long address err = %v", err)
	}
	if _, err := SaveCustomer(Input{ID: "nope", Name: "A"}); err == nil {
		t.Fatal("expected not found error")
	}
	if _, err := GetCustomer("nope"); err == nil {
		t.Fatal("expected detail not found error")
	}
	c, err := SaveCustomer(Input{Name: "Temp Person", Phone: "+91 90000 00009"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveCustomer(Input{Name: "Bad Edit", Phone: "12", ID: c.ID}); err == nil {
		t.Fatal("expected invalid phone on update")
	}
}
