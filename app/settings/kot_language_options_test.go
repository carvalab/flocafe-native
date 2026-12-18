package settings

import (
	"testing"

	"app/receipt"
)

func TestKOTLanguageOptionsShowNames(t *testing.T) {
	options := KOTLanguageOptions()
	codes := receipt.PrintLanguageCodes()
	if len(options) != len(codes) {
		t.Fatalf("options = %d, want %d", len(options), len(codes))
	}
	byCode := map[string]string{}
	for i, o := range options {
		if o.Code != codes[i] {
			t.Fatalf("option %d code = %q, want %q", i, o.Code, codes[i])
		}
		if o.Name == "" || o.Name == o.Code {
			t.Fatalf("option %q has no language name: %q", o.Code, o.Name)
		}
		byCode[o.Code] = o.Name
	}
	for code, want := range map[string]string{
		"en":    "English",
		"es":    "Español",
		"pt":    "Português",
		"zh-tw": "繁體中文",
	} {
		if byCode[code] != want {
			t.Fatalf("%s name = %q, want %q", code, byCode[code], want)
		}
	}
}
