package payments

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

func TestPaymentMethodLifecycle(t *testing.T) {
	dbFile := copyDB(t)

	if _, err := Save(MethodInput{Name: "   ", Active: true}); err == nil {
		t.Fatal("expected empty name error")
	}
	if _, err := Save(MethodInput{Name: strings.Repeat("a", 61), Active: true}); err == nil {
		t.Fatal("expected long name error")
	}
	for _, reserved := range []string{"cash", "Card", "wallet", "loyalty wallet"} {
		if _, err := Save(MethodInput{Name: reserved, Active: true}); err == nil {
			t.Fatalf("expected reserved name error for %q", reserved)
		}
	}

	m, err := Save(MethodInput{Name: "  Gift   Card  ", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if m.ID == 0 || m.Name != "Gift Card" || !m.Active || m.SortOrder <= 0 {
		t.Fatalf("method = %+v", m)
	}
	if _, err := Save(MethodInput{Name: "gift card", Active: true}); err == nil {
		t.Fatal("expected duplicate name error")
	}

	got, err := Save(MethodInput{ID: m.ID, Name: "Voucher", Active: false, SortOrder: 20})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != m.ID || got.Name != "Voucher" || got.Active || got.SortOrder != 20 {
		t.Fatalf("updated method = %+v", got)
	}

	temp, err := Save(MethodInput{Name: "Temp Card", Active: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := Delete(temp.ID); err != nil {
		t.Fatal(err)
	}

	// A method used by a bill cannot be deleted, like FloCafe.
	db, err := sql.Open("sqlite3", "file:"+dbFile+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	res, err := db.Exec(`INSERT INTO orders (order_number, type) VALUES ('ORD-PAYTEST', 'dine_in')`)
	if err != nil {
		t.Fatal(err)
	}
	orderID, _ := res.LastInsertId()
	details := `[{"method":"Voucher","payment_method_id":` + itoa(m.ID) + `,"amount":10}]`
	if _, err := db.Exec(`INSERT INTO bills (bill_number, order_id, total, payment_status, payment_details)
		VALUES ('INV-PAYTEST', ?, 10, 'paid', ?)`, orderID, details); err != nil {
		t.Fatal(err)
	}
	if err := Delete(m.ID); err == nil || !strings.Contains(err.Error(), "recorded payment") {
		t.Fatalf("delete used method error = %v", err)
	}
	list, err := List()
	if err != nil {
		t.Fatal(err)
	}
	foundUsed := false
	for _, item := range list {
		if item.ID == m.ID {
			foundUsed = true
			if item.UsageCount != 1 {
				t.Fatalf("usage count = %+v", item)
			}
		}
		if item.ID == temp.ID {
			t.Fatalf("deleted method still listed: %+v", list)
		}
	}
	if !foundUsed {
		t.Fatalf("new method missing from list = %+v", list)
	}
	if _, err := GetActive(m.ID); err == nil {
		t.Fatal("hidden method must not be active")
	}
	if _, err := Save(MethodInput{ID: m.ID, Name: "Voucher", Active: true, SortOrder: 20}); err != nil {
		t.Fatal(err)
	}
	active, err := GetActive(m.ID)
	if err != nil || active.Name != "Voucher" {
		t.Fatalf("active = %+v, err = %v", active, err)
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	if neg {
		digits = append([]byte{'-'}, digits...)
	}
	return string(digits)
}
