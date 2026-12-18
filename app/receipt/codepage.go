package receipt

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/unicode/norm"
)

// codePage matches FloCafe's ThermalCodePage (shared/print/thermal-capabilities.ts c71c7e10).
type codePage struct {
	name  string
	id    byte // ESC t n value from escPosCodePageId
	cm    *charmap.Charmap
	chars string // FloCafe CODE_PAGE_CHARACTERS, used for page selection
}

var codePages = map[string]codePage{
	"ascii":       {name: "ascii", id: 0},
	"cp437":       {name: "cp437", id: 0, cm: charmap.CodePage437, chars: "ÇüéâäàåçêëèïîìÄÅÉæÆôöòûùÿÖÜ¢£¥₧ƒáíóúñÑªº¿⌐¬½¼¡«»░▒▓│┤╡╢╖╕╣║╗╝╜╛┐└┴┬├─┼╞╟╚╔╩╦╠═╬╧╨╤╥╙╘╒╓╫╪┘┌█▄▌▐▀αßΓπΣσµτΦΘΩδ∞φε∩≡±≥≤⌠⌡÷≈°∙·√ⁿ²■ "},
	"cp850":       {name: "cp850", id: 2, cm: charmap.CodePage850, chars: "ÇüéâäàåçêëèïîìÄÅÉæÆôöòûùÿÖÜø£Ø×ƒáíóúñÑªº¿®¬½¼¡«»░▒▓│┤ÁÂÀ©╣║╗╝¢¥┐└┴┬├─┼ãÃ╚╔╩╦╠═╬¤ðÐÊËÈıÍÎÏ┘┌█▄¦Ì▀ÓßÔÒõÕµþÞÚÛÙýÝ¯´­±‗¾¶§÷¸°¨·¹³²■ "},
	"cp858":       {name: "cp858", id: 19, cm: charmap.CodePage858, chars: "ÇüéâäàåçêëèïîìÄÅÉæÆôöòûùÿÖÜø£Ø×ƒáíóúñÑªº¿®¬½¼¡«»░▒▓│┤ÁÂÀ©╣║╗╝¢¥┐└┴┬├─┼ãÃ╚╔╩╦╠═╬¤ðÐÊËÈ€ÍÎÏ┘┌█▄¦Ì▀ÓßÔÒõÕµþÞÚÛÙýÝ¯´­±‗¾¶§÷¸°¨·¹³²■ "},
	"windows1252": {name: "windows1252", id: 16, cm: charmap.Windows1252, chars: "€‚ƒ„…†‡ˆ‰Š‹ŒŽ‘’“”•–—˜š›œžŸÀÁÂÃÄÅÆÇÈÉÊËÌÍÎÏÐÑÒÓÔÕÖØÙÚÛÜÝÞßàáâãäåæçèéêëìíîïðñòóôõöøùúûüýþÿ"},
}

var latinCodePageOrder = []string{"cp437", "cp850", "cp858", "windows1252", "ascii"}

func normalizeCodePage(name string) string {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "cp437", "cp-437", "ibm437":
		return "cp437"
	case "cp850", "cp-850", "ibm850":
		return "cp850"
	case "cp858", "cp-858", "ibm858":
		return "cp858"
	case "windows1252", "windows-1252", "cp1252":
		return "windows1252"
	case "ascii":
		return "ascii"
	}
	return "cp437"
}

// codePageOrder returns the pages tried for each line: preferred first, as in a
// FloCafe printer profile. ASCII stays alone, like GENERIC_THERMAL_CAPABILITIES.
func codePageOrder(preferred string) []codePage {
	pref := normalizeCodePage(preferred)
	if pref == "ascii" {
		return []codePage{codePages["ascii"]}
	}
	names := []string{pref}
	for _, name := range latinCodePageOrder {
		if name != pref {
			names = append(names, name)
		}
	}
	out := make([]codePage, 0, len(names))
	for _, name := range names {
		out = append(out, codePages[name])
	}
	return out
}

func (p codePage) canRepresent(text string) bool {
	for _, r := range text {
		if r <= 0x7f {
			continue
		}
		if p.name == "ascii" || !strings.ContainsRune(p.chars, r) {
			return false
		}
	}
	return true
}

var latinASCIIMap = map[rune]string{
	'Ä': "AE", 'Ö': "OE", 'Ü': "UE", 'ä': "ae", 'ö': "oe", 'ü': "ue",
	'ß': "ss", 'Ç': "C", 'ç': "c", 'Ë': "E", 'ë': "e",
}

var latinExtendedASCIIMap = map[rune]string{
	'Æ': "AE", 'æ': "ae", 'Œ': "OE", 'œ': "oe", 'Ø': "O", 'ø': "o",
	'Ł': "L", 'ł': "l", 'Đ': "D", 'đ': "d", 'Ð': "D", 'ð': "d",
	'Þ': "TH", 'þ': "th", 'Ğ': "G", 'ğ': "g", 'İ': "I", 'ı': "i",
	'Ş': "S", 'ş': "s", 'Ơ': "O", 'ơ': "o", 'Ư': "U", 'ư': "u",
}

func mapRunes(text string, table map[rune]string) string {
	var b strings.Builder
	for _, r := range text {
		if s, ok := table[r]; ok {
			b.WriteString(s)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// stripLatinMarks matches FloCafe's NFD + Diacritic strip on Latin letters.
func stripLatinMarks(text string) string {
	var b strings.Builder
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if !unicode.Is(unicode.Latin, r) {
			b.WriteRune(r)
			i += size
			continue
		}
		j := i + size
		for j < len(text) {
			r2, size2 := utf8.DecodeRuneInString(text[j:])
			if !unicode.Is(unicode.Mn, r2) {
				break
			}
			j += size2
		}
		for _, nr := range norm.NFD.String(text[i:j]) {
			if !unicode.Is(unicode.Mn, nr) {
				b.WriteRune(nr)
			}
		}
		i = j
	}
	return b.String()
}

// normalizeThermalText follows FloCafe normalizeThermalText: keep native Latin
// characters when a page represents them, else fold to ASCII.
func normalizeThermalText(text string, pages []codePage) string {
	for _, p := range pages {
		if p.name != "ascii" && p.canRepresent(text) {
			return text
		}
	}
	text = mapRunes(text, latinASCIIMap)
	text = mapRunes(text, latinExtendedASCIIMap)
	return stripLatinMarks(text)
}

func selectCodePage(text string, pages []codePage) *codePage {
	for i := range pages {
		if pages[i].canRepresent(text) {
			return &pages[i]
		}
	}
	return nil
}

// encodeText encodes with the selected page. Unmappable runes become '?',
// matching @point-of-sale/codepage-encoder CodepageEncoder.encode.
func encodeText(text string, page codePage) []byte {
	out := make([]byte, 0, len(text))
	for _, r := range text {
		if page.cm == nil {
			if r > 0x7f {
				out = append(out, '?')
			} else {
				out = append(out, byte(r))
			}
			continue
		}
		b, ok := page.cm.EncodeRune(r)
		if !ok {
			b = '?'
		}
		out = append(out, b)
	}
	return out
}
