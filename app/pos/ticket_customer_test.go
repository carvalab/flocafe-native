package pos

import (
	"os"
	"strings"
	"testing"

	"app/store"
)

// TicketBytes must print the customer name/phone and the large order number
// banner from the saved settings, like FloCafe document-classic.ts.
func TestTicketBytesIncludesCustomerAndOrderNumber(t *testing.T) {
	copyDB(t)
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT OR REPLACE INTO customers (id, name, phone, country_code, is_active, created_at, updated_at)
		VALUES ('cust-ticket-test', 'Asha Rao', '9876543210', '+91', 1, '2026-12-18 10:00:00', '2026-12-18 10:00:00')`); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"bill_show_customer_name", "bill_show_customer_phone"} {
		if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, 'true', '2026-12-18 10:00:00')
			ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key); err != nil {
			t.Fatal(err)
		}
	}
	created, err := CreateOrder(CreateOrderInput{
		TableID: "tbl-1c27b5d3", OrderType: "dine_in", CustomerID: "cust-ticket-test",
		Subtotal: 320, Total: 320, PayableTotal: 320,
		Items: []OrderItemInput{{ProductID: "prod-demo-butter-chicken", ProductName: "Butter Chicken",
			UnitPrice: 320, Quantity: 1, Subtotal: 320, Total: 320, TaxBreakdownJSON: "[]", TaxType: "none"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := PayBill(created.BillID, 320); err != nil {
		t.Fatal(err)
	}
	_, ticket, err := TicketBytes(created.BillID)
	if err != nil {
		t.Fatal(err)
	}
	text := string(ticket)
	for _, want := range []string{
		"Asha Rao",
		"+91 9876543210",
		"#" + created.OrderNumber,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("ticket missing %q:\n%s", want, text)
		}
	}
}

// The receipt printed at POS checkout must carry the same customer lines and
// order banner as a reprint, since both print the same bill in FloCafe.
func TestCheckoutTicketIncludesCustomerAndOrderNumber(t *testing.T) {
	copyDB(t)
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	db, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT OR REPLACE INTO customers (id, name, phone, country_code, is_active, created_at, updated_at)
		VALUES ('cust-ticket-test', 'Asha Rao', '9876543210', '+91', 1, '2026-12-18 10:00:00', '2026-12-18 10:00:00')`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	res, err := Checkout(QuoteInput{CustomerID: "cust-ticket-test",
		Items: []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1}}}, "tbl-1c27b5d3", "1", 1000)
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(res.TicketPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Asha Rao", "#" + res.OrderNumber} {
		if !strings.Contains(string(data), want) {
			t.Errorf("checkout ticket missing %q", want)
		}
	}
}
