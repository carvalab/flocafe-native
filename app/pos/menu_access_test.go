package pos

import (
	"database/sql"
	"testing"

	"app/internal/testdb"
)

// main/services/menu-access.ts: a role or a person sells only the picked
// categories and what is under them, on every path that adds to an order.
func TestMenuAccessLimitsWhatStaffSell(t *testing.T) {
	const cashier = "user-demo-cashier"
	const refused = `"Cola" is not in the menu categories you can sell.`
	dbFile := testdb.Copy(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE users SET is_active = 1 WHERE id = ?`, cashier)
	exec(`UPDATE products SET name = 'Cola' WHERE id = 'prod-demo-cola'`)
	exec(`INSERT OR REPLACE INTO settings (key, value) VALUES ('kot_printing_enabled', 'true')`)
	menu := func(actor string) (categories, products int) {
		t.Helper()
		c, err := ListPosCategories(actor)
		if err != nil {
			t.Fatal(err)
		}
		p, err := ListPosProducts(actor)
		if err != nil {
			t.Fatal(err)
		}
		return len(c), len(p)
	}
	allCategories, allProducts := menu(cashier)
	item := func(id string) QuoteInput {
		return QuoteInput{OrderType: "takeaway", Items: []QuoteItem{{ProductID: id, Quantity: 1}}}
	}
	exec(`UPDATE categories SET parent_id = 'cat-demo-main' WHERE id = 'cat-demo-desserts'`)
	exec(`INSERT INTO role_menu_access VALUES ('cashier', 'selected', '["cat-demo-main"]', 'x')`)

	if c, p := menu(cashier); c != 2 || p != 4 {
		t.Fatalf("limited cashier sees %d categories and %d products, want 2 and 4", c, p)
	}
	if c, p := menu(testOwner); c != allCategories || p != allProducts {
		t.Fatalf("owner sees %d categories and %d products, want %d and %d", c, p, allCategories, allProducts)
	}
	if _, err := StartOrderAs(cashier, item("prod-demo-gulab-jamun"), "", ""); err != nil {
		t.Fatalf("a subcategory of a picked category was refused: %v", err)
	}
	open, err := StartOrderAs(testOwner, item("prod-demo-cola"), "", "")
	if err != nil {
		t.Fatalf("owner: %v", err)
	}
	var before, after int
	count := func(n *int) {
		if err := db.QueryRow(`SELECT (SELECT COUNT(*) FROM orders) + (SELECT COUNT(*) FROM order_items)`).Scan(n); err != nil {
			t.Fatal(err)
		}
	}
	count(&before)
	mixed := item("prod-demo-butter-chicken")
	mixed.Items = append(mixed.Items, QuoteItem{ProductID: "prod-demo-cola", Quantity: 1})
	_, errStart := StartOrderAs(cashier, mixed, "", "")
	_, errPay := CheckoutWithMethodAs(cashier, mixed, "", "", "cash", 0, 100000)
	_, errSend := SendToKitchenAs(cashier, mixed, "", "", 0)
	_, errAppend := SendToKitchenAs(cashier, mixed, "", "", open.OrderID)
	for path, err := range map[string]error{"start": errStart, "checkout": errPay, "send": errSend, "append": errAppend} {
		if err == nil || err.Error() != refused {
			t.Errorf("%s: err = %v, want %s", path, err, refused)
		}
	}
	if count(&after); after != before {
		t.Errorf("a refused sale left rows behind: %d, want %d", after, before)
	}

	// The person's own setting beats the role's.
	exec(`INSERT INTO user_menu_access VALUES (?, 'all', '[]', 'x')`, cashier)
	if _, err := StartOrderAs(cashier, item("prod-demo-cola"), "", ""); err != nil {
		t.Fatalf("own setting 'all': %v", err)
	}
	exec(`UPDATE user_menu_access SET mode = 'selected', category_ids = '["cat-demo-starters"]'`)
	if c, p := menu(cashier); c != 1 || p != 2 {
		t.Fatalf("own setting: %d categories and %d products, want 1 and 2", c, p)
	}
}
