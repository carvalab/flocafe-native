package orders

import (
	"database/sql"
	"testing"
)

func TestSearchMatchesOrderNumberAndCustomer(t *testing.T) {
	dbFile := copyDB(t)
	a := seed(t, dbFile, "ORD-20261216-0101", "completed", "2026-12-16 10:00:00", 320, 0, 0, true)
	seed(t, dbFile, "ORD-20261216-0102", "pending", "2026-12-16 10:05:00", 250, 0, 0, false)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO customers (id, name, phone, created_at, updated_at) VALUES ('cust-search', 'Priya Sharma', '+91 90002 12345', '2026-12-16 09:00:00', '2026-12-16 09:00:00')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE orders SET customer_id = 'cust-search' WHERE id = ?`, a.OrderID); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		search string
		want   string
	}{
		{"0101", "ORD-20261216-0101"},
		{"ORD-20261216-0102", "ORD-20261216-0102"},
		{"priya", "ORD-20261216-0101"},
		{"9000212345", "ORD-20261216-0101"},
	}
	for _, c := range cases {
		page, err := Search(Filter{StartDate: "2026-12-16", Limit: 20}, c.search)
		if err != nil {
			t.Fatalf("search %q: %v", c.search, err)
		}
		if len(page.Orders) != 1 || page.Orders[0].OrderNumber != c.want {
			t.Fatalf("search %q = %+v, want %s", c.search, page.Orders, c.want)
		}
	}
	page, err := Search(Filter{StartDate: "2026-12-16", Limit: 20}, "no-such-order")
	if err != nil || len(page.Orders) != 0 {
		t.Fatalf("no-match search = %+v, %v", page.Orders, err)
	}
}
