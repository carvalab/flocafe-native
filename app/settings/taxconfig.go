package settings

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"app/flows"
	"app/store"
	"app/tax"

	"github.com/shopspring/decimal"
)

type manualPack struct {
	SchemaVersion           int                 `json:"schemaVersion"`
	ID                      string              `json:"id"`
	Publisher               string              `json:"publisher"`
	Version                 string              `json:"version"`
	Country                 string              `json:"country"`
	Jurisdiction            string              `json:"jurisdiction"`
	Currency                string              `json:"currency"`
	EffectiveFrom           string              `json:"effectiveFrom"`
	PublishedAt             string              `json:"publishedAt"`
	MinFloVersion           string              `json:"minFloVersion"`
	TaxPoint                string              `json:"taxPoint"`
	InclusivePricingDefault bool                `json:"inclusivePricingDefault"`
	RegistrationNumberLabel string              `json:"registrationNumberLabel"`
	Categories              []tax.TaxCategory   `json:"categories"`
	DefaultCategories       map[string]string   `json:"defaultCategories"`
	UnclassifiedCategoryID  string              `json:"unclassifiedCategoryId"`
	Rules                   []tax.TaxRule       `json:"rules"`
	TaxRounding             tax.TaxRounding     `json:"taxRounding"`
	PayableRounding         tax.PayableRounding `json:"payableRounding"`
}

func parsePositive(raw string) (decimal.Decimal, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return decimal.Zero, fmt.Errorf("empty number")
	}
	low := strings.ToLower(s)
	if strings.Contains(low, "nan") || strings.Contains(low, "inf") {
		return decimal.Zero, fmt.Errorf("not finite")
	}
	return decimal.NewFromString(s)
}

// buildManualPack ports buildManualPack (main/routes/tax-packs.ts:1281).
func buildManualPack(cfg TaxConfig, country, currency string) (manualPack, error) {
	if len(cfg.Groups) == 0 {
		return manualPack{}, fmt.Errorf("At least one tax category is required")
	}
	usedCategoryIDs := map[string]bool{}
	usedRuleIDs := map[string]bool{}
	tempToCategory := map[string]string{}
	categories := []tax.TaxCategory{}
	rules := []tax.TaxRule{}
	for ci, g := range cfg.Groups {
		label := strings.TrimSpace(g.Label)
		if label == "" {
			return manualPack{}, fmt.Errorf("Category %d needs a name", ci+1)
		}
		tempID := g.ID
		if tempID == "" {
			tempID = fmt.Sprintf("__index_%d", ci)
		}
		categoryID := slugifyTaxId(label, usedCategoryIDs, fmt.Sprintf("category_%d", ci+1))
		tempToCategory[tempID] = categoryID
		if len(g.Components) == 0 {
			return manualPack{}, fmt.Errorf(`"%s" needs at least one tax component (use 0%% if it should stay tax-free)`, label)
		}
		ruleIDs := []string{}
		for compIndex, comp := range g.Components {
			componentLabel := strings.TrimSpace(comp.Label)
			if componentLabel == "" {
				componentLabel = label
			}
			typ := "percent"
			if comp.Type == "fixed" {
				typ = "fixed"
			}
			value, err := parsePositive(comp.Value)
			if err != nil {
				return manualPack{}, fmt.Errorf(`"%s" needs a valid number`, componentLabel)
			}
			if value.IsNegative() {
				return manualPack{}, fmt.Errorf(`"%s" must be zero or a positive number`, componentLabel)
			}
			if typ == "percent" && value.GreaterThan(decimal.NewFromInt(100)) {
				return manualPack{}, fmt.Errorf(`"%s" cannot exceed 100%%`, componentLabel)
			}
			ruleID := slugifyTaxId(categoryID+"_"+componentLabel, usedRuleIDs,
				fmt.Sprintf("rule_%d_%d", ci+1, compIndex+1))
			ruleIDs = append(ruleIDs, ruleID)
			valueStr := value.String()
			rule := tax.TaxRule{ID: ruleID, Label: componentLabel, Type: typ, CategoryIDs: []string{categoryID}}
			if typ == "percent" {
				rule.Rate = &valueStr
			} else {
				rule.Amount = &valueStr
				rule.AppliesPer = "line"
			}
			rules = append(rules, rule)
		}
		categories = append(categories, tax.TaxCategory{ID: categoryID, Label: label, RuleIDs: ruleIDs})
	}
	resolveDefault := func(field, tempID string) (string, error) {
		if tempID == "" {
			return "", fmt.Errorf("Choose a default category for %s", field)
		}
		categoryID, ok := tempToCategory[tempID]
		if !ok {
			return "", fmt.Errorf("Default category for %s does not match any category above", field)
		}
		return categoryID, nil
	}
	product, err := resolveDefault("products", cfg.Defaults.Product)
	if err != nil {
		return manualPack{}, err
	}
	packaging, err := resolveDefault("packaging charges", cfg.Defaults.Packaging)
	if err != nil {
		return manualPack{}, err
	}
	delivery, err := resolveDefault("delivery charges", cfg.Defaults.Delivery)
	if err != nil {
		return manualPack{}, err
	}
	serviceCharge, err := resolveDefault("service charges", cfg.Defaults.ServiceCharge)
	if err != nil {
		return manualPack{}, err
	}
	unclassifiedID := slugifyTaxId("unclassified", usedCategoryIDs, "unclassified")
	categories = append(categories, tax.TaxCategory{ID: unclassifiedID, Label: "Unclassified", RuleIDs: []string{}})
	effectiveFrom := time.Now().UTC().Format("2006-01-02")
	version := fmt.Sprintf("1.0.%d", time.Now().UnixMilli())
	return manualPack{
		SchemaVersion: 1, ID: "manual-" + strings.ToLower(country), Publisher: "local",
		Version: version, Country: country, Jurisdiction: "*", Currency: currency,
		EffectiveFrom: effectiveFrom, PublishedAt: effectiveFrom, MinFloVersion: "2.4.0",
		TaxPoint: "finalized_at", InclusivePricingDefault: cfg.Inclusive,
		RegistrationNumberLabel: "Tax registration",
		Categories:              categories,
		DefaultCategories: map[string]string{
			"product": product, "packaging": packaging, "delivery": delivery,
			"service_charge": serviceCharge, "addon": product,
		},
		UnclassifiedCategoryID: unclassifiedID,
		Rules:                  rules,
		TaxRounding: tax.TaxRounding{
			Scope: "line", Method: tax.HalfUp, DecimalPlaces: 2, RemainderAllocation: "largest_remainder",
		},
		PayableRounding: tax.PayableRounding{Increment: "0.01", Method: tax.HalfUp},
	}, nil
}

