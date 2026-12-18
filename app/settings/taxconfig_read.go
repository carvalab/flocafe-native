package settings

import (
	"database/sql"
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"app/store"
	"app/tax"
)

// TaxConfig is the full Tax settings tab: mode, manual tax groups (categories
// with rate components), inclusive/exclusive, rounding, defaults and merchant
// overrides. It maps to FloCafe's TaxConfigurationPanel.tsx and
// main/routes/tax-packs.ts.
type TaxConfig struct {
	Enabled                bool                `json:"enabled"`
	Mode                   string              `json:"mode"` // off, official, manual
	Publisher              string              `json:"publisher"`
	PackID                 string              `json:"packId"`
	PackVersion            string              `json:"packVersion"`
	Country                string              `json:"country"`
	Currency               string              `json:"currency"`
	Inclusive              bool                `json:"inclusive"`
	Groups                 []TaxGroup          `json:"groups"`
	Defaults               TaxDefaults         `json:"defaults"`
	UnclassifiedCategoryID string              `json:"unclassifiedCategoryId"`
	TaxRounding            tax.TaxRounding     `json:"taxRounding"`
	PayableRounding        tax.PayableRounding `json:"payableRounding"`
	Overrides              []TaxOverride       `json:"overrides"`
	Products               []TaxTarget         `json:"products"`
	Addons                 []TaxTarget         `json:"addons"`
	OverrideOfficial       bool                `json:"overrideOfficial,omitempty"`
}

type TaxGroup struct {
	ID         string         `json:"id,omitempty"`
	Label      string         `json:"label"`
	Components []TaxComponent `json:"components"`
}

type TaxComponent struct {
	Label string `json:"label"`
	Type  string `json:"type"` // percent or fixed
	Value string `json:"value"`
}

type TaxDefaults struct {
	Product       string `json:"product"`
	Packaging     string `json:"packaging"`
	Delivery      string `json:"delivery"`
	ServiceCharge string `json:"serviceCharge"`
}

type TaxOverride struct {
	ID         string `json:"id,omitempty"`
	EntityType string `json:"entityType"` // product, addon, packaging, delivery, service_charge
	EntityID   string `json:"entityId,omitempty"`
	EntityName string `json:"entityName,omitempty"`
	CategoryID string `json:"categoryId"`
}

type TaxTarget struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	TaxCategoryID string `json:"taxCategoryId,omitempty"`
}

type taxPackRow struct {
	ID            string
	Publisher     string
	Country       string
	VersionID     string
	Version       string
	PackJSON      string
	EffectiveFrom string
	SchemaVersion int
	MinFloVersion string
	Status        string
}

var slugRe = regexp.MustCompile(`[^a-z0-9]+`)

// slugifyTaxId ports slugifyTaxId (main/routes/tax-packs.ts:1265).
func slugifyTaxId(label string, used map[string]bool, fallback string) string {
	base := strings.TrimSpace(strings.ToLower(label))
	base = slugRe.ReplaceAllString(base, "_")
	base = strings.Trim(base, "_")
	if base == "" {
		base = fallback
	}
	candidate := base
	suffix := 2
	for used[candidate] {
		candidate = base + "_" + strconv.Itoa(suffix)
		suffix++
	}
	used[candidate] = true
	return candidate
}

type dbtx interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
	Exec(string, ...any) (sql.Result, error)
}

func tableExists(db dbtx, name string) bool {
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, name).Scan(&n); err != nil {
		return false
	}
	return n > 0
}

func colSet(db dbtx, table string) map[string]bool {
	cols := map[string]bool{}
	rows, err := db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return cols
	}
	defer rows.Close()
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk) == nil {
			cols[name] = true
		}
	}
	return cols
}

