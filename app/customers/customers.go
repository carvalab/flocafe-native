// Package customers manages FloCafe customers: search with visit/spend stats,
// detail with order history and loyalty balance, create and edit.
package customers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"

	"github.com/nyaruka/phonenumbers/v2"

	"app/store"
)

type Customer struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	Phone         string  `json:"phone"`
	CountryCode   string  `json:"countryCode"`
	Address       string  `json:"address"`
	Notes         string  `json:"notes"`
	Active        bool    `json:"active"`
	CreatedAt     string  `json:"createdAt"`
	UpdatedAt     string  `json:"updatedAt"`
	Visits        int     `json:"visits"`
	TotalSpent    float64 `json:"totalSpent"`
	WalletBalance float64 `json:"walletBalance"`
	LastVisitAt   string  `json:"lastVisitAt"`
}

type Order struct {
	ID          int64   `json:"id"`
	OrderNumber string  `json:"orderNumber"`
	Type        string  `json:"type"`
	Status      string  `json:"status"`
	Total       float64 `json:"total"`
	CreatedAt   string  `json:"createdAt"`
}

type LoyaltyEntry struct {
	Type        string  `json:"type"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	CreatedAt   string  `json:"createdAt"`
}

type Detail struct {
	Customer
	RecentOrders   []Order        `json:"recentOrders"`
	LoyaltyHistory []LoyaltyEntry `json:"loyaltyHistory"`
}

type Input struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	CountryCode string `json:"countryCode"`
	Address     string `json:"address"`
	Notes       string `json:"notes"`
}

const invalidPhoneMessage = "Phone number is not valid. Use international format (e.g. +919876543210)."
const duplicatePhoneMessage = "Customer with this phone already exists"

func trim(s string) string { return strings.TrimSpace(s) }

func optionalText(s string) any {
	s = trim(s)
	if s == "" {
		return nil
	}
	return s
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return "cust-" + hex.EncodeToString(b)
}

func stripDigits(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Countries where libphonenumber-js (min metadata) keeps per-type patterns,
// so validity uses type matching instead of the general pattern.
var typedPhoneRegions = map[string]bool{
	"AU": true, "BL": true, "CA": true, "CC": true, "CX": true, "EH": true,
	"GB": true, "GG": true, "GP": true, "IT": true, "JE": true, "MF": true,
	"RE": true, "US": true, "YT": true,
}

var (
	phonePatternsOnce  sync.Once
	phoneRegionPattern map[string]*regexp.Regexp
	phoneNonGeoPattern map[int32]*regexp.Regexp
)

func phonePatternFor(region string, cc int32) *regexp.Regexp {
	phonePatternsOnce.Do(func() {
		phoneRegionPattern = map[string]*regexp.Regexp{}
		phoneNonGeoPattern = map[int32]*regexp.Regexp{}
		col, err := phonenumbers.MetadataCollection()
		if err != nil {
			return
		}
		for _, m := range col.GetMetadata() {
			pat := m.GetGeneralDesc().GetNationalNumberPattern()
			if pat == "" {
				continue
			}
			re, err := regexp.Compile("^(?:" + pat + ")$")
			if err != nil {
				continue
			}
			if m.GetId() == "001" {
				phoneNonGeoPattern[m.GetCountryCode()] = re
			} else {
				phoneRegionPattern[m.GetId()] = re
			}
		}
	})
	if region == "001" {
		return phoneNonGeoPattern[cc]
	}
	return phoneRegionPattern[region]
}

// parsePhone normalizes a phone like FloCafe's parsePhoneE164 (libphonenumber):
// a full number may use any country; a national number uses the store country.
func parsePhone(raw, defaultCountry string) (e164, countryCode string, ok bool) {
	raw = trim(raw)
	if raw == "" {
		return "", "", false
	}
	region := strings.ToUpper(trim(defaultCountry))
	if region != "" && !phonenumbers.GetSupportedRegions()[region] {
		return "", "", false
	}
	if region == "" && !strings.HasPrefix(raw, "+") {
		return "", "", false
	}
	num, err := phonenumbers.Parse(raw, region)
	if err != nil {
		return "", "", false
	}
	// libphonenumber-js rejects alpha dialing with extract:false unless the
	// letters are part of an extension.
	if strings.ContainsFunc(raw, unicode.IsLetter) && num.GetExtension() == "" {
		return "", "", false
	}
	valid := false
	numberRegion := phonenumbers.GetRegionCodeForNumber(num)
	if numberRegion == "" || typedPhoneRegions[numberRegion] {
		valid = phonenumbers.IsValidNumber(num)
	} else if re := phonePatternFor(numberRegion, num.GetCountryCode()); re != nil {
		valid = re.MatchString(phonenumbers.GetNationalSignificantNumber(num))
	}
	if !valid {
		return "", "", false
	}
	cc := num.GetCountryCode()
	if cc <= 0 {
		return "", "", false
	}
	return phonenumbers.Format(num, phonenumbers.E164), fmt.Sprintf("+%d", cc), true
}

func tenantCountry(db *sql.DB) string {
	m, err := store.ReadSettings(db)
	if err != nil {
		return ""
	}
	return m["country"]
}

func maxAddressLength(db *sql.DB) int {
	var raw string
	_ = db.QueryRow(`SELECT COALESCE(value, '') FROM settings WHERE key = 'max_customer_address_length'`).Scan(&raw)
	if n, err := strconv.Atoi(strings.TrimSpace(raw)); err == nil && n > 0 {
		return n
	}
	return 300
}

func validateAddress(db *sql.DB, address string) error {
	if address == "" {
		return nil
	}
	max := maxAddressLength(db)
	if len([]rune(address)) > max {
		return fmt.Errorf("Customer address exceed maximum length of %d characters", max)
	}
	return nil
}

// ListCustomers returns active customers with stats, like FloCafe's
// GET /api/customers?search=... (default limit 200, ordered by name).
func ListCustomers(search string) ([]Customer, error) {
	db, err := store.OpenRead()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return listCustomers(db, search, 200)
}

func listCustomers(db *sql.DB, search string, limit int) ([]Customer, error) {
	query, args := listQuery(db, search, limit)
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Customer{}
	for rows.Next() {
		var c Customer
		var active int
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.Phone, &c.CountryCode,
			&c.Address, &c.Notes, &active, &c.CreatedAt, &c.UpdatedAt,
			&c.Visits, &c.TotalSpent, &c.WalletBalance, &c.LastVisitAt); err != nil {
			return nil, err
		}
		c.Active = active != 0
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetCustomer returns one customer with stats, recent orders and loyalty rows.
func GetCustomer(id string) (Detail, error) {
	db, err := store.OpenRead()
	if err != nil {
		return Detail{}, err
	}
	defer db.Close()
	c, err := getCustomer(db, id)
	if err != nil {
		return Detail{}, err
	}
	recent, err := recentOrders(db, id)
	if err != nil {
		return Detail{}, err
	}
	ledger, err := loyaltyHistory(db, id)
	if err != nil {
		return Detail{}, err
	}
	return Detail{Customer: c, RecentOrders: recent, LoyaltyHistory: ledger}, nil
}

// SaveCustomer creates a customer when ID is empty and updates it otherwise.
// An inactive customer with the same phone is reactivated, like FloCafe.
func SaveCustomer(in Input) (Customer, error) {
	name := trim(in.Name)
	if name == "" {
		return Customer{}, fmt.Errorf("Name is required")
	}
	db, err := store.Open()
	if err != nil {
		return Customer{}, err
	}
	defer db.Close()
	address := trim(in.Address)
	if err := validateAddress(db, address); err != nil {
		return Customer{}, err
	}
	phone := trim(in.Phone)
	countryCode := trim(in.CountryCode)
	var finalPhone any
	if phone != "" {
		e164, cc, ok := parsePhone(phone, tenantCountry(db))
		if !ok {
			return Customer{}, fmt.Errorf(invalidPhoneMessage)
		}
		phone = e164
		countryCode = cc
		finalPhone = e164
	} else {
		phone = ""
		countryCode = ""
	}
	now := store.NowDB()
	if in.ID == "" {
		if phone != "" {
			existingID, active, found, err := findByPhone(db, phone, stripDigits(trim(in.Phone)))
			if err != nil {
				return Customer{}, err
			}
			if found {
				if active {
					return Customer{}, fmt.Errorf(duplicatePhoneMessage)
				}
				if err := reactivateCustomer(db, existingID, name, optionalText(in.Email), finalPhone,
					nullable(countryCode), optionalText(address), optionalText(in.Notes), now); err != nil {
					return Customer{}, err
				}
				return getCustomer(db, existingID)
			}
		}
		id := newID()
		if err := insertCustomer(db, id, name, optionalText(in.Email), finalPhone,
			nullable(countryCode), optionalText(address), optionalText(in.Notes), now); err != nil {
			return Customer{}, err
		}
		return getCustomer(db, id)
	}
	if _, err := getCustomer(db, in.ID); err != nil {
		return Customer{}, err
	}
	if anonymized, err := isAnonymized(db, in.ID); err != nil {
		return Customer{}, err
	} else if anonymized {
		return Customer{}, fmt.Errorf("This customer was anonymized and can no longer be edited")
	}
	if phone != "" {
		// FloCafe update checks the canonical digits only, unlike create
		// (main/services/customer-writes.ts:230-234).
		existingID, _, found, err := findByPhone(db, phone, stripDigits(phone))
		if err != nil {
			return Customer{}, err
		}
		if found && existingID != in.ID {
			return Customer{}, fmt.Errorf(duplicatePhoneMessage)
		}
	}
	if err := updateCustomer(db, in.ID, name, optionalText(in.Email), finalPhone,
		nullable(countryCode), optionalText(address), optionalText(in.Notes), now); err != nil {
		return Customer{}, err
	}
	return getCustomer(db, in.ID)
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}