// validationChecklist ports the activation checklist (main/routes/tax-packs.ts:499)
// for the checks a saved pack can fail.
func validationChecklist(p manualPack) []string {
	fails := []string{}
	pack := tax.CountryPack{
		SchemaVersion: p.SchemaVersion, ID: p.ID, Publisher: p.Publisher, Version: p.Version,
		Country: p.Country, Jurisdiction: p.Jurisdiction, Currency: p.Currency,
		EffectiveFrom: p.EffectiveFrom, InclusivePricingDefault: p.InclusivePricingDefault,
		Categories: p.Categories, DefaultCategories: p.DefaultCategories,
		UnclassifiedCategoryID: p.UnclassifiedCategoryID, Rules: p.Rules,
		TaxRounding: p.TaxRounding, PayableRounding: p.PayableRounding,
	}
	if p.SchemaVersion != 1 {
		fails = append(fails, "Supported manifest and schema version")
	}
	if p.ID == "" || p.Publisher == "" || p.Jurisdiction == "" {
		fails = append(fails, "Valid pack identity, publisher, country, and jurisdiction scope")
	}
	catIDs := map[string]bool{}
	for _, c := range p.Categories {
		if catIDs[c.ID] {
			fails = append(fails, "Category and rule IDs are unique")
		}
		catIDs[c.ID] = true
	}
	ruleIDs := map[string]bool{}
	for _, r := range p.Rules {
		if ruleIDs[r.ID] {
			fails = append(fails, "Category and rule IDs are unique")
		}
		ruleIDs[r.ID] = true
	}
	for _, kind := range []string{"packaging", "delivery", "service_charge", "addon"} {
		if !catIDs[p.DefaultCategories[kind]] {
			fails = append(fails, "Required defaults and unclassified category exist")
			break
		}
	}
	if !catIDs[p.UnclassifiedCategoryID] {
		fails = append(fails, "Required defaults and unclassified category exist")
	}
	refsOK := true
	for _, c := range p.Categories {
		for _, id := range c.RuleIDs {
			refsOK = refsOK && ruleIDs[id]
		}
	}
	for _, r := range p.Rules {
		for _, id := range r.CategoryIDs {
			refsOK = refsOK && catIDs[id]
		}
		for _, id := range r.BaseRuleIDs {
			refsOK = refsOK && ruleIDs[id]
		}
	}
	if !refsOK {
		fails = append(fails, "All category, rule, and dependency references resolve")
	}
	amountsOK := true
	for _, r := range p.Rules {
		raw := ""
		if r.Type == "fixed" {
			if r.Amount != nil {
				raw = *r.Amount
			}
		} else if r.Rate != nil {
			raw = *r.Rate
		}
		d, err := parsePositive(raw)
		if err != nil || d.IsNegative() {
			amountsOK = false
		}
	}
	inc := p.PayableRounding.Increment
	incD, incErr := parsePositive(inc)
	incrementOK := incErr == nil && incD.IsPositive() && incD.LessThanOrEqual(decimal.NewFromInt(1000))
	placesOK := p.TaxRounding.DecimalPlaces >= 0 && p.TaxRounding.DecimalPlaces <= 6
	if !amountsOK || !incrementOK || !placesOK {
		fails = append(fails, "Rates, fixed amounts, precision, and payable increment are within bounds")
	}
	for _, r := range p.Rules {
		if r.Type == "fixed" && len(r.BaseRuleIDs) > 0 {
			fails = append(fails, "Fixed rules have no tax-rule dependencies")
			break
		}
	}
	for _, c := range p.Categories {
		fixedTotal := decimal.Zero
		for _, r := range p.Rules {
			if r.Type == "fixed" && r.Amount != nil && contains(c.RuleIDs, r.ID) {
				if d, err := parsePositive(*r.Amount); err == nil {
					fixedTotal = fixedTotal.Add(d)
				}
			}
		}
		if fixedTotal.IsPositive() {
			cat := c.ID
			price := fixedTotal.Add(decimal.NewFromInt(1)).String()
			calc, err := tax.Calculate(tax.Input{
				Pack: pack, Currency: p.Currency, BusinessType: "restaurant",
				Lines: []tax.LineInput{{
					LineID: "inclusive-fixed-" + cat, Kind: "product", Quantity: "1",
					UnitPrice: price, ProductCategoryID: cat, TaxBehavior: "inclusive",
				}},
			})
			bad := err != nil
			for _, line := range calc.Lines {
				if strings.HasPrefix(line.TaxableBase, "-") {
					bad = true
				}
			}
			if bad {
				fails = append(fails, "Inclusive fixed-tax combinations produce a non-negative net amount")
				break
			}
		}
	}
	scopesOK := p.TaxRounding.Scope == "unit" || p.TaxRounding.Scope == "line" || p.TaxRounding.Scope == "document"
	methodOK := func(m tax.RoundingMethod) bool {
		return m == tax.HalfUp || m == tax.HalfEven || m == tax.Floor || m == tax.Ceiling
	}
	if !scopesOK || !methodOK(p.TaxRounding.Method) || !methodOK(p.PayableRounding.Method) || !incD.IsPositive() {
		fails = append(fails, "Tax and payable rounding policies are complete")
	}
	cur := p.Currency
	if len(cur) != 3 || strings.Trim(cur, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		fails = append(fails, "Currency code and decimal settings are valid")
	}
	seen := map[string]bool{}
	out := []string{}
	for _, f := range fails {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func newUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func auditRow(tx *sql.Tx, db dbtx, action, packID, versionID, overrideID, actorID string, details map[string]any) {
	if !tableExists(tx, "tax_config_audit") {
		return
	}
	raw, _ := json.Marshal(details)
	_, _ = tx.Exec(`INSERT INTO tax_config_audit (action, pack_id, pack_version_id, override_id, actor_user_id, details_json, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`, action, nullableString(packID), nullableString(versionID),
		nullableString(overrideID), nullableString(actorID), string(raw), store.NowDB())
}

// SaveTaxConfig writes the Tax tab state like FloCafe's tax-packs routes.
func SaveTaxConfig(cfg TaxConfig, actorID string) (TaxConfig, error) {
	db, err := store.Open()
	if err != nil {
		return TaxConfig{}, err
	}
	defer db.Close()
	m, err := store.ReadSettings(db)
	if err != nil {
		return TaxConfig{}, err
	}
	country := strings.ToUpper(strings.TrimSpace(m["country"]))
	currency := strings.ToUpper(strings.TrimSpace(strings.TrimSpace(m["currency"])))
	if currency == "" {
		currency = "USD"
	}
	mode := strings.TrimSpace(cfg.Mode)
	if mode != "off" && mode != "official" && mode != "manual" {
		return TaxConfig{}, fmt.Errorf("tax mode must be off, official or manual")
	}
	tx, err := db.Begin()
	if err != nil {
		return TaxConfig{}, err
	}
	defer tx.Rollback()
	now := store.NowDB()

	switch mode {
	case "off":
		if err := upsertSetting(tx, "taxes_enabled", "false", now); err != nil {
			return TaxConfig{}, err
		}
	case "official":
		if len(country) != 2 {
			return TaxConfig{}, fmt.Errorf("A valid store country must be set in Settings first")
		}
		var packID, versionID, packJSON string
		err := tx.QueryRow(`SELECT pack.id, version.id, version.pack_json FROM country_packs AS pack
			JOIN country_pack_versions AS version ON version.id = COALESCE(pack.active_version_id,
				(SELECT id FROM country_pack_versions WHERE pack_id = pack.id AND status IN ('installed','active') ORDER BY published_at DESC LIMIT 1))
			WHERE pack.country = ? AND pack.status IN ('active','installed') AND COALESCE(pack.publisher,'') != 'local'
			ORDER BY CASE WHEN pack.status = 'active' THEN 0 ELSE 1 END, pack.updated_at DESC LIMIT 1`, country).
			Scan(&packID, &versionID, &packJSON)
		if err == sql.ErrNoRows {
			return TaxConfig{}, fmt.Errorf("No official tax pack for %s is installed. Downloading country packs needs the cloud catalog.", country)
		}
		if err != nil {
			return TaxConfig{}, err
		}
		var p tax.CountryPack
		if err := json.Unmarshal([]byte(packJSON), &p); err != nil {
			return TaxConfig{}, fmt.Errorf("parse tax pack: %w", err)
		}
		if err := activatePack(tx, db, packID, versionID, country, now); err != nil {
			return TaxConfig{}, err
		}
		// ensure-country assigns defaults to unclassified products and add-ons
		// (main/routes/tax-packs.ts:1238-1244).
		if p.DefaultCategories["product"] != "" {
			if _, err := tx.Exec(`UPDATE products SET tax_category_id = ?, updated_at = ?
				WHERE tax_category_id IS NULL AND deleted_at IS NULL`, p.DefaultCategories["product"], now); err != nil {
				return TaxConfig{}, err
			}
		}
		if cols := colSet(tx, "addons"); cols["tax_category_id"] && p.DefaultCategories["addon"] != "" {
			if _, err := tx.Exec(`UPDATE addons SET tax_category_id = ? WHERE tax_category_id IS NULL`,
				p.DefaultCategories["addon"]); err != nil {
				return TaxConfig{}, err
			}
		}
		auditRow(tx, db, "activate_pack", packID, versionID, "", actorID, map[string]any{"automatic": true})
		if err := upsertSetting(tx, "taxes_enabled", "true", now); err != nil {
			return TaxConfig{}, err
		}
	case "manual":
		if len(country) != 2 {
			return TaxConfig{}, fmt.Errorf("A valid store country must be set in Settings first")
		}
		active, err := activePackRow(tx, country)
		if err != nil {
			return TaxConfig{}, err
		}
		replacedOfficial := ""
		if active != nil && active.Publisher != "local" && active.Country == country {
			if !cfg.OverrideOfficial {
				return TaxConfig{}, fmt.Errorf("An official tax pack is already active for %s. Confirm replacing it with your manual configuration.", country)
			}
			replacedOfficial = active.ID
		}
		pack, err := buildManualPack(cfg, country, currency)
		if err != nil {
			return TaxConfig{}, err
		}
		if fails := validationChecklist(pack); len(fails) > 0 {
			return TaxConfig{}, fmt.Errorf("Manual tax configuration failed validation: %s", strings.Join(fails, "; "))
		}
		packJSON, err := json.Marshal(pack)
		if err != nil {
			return TaxConfig{}, err
		}
		versionID := pack.ID + "@" + pack.Version
		digestSum := sha256.Sum256(packJSON)
		manifest, _ := json.Marshal(map[string]any{
			"id": pack.ID, "publisher": "local", "country": country, "jurisdiction": "*",
			"version": pack.Version, "publishedAt": pack.PublishedAt,
		})
		var existingPack int
		_ = tx.QueryRow(`SELECT COUNT(*) FROM country_packs WHERE id = ?`, pack.ID).Scan(&existingPack)
		if existingPack == 0 {
			if err := flows.CreateTaxPack(tx, pack.ID, country, now); err != nil {
				return TaxConfig{}, err
			}
		} else if _, err := tx.Exec(`UPDATE country_packs SET updated_at = ? WHERE id = ?`, now, pack.ID); err != nil {
			return TaxConfig{}, err
		}
		if err := flows.InstallTaxPackVersion(tx, versionID, pack.ID, pack.Version, string(manifest), string(packJSON),
			hex.EncodeToString(digestSum[:]), pack.EffectiveFrom, pack.MinFloVersion, pack.PublishedAt, now); err != nil {
			return TaxConfig{}, err
		}
		for _, c := range pack.Categories {
			cJSON, _ := json.Marshal(c)
			if _, err := tx.Exec(`INSERT INTO tax_categories (id, pack_version_id, category_id, label, default_behavior, definition_json, created_at)
				VALUES (?, ?, ?, ?, NULL, ?, ?)`, versionID+":category:"+c.ID, versionID, c.ID, c.Label, string(cJSON), now); err != nil {
				return TaxConfig{}, err
			}
		}
		for _, r := range pack.Rules {
			rJSON, _ := json.Marshal(r)
			base, _ := json.Marshal(r.BaseRuleIDs)
			var rate, amount, appliesPer any
			if r.Rate != nil {
				rate = *r.Rate
			}
			if r.Amount != nil {
				amount = *r.Amount
			}
			if r.AppliesPer != "" {
				appliesPer = r.AppliesPer
			}
			if _, err := tx.Exec(`INSERT INTO tax_rules (id, pack_version_id, rule_id, label, calculation_type, rate, amount, applies_per, base_rule_ids, definition_json, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, versionID+":rule:"+r.ID, versionID, r.ID, r.Label,
				r.Type, rate, amount, appliesPer, string(base), string(rJSON), now); err != nil {
				return TaxConfig{}, err
			}
		}
		if err := activatePack(tx, db, pack.ID, versionID, country, now); err != nil {
			return TaxConfig{}, err
		}
		categoryIDs := make([]string, 0, len(pack.Categories))
		placeholders := make([]string, 0, len(pack.Categories))
		args := make([]any, 0, len(pack.Categories)+2)
		for _, c := range pack.Categories {
			categoryIDs = append(categoryIDs, c.ID)
			placeholders = append(placeholders, "?")
			args = append(args, c.ID)
		}
		in := strings.Join(placeholders, ",")
		// Reassign products, add-ons and stale overrides to the new defaults
		// (main/routes/tax-packs.ts:1515-1570).
		prodArgs := append([]any{pack.DefaultCategories["product"], now}, args...)
		if _, err := tx.Exec(`UPDATE products SET tax_category_id = ?, updated_at = ?
			WHERE deleted_at IS NULL AND (tax_category_id IS NULL OR tax_category_id NOT IN (`+in+`))`, prodArgs...); err != nil {
			return TaxConfig{}, err
		}
		if cols := colSet(tx, "addons"); cols["tax_category_id"] {
			addonArgs := append([]any{pack.DefaultCategories["addon"]}, args...)
			if _, err := tx.Exec(`UPDATE addons SET tax_category_id = ?
				WHERE tax_category_id IS NULL OR tax_category_id NOT IN (`+in+`)`, addonArgs...); err != nil {
				return TaxConfig{}, err
			}
		}
		remapOverrides(tx, db, versionID, categoryIDs, map[string]string{
			"product": pack.DefaultCategories["product"], "addon": pack.DefaultCategories["addon"],
			"packaging": pack.DefaultCategories["packaging"], "delivery": pack.DefaultCategories["delivery"],
			"service_charge": pack.DefaultCategories["service_charge"],
		}, now)
		auditRow(tx, db, "save_manual_config", pack.ID, versionID, "", actorID, map[string]any{
			"replacedOfficialPackId": replacedOfficial, "categoryCount": len(pack.Categories), "ruleCount": len(pack.Rules),
		})
		if err := upsertSetting(tx, "taxes_enabled", "true", now); err != nil {
			return TaxConfig{}, err
		}
	}

	if err := applyOverrides(tx, db, country, cfg, mode, actorID, now); err != nil {
		return TaxConfig{}, err
	}
	if err := tx.Commit(); err != nil {
		return TaxConfig{}, err
	}
	return getTaxConfig(db)
}

// activatePack activates one pack version and moves overrides from the
// previous version (main/routes/tax-packs.ts:105).
func activatePack(tx *sql.Tx, db dbtx, packID, versionID, country, now string) error {
	var previous sql.NullString
	_ = tx.QueryRow(`SELECT active_version_id FROM country_packs WHERE id = ?`, packID).Scan(&previous)
	if previous.Valid && previous.String != "" && previous.String != versionID && tableExists(tx, "tax_overrides") {
		if _, err := tx.Exec(`UPDATE tax_overrides SET pack_version_id = ?, updated_at = ? WHERE pack_version_id = ?`,
			versionID, now, previous.String); err != nil {
			return err
		}
	}
	return flows.ActivateTaxPack(tx, packID, versionID, previous.String, country, now)
}

func remapOverrides(tx *sql.Tx, db dbtx, versionID string, categoryIDs []string, byEntity map[string]string, now string) {
	if !tableExists(tx, "tax_overrides") {
		return
	}
	rows, err := tx.Query(`SELECT id, entity_type, value_json FROM tax_overrides
		WHERE pack_version_id = ? AND field_name = 'tax_category_id'`, versionID)
	if err != nil {
		return
	}
	type row struct{ id, entityType, categoryID string }
	var list []row
	for rows.Next() {
		var id, et, raw string
		if rows.Scan(&id, &et, &raw) == nil {
			list = append(list, row{id, et, overrideCategoryID(raw)})
		}
	}
	rows.Close()
	for _, r := range list {
		if r.categoryID != "" && contains(categoryIDs, r.categoryID) {
			continue
		}
		fallback := byEntity[r.entityType]
		if fallback == "" {
			continue
		}
		raw, _ := json.Marshal(map[string]string{"categoryId": fallback})
		_, _ = tx.Exec(`UPDATE tax_overrides SET value_json = ?, updated_at = ? WHERE id = ?`, string(raw), now, r.id)
	}
}

func validEntityType(t string) bool {
	switch t {
	case "product", "addon", "packaging", "delivery", "service_charge":
		return true
	}
	return false
}

// applyOverrides makes the tax_overrides rows of the active pack match
// cfg.Overrides, with validateOverrideTarget rules
// (main/routes/tax-packs.ts:322).
func applyOverrides(tx *sql.Tx, db dbtx, country string, cfg TaxConfig, mode, actorID, now string) error {
	if !cfg.Enabled && cfg.Mode == "off" && len(cfg.Overrides) == 0 {
		// FloCafe keeps overrides when taxes are turned off; nothing to write.
		return nil
	}
	if !tableExists(tx, "tax_overrides") {
		return nil
	}
	var packID, versionID string
	err := tx.QueryRow(`SELECT pack.id, version.id FROM country_packs AS pack
		JOIN country_pack_versions AS version ON version.id = pack.active_version_id
		WHERE pack.country IN (?, '*') AND pack.status = 'active'
		ORDER BY CASE WHEN pack.country = ? THEN 0 ELSE 1 END, pack.updated_at DESC LIMIT 1`,
		country, country).Scan(&packID, &versionID)
	if err == sql.ErrNoRows {
		if len(cfg.Overrides) > 0 {
			return fmt.Errorf("No active tax pack for category overrides")
		}
		return nil
	}
	if err != nil {
		return err
	}
	catRows, err := tx.Query(`SELECT category_id FROM tax_categories WHERE pack_version_id = ?`, versionID)
	if err != nil {
		return err
	}
	categories := map[string]bool{}
	for catRows.Next() {
		var id string
		if catRows.Scan(&id) == nil {
			categories[id] = true
		}
	}
	catRows.Close()
	existing := map[string]TaxOverride{}
	if rows, err := tx.Query(`SELECT id, entity_type, COALESCE(entity_id, ''), value_json
		FROM tax_overrides WHERE pack_version_id = ? AND field_name = 'tax_category_id'`, versionID); err == nil {
		for rows.Next() {
			var o TaxOverride
			var raw string
			if rows.Scan(&o.ID, &o.EntityType, &o.EntityID, &raw) == nil {
				o.CategoryID = overrideCategoryID(raw)
				existing[o.EntityType+"|"+o.EntityID] = o
			}
		}
		rows.Close()
	}
	desired := map[string]TaxOverride{}
	for _, o := range cfg.Overrides {
		et := strings.TrimSpace(o.EntityType)
		eid := strings.TrimSpace(o.EntityID)
		cid := strings.TrimSpace(o.CategoryID)
		if !validEntityType(et) {
			return fmt.Errorf("entity_type must be one of: product, addon, packaging, delivery, service_charge")
		}
		if cid == "" {
			return fmt.Errorf("category_id is required")
		}
		if !categories[cid] {
			return fmt.Errorf(`Unknown category "%s" for the active pack version`, cid)
		}
		requiresEntity := et == "product" || et == "addon"
		if requiresEntity && eid == "" {
			return fmt.Errorf("entity_id is required for %s overrides", et)
		}
		if !requiresEntity && eid != "" {
			return fmt.Errorf("entity_id must be empty for %s overrides", et)
		}
		if et == "product" {
			var n int
			_ = tx.QueryRow(`SELECT COUNT(*) FROM products WHERE id = ? AND deleted_at IS NULL`, eid).Scan(&n)
			if n == 0 {
				return fmt.Errorf("Product not found")
			}
		}
		if et == "addon" {
			var n int
			_ = tx.QueryRow(`SELECT COUNT(*) FROM addons WHERE id = ?`, eid).Scan(&n)
			if n == 0 {
				return fmt.Errorf("Add-on not found")
			}
		}
		key := et + "|" + eid
		if _, dup := desired[key]; dup {
			return fmt.Errorf("An override already exists for this target")
		}
		desired[key] = TaxOverride{EntityType: et, EntityID: eid, CategoryID: cid}
	}
	for key, old := range existing {
		if _, keep := desired[key]; !keep {
			if _, err := tx.Exec(`DELETE FROM tax_overrides WHERE id = ?`, old.ID); err != nil {
				return err
			}
			auditRow(tx, db, "reset_override", packID, versionID, old.ID, actorID, map[string]any{
				"entityType": old.EntityType, "entityId": nullableString(old.EntityID), "fieldName": "tax_category_id",
				"removedValue": map[string]string{"categoryId": old.CategoryID},
			})
		}
	}
	keys := make([]string, 0, len(desired))
	for k := range desired {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		want := desired[key]
		raw, _ := json.Marshal(map[string]string{"categoryId": want.CategoryID})
		if old, ok := existing[key]; ok {
			if old.CategoryID == want.CategoryID {
				continue
			}
			if _, err := tx.Exec(`UPDATE tax_overrides SET value_json = ?, updated_at = ? WHERE id = ?`,
				string(raw), now, old.ID); err != nil {
				return err
			}
			auditRow(tx, db, "update_override", packID, versionID, old.ID, actorID, map[string]any{
				"before": map[string]any{"entityType": old.EntityType, "entityId": nullableString(old.EntityID), "categoryId": old.CategoryID},
				"after":  map[string]any{"entityType": want.EntityType, "entityId": nullableString(want.EntityID), "categoryId": want.CategoryID},
			})
			continue
		}
		id := newUUID()
		if _, err := tx.Exec(`INSERT INTO tax_overrides (id, pack_version_id, entity_type, entity_id, field_name, value_json, created_by_user_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, 'tax_category_id', ?, ?, ?, ?)`, id, versionID, want.EntityType,
			nullableString(want.EntityID), string(raw), nullableString(actorID), now, now); err != nil {
			return err
		}
		auditRow(tx, db, "create_override", packID, versionID, id, actorID, map[string]any{
			"entityType": want.EntityType, "entityId": nullableString(want.EntityID),
			"fieldName": "tax_category_id", "categoryId": want.CategoryID,
		})
	}
	return nil
}
