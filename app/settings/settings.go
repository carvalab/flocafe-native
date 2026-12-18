// Package settings reads and writes FloCafe's business, tax and receipt
// printer settings in the shared SQLite file.
package settings

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net"
	"strconv"
	"strings"

	"app/receipt"
	"app/store"
)

func printerHasProfileColumn(db *sql.DB) bool {
	cols, err := store.ColumnSet(db, "printers")
	return err == nil && cols["profile_id"]
}

func readPrinter(db *sql.DB) (Printer, error) {
	hasProfile := printerHasProfileColumn(db)
	query := `SELECT name, connection_type, COALESCE(ip_address, ''), COALESCE(port, 9100),
		COALESCE(paper_width, ''), '' FROM printers ORDER BY is_default DESC, created_at, name LIMIT 1`
	if hasProfile {
		query = `SELECT name, connection_type, COALESCE(ip_address, ''), COALESCE(port, 9100),
			COALESCE(paper_width, ''), COALESCE(profile_id, '') FROM printers
			ORDER BY is_default DESC, created_at, name LIMIT 1`
	}
	var name, conn, ip, rawWidth, profileID string
	var port int
	err := db.QueryRow(query).Scan(&name, &conn, &ip, &port, &rawWidth, &profileID)
	if err == sql.ErrNoRows {
		p, _ := profileByID(defaultProfileID)
		return Printer{
			PaperWidth: "cols-48", ProfileID: p.ID, CodePage: p.CodePage, Columns: 48,
		}, nil
	}
	if err != nil {
		return Printer{}, err
	}
	target := ""
	switch conn {
	case "network":
		if ip != "" {
			target = "tcp://" + net.JoinHostPort(ip, strconv.Itoa(port))
		}
	case "usb":
		if name != "" {
			target = "queue://" + name
		}
	}
	p := resolveProfile(name, profileID, rawWidth)
	width := normalizePaperWidth(rawWidth)
	return Printer{
		Target: target, PaperWidth: width, ProfileID: p.ID, CodePage: p.CodePage,
		Columns: paperWidths[width],
	}, nil
}

// ReadPrinterByID loads one printer row with its derived target, columns and
// code page. Nil means the row is missing or a WebUSB printer, which backend
// KOT routing skips (main/routes/printers.ts:1430).
func ReadPrinterByID(db *sql.DB, id string) (*Printer, error) {
	profileExpr := "''"
	if printerHasProfileColumn(db) {
		profileExpr = "COALESCE(profile_id, '')"
	}
	var name, conn, ip, rawWidth, profileID string
	var port int
	err := db.QueryRow(`SELECT name, connection_type, COALESCE(ip_address, ''), COALESCE(port, 9100),
		COALESCE(paper_width, ''), `+profileExpr+` FROM printers WHERE id = ?`, id).
		Scan(&name, &conn, &ip, &port, &rawWidth, &profileID)
	if err == sql.ErrNoRows || conn == "webusb" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	target := ""
	switch conn {
	case "network":
		if ip != "" {
			target = "tcp://" + net.JoinHostPort(ip, strconv.Itoa(port))
		}
	case "usb":
		if name != "" {
			target = "queue://" + name
		}
	}
	p := resolveProfile(name, profileID, rawWidth)
	width := normalizePaperWidth(rawWidth)
	return &Printer{
		Target: target, PaperWidth: width, ProfileID: p.ID, CodePage: p.CodePage,
		Columns: paperWidths[width],
	}, nil
}

func ReadPrinter() (Printer, error) {
	db, err := store.Open()
	if err != nil {
		return Printer{}, err
	}
	defer db.Close()
	return readPrinter(db)
}

func Get() (Settings, error) {
	db, err := store.Open()
	if err != nil {
		return Settings{}, err
	}
	defer db.Close()
	m, err := store.ReadSettings(db)
	if err != nil {
		return Settings{}, err
	}
	s := Settings{
		Country: m["country"],
		Business: Business{
			Name:     m["business_name"],
			Address:  store.FirstNonEmpty(m["business_address"], m["address"]),
			Phone:    store.FirstNonEmpty(m["business_phone"], m["phone"]),
			Currency: m["currency"],
		},
		Tax:     Tax{Mode: "off", Rate: "0"},
		Kitchen: Kitchen{KDSEnabled: m["kds_enabled"] != "false", KOTPrintingEnabled: m["kot_printing_enabled"] != "false", AutoPrintKOT: m["auto_print_kot"] == "true"},
	}
	pack, err := store.LoadPack(db, m["country"])
	if err != nil {
		return Settings{}, err
	}
	if pack != nil {
		catID := pack.DefaultCategories["product"]
		if catID == "" {
			catID = "standard"
		}
		ruleByID := map[string]string{}
		for _, r := range pack.Rules {
			if r.Type == "percent" && r.Rate != nil {
				ruleByID[r.ID] = *r.Rate
			}
		}
		for _, cat := range pack.Categories {
			if cat.ID != catID {
				continue
			}
			for _, rid := range cat.RuleIDs {
				if rate, ok := ruleByID[rid]; ok {
					s.Tax.Rate = rate
					break
				}
			}
		}
		if isTrue(m["taxes_enabled"]) {
			if pack.InclusivePricingDefault {
				s.Tax.Mode = "inclusive"
			} else {
				s.Tax.Mode = "exclusive"
			}
		}
	}
	s.Printer, err = readPrinter(db)
	if err != nil {
		return Settings{}, err
	}
	return s, nil
}

