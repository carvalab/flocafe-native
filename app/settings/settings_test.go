package settings

import (
	"app/internal/testdb"
	"database/sql"
	"encoding/json"
	"testing"

	"app/store"
	"app/tax"
)

func copyDB(t *testing.T) string {
	t.Helper()
	dst := testdb.Copy(t)
	t.Setenv("FLO_PRINTER", "")
	return dst
}

func findRule(pack tax.CountryPack) *tax.TaxRule {
	for i := range pack.Rules {
		if pack.Rules[i].Type == "percent" && pack.Rules[i].Rate != nil {
			return &pack.Rules[i]
		}
	}
	return nil
}

func TestSaveAndReadRoundTrip(t *testing.T) {
	dbFile := copyDB(t)
	want := Settings{
		Business: Business{Name: "Café Muñoz", Address: "12 Main St", Phone: "+54 11 5555 0100", Currency: "ARS"},
		Tax:      Tax{Mode: "exclusive", Rate: "21"},
		Printer:  Printer{Target: "tcp://127.0.0.1:9100", PaperWidth: "cols-32", ProfileID: "xprinter-xp-v320m-v330m"},
	}
	got, err := Save(want)
	if err != nil {
		t.Fatal(err)
	}
	if got.Business != want.Business {
		t.Errorf("business = %+v, want %+v", got.Business, want.Business)
	}
	if got.Tax != want.Tax {
		t.Errorf("tax = %+v, want %+v", got.Tax, want.Tax)
	}
	if got.Printer.Target != want.Printer.Target || got.Printer.PaperWidth != want.Printer.PaperWidth ||
		got.Printer.ProfileID != want.Printer.ProfileID {
		t.Errorf("printer = %+v, want %+v", got.Printer, want.Printer)
	}
	if got.Printer.CodePage != "cp437" || got.Printer.Columns != 32 {
		t.Errorf("derived printer = %+v, want cp437 32 columns", got.Printer)
	}
	read, err := Get()
	if err != nil {
		t.Fatal(err)
	}
	if read != got {
		t.Fatalf("Get = %+v, want %+v", read, got)
	}

	db, err := sql.Open("sqlite3", "file:"+dbFile+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	setting := func(key string) string {
		var v string
		if err := db.QueryRow("SELECT COALESCE(value, '') FROM settings WHERE key = ?", key).Scan(&v); err != nil {
			t.Fatalf("setting %s: %v", key, err)
		}
		return v
	}
	if got := setting("business_name"); got != "Café Muñoz" {
		t.Errorf("business_name = %q", got)
	}
	if got := setting("business_address"); got != "12 Main St" {
		t.Errorf("business_address = %q", got)
	}
	if got := setting("business_phone"); got != "+54 11 5555 0100" {
		t.Errorf("business_phone = %q", got)
	}
	if got := setting("currency"); got != "ARS" {
		t.Errorf("currency = %q", got)
	}
	if got := setting("currency_symbol"); got != "$" {
		t.Errorf("currency_symbol = %q", got)
	}
	if got := setting("taxes_enabled"); got != "true" {
		t.Errorf("taxes_enabled = %q", got)
	}
	var codePageRows int
	if err := db.QueryRow("SELECT COUNT(*) FROM settings WHERE key = 'printer_code_page'").Scan(&codePageRows); err != nil {
		t.Fatal(err)
	}
	if codePageRows != 0 {
		t.Error("printer_code_page setting must not be written")
	}

	var conn, ip, paper, profileID string
	var port, isDefault int
	if err := db.QueryRow(`SELECT connection_type, COALESCE(ip_address, ''), COALESCE(port, 0),
		COALESCE(paper_width, ''), is_default FROM printers ORDER BY is_default DESC LIMIT 1`).
		Scan(&conn, &ip, &port, &paper, &isDefault); err != nil {
		t.Fatal(err)
	}
	if conn != "network" || ip != "127.0.0.1" || port != 9100 || paper != "cols-32" || isDefault != 1 {
		t.Errorf("printer row = %s %s %d %s %d", conn, ip, port, paper, isDefault)
	}
	cols, err := store.ColumnSet(db, "printers")
	if err == nil && cols["profile_id"] {
		if err := db.QueryRow("SELECT COALESCE(profile_id, '') FROM printers LIMIT 1").Scan(&profileID); err != nil {
			t.Fatal(err)
		}
		if profileID != "xprinter-xp-v320m-v330m" {
			t.Errorf("profile_id = %q", profileID)
		}
	}

	var packJSON string
	if err := db.QueryRow(`SELECT pack_json FROM country_pack_versions WHERE id =
		(SELECT active_version_id FROM country_packs WHERE country IN (?, '*') AND status = 'active'
		 ORDER BY CASE WHEN country = ? THEN 0 ELSE 1 END LIMIT 1)`, "IN", "IN").Scan(&packJSON); err != nil {
		t.Fatal(err)
	}
	var pack tax.CountryPack
	if err := json.Unmarshal([]byte(packJSON), &pack); err != nil {
		t.Fatal(err)
	}
	if pack.InclusivePricingDefault {
		t.Error("pack inclusive should be false in exclusive mode")
	}
	rule := findRule(pack)
	if rule == nil || *rule.Rate != "21" {
		t.Fatalf("pack tax rate = %+v", rule)
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(packJSON), &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["registrationNumberLabel"]; !ok {
		t.Error("save dropped unknown pack fields")
	}
	var ruleRate string
	if err := db.QueryRow("SELECT COALESCE(rate, '') FROM tax_rules WHERE rule_id = ?", rule.ID).Scan(&ruleRate); err != nil {
		t.Fatal(err)
	}
	if ruleRate != "21" {
		t.Errorf("tax_rules rate = %q", ruleRate)
	}

	// Inclusive mode and a decimal rate; the same rule row updates in place.
	want.Tax = Tax{Mode: "inclusive", Rate: "7.5"}
	got, err = Save(want)
	if err != nil {
		t.Fatal(err)
	}
	if got.Tax.Mode != "inclusive" || got.Tax.Rate != "7.5" {
		t.Errorf("inclusive tax = %+v", got.Tax)
	}
	if err := db.QueryRow("SELECT pack_json FROM country_pack_versions").Scan(&packJSON); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(packJSON), &pack); err != nil {
		t.Fatal(err)
	}
	if !pack.InclusivePricingDefault {
		t.Error("pack inclusive should be true in inclusive mode")
	}
	if rule := findRule(pack); rule == nil || *rule.Rate != "7.5" {
		t.Fatalf("pack tax rate after update = %+v", rule)
	}
	var ruleCount int
	if err := db.QueryRow("SELECT COUNT(*) FROM tax_rules WHERE calculation_type = 'percent'").Scan(&ruleCount); err != nil {
		t.Fatal(err)
	}
	if ruleCount != 1 {
		t.Errorf("percent tax_rules rows = %d, want 1", ruleCount)
	}

	// Off mode disables taxes and keeps the pack rate for the next enable.
	want.Tax.Mode = "off"
	got, err = Save(want)
	if err != nil {
		t.Fatal(err)
	}
	if got.Tax.Mode != "off" {
		t.Errorf("tax mode = %q, want off", got.Tax.Mode)
	}
	if got := setting("taxes_enabled"); got != "false" {
		t.Errorf("taxes_enabled = %q, want false", got)
	}

	// Queue target maps to a usb printer row named after the queue.
	want.Printer = Printer{Target: "queue://EPSON TM-T20III", PaperWidth: "cols-48", ProfileID: "generic-escpos-80"}
	got, err = Save(want)
	if err != nil {
		t.Fatal(err)
	}
	if got.Printer.Target != want.Printer.Target || got.Printer.PaperWidth != want.Printer.PaperWidth ||
		got.Printer.ProfileID != want.Printer.ProfileID || got.Printer.CodePage != "ascii" || got.Printer.Columns != 48 {
		t.Fatalf("queue printer = %+v", got.Printer)
	}
	var name string
	var rows int
	if err := db.QueryRow("SELECT COUNT(*) FROM printers").Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Errorf("printers rows = %d, want 1", rows)
	}
	if err := db.QueryRow("SELECT connection_type, name FROM printers").Scan(&conn, &name); err != nil {
		t.Fatal(err)
	}
	if conn != "usb" || name != "EPSON TM-T20III" {
		t.Errorf("queue printer row = %s %q", conn, name)
	}
}

