// Command tax-write saves a full Tax config through app/settings and writes
// back the config the MVP reads plus one test calculation from app/tax.
// Used by scripts/tax-roundtrip.sh.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"app/settings"
	"app/store"
	"app/tax"

	"github.com/shopspring/decimal"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: tax-write <in.json> <out.json>")
		os.Exit(2)
	}
	raw, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var in struct {
		settings.TaxConfig
		TestCategoryID string `json:"testCategoryId"`
		TestAmount     string `json:"testAmount"`
		TestBehavior   string `json:"testBehavior"`
	}
	if err := json.Unmarshal(raw, &in); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	saved, err := settings.SaveTaxConfig(in.TaxConfig, "f6b9ae83-0e5e-49aa-acf9-d867be72185f")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	out := struct {
		Config         settings.TaxConfig `json:"config"`
		TestCategoryID string             `json:"testCategoryId"`
		TestAmount     string             `json:"testAmount"`
		TestBehavior   string             `json:"testBehavior"`
		Calculation    any                `json:"calculation"`
	}{Config: saved, TestCategoryID: in.TestCategoryID, TestAmount: in.TestAmount, TestBehavior: in.TestBehavior}
	db, err := store.Open()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer db.Close()
	pack, err := store.LoadPack(db, saved.Country)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if pack != nil {
		calc, err := tax.Calculate(tax.Input{
			Pack: *pack, Currency: saved.Currency, Country: saved.Country,
			BusinessType: "restaurant",
			Lines: []tax.LineInput{{
				LineID: "settings-test-calculation", Kind: "product", Quantity: "1",
				UnitPrice: in.TestAmount, ProductCategoryID: in.TestCategoryID,
				TaxBehavior: in.TestBehavior,
			}},
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		taxAmount, _ := decimal.NewFromString(calc.TaxAmount)
		out.Calculation = map[string]string{
			"taxableBase":  calc.Lines[0].TaxableBase,
			"taxAmount":    calc.TaxAmount,
			"payableTotal": calc.PayableTotal,
			"taxableTotal": taxAmount.String(),
		}
	}
	encoded, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[2], append(encoded, '\n'), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
