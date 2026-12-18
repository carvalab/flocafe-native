package settings

import (
	"fmt"
	"strings"
)

// Profile mirrors a FloCafe printer profile (main/printers/profiles.ts and
// main/printers/capability-db.ts at 78635ea7). CodePage is the profile's
// capabilities.encoding.preferredCodePage.
type profile struct {
	ID                string
	Label             string
	DefaultPaperWidth string
	CodePage          string
	Alnum             string // lower-case match tokens for name matching
}

type ProfileOption struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	CodePage   string `json:"codePage"`
	PaperWidth string `json:"paperWidth"`
}

var profiles = []profile{
	{
		ID: "xprinter-xp-v320m-v330m", Label: "Xprinter XP-V320M / XP-V330M", DefaultPaperWidth: "cols-48",
		CodePage: "cp437", Alnum: " xprinter xp-v320m xprinter xp-v330m xp-v320m xp-v330m v320m v330m ",
	},
	{
		ID: "escpos-impact-76", Label: "Epson TM-U220 / 76mm Impact", DefaultPaperWidth: "cols-32",
		CodePage: "cp437", Alnum: " epson tm-u epson tm u tm-u series tm u series tm-u220 tm u220 tm-u220a tm-u220b tm-u220d tm-u230 tm u230 tm-u u220 srp-275 srp-270 bixolon srp-275 xp-76 xp-76i xp-c76 xprinter xp-76 76mm impact impact 76 ",
	},
	{
		ID: "epson-tm-series", Label: "Epson TM Series ESC/POS", DefaultPaperWidth: "cols-48",
		CodePage: "cp437", Alnum: " epson tm tm series epson tm-t epson tm-m epson tm-p epson tm-h tm-t tm t tm-m tm m tm-p tm p tm-h tm h tm-t88 tm-t82 tm-t81 tm-t70 tm-t60 tm-t20 tm-t100 tm-m30 tm-m10 tm-m50 tm-p20 tm-p80 tm-h600 tm-h6000 srp-330 srp-350 ct-s310 ct-e351 mp-4200 ",
	},
	{
		ID: "generic-escpos-80", Label: "Generic ESC/POS 80mm", DefaultPaperWidth: "cols-42",
		CodePage: "ascii", Alnum: " generic 80mm 80mm thermal thermal 80 ",
	},
	{
		ID: "generic-escpos-58", Label: "Generic ESC/POS 58mm", DefaultPaperWidth: "cols-32",
		CodePage: "ascii", Alnum: " generic 58mm 58mm thermal thermal 58 ",
	},
}

const defaultProfileID = "xprinter-xp-v320m-v330m"

func profileByID(id string) (profile, bool) {
	for _, p := range profiles {
		if p.ID == id {
			return p, true
		}
	}
	if strings.HasPrefix(id, "escpos-db-") {
		// Every profile in FloCafe's escpos-printer-db snapshot prefers cp437
		// (checked on all DB_PROFILES at 78635ea7).
		return profile{ID: id, Label: id, DefaultPaperWidth: "cols-42", CodePage: "cp437"}, true
	}
	return profile{}, false
}

func CodePageForProfile(id string) (string, error) {
	p, ok := profileByID(strings.TrimSpace(id))
	if !ok {
		return "", fmt.Errorf("unknown printer profile %q", id)
	}
	return p.CodePage, nil
}

func ProfileOptions() []ProfileOption {
	out := make([]ProfileOption, 0, len(profiles))
	for _, p := range profiles {
		out = append(out, ProfileOption{ID: p.ID, Label: p.Label, CodePage: p.CodePage, PaperWidth: p.DefaultPaperWidth})
	}
	return out
}

// resolveProfile follows FloCafe's resolvePrinterProfile order: explicit
// profile_id, then name tokens, then the generic fallback from paper_width.
func resolveProfile(name, profileID, paperWidth string) profile {
	if profileID != "" {
		if p, ok := profileByID(profileID); ok {
			return p
		}
	}
	haystack := " " + strings.Join(strings.Fields(strings.ToLower(strings.ReplaceAll(name, "_", "-"))), " ") + " "
	for _, p := range profiles {
		if p.ID == "epson-tm-series" && strings.Contains(haystack, "tm-u") {
			continue
		}
		for _, token := range strings.Fields(p.Alnum) {
			if strings.Contains(haystack, token) {
				return p
			}
		}
	}
	if strings.HasPrefix(paperWidth, "58mm") {
		return profiles[4]
	}
	return profiles[3]
}
