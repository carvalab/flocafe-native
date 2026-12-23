// Kitchen order ticket (KOT) renderer, ported from FloCafe's
// main/printers/document-kot.ts, shared/print/document.ts and kot-time.ts (6e71bbc3).
package receipt

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type KotCustomer struct {
	Name string `json:"name"`
}

type KotOrder struct {
	OrderNumber          string      `json:"order_number"`
	CreatedAt            string      `json:"created_at"`
	ReleasedAt           string      `json:"released_at"`
	Type                 string      `json:"type"`
	Table                TableRef    `json:"table"`
	Customer             KotCustomer `json:"customer"`
	SpecialInstructions  string      `json:"special_instructions"`
	OrderNotes           string      `json:"order_notes"`
	ShowLargeOrderNumber *bool       `json:"show_large_order_number"`
}

type KotAddon struct {
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity,omitempty"`
}

type KotItem struct {
	ProductName         string          `json:"product_name"`
	Quantity            float64         `json:"quantity"`
	Status              string          `json:"status"`
	CreatedAt           string          `json:"created_at"`
	SpecialInstructions string          `json:"special_instructions"`
	VariantSelection    json.RawMessage `json:"variant_selection"`
	Addons              []KotAddon      `json:"addons"`
}

type KotOptions struct {
	Columns  int    `json:"columns"`
	Language string `json:"language"`
	Locale   string `json:"locale"`
	Timezone string `json:"timezone"`
	CutMode  string `json:"cutMode"`
	CodePage string `json:"codePage"`
}

var kotControlTokens = map[string]bool{
	"{CENTER}": true, "{/CENTER}": true, "{BOLD}": true, "{/BOLD}": true,
	"{DOUBLE_HEIGHT}": true, "{/DOUBLE_HEIGHT}": true, "{DOUBLE_WIDTH}": true, "{/DOUBLE_WIDTH}": true,
	"{FONT_B}": true, "{/FONT_B}": true, "{CUT}": true, "{FEED}": true, "{INIT}": true,
	"{STORE_NAME}": true, "{FINANCIAL}": true,
}

var (
	kotBraceTokenRe = regexp.MustCompile(`\{[^{}]+\}`)
	kotRawPrefixRe  = regexp.MustCompile(`\{[^{}:]+:`)
	kotSpaceRunRe   = regexp.MustCompile(`[\r\n\t]+`)
)

// safePrinterText matches FloCafe safePrinterText: strip control bytes and
// break user text that looks like an ESC/POS line token.
func safePrinterText(text string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, text)
	if !strings.Contains(cleaned, "{") {
		return cleaned
	}
	cleaned = kotRawPrefixRe.ReplaceAllStringFunc(cleaned, func(p string) string {
		if foldForTokenCheck(p) == "{RAW_BYTES:" {
			return "{ " + p[1:]
		}
		return p
	})
	return kotBraceTokenRe.ReplaceAllStringFunc(cleaned, func(t string) string {
		if kotControlTokens[t] {
			return "{ " + t[1:len(t)-1] + " }"
		}
		return t
	})
}

func foldForTokenCheck(text string) string {
	text = mapRunes(text, latinASCIIMap)
	text = mapRunes(text, latinExtendedASCIIMap)
	return stripLatinMarks(text)
}

func safeMultilinePrinterText(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	parts := strings.Split(text, "\n")
	for i, line := range parts {
		parts[i] = safePrinterText(strings.ReplaceAll(line, "\t", " "))
	}
	return strings.Join(parts, "\n")
}

func kotSafeLine(value string) string {
	return safePrinterText(kotSpaceRunRe.ReplaceAllString(value, " "))
}

func kotWrap(text string, columns int) []string {
	max := columns
	if max < 1 {
		max = 1
	}
	words := strings.Fields(text)
	var lines []string
	current := ""
	for _, word := range words {
		if displayWidth(word) > max {
			if current != "" {
				lines = append(lines, current)
				current = ""
			}
			for _, r := range word {
				cand := current + string(r)
				if current != "" && displayWidth(cand) > max {
					lines = append(lines, current)
					current = ""
				}
				current += string(r)
			}
			continue
		}
		cand := word
		if current != "" {
			cand = current + " " + word
		}
		if displayWidth(cand) <= max {
			current = cand
		} else {
			if current != "" {
				lines = append(lines, current)
			}
			current = word
		}
	}
	if current != "" || len(lines) == 0 {
		lines = append(lines, current)
	}
	return lines
}

