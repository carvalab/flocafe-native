package settings

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"app/receipt"
	"app/store"
)

// KOTLanguageFor resolves the kitchen ticket language from FloCafe's
// kot_language_policy setting (main/routes/printers.ts:1994, resolving through
// resolveKotLanguage in shared/print/policy.ts:52 and the tenant language key
// from settings "language"). Unknown codes fall back to English.
func KOTLanguageFor(db *sql.DB) (string, error) {
	m, err := store.ReadSettings(db)
	if err != nil {
		return "", err
	}
	lang := m["language"]
	if stored := strings.TrimSpace(m["kot_language_policy"]); stored != "" {
		var policy struct {
			Primary struct {
				Mode     string `json:"mode"`
				Language string `json:"language"`
			} `json:"primary"`
		}
		if err := json.Unmarshal([]byte(stored), &policy); err == nil {
			if policy.Primary.Mode == "fixed" && policy.Primary.Language != "" {
				lang = policy.Primary.Language
			} else if policy.Primary.Mode == "inherit" {
				lang = m["language"]
			}
		}
	}
	if !receipt.IsPrintLanguage(lang) {
		lang = "en"
	}
	return lang, nil
}

func KOTLanguage() (string, error) {
	db, err := store.Open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	return KOTLanguageFor(db)
}

// SetKOTLanguage stores kot_language_policy in FloCafe's canonical JSON shape.
// An empty language stores the inherit policy.
// KOTLanguageCodes lists the language codes a kitchen ticket can print in.
func KOTLanguageCodes() []string {
	return receipt.PrintLanguageCodes()
}

// KOTLanguageOption is one choice of the kitchen ticket language picker.
type KOTLanguageOption struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// kotLanguageNames are FloCafe's native language names
// (LANGUAGES[code].nativeName in frontend/src/lib/i18n/languages.ts), which its
// kitchen ticket language select shows instead of the code
// (PrintersSettingsTab.tsx:1243).
var kotLanguageNames = map[string]string{
	"en":    "English",
	"es":    "Español",
	"de":    "Deutsch",
	"tr":    "Türkçe",
	"th":    "ไทย",
	"fil":   "Filipino",
	"fr":    "Français",
	"it":    "Italiano",
	"pt":    "Português",
	"ru":    "Русский",
	"fa":    "فارسی",
	"ar":    "العربية",
	"ur":    "اردو",
	"ja":    "日本語",
	"zh":    "简体中文",
	"zh-tw": "繁體中文",
	"ko":    "한국어",
	"id":    "Bahasa Indonesia",
	"nl":    "Nederlands",
	"hi":    "हिन्दी",
	"bn":    "বাংলা",
	"sq":    "Shqip",
	"vi":    "Tiếng Việt",
	"ne":    "नेपाली",
	"ha":    "Hausa",
	"jv":    "Basa Jawa",
	"mr":    "मराठी",
	"sw":    "Kiswahili",
	"pa":    "ਪੰਜਾਬੀ",
	"te":    "తెలుగు",
	"ta":    "தமிழ்",
	"uk":    "Українська",
}

// KOTLanguageOptions lists the kitchen ticket languages with their display
// names, in FloCafe's picker order.
func KOTLanguageOptions() []KOTLanguageOption {
	codes := KOTLanguageCodes()
	out := make([]KOTLanguageOption, 0, len(codes))
	for _, code := range codes {
		name := kotLanguageNames[code]
		if name == "" {
			name = code
		}
		out = append(out, KOTLanguageOption{Code: code, Name: name})
	}
	return out
}

func SetKOTLanguage(lang string) (string, error) {
	lang = strings.TrimSpace(lang)
	stored := `{"primary":{"mode":"inherit"},"additional":[]}`
	if lang != "" && lang != "inherit" {
		if !receipt.IsPrintLanguage(lang) {
			return "", fmt.Errorf("language %q is not a registered selectable language", lang)
		}
		encoded, _ := json.Marshal(map[string]any{
			"primary":    map[string]any{"mode": "fixed", "language": lang},
			"additional": []string{},
		})
		stored = string(encoded)
	}
	db, err := store.Open()
	if err != nil {
		return "", err
	}
	defer db.Close()
	now := store.NowDB()
	if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES ('kot_language_policy', ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		stored, now); err != nil {
		return "", err
	}
	return KOTLanguageFor(db)
}
