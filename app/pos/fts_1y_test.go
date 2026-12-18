package pos

import (
	"database/sql"
	"os"
	"testing"
)

// FLO_FTS_DB names a writable copy of the 1-year v161 DB, whose FTS5 triggers
// run on every order insert; the test writes to it.
func TestCreateOrderOnV161WithFTS5Triggers(t *testing.T) {
	p := os.Getenv("FLO_FTS_DB")
	if p == "" {
		t.Skip("FLO_FTS_DB not set")
	}
	t.Setenv("FLO_DB", p)
	db, err := sql.Open("sqlite3", "file:"+p)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var productID, name, tableID string
	if err := db.QueryRow(`SELECT id, name FROM products WHERE is_active = 1 LIMIT 1`).Scan(&productID, &name); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT id FROM tables LIMIT 1`).Scan(&tableID); err != nil {
		t.Fatal(err)
	}
	created, err := CreateOrder(CreateOrderInput{
		TableID: tableID, OrderType: "dine_in", Subtotal: 100, Total: 100, PayableTotal: 100,
		Items: []OrderItemInput{{ProductID: productID, ProductName: name, UnitPrice: 100, Quantity: 1, Subtotal: 100, Total: 100, TaxBreakdownJSON: "[]", TaxType: "none"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var hits int
	if err := db.QueryRow(`SELECT count(*) FROM orders_search_fts WHERE orders_search_fts MATCH ?`, `"`+created.OrderNumber+`"`).Scan(&hits); err != nil {
		t.Fatal(err)
	}
	if hits != 1 {
		t.Fatalf("FTS hits for %s = %d", created.OrderNumber, hits)
	}
	t.Logf("order %s indexed", created.OrderNumber)
}
