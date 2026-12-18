package customers

import (
	"encoding/json"
	"os"
	"testing"
)

type goldenPhoneCase struct {
	Input       string `json:"input"`
	Country     string `json:"country"`
	OK          bool   `json:"ok"`
	E164        string `json:"e164"`
	CountryCode string `json:"countryCode"`
}

func TestParsePhoneGoldenFromFloCafe(t *testing.T) {
	raw, err := os.ReadFile("../testdata/golden-phone.json")
	if err != nil {
		t.Fatal(err)
	}
	var golden struct {
		Cases []goldenPhoneCase `json:"cases"`
	}
	if err := json.Unmarshal(raw, &golden); err != nil {
		t.Fatal(err)
	}
	if len(golden.Cases) < 25 {
		t.Fatalf("golden has %d cases; want at least 25", len(golden.Cases))
	}
	for _, c := range golden.Cases {
		e164, code, ok := parsePhone(c.Input, c.Country)
		if ok != c.OK || e164 != c.E164 || code != c.CountryCode {
			t.Errorf("parsePhone(%q, %q) = (%q, %q, %v); want (%q, %q, %v)",
				c.Input, c.Country, e164, code, ok, c.E164, c.CountryCode, c.OK)
		}
	}
}
