package receipt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Golden values from FloCafe shared/print/currency.ts and
// main/printers/formatting-helpers.ts resolveCurrencyPrefix. Written by
// scripts/golden-currency-ascii-from-flocafe.ts.
func TestCurrencyASCIIGoldenFromFloCafe(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "golden-currency-ascii.json"))
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Normalize []struct {
			Input      string `json:"input"`
			Normalized string `json:"normalized"`
			Stripped   string `json:"stripped"`
		} `json:"normalize"`
		Prefixes []struct {
			Symbol         string  `json:"symbol"`
			UseUnicode     bool    `json:"useUnicode"`
			CapabilityMode string  `json:"capabilityMode"`
			Preserve       bool    `json:"preserve"`
			CurrencyCode   *string `json:"currencyCode"`
			Prefix         string  `json:"prefix"`
		} `json:"prefixes"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	if len(golden.Normalize) < 100 || len(golden.Prefixes) < 100 {
		t.Fatalf("golden too small: %d normalize, %d prefixes", len(golden.Normalize), len(golden.Prefixes))
	}
	for _, c := range golden.Normalize {
		if got := normalizeCurrencyToAscii(c.Input); got != c.Normalized {
			t.Errorf("normalizeCurrencyToAscii(%q) = %q, want %q", c.Input, got, c.Normalized)
		}
		if got := stripCurrencyTokens(c.Input); got != c.Stripped {
			t.Errorf("stripCurrencyTokens(%q) = %q, want %q", c.Input, got, c.Stripped)
		}
	}
	for _, p := range golden.Prefixes {
		var pages []codePage
		hasCaps := p.CapabilityMode != "none"
		switch p.CapabilityMode {
		case "none":
		case "ascii":
			pages = codePageOrder("ascii")
		case "latin":
			pages = codePageOrder("cp437")
		default:
			t.Fatalf("unknown capability mode %q", p.CapabilityMode)
		}
		code := ""
		if p.CurrencyCode != nil {
			code = *p.CurrencyCode
		}
		got := resolveCurrencyPrefix(p.Symbol, p.UseUnicode, pages, hasCaps, p.Preserve, code)
		if got != p.Prefix {
			t.Errorf("resolveCurrencyPrefix(%q, unicode=%v, caps=%s, preserve=%v, code=%q) = %q, want %q",
				p.Symbol, p.UseUnicode, p.CapabilityMode, p.Preserve, code, got, p.Prefix)
		}
	}
}
