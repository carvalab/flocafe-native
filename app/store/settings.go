package store

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"app/money"
	"app/tax"
)

type Settings struct {
	SchemaVersion    int
	BusinessName     string
	Address          string
	Phone            string
	Country          string
	Currency         string
	CurrencySymbol   string
	Timezone         string
	BusinessType     string
	StateCode        string
	TaxesEnabled     bool
	TaxPackJSON      string
	BillShowName     bool
	BillShowAddress  bool
	BillShowPhone    bool
	BillShowTax      bool
	BillShowTable    bool
	BillFooter       string
	TrimDecimals     bool
	KDSEnabled       bool
	KOTPrinting      bool
	AutoPrintKOT     bool
	LargeOrderNumber bool
}

func ReadSettings(db *sql.DB) (map[string]string, error) {
	rows, err := db.Query("SELECT key, COALESCE(value, '') FROM settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

func isTrue(v string) bool { return strings.EqualFold(v, "true") || v == "1" }

func SettingsFromMap(m map[string]string) Settings {
	return Settings{
		BusinessName:     m["business_name"],
		Address:          FirstNonEmpty(m["business_address"], m["address"]),
		Phone:            FirstNonEmpty(m["business_phone"], m["phone"]),
		Country:          m["country"],
		Currency:         m["currency"],
		CurrencySymbol:   m["currency_symbol"],
		Timezone:         m["timezone"],
		BusinessType:     FirstNonEmpty(m["business_type"], "restaurant"),
		StateCode:        m["state_code"],
		TaxesEnabled:     isTrue(m["taxes_enabled"]),
		BillShowName:     m["bill_show_name"] != "false",
		BillShowAddress:  m["bill_show_address"] != "false",
		BillShowPhone:    m["bill_show_phone"] != "false",
		BillShowTax:      m["bill_show_tax_breakdown"] == "true",
		BillShowTable:    m["bill_show_table_number"] != "false",
		BillFooter:       m["bill_footer_message"],
		TrimDecimals:     isTrue(m["printer_trim_decimals"]),
		KDSEnabled:       m["kds_enabled"] != "false",
		KOTPrinting:      m["kot_printing_enabled"] != "false",
		AutoPrintKOT:     m["auto_print_kot"] == "true",
		LargeOrderNumber: m["bill_show_large_order_number"] != "false",
	}
}

func GetSettings() (Settings, error) {
	db, err := Open()
	if err != nil {
		return Settings{}, err
	}
	defer db.Close()
	sv, err := SchemaVersion(db)
	if err != nil {
		return Settings{}, err
	}
	m, err := ReadSettings(db)
	if err != nil {
		return Settings{}, err
	}
	s := SettingsFromMap(m)
	s.SchemaVersion = sv
	var packJSON sql.NullString
	_ = db.QueryRow(`SELECT version.pack_json FROM country_packs AS pack
		JOIN country_pack_versions AS version ON version.id = pack.active_version_id
		WHERE pack.country IN (?, '*') AND pack.status = 'active'
		ORDER BY CASE WHEN pack.country = ? THEN 0 ELSE 1 END, pack.updated_at DESC LIMIT 1`,
		s.Country, s.Country).Scan(&packJSON)
	s.TaxPackJSON = packJSON.String
	return s, nil
}

func LoadPack(db *sql.DB, country string) (*tax.CountryPack, error) {
	var packJSON sql.NullString
	err := db.QueryRow(`SELECT version.pack_json FROM country_packs AS pack
		JOIN country_pack_versions AS version ON version.id = pack.active_version_id
		WHERE pack.country IN (?, '*') AND pack.status = 'active'
		ORDER BY CASE WHEN pack.country = ? THEN 0 ELSE 1 END, pack.updated_at DESC LIMIT 1`,
		country, country).Scan(&packJSON)
	if err == sql.ErrNoRows || !packJSON.Valid || packJSON.String == "" {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var pack tax.CountryPack
	if err := json.Unmarshal([]byte(packJSON.String), &pack); err != nil {
		return nil, fmt.Errorf("parse tax pack: %w", err)
	}
	return &pack, nil
}

type chargeDefJSON struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	Type             string   `json:"type"`
	Value            float64  `json:"value"`
	CalculationBasis string   `json:"calculation_basis"`
	OrderTypes       []string `json:"order_types"`
	IsOptional       bool     `json:"is_optional"`
	IsDefaultActive  *bool    `json:"is_default_active"`
	TaxCategoryID    string   `json:"tax_category_id"`
	IsActive         *bool    `json:"is_active"`
}

func LoadChargeDefinitions(m map[string]string) []money.ChargeDefinition {
	raw := strings.TrimSpace(m["custom_charges"])
	if raw == "" {
		return nil
	}
	var defs []chargeDefJSON
	if err := json.Unmarshal([]byte(raw), &defs); err != nil {
		return nil
	}
	out := make([]money.ChargeDefinition, 0, len(defs))
	for _, d := range defs {
		if d.ID == "" || (d.Type != "percentage" && d.Type != "fixed") {
			continue
		}
		if d.CalculationBasis != "net" && d.CalculationBasis != "gross" {
			continue
		}
		isDefault := true
		if d.IsDefaultActive != nil {
			isDefault = *d.IsDefaultActive
		}
		isActive := true
		if d.IsActive != nil {
			isActive = *d.IsActive
		}
		orderTypes := d.OrderTypes
		if len(orderTypes) == 0 {
			orderTypes = []string{"dine_in", "takeaway", "delivery", "online", "drive_through"}
		}
		out = append(out, money.ChargeDefinition{
			ID: d.ID, Name: d.Name, Type: d.Type, Value: d.Value,
			CalculationBasis: d.CalculationBasis, OrderTypes: orderTypes,
			IsOptional: d.IsOptional, IsDefaultActive: isDefault,
			TaxCategoryID: d.TaxCategoryID, IsActive: isActive,
		})
	}
	return out
}
