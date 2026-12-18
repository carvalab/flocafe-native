package receipt

import (
	"strings"
	"unicode"
)

// KOT label language helpers, ported from FloCafe's thermal safety rules
// (shared/print/thermal-capabilities.ts and main/printers/document-kot.ts at
// 78635ea7). Printer capabilities come from the ESC/POS code page, like
// GENERIC (ascii) and LATIN profiles in shared/print/thermal-capabilities.ts.

type kotThermalCaps struct {
	pages       []codePage
	latinScript bool
}

func kotCapsFor(codePage string) kotThermalCaps {
	pages := codePageOrder(codePage)
	latin := false
	for _, p := range pages {
		if p.name != "ascii" {
			latin = true
		}
	}
	return kotThermalCaps{pages: pages, latinScript: latin}
}

// transliterateKOT matches FloCafe transliterateThermalText: keep text when a
// native non-ASCII page represents it, else fold the À-ÿ map to ASCII.
func transliterateKOT(text string, caps kotThermalCaps) string {
	if caps.latinScript {
		for _, p := range caps.pages {
			if p.name != "ascii" && p.canRepresent(text) {
				return text
			}
		}
	}
	return mapRunes(text, latinASCIIMap)
}

// hasArabicScript matches ARABIC_SCRIPT_RE in thermal-capabilities.ts:155.
func hasArabicScript(text string) bool {
	for _, r := range text {
		if (r >= 0x0600 && r <= 0x06FF) || (r >= 0x0750 && r <= 0x077F) ||
			(r >= 0x08A0 && r <= 0x08FF) || (r >= 0xFB50 && r <= 0xFDFF) ||
			(r >= 0xFE70 && r <= 0xFEFF) {
			return true
		}
	}
	return false
}

// isKOTRepresentable mirrors isThermalTextRepresentable with transliteration
// either on or off (nativeCapabilities in shouldUseOrderTypeFallback).
func isKOTRepresentable(text string, caps kotThermalCaps, transliterate bool) bool {
	normalized := text
	if transliterate {
		normalized = transliterateKOT(text, caps)
	}
	if hasArabicScript(normalized) {
		return false
	}
	if caps.latinScript {
		for _, r := range normalized {
			if unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) {
				return false
			}
		}
	}
	return selectCodePage(normalized, caps.pages) != nil
}

// thermalSafeText matches thermalTextFallback: the transliterated value when a
// code page holds it, else the ASCII fallback.
func thermalSafeText(value, fallback string, caps kotThermalCaps) string {
	normalized := transliterateKOT(value, caps)
	if isKOTRepresentable(normalized, caps, false) {
		return normalized
	}
	return fallback
}

func thermalSafeMetadata(value string, caps kotThermalCaps) string {
	return thermalSafeText(value, "[UNSUPPORTED]", caps)
}

// shouldUseOrderTypeFallback matches shared/print/thermal-capabilities.ts:233.
func shouldUseOrderTypeFallback(localized string, caps kotThermalCaps) bool {
	return !isKOTRepresentable(localized, caps, false)
}

// normalizeKOTLanguage matches normalizePrintLanguage: unknown codes print in English.
func normalizeKOTLanguage(lang string) string {
	if IsPrintLanguage(lang) {
		return lang
	}
	return "en"
}

var kotOrderTypeConcepts = map[string]string{
	"dine_in":       "pos.orderTypeDineIn",
	"delivery":      "pos.orderTypeDelivery",
	"online":        "pos.orderTypeOnline",
	"takeaway":      "pos.orderTypeTakeaway",
	"drive_through": "pos.orderTypeDriveThrough",
}

// kotOrderTypeValue matches kotOrderTypeValue (shared/print/document.ts:505).
func kotOrderTypeValue(lang, value string) string {
	if concept, ok := kotOrderTypeConcepts[value]; ok {
		return PrintLabel(lang, concept)
	}
	return strings.ToUpper(strings.TrimSpace(strings.ReplaceAll(value, "_", " ")))
}
