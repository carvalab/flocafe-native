package settings

import (
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
)

type Business struct {
	Name     string `json:"name"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
	Currency string `json:"currency"`
}

type Tax struct {
	Mode string `json:"mode"` // off, inclusive, exclusive
	Rate string `json:"rate"` // percent, 0 to 100
}

type Printer struct {
	Target     string `json:"target"` // tcp://host:port or queue://name
	PaperWidth string `json:"paperWidth"`
	ProfileID  string `json:"profileId"`
	CodePage   string `json:"codePage"` // derived from the profile
	Columns    int    `json:"columns"`  // derived from paperWidth
}

type Kitchen struct {
	KDSEnabled         bool `json:"kdsEnabled"`
	KOTPrintingEnabled bool `json:"kotPrintingEnabled"`
	AutoPrintKOT       bool `json:"autoPrintKot"`
}

type Settings struct {
	Country  string   `json:"country,omitempty"`
	Business Business `json:"business"`
	Tax      Tax      `json:"tax"`
	Printer  Printer  `json:"printer"`
	Kitchen  Kitchen  `json:"kitchen"`
}

var paperWidths = map[string]int{
	"cols-32": 32, "cols-36": 36, "cols-40": 40, "cols-42": 42, "cols-44": 44, "cols-48": 48,
}

func isTrue(v string) bool { return strings.EqualFold(v, "true") || v == "1" }

func normalizePaperWidth(raw string) string {
	switch raw {
	case "58mm":
		return "cols-32"
	case "58mm-36":
		return "cols-36"
	case "80mm-42":
		return "cols-42"
	case "80mm":
		return "cols-48"
	}
	if _, ok := paperWidths[raw]; ok {
		return raw
	}
	return "cols-48"
}

func normalizeRate(raw string) (string, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 100 {
		return "", fmt.Errorf("tax rate must be a number from 0 to 100")
	}
	if v == 0 {
		return "0", nil
	}
	return strconv.FormatFloat(v, 'f', -1, 64), nil
}

type parsedTarget struct {
	conn string
	ip   string
	name string
	port int
}

func parseTarget(target string) (parsedTarget, error) {
	t := strings.TrimSpace(target)
	if t == "" {
		return parsedTarget{}, nil
	}
	if strings.HasPrefix(t, "queue://") {
		name := strings.TrimSpace(strings.TrimPrefix(t, "queue://"))
		if name == "" || len(name) > 128 || strings.ContainsAny(name, "\r\n\t\x00") {
			return parsedTarget{}, fmt.Errorf("queue:// target needs a printer name")
		}
		return parsedTarget{conn: "usb", name: name, port: 9100}, nil
	}
	if strings.HasPrefix(t, "tcp://") {
		u, err := url.Parse(t)
		if err != nil || u.Hostname() == "" {
			return parsedTarget{}, fmt.Errorf("invalid printer host or IP address")
		}
		port := 9100
		if p := u.Port(); p != "" {
			n, err := strconv.Atoi(p)
			if err != nil || n < 1 || n > 65535 {
				return parsedTarget{}, fmt.Errorf("invalid printer port %q", p)
			}
			port = n
		}
		return parsedTarget{conn: "network", ip: u.Hostname(), port: port}, nil
	}
	return parsedTarget{}, fmt.Errorf("printer target must start with tcp:// or queue://")
}

func validate(s *Settings) (parsedTarget, string, string, error) {
	s.Business.Name = strings.TrimSpace(s.Business.Name)
	s.Business.Address = strings.TrimSpace(s.Business.Address)
	s.Business.Phone = strings.TrimSpace(s.Business.Phone)
	s.Business.Currency = strings.ToUpper(strings.TrimSpace(s.Business.Currency))
	if s.Business.Name == "" {
		return parsedTarget{}, "", "", fmt.Errorf("business name is required")
	}
	if len(s.Business.Currency) != 3 || strings.Trim(s.Business.Currency, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") != "" {
		return parsedTarget{}, "", "", fmt.Errorf("currency must be a 3-letter ISO code")
	}
	s.Tax.Mode = strings.TrimSpace(s.Tax.Mode)
	if s.Tax.Mode != "off" && s.Tax.Mode != "inclusive" && s.Tax.Mode != "exclusive" {
		return parsedTarget{}, "", "", fmt.Errorf("tax mode must be off, inclusive or exclusive")
	}
	rate, err := normalizeRate(s.Tax.Rate)
	if err != nil {
		return parsedTarget{}, "", "", err
	}
	s.Tax.Rate = rate
	s.Printer.PaperWidth = strings.TrimSpace(s.Printer.PaperWidth)
	if _, ok := paperWidths[s.Printer.PaperWidth]; !ok {
		return parsedTarget{}, "", "", fmt.Errorf("paper width must be cols-32, cols-36, cols-40, cols-42, cols-44 or cols-48")
	}
	s.Printer.ProfileID = strings.TrimSpace(s.Printer.ProfileID)
	codePage, err := CodePageForProfile(s.Printer.ProfileID)
	if err != nil {
		return parsedTarget{}, "", "", err
	}
	target, err := parseTarget(s.Printer.Target)
	if err != nil {
		return parsedTarget{}, "", "", err
	}
	return target, rate, codePage, nil
}

func nullableString(v string) any {
	if v == "" {
		return nil
	}
	return v
}