func TestSaveRejectsInvalidSettings(t *testing.T) {
	copyDB(t)
	base := Settings{
		Business: Business{Name: "Demo", Currency: "INR"},
		Tax:      Tax{Mode: "off", Rate: "0"},
		Printer:  Printer{PaperWidth: "cols-48", ProfileID: "xprinter-xp-v320m-v330m"},
	}
	cases := map[string]func(*Settings){
		"empty name":       func(s *Settings) { s.Business.Name = "  " },
		"bad currency":     func(s *Settings) { s.Business.Currency = "RUPEE" },
		"bad tax mode":     func(s *Settings) { s.Tax.Mode = "later" },
		"negative rate":    func(s *Settings) { s.Tax.Rate = "-1" },
		"rate over 100":    func(s *Settings) { s.Tax.Rate = "101" },
		"bad rate":         func(s *Settings) { s.Tax.Rate = "abc" },
		"bad paper width":  func(s *Settings) { s.Printer.PaperWidth = "80mm" },
		"bad profile":      func(s *Settings) { s.Printer.ProfileID = "unknown-profile" },
		"bad printer host": func(s *Settings) { s.Printer.Target = "tcp://" },
		"bad target kind":  func(s *Settings) { s.Printer.Target = "http://printer" },
		"empty queue":      func(s *Settings) { s.Printer.Target = "queue://" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			s := base
			mutate(&s)
			if _, err := Save(s); err == nil {
				t.Fatalf("Save accepted invalid settings: %+v", s)
			}
		})
	}
}

func TestReadPrinterDefaults(t *testing.T) {
	copyDB(t)
	p, err := ReadPrinter()
	if err != nil {
		t.Fatal(err)
	}
	if p.Target != "" || p.PaperWidth != "cols-48" || p.Columns != 48 || p.CodePage != "cp437" {
		t.Fatalf("default printer = %+v", p)
	}
	for _, tc := range []struct{ profile, codePage string }{
		{"xprinter-xp-v320m-v330m", "cp437"},
		{"epson-tm-series", "cp437"},
		{"escpos-impact-76", "cp437"},
		{"generic-escpos-80", "ascii"},
		{"generic-escpos-58", "ascii"},
		{"escpos-db-ct-s651", "cp437"},
	} {
		got, err := CodePageForProfile(tc.profile)
		if err != nil {
			t.Fatalf("CodePageForProfile(%s): %v", tc.profile, err)
		}
		if got != tc.codePage {
			t.Errorf("CodePageForProfile(%s) = %s, want %s", tc.profile, got, tc.codePage)
		}
	}
}
