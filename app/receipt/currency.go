package receipt

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// currencyASCIIMap mirrors FloCafe CURRENCY_ASCII_MAP (shared/print/currency.ts).
var currencyASCIIMap = map[string]string{
	"₹": "Rs", "₨": "Rs", "€": "EUR", "£": "GBP", "¥": "Yen", "\uFFE5": "JPY",
	"₩": "KRW", "₺": "TRY", "₫": "VND", "₪": "ILS", "₽": "RUB", "฿": "THB",
	"₱": "PHP", "₴": "UAH", "₦": "NGN", "₵": "GHS", "₡": "CRC", "₲": "PYG",
	"د.إ": "AED", "﷼": "SAR", "ریال": "IRR", "৳": "BDT", "E£": "EGP",
	"L£": "LBP", "GH₵": "GHS", "₼": "AZN", "₾": "GEL", "₸": "KZT",
	"₭": "LAK", "₮": "MNT", "៛": "KHR", "֏": "AMD", "؋": "AFN",
	"⃀": "KGS", "F\u202fCFA": "XOF", "CN¥": "CNY", "¥CN": "CNY", "JP¥": "JPY",
	"UK£": "GBP", "£GB": "GBP", "£E": "EGP", "£L": "LBP", "£LB": "LBP",
	"£GI": "GIP", "£FK": "FKP", "FK£": "FKP", "Fl£": "FKP", "S£": "SYP",
	"د.ب.": "BHD", "د.ج.": "DZD", "ج.م.": "EGP", "د.ع.": "IQD", "ر.إ.": "IRR",
	"د.أ.": "JOD", "د.ك.": "KWD", "ل.ل.": "LBP", "د.ل.": "LYD", "د.م.": "MAD",
	"أ.م.": "MRU", "ر.ع.": "OMR", "ر.ق.": "QAR", "ر.س.": "SAR", "ج.س.": "SDG",
	"ل.س.": "SYP", "ل.س": "SYP", "د.ت.": "TND", "ر.ي.": "YER", "د.إ.": "AED",
	"лв.": "BGN", "ден.": "MKD", "руб.": "RUB", "сом.": "TJS", "грн.": "UAH",
	"Íkr": "ISK", "රු.": "LKR", "ТМТ": "TMT",
}

type currencyToken struct {
	text        string
	runes       []rune
	startLet    bool
	endLet      bool
	replacement string
}

var currencyTokens = func() []currencyToken {
	keys := make([]string, 0, len(currencyASCIIMap))
	for k := range currencyASCIIMap {
		keys = append(keys, k)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		return utf8.RuneCountInString(keys[i]) > utf8.RuneCountInString(keys[j])
	})
	out := make([]currencyToken, 0, len(keys))
	for _, k := range keys {
		rs := []rune(k)
		out = append(out, currencyToken{
			text:        k,
			runes:       rs,
			startLet:    unicode.IsLetter(rs[0]),
			endLet:      unicode.IsLetter(rs[len(rs)-1]),
			replacement: currencyASCIIMap[k],
		})
	}
	return out
}()

func replaceCurrencyTokens(text string, strip bool) string {
	runes := []rune(text)
	var b strings.Builder
	for i := 0; i < len(runes); {
		matched := false
		for _, tok := range currencyTokens {
			n := len(tok.runes)
			if i+n > len(runes) {
				continue
			}
			ok := true
			for j := 0; j < n; j++ {
				if runes[i+j] != tok.runes[j] {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
			if tok.startLet && i > 0 && unicode.IsLetter(runes[i-1]) {
				continue
			}
			if tok.endLet && i+n < len(runes) && unicode.IsLetter(runes[i+n]) {
				continue
			}
			if !strip {
				b.WriteString(tok.replacement)
			}
			i += n
			matched = true
			break
		}
		if !matched {
			b.WriteRune(runes[i])
			i++
		}
	}
	return b.String()
}

// normalizeCurrencyToAscii mirrors FloCafe normalizeCurrencyToAscii.
func normalizeCurrencyToAscii(text string) string {
	return replaceCurrencyTokens(text, false)
}

// stripCurrencyTokens mirrors FloCafe stripCurrencyTokens.
func stripCurrencyTokens(text string) string {
	return replaceCurrencyTokens(text, true)
}

var ambiguousCurrencyASCIIOwner = map[string]string{
	"¥": "JPY", "\uFFE5": "JPY", "£": "GBP", "₩": "KRW",
}

func resolveAsciiCurrencyFallback(symbol, currencyCode string) (string, bool) {
	if owner, ok := ambiguousCurrencyASCIIOwner[symbol]; ok && currencyCode != "" && currencyCode != owner {
		return currencyCode, true
	}
	v, ok := currencyASCIIMap[symbol]
	return v, ok
}

func allASCII(s string) bool {
	for _, r := range s {
		if r > 0x7f {
			return false
		}
	}
	return true
}

// normalizeForCurrencyCapabilities matches FloCafe normalizeThermalTextByCapabilities
// for the symbol strings resolveCurrencyPrefix receives.
func normalizeForCurrencyCapabilities(text string, pages []codePage) string {
	hasLatin := false
	for _, p := range pages {
		if p.name != "ascii" {
			hasLatin = true
			if p.canRepresent(text) {
				return text
			}
		}
	}
	if !hasLatin {
		return mapRunes(text, latinASCIIMap)
	}
	text = mapRunes(text, latinASCIIMap)
	text = mapRunes(text, latinExtendedASCIIMap)
	return stripLatinMarks(text)
}

// resolveCurrencyPrefix mirrors resolveCurrencyPrefix
// (main/printers/formatting-helpers.ts:587-617).
func resolveCurrencyPrefix(symbol string, useUnicode bool, pages []codePage, hasCapabilities bool, preserve bool, currencyCode string) string {
	normalizedSymbol := symbol
	if !preserve && symbol == "ریال" {
		normalizedSymbol = "IRR"
	}
	if preserve {
		return normalizedSymbol
	}
	isAsciiSafe := len(normalizedSymbol) > 0 && allASCII(normalizedSymbol)
	normalizedForCapabilities := normalizedSymbol
	if hasCapabilities {
		normalizedForCapabilities = normalizeForCurrencyCapabilities(normalizedSymbol, pages)
	}
	fallbackCurrency := currencyCode
	if fallbackCurrency == "" {
		rs := []rune(normalizedSymbol)
		if len(rs) > 3 {
			rs = rs[:3]
		}
		fallbackCurrency = strings.ToUpper(string(rs))
		if fallbackCurrency == "" {
			fallbackCurrency = "Rs"
		}
	}
	candidateFallback := fallbackCurrency
	if v, ok := resolveAsciiCurrencyFallback(normalizedSymbol, currencyCode); ok {
		candidateFallback = v
	}
	mappedFallback := ""
	if allASCII(candidateFallback) {
		mappedFallback = candidateFallback
	} else {
		mappedFallback = currencyCode
	}
	var rawPrefix string
	trimmed := strings.TrimSpace(normalizedSymbol)
	if hasCapabilities {
		if len([]rune(trimmed)) > 0 && selectCodePage(normalizedForCapabilities, pages) != nil {
			rawPrefix = normalizedForCapabilities
		} else {
			rawPrefix = mappedFallback
		}
	} else {
		if len([]rune(trimmed)) > 0 && (useUnicode || isAsciiSafe) {
			rawPrefix = normalizedSymbol
		} else {
			rawPrefix = mappedFallback
		}
	}
	width := displayWidth(rawPrefix)
	if width >= 3 {
		return rawPrefix
	}
	return strings.Repeat(" ", 3-width) + rawPrefix
}
