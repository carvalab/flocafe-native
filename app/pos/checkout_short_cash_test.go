package pos

import (
	"database/sql"
	"os"
	"strings"
	"testing"
)

// A refused short-cash checkout must not leave a pending order on the table:
// the next tap on that table would open the orphan order.
func TestShortCashCheckoutCreatesNoOrder(t *testing.T) {
	copyDB(t)
	count := func() int {
		db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		var n int
		if err := db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before := count()
	_, err := Checkout(QuoteInput{Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1}}}, "tbl-1c27b5d3", "1", 100)
	if err == nil || !strings.Contains(err.Error(), "less than total") {
		t.Fatalf("short cash err = %v", err)
	}
	if after := count(); after != before {
		t.Fatalf("orders %d -> %d: a refused payment left an order", before, after)
	}
}