func kotNorm(text string, pages []codePage) string {
	return normalizeThermalText(safePrinterText(kotSpaceRunRe.ReplaceAllString(text, " ")), pages)
}

func kotTruncate(text string, length int, pages []codePage) string {
	normalized := kotNorm(text, pages)
	if length <= 0 || displayWidth(normalized) <= length {
		return normalized
	}
	cut := func(s string, width int) string {
		var b strings.Builder
		w := 0
		for _, r := range s {
			rw := runeWidth(r)
			if w+rw > width {
				break
			}
			b.WriteRune(r)
			w += rw
		}
		return b.String()
	}
	if length <= 2 {
		return cut(normalized, length)
	}
	return cut(normalized, length-2) + ".."
}

// kotInstant reads a stored timestamp; the form with a space is UTC.
func kotInstant(ts string) (time.Time, error) {
	if len(ts) >= 19 && ts[10] == ' ' {
		return time.Parse("2006-01-02 15:04:05", ts)
	}
	return time.Parse(time.RFC3339, ts)
}

// kotTicketTime is when the items on this ticket were added, never before the
// order's release (resolveKotTicketTime, shared/print/kot-time.ts).
func kotTicketTime(order KotOrder, items []KotItem) string {
	raw := order.CreatedAt
	base, baseErr := kotInstant(raw)
	found := false
	for _, it := range items {
		if !kotItemPending(it) {
			continue
		}
		if at, err := kotInstant(it.CreatedAt); err == nil && (!found || at.Before(base)) {
			raw, base, baseErr, found = it.CreatedAt, at, nil, true
		}
	}
	if released, err := kotInstant(order.ReleasedAt); err == nil && (baseErr != nil || released.After(base)) {
		return order.ReleasedAt
	}
	return raw
}

func kotTime(ts, timezone string) string {
	parsed, err := kotInstant(ts)
	if err != nil {
		return "Invalid Date"
	}
	loc := time.UTC
	if timezone != "" {
		if l, e := time.LoadLocation(timezone); e == nil {
			loc = l
		}
	}
	return parsed.In(loc).Format("3:04:05 PM")
}

func kotOrderTypeLabel(value string) string {
	return kotOrderTypeValue("en", value)
}

func kotItemPending(it KotItem) bool {
	switch it.Status {
	case "served", "ready", "cancelled", "voided", "void_adjustment", "refunded":
		return false
	}
	return true
}

func kotQty(q float64) string {
	return strconv.FormatFloat(q, 'f', -1, 64)
}

