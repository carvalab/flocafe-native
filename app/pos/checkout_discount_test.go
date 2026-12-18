package pos

import (
	"database/sql"
	"os"
	"strings"
	"testing"

	"app/internal/testdb"
)

func setDiscountSettings(t *testing.T, values map[string]string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+os.Getenv("FLO_DB"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for k, v := range values {
		if _, err := db.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value`, k, v); err != nil {
			t.Fatal(err)
		}
	}
}

// FloCafe main/routes/orders.ts:5053,5098: the POS checkout enforces the saved
// discount mode, the maximum and the manager approval PIN.
func TestCheckoutEnforcesDiscountRules(t *testing.T) {
	dbFile := testdb.Copy(t)
	setDiscountSettings(t, map[string]string{
		"discount_mode": "percentage", "discount_max_percentage": "10",
	})
	t.Setenv("FLO_TICKET_DIR", t.TempDir())
	input := QuoteInput{
		Items:             []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1}},
		OrderType:         "takeaway",
		OrderDiscountType: "percentage", OrderDiscountValue: 25,
	}
	if _, err := QuoteOrderAs(testOwner, input); err == nil ||
		!strings.Contains(err.Error(), "exceeds maximum percentage of 10") {
		t.Fatalf("quote over limit error = %v", err)
	}
	if _, err := CheckoutWithMethodAs(testOwner, input, "", "", "cash", 0, 100000); err == nil ||
		!strings.Contains(err.Error(), "exceeds maximum percentage of 10") {
		t.Fatalf("checkout over limit error = %v", err)
	}
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM orders`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("refused checkout created %d orders", count)
	}
	setDiscountSettings(t, map[string]string{"discount_mode": "flat"})
	input.OrderDiscountType = "percentage"
	if _, err := QuoteOrderAs(testOwner, input); err == nil ||
		!strings.Contains(err.Error(), "Percentage discounts are disabled") {
		t.Fatalf("flat mode percentage error = %v", err)
	}
	setDiscountSettings(t, map[string]string{"discount_mode": "none"})
	if _, err := QuoteOrderAs(testOwner, input); err == nil ||
		!strings.Contains(err.Error(), "Discounts are disabled") {
		t.Fatalf("none mode error = %v", err)
	}
	setDiscountSettings(t, map[string]string{
		"discount_mode": "both", "discount_max_percentage": "25", "discount_requires_approval": "true",
	})
	okInput := QuoteInput{
		Items:             []QuoteItem{{ProductID: "prod-demo-butter-chicken", Quantity: 1}},
		OrderType:         "takeaway",
		OrderDiscountType: "percentage", OrderDiscountValue: 10,
	}
	if _, err := CheckoutWithMethodAs(testOwner, okInput, "", "", "cash", 0, 100000); err == nil ||
		!strings.Contains(err.Error(), "Manager PIN required for discounts") {
		t.Fatalf("checkout without approval PIN error = %v", err)
	}
	okInput.ManagerPIN = "0000"
	if _, err := CheckoutWithMethodAs(testOwner, okInput, "", "", "cash", 0, 100000); err == nil ||
		!strings.Contains(err.Error(), "Invalid manager PIN") {
		t.Fatalf("checkout with wrong PIN error = %v", err)
	}
	okInput.ManagerPIN = "1234"
	okInput.ApproverID = testOwner
	if _, err := CheckoutWithMethodAs(testOwner, okInput, "", "", "cash", 0, 100000); err != nil {
		t.Fatalf("checkout with approval PIN: %v", err)
	}
}