func activePackRow(db dbtx, country string) (*taxPackRow, error) {
	if !tableExists(db, "country_packs") || !tableExists(db, "country_pack_versions") {
		return nil, nil
	}
	var p taxPackRow
	err := db.QueryRow(`SELECT pack.id, COALESCE(pack.publisher, ''), COALESCE(pack.country, ''),
		version.id, version.version, version.pack_json, COALESCE(version.effective_from, ''),
		COALESCE(version.schema_version, 1), COALESCE(version.min_flo_version, ''), COALESCE(pack.status, '')
		FROM country_packs AS pack
		JOIN country_pack_versions AS version ON version.id = pack.active_version_id
		WHERE pack.country IN (?, '*') AND pack.status = 'active'
		ORDER BY CASE WHEN pack.country = ? THEN 0 ELSE 1 END, pack.updated_at DESC LIMIT 1`,
		country, country).Scan(&p.ID, &p.Publisher, &p.Country, &p.VersionID, &p.Version,
		&p.PackJSON, &p.EffectiveFrom, &p.SchemaVersion, &p.MinFloVersion, &p.Status)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func readTargets(db *sql.DB) (products, addons []TaxTarget) {
	products = []TaxTarget{}
	if rows, err := db.Query(`SELECT id, COALESCE(name, ''), COALESCE(tax_category_id, '')
		FROM products WHERE deleted_at IS NULL AND is_active = 1 ORDER BY name`); err == nil {
		for rows.Next() {
			var t TaxTarget
			if rows.Scan(&t.ID, &t.Name, &t.TaxCategoryID) == nil {
				products = append(products, t)
			}
		}
		rows.Close()
	}
	addons = []TaxTarget{}
	if cols := colSet(db, "addons"); cols["id"] {
		expr := "''"
		if cols["tax_category_id"] {
			expr = "COALESCE(tax_category_id, '')"
		}
		if rows, err := db.Query(`SELECT id, COALESCE(name, ''), ` + expr + `
			FROM addons WHERE COALESCE(is_active, 1) = 1 ORDER BY name`); err == nil {
			for rows.Next() {
				var t TaxTarget
				if rows.Scan(&t.ID, &t.Name, &t.TaxCategoryID) == nil {
					addons = append(addons, t)
				}
			}
			rows.Close()
		}
	}
	return products, addons
}

// TaxOverridesForActivePack returns the product overrides and the charge
// category overrides for the active pack, like getActiveTaxOverride
// (main/services/tax.ts:248) and getConfiguredChargeTaxCategories
// (main/services/tax.ts:284). Only used when taxes are enabled, as FloCafe does.
func TaxOverridesForActivePack(db *sql.DB, country string, taxesEnabled bool) (map[string]string, map[string]string) {
	products := map[string]string{}
	charges := map[string]string{}
	if !taxesEnabled || !tableExists(db, "tax_overrides") {
		return products, charges
	}
	pack, err := activePackRow(db, country)
	if err != nil || pack == nil {
		return products, charges
	}
	rows, err := db.Query(`SELECT entity_type, COALESCE(entity_id, ''), value_json
		FROM tax_overrides
		WHERE pack_version_id = ? AND field_name = 'tax_category_id'
		ORDER BY updated_at DESC`, pack.VersionID)
	if err != nil {
		return products, charges
	}
	defer rows.Close()
	for rows.Next() {
		var entityType, entityID, raw string
		if rows.Scan(&entityType, &entityID, &raw) != nil {
			continue
		}
		categoryID := overrideCategoryID(raw)
		if categoryID == "" {
			continue
		}
		if entityType == "product" && entityID != "" {
			if _, exists := products[entityID]; !exists {
				products[entityID] = categoryID
			}
		} else if (entityType == "packaging" || entityType == "delivery" || entityType == "service_charge") && entityID == "" {
			if _, exists := charges[entityType]; !exists {
				charges[entityType] = categoryID
			}
		}
	}
	return products, charges
}

func overrideCategoryID(raw string) string {
	var v any
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case map[string]any:
		s, _ := x["categoryId"].(string)
		return s
	}
	return ""
}

