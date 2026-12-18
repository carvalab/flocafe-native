package customers

import (
	"database/sql"
	"testing"
)

// Examples copied from FloCafe's own tests: tests/phone-validation.test.ts,
// tests/phone.test.ts, tests/issue-263-phone-normalization.test.ts,
// tests/phone-migration.test.ts and tests/phone-search-integration.test.ts.
func TestParsePhoneFloCafeExamples(t *testing.T) {
	cases := []struct {
		raw, country, e164, code string
		ok                       bool
	}{
		{"+919876543210", "IN", "+919876543210", "+91", true},
		{"9876543210", "IN", "+919876543210", "+91", true},
		{"+91 987-654-3210", "IN", "+919876543210", "+91", true},
		{"(408) 996-1010", "US", "+14089961010", "+1", true},
		{"+919876543210", "", "+919876543210", "+91", true},
		{"9876543210", "", "", "", false},
		{"1145678901", "AR", "+541145678901", "+54", true},
		{"+14155552671", "IN", "+14155552671", "+1", true},
		{"+1 650 253 0000", "IN", "+16502530000", "+1", true},
		{"+44 20 7946 0958", "IN", "+442079460958", "+44", true},
		{"+54 11 4321 0000", "AR", "+541143210000", "+54", true},
		{"+91 5555555555", "IN", "+915555555555", "+91", true},
		{"+6491570159", "IN", "+6491570159", "+64", true},
		{"12345", "IN", "", "", false},
		{"not-a-phone", "US", "", "", false},
		{"+1 555", "IN", "", "", false},
		{"123", "IN", "", "", false},
	}
	for _, c := range cases {
		e164, code, ok := parsePhone(c.raw, c.country)
		if ok != c.ok || e164 != c.e164 || code != c.code {
			t.Errorf("parsePhone(%q, %q) = (%q, %q, %v); want (%q, %q, %v)",
				c.raw, c.country, e164, code, ok, c.e164, c.code, c.ok)
		}
	}
	if got := stripDigits("+91 987-654-3210"); got != "919876543210" {
		t.Fatalf("stripDigits = %q", got)
	}
}

func TestCustomerPhoneSaveAndSearchMatchesFloCafe(t *testing.T) {
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`DELETE FROM customers`); err != nil {
		t.Fatal(err)
	}
	insert := `INSERT INTO customers (id, name, email, phone, country_code, is_active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, datetime('now'), datetime('now'))`
	rows := []struct {
		id, name, email, phone, code string
		active                       int
	}{
		{"ci-e164", "Anita E164", "", "+919876543210", "+91", 1},
		{"ci-local", "Anita Local", "", "9876543211", "+91", 1},
		{"ci-formatted", "Anita Pretty", "", "+91/987-654-3212", "+91", 1},
		{"ci-us", "Bob US", "", "+1 (555) 123-4567", "+1", 1},
		{"ci-ar", "Carlos AR", "", "+541143210000", "+54", 1},
		{"ci-inactive", "Inactive", "", "+911111111111", "+91", 0},
		{"ci-alice", "Alice Smith", "alice@example.com", "", "", 1},
		{"ci-digit-text", "Alice 2", "user2@example.com", "", "", 1},
	}
	for _, r := range rows {
		if _, err := db.Exec(insert, r.id, r.name, nullable(r.email), r.phone, nullable(r.code), r.active); err != nil {
			t.Fatal(err)
		}
	}
	find := func(search string, want ...string) {
		t.Helper()
		list, err := ListCustomers(search)
		if err != nil {
			t.Fatalf("search %q: %v", search, err)
		}
		got := map[string]bool{}
		for _, c := range list {
			got[c.ID] = true
		}
		if len(list) != len(want) {
			t.Fatalf("search %q returned %d rows %v; want %v", search, len(list), got, want)
		}
		for _, id := range want {
			if !got[id] {
				t.Fatalf("search %q missing %s; got %v", search, id, got)
			}
		}
	}
	find("9876543210", "ci-e164")
	find("919876543210", "ci-e164")
	find("+91 98765 43212", "ci-formatted")
	find("+1 (555) 123-4567", "ci-us")
	find("541143210000", "ci-ar")
	find("5551234567", "ci-us")
	find("15551234567", "ci-us")
	find("1111111111")
	find("anita", "ci-e164", "ci-local", "ci-formatted")
	find("Alice Smith", "ci-alice")
	find("alice@example.com", "ci-alice")
	find("Alice 2", "ci-digit-text")

	// FloCafe create rejects a phone that matches a legacy local row, but update
	// checks only the canonical digits (main/services/customer-writes.ts:218-233).
	if _, err := db.Exec(insert, "ci-legacy", "Legacy Row", nil, "9876543219", "+91", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveCustomer(Input{Name: "New Legacy Dupe", Phone: "9876543219"}); err == nil ||
		err.Error() != duplicatePhoneMessage {
		t.Fatalf("create duplicate legacy err = %v", err)
	}
	legacyUpdate, err := SaveCustomer(Input{Name: "Legacy Updater", Phone: "9123456790"})
	if err != nil {
		t.Fatal(err)
	}
	legacyUpdate, err = SaveCustomer(Input{ID: legacyUpdate.ID, Name: legacyUpdate.Name, Phone: "9876543219"})
	if err != nil || legacyUpdate.Phone != "+919876543219" {
		t.Fatalf("update to national copy = %+v err=%v", legacyUpdate, err)
	}

	// Trunk-zero search with a configured country (TH): FloCafe stores +66899123456.
	if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES ('country', 'TH', datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = 'TH', updated_at = excluded.updated_at`); err != nil {
		t.Fatal(err)
	}
	th, err := SaveCustomer(Input{Name: "Somchai TH", Phone: "+66899123456"})
	if err != nil {
		t.Fatal(err)
	}
	if th.Phone != "+66899123456" || th.CountryCode != "+66" {
		t.Fatalf("TH customer = %+v", th)
	}
	find("0899123456", th.ID)
	find("0899")
	find("899123", th.ID)
	find("0000", "ci-ar")

	// Save normalization and duplicate/clear/update rules from issue-263.
	if _, err := db.Exec(`UPDATE settings SET value = 'IN' WHERE key = 'country'`); err != nil {
		t.Fatal(err)
	}
	created, err := SaveCustomer(Input{Name: "Bob Smith", Phone: "9876543210"})
	if err == nil || err.Error() != duplicatePhoneMessage {
		t.Fatalf("duplicate phone err = %v", err)
	}
	_ = created
	bob, err := SaveCustomer(Input{Name: "Bob Smith", Phone: "9123456780"})
	if err != nil {
		t.Fatal(err)
	}
	if bob.Phone != "+919123456780" || bob.CountryCode != "+91" {
		t.Fatalf("created = %+v", bob)
	}
	cleared, err := SaveCustomer(Input{ID: bob.ID, Name: bob.Name, Phone: ""})
	if err != nil {
		t.Fatal(err)
	}
	if cleared.Phone != "" || cleared.CountryCode != "" {
		t.Fatalf("cleared phone = %+v", cleared)
	}
	updated, err := SaveCustomer(Input{ID: bob.ID, Name: bob.Name, Phone: "+1 415 555 2671"})
	if err != nil || updated.Phone != "+14155552671" || updated.CountryCode != "+1" {
		t.Fatalf("updated = %+v err=%v", updated, err)
	}
	if _, err := SaveCustomer(Input{ID: bob.ID, Name: bob.Name, Phone: "invalid-num"}); err == nil ||
		err.Error() != invalidPhoneMessage {
		t.Fatalf("bad update err = %v", err)
	}
}