func boolString(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func upsertSetting(tx *sql.Tx, key, value, now string) error {
	_, err := tx.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, now)
	return err
}

func stringList(v any) []string {
	arr, _ := v.([]any)
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func anyList(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}

// writeTaxPack keeps the active pack JSON and its tax_categories/tax_rules
// rows in step, in FloCafe's formats (main/routes/tax-packs.ts).
func writeTaxPack(tx *sql.Tx, country, mode, rate, now string) error {
	var versionID, packJSON string
	err := tx.QueryRow(`SELECT version.id, version.pack_json FROM country_packs AS pack
		JOIN country_pack_versions AS version ON version.id = pack.active_version_id
		WHERE pack.country IN (?, '*') AND pack.status = 'active'
		ORDER BY CASE WHEN pack.country = ? THEN 0 ELSE 1 END, pack.updated_at DESC LIMIT 1`,
		country, country).Scan(&versionID, &packJSON)
	if err == sql.ErrNoRows {
		if mode == "off" && rate == "0" {
			return nil
		}
		return fmt.Errorf("no active tax pack for country %q", country)
	}
	if err != nil {
		return err
	}
	var raw map[string]any
	if err := json.Unmarshal([]byte(packJSON), &raw); err != nil {
		return fmt.Errorf("parse tax pack: %w", err)
	}
	if mode != "off" {
		raw["inclusivePricingDefault"] = mode == "inclusive"
	}
	catID := "standard"
	if defs, ok := raw["defaultCategories"].(map[string]any); ok {
		if v, ok := defs["product"].(string); ok && v != "" {
			catID = v
		}
	}
	categories, _ := raw["categories"].([]any)
	rules, _ := raw["rules"].([]any)
	var category map[string]any
	for _, c := range categories {
		if m, ok := c.(map[string]any); ok && m["id"] == catID {
			category = m
			break
		}
	}
	if category == nil {
		return fmt.Errorf("tax pack has no %q category", catID)
	}
	ruleIDs := stringList(category["ruleIds"])
	findRule := func(id string) (int, map[string]any) {
		for i, r := range rules {
			if m, ok := r.(map[string]any); ok && m["id"] == id {
				return i, m
			}
		}
		return -1, nil
	}
	var percent map[string]any
	for _, id := range ruleIDs {
		if _, m := findRule(id); m != nil && m["type"] == "percent" {
			percent = m
			break
		}
	}
	const ownRuleID = "mvp-tax-rate"
	if percent != nil {
		percent["rate"] = rate
	} else if rate != "0" {
		_, m := findRule(ownRuleID)
		if m == nil {
			m = map[string]any{
				"id": ownRuleID, "label": "Tax", "type": "percent",
				"categoryIds": []any{catID}, "rate": rate,
			}
			rules = append(rules, m)
		} else {
			m["rate"] = rate
			m["type"] = "percent"
			m["categoryIds"] = []any{catID}
		}
		ruleIDs = append(ruleIDs, ownRuleID)
	}
	category["ruleIds"] = anyList(ruleIDs)
	raw["rules"] = rules
	encoded, err := json.Marshal(raw)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE country_pack_versions SET pack_json = ? WHERE id = ?`, string(encoded), versionID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE country_packs SET updated_at = ? WHERE active_version_id = ?`, now, versionID); err != nil {
		return err
	}
	catJSON, _ := json.Marshal(category)
	label, _ := category["label"].(string)
	res, err := tx.Exec(`UPDATE tax_categories SET label = ?, definition_json = ? WHERE pack_version_id = ? AND category_id = ?`,
		label, string(catJSON), versionID, catID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if _, err := tx.Exec(`INSERT INTO tax_categories (id, pack_version_id, category_id, label, default_behavior, definition_json, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, versionID+":category:"+catID, versionID, catID, label, nil, string(catJSON), now); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`DELETE FROM tax_rules WHERE pack_version_id = ?`, versionID); err != nil {
		return err
	}
	for _, r := range rules {
		rule, ok := r.(map[string]any)
		if !ok {
			continue
		}
		id, _ := rule["id"].(string)
		ruleLabel, _ := rule["label"].(string)
		typ, _ := rule["type"].(string)
		ruleJSON, _ := json.Marshal(rule)
		base := rule["baseRuleIds"]
		if base == nil {
			base = []any{}
		}
		baseJSON, _ := json.Marshal(base)
		nullable := func(key string) any {
			if v, ok := rule[key].(string); ok && v != "" {
				return v
			}
			return nil
		}
		if _, err := tx.Exec(`INSERT INTO tax_rules (id, pack_version_id, rule_id, label, calculation_type, rate, amount, applies_per, base_rule_ids, definition_json, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			versionID+":rule:"+id, versionID, id, ruleLabel, typ, nullable("rate"), nullable("amount"),
			nullable("appliesPer"), string(baseJSON), string(ruleJSON), now); err != nil {
			return err
		}
	}
	return nil
}

func Save(s Settings) (Settings, error) {
	// An omitting caller (Settings.tsx without the legacy tax card) keeps the
	// saved tax mode and rate; the Tax section writes them through SaveTaxConfig.
	if s.Tax.Mode == "" && s.Tax.Rate == "" {
		if prev, err := Get(); err == nil {
			s.Tax = prev.Tax
		}
	}
	target, _, _, err := validate(&s)
	if err != nil {
		return Settings{}, err
	}
	db, err := store.Open()
	if err != nil {
		return Settings{}, err
	}
	defer db.Close()

	existing, err := store.ReadSettings(db)
	if err != nil {
		return Settings{}, err
	}
	country := existing["country"]

	hasProfile := printerHasProfileColumn(db)
	if !hasProfile {
		if _, err := db.Exec(`ALTER TABLE printers ADD COLUMN profile_id TEXT DEFAULT NULL`); err != nil {
			return Settings{}, err
		}
		hasProfile = true
	}
	var existingID, existingName string
	hasRow := true
	err = db.QueryRow(`SELECT id, name FROM printers ORDER BY is_default DESC, created_at, name LIMIT 1`).
		Scan(&existingID, &existingName)
	if err == sql.ErrNoRows {
		hasRow = false
	} else if err != nil {
		return Settings{}, err
	}

	now := store.NowDB()
	tx, err := db.Begin()
	if err != nil {
		return Settings{}, err
	}
	defer tx.Rollback()

	entries := map[string]string{
		"business_name":        s.Business.Name,
		"business_address":     s.Business.Address,
		"business_phone":       s.Business.Phone,
		"currency":             s.Business.Currency,
		"currency_symbol":      receipt.CurrencySymbol(s.Business.Currency),
		"kds_enabled":          boolString(s.Kitchen.KDSEnabled),
		"kot_printing_enabled": boolString(s.Kitchen.KOTPrintingEnabled),
		"auto_print_kot":       boolString(s.Kitchen.AutoPrintKOT),
	}
	if c := strings.ToUpper(strings.TrimSpace(s.Country)); c != "" {
		if len(c) != 2 || strings.Trim(c, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
			return Settings{}, fmt.Errorf("country must be a 2-letter code")
		}
		entries["country"] = c
	}
	if s.Tax.Mode == "off" {
		entries["taxes_enabled"] = "false"
	} else {
		entries["taxes_enabled"] = "true"
	}
	for k, v := range entries {
		if err := upsertSetting(tx, k, v, now); err != nil {
			return Settings{}, err
		}
	}
	if err := writeTaxPack(tx, country, s.Tax.Mode, s.Tax.Rate, now); err != nil {
		return Settings{}, err
	}
	if target.conn != "" {
		name := existingName
		if target.conn == "usb" {
			name = target.name
		} else if name == "" {
			name = "Receipt printer"
		}
		if hasRow {
			if _, err := tx.Exec(`UPDATE printers SET name = ?, connection_type = ?, ip_address = ?, port = ?,
				is_default = 1, paper_width = ?, profile_id = ?, updated_at = ? WHERE id = ?`,
				name, target.conn, nullableString(target.ip), target.port, s.Printer.PaperWidth, s.Printer.ProfileID, now, existingID); err != nil {
				return Settings{}, err
			}
		} else {
			if _, err := tx.Exec(`INSERT INTO printers (id, name, connection_type, ip_address, port, is_default,
				cash_drawer_pulse_enabled, paper_width, profile_id, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, 1, 0, ?, ?, ?, ?)`,
				"mvp-receipt-printer", name, target.conn, nullableString(target.ip), target.port,
				s.Printer.PaperWidth, s.Printer.ProfileID, now, now); err != nil {
				return Settings{}, err
			}
		}
	} else if hasRow {
		if _, err := tx.Exec(`UPDATE printers SET paper_width = ?, profile_id = ?, updated_at = ? WHERE id = ?`,
			s.Printer.PaperWidth, s.Printer.ProfileID, now, existingID); err != nil {
			return Settings{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Settings{}, err
	}
	return Get()
}