func readOverrides(db *sql.DB, versionID string) []TaxOverride {
	out := []TaxOverride{}
	if versionID == "" || !tableExists(db, "tax_overrides") {
		return out
	}
	rows, err := db.Query(`SELECT override.id, override.entity_type, COALESCE(override.entity_id, ''),
		COALESCE(CASE
			WHEN override.entity_type = 'product' THEN (SELECT name FROM products WHERE id = override.entity_id)
			WHEN override.entity_type = 'addon' THEN (SELECT name FROM addons WHERE id = override.entity_id)
			ELSE override.entity_type
		END, ''), override.value_json
		FROM tax_overrides AS override
		WHERE override.pack_version_id = ? AND override.field_name = 'tax_category_id'
		ORDER BY override.updated_at DESC`, versionID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var o TaxOverride
		var raw string
		if rows.Scan(&o.ID, &o.EntityType, &o.EntityID, &o.EntityName, &raw) != nil {
			continue
		}
		o.CategoryID = overrideCategoryID(raw)
		out = append(out, o)
	}
	return out
}

// GetTaxConfig reads the Tax tab state from the shared database.
func GetTaxConfig() (TaxConfig, error) {
	db, err := store.Open()
	if err != nil {
		return TaxConfig{}, err
	}
	defer db.Close()
	return getTaxConfig(db)
}

func getTaxConfig(db *sql.DB) (TaxConfig, error) {
	m, err := store.ReadSettings(db)
	if err != nil {
		return TaxConfig{}, err
	}
	cfg := TaxConfig{
		Mode:     "off",
		Country:  strings.ToUpper(strings.TrimSpace(m["country"])),
		Currency: strings.ToUpper(strings.TrimSpace(m["currency"])),
		Groups:   []TaxGroup{}, Overrides: []TaxOverride{},
		Defaults: TaxDefaults{},
	}
	cfg.Enabled = isTrue(m["taxes_enabled"])
	pack, err := activePackRow(db, cfg.Country)
	if err != nil {
		return TaxConfig{}, err
	}
	if pack != nil {
		cfg.Publisher = pack.Publisher
		cfg.PackID = pack.ID
		cfg.PackVersion = pack.Version
		var p tax.CountryPack
		if err := json.Unmarshal([]byte(pack.PackJSON), &p); err == nil {
			cfg.Inclusive = p.InclusivePricingDefault
			cfg.UnclassifiedCategoryID = p.UnclassifiedCategoryID
			cfg.TaxRounding = p.TaxRounding
			cfg.PayableRounding = p.PayableRounding
			cfg.Defaults = TaxDefaults{
				Product: p.DefaultCategories["product"], Packaging: p.DefaultCategories["packaging"],
				Delivery: p.DefaultCategories["delivery"], ServiceCharge: p.DefaultCategories["service_charge"],
			}
			rules := map[string]tax.TaxRule{}
			for _, r := range p.Rules {
				rules[r.ID] = r
			}
			for _, c := range p.Categories {
				if c.ID == p.UnclassifiedCategoryID {
					continue
				}
				g := TaxGroup{ID: c.ID, Label: c.Label, Components: []TaxComponent{}}
				for _, rid := range c.RuleIDs {
					r, ok := rules[rid]
					if !ok {
						continue
					}
					comp := TaxComponent{Label: r.Label, Type: r.Type}
					if r.Type == "fixed" && r.Amount != nil {
						comp.Value = *r.Amount
					} else if r.Rate != nil {
						comp.Value = *r.Rate
					} else {
						comp.Value = "0"
					}
					g.Components = append(g.Components, comp)
				}
				cfg.Groups = append(cfg.Groups, g)
			}
		}
		cfg.Overrides = readOverrides(db, pack.VersionID)
	}
	if cfg.Enabled {
		if cfg.Publisher == "local" {
			cfg.Mode = "manual"
		} else {
			cfg.Mode = "official"
		}
	}
	cfg.Products, cfg.Addons = readTargets(db)
	return cfg, nil
}