// BuildKOT renders a kitchen order ticket and its ESC/POS bytes.
func BuildKOT(order KotOrder, items []KotItem, stationName string, opts KotOptions) ([]string, []byte) {
	cols := opts.Columns
	if cols <= 0 {
		cols = 48
	}
	pages := codePageOrder(opts.CodePage)
	bar := strings.Repeat("=", cols)
	lang := normalizeKOTLanguage(opts.Language)
	caps := kotCapsFor(opts.CodePage)
	kotType := strings.TrimSpace(kotSafeLine(order.Type))
	tableName := kotSafeLine(order.Table.Name)
	customerName := strings.TrimSpace(kotSafeLine(order.Customer.Name))
	orderNotes := ""
	for _, raw := range []string{order.SpecialInstructions, order.OrderNotes} {
		if strings.TrimSpace(raw) != "" {
			orderNotes = strings.TrimSpace(safeMultilinePrinterText(raw))
			break
		}
	}
	orderNumber := kotSafeLine(order.OrderNumber)
	stationSafe := kotSafeLine(stationName)

	lines := []string{"{INIT}"}
	banner := thermalSafeText(PrintLabel(lang, "print.kot.banner"), "KITCHEN ORDER TICKET", caps)
	lines = append(lines, "{CENTER}{BOLD}"+banner+"{/BOLD}{/CENTER}")
	showLarge := order.ShowLargeOrderNumber == nil || *order.ShowLargeOrderNumber
	cleanNumber := strings.TrimPrefix(strings.TrimSpace(orderNumber), "#")
	if showLarge && cleanNumber != "" {
		text := "#" + cleanNumber
		multiplier := 2
		styleCols := cols / 2
		if styleCols < 1 {
			styleCols = 1
		}
		available := styleCols
		if displayWidth(text) > styleCols {
			multiplier = 1
			available = cols
		}
		openW, closeW := "{DOUBLE_WIDTH}", "{/DOUBLE_WIDTH}"
		if multiplier != 2 {
			openW, closeW = "", ""
		}
		for _, seg := range kotWrap(kotNorm(text, pages), available) {
			lines = append(lines, "{CENTER}{BOLD}{DOUBLE_HEIGHT}"+openW+seg+closeW+"{/DOUBLE_HEIGHT}{/BOLD}{/CENTER}")
		}
	}
	lines = append(lines, "")
	stationLine := thermalSafeText(PrintLabel(lang, "print.kot.station")+": "+stationSafe,
		"Station: "+thermalSafeMetadata(stationSafe, caps), caps)
	lines = append(lines, kotNorm(stationLine, pages))
	orderNumberLocalized := strings.ReplaceAll(PrintLabel(lang, "pos.orderNumber"), "{number}", orderNumber)
	orderNumberLine := thermalSafeText(orderNumberLocalized, "Order #"+thermalSafeMetadata(orderNumber, caps), caps)
	lines = append(lines, kotNorm(orderNumberLine, pages))
	if tableName != "" {
		tableLine := thermalSafeText(strings.ReplaceAll(PrintLabel(lang, "pos.tableLabel"), "{name}", tableName),
			"Table: "+thermalSafeMetadata(tableName, caps), caps)
		lines = append(lines, kotNorm(tableLine, pages))
	}
	if kotType != "" {
		localized := PrintLabel(lang, "print.kot.type") + ": " + kotOrderTypeValue(lang, kotType)
		fallback := "Type: " + strings.ToUpper(strings.TrimSpace(strings.ReplaceAll(kotType, "_", " ")))
		orderTypeLine := fallback
		if !shouldUseOrderTypeFallback(localized, caps) {
			orderTypeLine = thermalSafeText(localized, fallback, caps)
		}
		lines = append(lines, kotNorm(orderTypeLine, pages))
	}
	if customerName != "" {
		customerLine := thermalSafeText(PrintLabel(lang, "pos.customer")+": "+customerName,
			"Customer: "+thermalSafeMetadata(customerName, caps), caps)
		lines = append(lines, kotNorm(customerLine, pages))
	}
	clock := kotTime(kotTicketTime(order, items), opts.Timezone)
	timeLine := thermalSafeText(PrintLabel(lang, "print.time")+": "+clock, "Time: "+clock, caps)
	lines = append(lines, kotNorm(timeLine, pages))
	if orderNotes != "" {
		lines = append(lines, "")
		noteLabel := thermalSafeText(PrintLabel(lang, "print.note"), "Note", caps)
		var wrapped []string
		for _, line := range strings.Split(noteLabel+": "+orderNotes, "\n") {
			wrapped = append(wrapped, kotWrap(kotNorm(line, pages), cols-6)...)
		}
		for i, seg := range wrapped {
			prefix := "   "
			if i == 0 {
				prefix = "!! "
			}
			lines = append(lines, "{DOUBLE_HEIGHT}{BOLD}"+prefix+seg+"{/BOLD}{/DOUBLE_HEIGHT}")
		}
	}
	lines = append(lines, bar, "")
	for _, it := range items {
		if !kotItemPending(it) {
			continue
		}
		prefix := kotQty(it.Quantity) + "x  "
		indent := strings.Repeat(" ", displayWidth(prefix))
		name := kotNorm(variantItemHeading(it.ProductName, it.VariantSelection), pages)
		for i, seg := range kotWrap(name, cols-displayWidth(prefix)) {
			lead := indent
			if i == 0 {
				lead = prefix
			}
			lines = append(lines, "{DOUBLE_HEIGHT}{BOLD}"+lead+seg+"{/BOLD}{/DOUBLE_HEIGHT}")
		}
		for _, addon := range it.Addons {
			if addon.Name == "" {
				continue
			}
			q := addon.Quantity
			if q <= 0 {
				q = 1
			}
			suffix := ""
			if q > 1 {
				suffix = " x" + kotQty(q)
			}
			max := cols - 4 - displayWidth(suffix)
			if max < 1 {
				max = 1
			}
			lines = append(lines, "  + "+kotTruncate(addon.Name, max, pages)+suffix)
		}
		if it.SpecialInstructions != "" {
			note := kotNorm(safeMultilinePrinterText(it.SpecialInstructions), pages)
			for i, seg := range kotWrap(note, cols-5) {
				prefix := "     "
				if i == 0 {
					prefix = "  >> "
				}
				lines = append(lines, prefix+seg)
			}
		}
	}
	lines = append(lines, "", bar, "{CUT}")
	return lines, BuildEscPos(lines, opts.CutMode, opts.CodePage)
}
