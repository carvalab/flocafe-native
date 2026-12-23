// Package receipt builds the bill receipt document and ESC/POS bytes.
// It ports the classic renderer path used by FloCafe (main/printers/document-classic.ts
// and main/printers/formatting-helpers.ts at c71c7e10) for the MVP bill shape.
package receipt

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type TableRef struct {
	Name string `json:"name"`
}

type Addon struct {
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity float64 `json:"quantity"`
}

type Item struct {
	ProductName         string          `json:"product_name"`
	Quantity            float64         `json:"quantity"`
	UnitPrice           float64         `json:"unit_price"`
	Total               float64         `json:"total"`
	Status              string          `json:"status"`
	SpecialInstructions string          `json:"special_instructions"`
	VariantSelection    json.RawMessage `json:"variant_selection"`
	Addons              []Addon         `json:"addons"`
}

type Order struct {
	OrderNumber string   `json:"order_number"`
	CreatedAt   string   `json:"created_at"`
	Type        string   `json:"type"`
	Table       TableRef `json:"table"`
	Items       []Item   `json:"items"`
}

type Bill struct {
	BillNumber      string   `json:"bill_number"`
	Subtotal        float64  `json:"subtotal"`
	DiscountAmount  float64  `json:"discount_amount"`
	CouponCode      string   `json:"coupon_code"`
	TaxAmount       float64  `json:"tax_amount"`
	Total           float64  `json:"total"`
	ServiceCharge   float64  `json:"service_charge"`
	PackagingCharge float64  `json:"packaging_charge"`
	DeliveryCharge  float64  `json:"delivery_charge"`
	TaxBreakdown    string   `json:"tax_breakdown"`
	TaxSnapshot     string   `json:"tax_snapshot"`
	PaymentDetails  string   `json:"payment_details"`
	PointsEarned    float64  `json:"points_earned"`
	PointsRedeemed  float64  `json:"points_redeemed"`
	PointsBalance   *float64 `json:"points_balance"`
}

type Business struct {
	Name                 string `json:"name"`
	Address              string `json:"address"`
	Phone                string `json:"phone"`
	Country              string `json:"country"`
	Currency             string `json:"currency"`
	Timezone             string `json:"timezone"`
	TrimDecimals         bool   `json:"trim_decimals"`
	ShowName             bool   `json:"show_name"`
	ShowAddress          bool   `json:"show_address"`
	ShowPhone            bool   `json:"show_phone"`
	ShowTax              bool   `json:"show_tax_breakdown"`
	ShowTable            bool   `json:"show_table_number"`
	ShowCustomerName     bool   `json:"show_customer_name"`
	ShowCustomerPhone    bool   `json:"show_customer_phone"`
	ShowLargeOrderNumber bool   `json:"show_large_order_number"`
	CustomerName         string `json:"customer_name"`
	CustomerPhone        string `json:"customer_phone"`
	FooterNote           string `json:"footer_note"`
	CurrencySymbol       string `json:"currency_symbol"`
}

type Options struct {
	Columns       int    `json:"columns"`
	Language      string `json:"language"`
	IsReprint     bool   `json:"isReprint"`
	UseUnicode    bool   `json:"useUnicode"`
	ArabicShaping bool   `json:"arabicShaping"`
	CutMode       string `json:"cutMode"`
	CodePage      string `json:"codePage"`
}

type TaxComponent struct {
	Title  string  `json:"title"`
	Rate   float64 `json:"rate"`
	Amount float64 `json:"amount"`
}

type Payment struct {
	Method         string   `json:"method"`
	Amount         float64  `json:"amount"`
	TenderedAmount *float64 `json:"tendered_amount,omitempty"`
	ChangeAmount   *float64 `json:"change_amount,omitempty"`
}

var currencySymbols = map[string]string{
	"USD": "$", "EUR": "€", "GBP": "£", "JPY": "¥", "INR": "₹", "GHS": "GH₵",
	"ARS": "$", "MXN": "$", "SGD": "$", "PHP": "₱", "IDR": "Rp", "SAR": "﷼", "ZAR": "R",
}

// CurrencySymbol returns the display symbol for an ISO currency code.
func CurrencySymbol(currency string) string {
	code := strings.ToUpper(strings.TrimSpace(currency))
	if s, ok := currencySymbols[code]; ok {
		return s
	}
	return code
}

func symbolFor(b Business) string {
	if b.CurrencySymbol != "" {
		return b.CurrencySymbol
	}
	if s, ok := currencySymbols[strings.ToUpper(b.Currency)]; ok {
		return s
	}
	return b.Currency
}

func fractionDigits(currency string) int {
	switch strings.ToUpper(currency) {
	case "BIF", "CLP", "COP", "DJF", "GNF", "ISK", "JPY", "KMF", "KRW", "PYG", "RWF", "UGX", "UYI", "VND", "VUV", "XAF", "XOF", "XPF":
		return 0
	case "BHD", "IQD", "JOD", "KWD", "LYD", "OMR", "TND":
		return 3
	}
	return 2
}

// localeForCountry maps the store country to the locale FloCafe's country
// profile uses (main/countries.ts).
func localeForCountry(country string) string {
	switch strings.ToUpper(strings.TrimSpace(country)) {
	case "IN":
		return "en-IN"
	case "GB":
		return "en-GB"
	case "JP":
		return "ja-JP"
	case "AE":
		return "ar-AE"
	case "DE":
		return "de-DE"
	}
	return "en-US"
}

// receiptCurrencySymbol resolves the CLDR symbol FloCafe uses for the tenant
// currency and locale (main/countries.ts getCurrencySymbol).
func receiptCurrencySymbol(currency, country string) string {
	code := strings.ToUpper(strings.TrimSpace(currency))
	switch code {
	case "JPY":
		return "￥"
	case "AED":
		return "د.إ."
	}
	if s, ok := currencySymbols[code]; ok {
		return s
	}
	return code
}

func formatAmountWithPrefix(value float64, prefix string, b Business) string {
	digits := fractionDigits(b.Currency)
	raw := fmt.Sprintf("%.*f", digits, value)
	sign := ""
	if strings.HasPrefix(raw, "-") {
		sign = "-"
		raw = raw[1:]
	}
	intPart := raw
	frac := ""
	if i := strings.IndexByte(raw, '.'); i >= 0 {
		intPart, frac = raw[:i], raw[i+1:]
	}
	// FloCafe trimDecimals drops the decimals only for a whole amount
	// (main/printers/formatting-helpers.ts:437-442).
	if b.TrimDecimals && frac != "" && strings.Trim(frac, "0") == "" {
		frac = ""
	}
	locale := localeForCountry(b.Country)
	thousands, decimal := ",", "."
	if locale == "de-DE" {
		thousands, decimal = ".", ","
	}
	var grouped strings.Builder
	// India (en-IN) groups the last three digits, then pairs.
	if locale == "en-IN" {
		head := len(intPart) - 3
		if head < 0 {
			head = 0
		}
		for i := 0; i < head; i++ {
			if i > 0 && (head-i)%2 == 0 {
				grouped.WriteString(thousands)
			}
			grouped.WriteRune(rune(intPart[i]))
		}
		if head > 0 {
			grouped.WriteString(thousands)
		}
		grouped.WriteString(intPart[head:])
	} else {
		for i, ch := range intPart {
			if i > 0 && (len(intPart)-i)%3 == 0 {
				grouped.WriteString(thousands)
			}
			grouped.WriteRune(ch)
		}
	}
	out := sign + grouped.String()
	if frac != "" {
		out += decimal + frac
	}
	return prefix + out
}

func formatAmount(value float64, b Business) string {
	return formatAmountWithPrefix(value, symbolFor(b), b)
}

func divider(cols int) string { return strings.Repeat("-", cols) }

func formatPoints(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

// isFullWidthCodePoint matches FloCafe displayCellWidth (shared/print/width.ts).
func isFullWidthCodePoint(r rune) bool {
	return r >= 0x1100 && (r <= 0x115f ||
		r == 0x2329 || r == 0x232a ||
		(r >= 0x2e80 && r <= 0xa4cf && r != 0x303f) ||
		(r >= 0xac00 && r <= 0xd7a3) ||
		(r >= 0xf900 && r <= 0xfaff) ||
		(r >= 0xfe10 && r <= 0xfe19) ||
		(r >= 0xfe30 && r <= 0xfe6f) ||
		(r >= 0xff00 && r <= 0xff60) ||
		(r >= 0xffe0 && r <= 0xffe6) ||
		(r >= 0x1f300 && r <= 0x1f64f) ||
		(r >= 0x1f900 && r <= 0x1f9ff) ||
		(r >= 0x20000 && r <= 0x3fffd))
}

func runeWidth(r rune) int {
	if unicode.Is(unicode.Mn, r) || unicode.Is(unicode.Me, r) || r == '\u200d' || r == '\ufe0f' {
		return 0
	}
	if isFullWidthCodePoint(r) {
		return 2
	}
	return 1
}

func displayWidth(s string) int {
	w := 0
	for _, r := range s {
		w += runeWidth(r)
	}
	return w
}

func truncateWidth(s string, width int) string {
	if displayWidth(s) <= width {
		return s
	}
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

func padRight(s string, width int) string {
	s = truncateWidth(s, width)
	if d := displayWidth(s); d < width {
		return s + strings.Repeat(" ", width-d)
	}
	return s
}

func rightAlign(s string, width int) string {
	if d := displayWidth(s); d < width {
		return strings.Repeat(" ", width-d) + s
	}
	return s
}

func financialRow(label, value string, cols int) string {
	lw := displayWidth(label)
	if lw+displayWidth(value)+1 <= cols {
		return label + rightAlign(value, cols-lw)
	}
	return label + "\n" + padRight("", 0) + rightAlign(value, cols)
}

func wrapText(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	if displayWidth(text) <= width {
		return []string{text}
	}
	var lines []string
	for displayWidth(text) > width {
		w, cut := 0, 0
		for i, r := range text {
			rw := runeWidth(r)
			if i > 0 && w+rw > width {
				break
			}
			w += rw
			cut = i + utf8.RuneLen(r)
		}
		if cut == 0 {
			_, size := utf8.DecodeRuneInString(text)
			cut = size
		}
		lines = append(lines, text[:cut])
		text = text[cut:]
	}
	if text != "" {
		lines = append(lines, text)
	}
	return lines
}

func parseSnapshotTax(snapshot string) []TaxComponent {
	if snapshot == "" {
		return nil
	}
	var snaps []struct {
		Lines []struct {
			Components []struct {
				Label  string `json:"label"`
				Rate   string `json:"rate"`
				Amount string `json:"amount"`
			} `json:"components"`
		} `json:"lines"`
	}
	if err := json.Unmarshal([]byte(snapshot), &snaps); err != nil {
		return nil
	}
	var out []TaxComponent
	for _, s := range snaps {
		for _, l := range s.Lines {
			for _, c := range l.Components {
				var rate, amount float64
				fmt.Sscanf(c.Rate, "%g", &rate)
				fmt.Sscanf(c.Amount, "%g", &amount)
				out = append(out, TaxComponent{Title: c.Label, Rate: rate, Amount: amount})
			}
		}
	}
	return out
}

func taxComponents(bill Bill) []TaxComponent {
	if bill.TaxBreakdown != "" {
		var out []TaxComponent
		if err := json.Unmarshal([]byte(bill.TaxBreakdown), &out); err == nil && len(out) > 0 {
			return mergeTax(out)
		}
		// orders.ts:2723-2754 writes one breakdown per item.
		out = nil
		var nested [][]TaxComponent
		if err := json.Unmarshal([]byte(bill.TaxBreakdown), &nested); err == nil {
			for _, item := range nested {
				out = append(out, item...)
			}
			if len(out) > 0 {
				return mergeTax(out)
			}
		}
	}
	return mergeTax(parseSnapshotTax(bill.TaxSnapshot))
}

// mergeTax sums lines with the same title and rate, in first-seen order, like
// mergeComponents in FloCafe main/services/tax-components.ts.
func mergeTax(in []TaxComponent) []TaxComponent {
	var out []TaxComponent
	index := map[string]int{}
	for _, c := range in {
		key := fmt.Sprintf("%s\x00%g", c.Title, c.Rate)
		if i, ok := index[key]; ok {
			out[i].Amount = math.Round((out[i].Amount+c.Amount)*1e6) / 1e6
			continue
		}
		index[key] = len(out)
		out = append(out, c)
	}
	return out
}

// variantItemHeading mirrors formatVariantItemHeading (main/printers/formatting-helpers.ts:407).
func variantItemHeading(productName string, raw json.RawMessage) string {
	if len(raw) == 0 {
		return productName
	}
	body := []byte(raw)
	var text string
	if json.Unmarshal(raw, &text) == nil {
		body = []byte(text)
	}
	var selection struct {
		Name string  `json:"name"`
		SKU  *string `json:"sku"`
	}
	if json.Unmarshal(body, &selection) != nil {
		return productName
	}
	name := strings.TrimSpace(selection.Name)
	if name == "" {
		return productName
	}
	sku := ""
	if selection.SKU != nil {
		sku = strings.TrimSpace(*selection.SKU)
	}
	if sku != "" {
		return productName + " (" + name + ") [" + sku + "]"
	}
	return productName + " (" + name + ")"
}

func normalizeFinancialValue(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "- ") {
		s = "-" + s[2:]
	}
	return s
}

func safeReceiptLine(value string) string {
	return safePrinterText(kotSpaceRunRe.ReplaceAllString(value, " "))
}

// addonRows mirrors addonRows (main/printers/formatting-helpers.ts:247).
// wrapWords mirrors wrapToDisplayCells (shared/print/width.ts:236): trim,
// split on whitespace, keep words together and break only over-long words.
func wrapWords(text string, width int) []string {
	maxCols := width
	if maxCols < 1 {
		maxCols = 1
	}
	words := strings.Fields(strings.TrimSpace(text))
	var lines []string
	current := ""
	for _, word := range words {
		if displayWidth(word) > maxCols {
			if current != "" {
				lines = append(lines, current)
				current = ""
			}
			for _, r := range word {
				cand := current + string(r)
				if current != "" && displayWidth(cand) > maxCols {
					lines = append(lines, current)
					current = ""
					cand = string(r)
				}
				current = cand
			}
			continue
		}
		cand := word
		if current != "" {
			cand = current + " " + word
		}
		if displayWidth(cand) <= maxCols {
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

func addonRows(name string, price float64, quantity float64, nameLen int, cols int, business Business, prefix string) []string {
	addonName := safeReceiptLine(name)
	qtySuffix := ""
	if quantity > 1 {
		qtySuffix = " x" + strconv.FormatFloat(quantity, 'f', -1, 64)
	}
	fullName := "  + " + addonName + qtySuffix
	if price == 0 {
		out := []string{}
		for _, line := range wrapWords(fullName, cols) {
			out = append(out, padRight(line, cols))
		}
		return out
	}
	priceStr := formatAmountWithPrefix(price, prefix, business)
	trimmedPrice := normalizeFinancialValue(priceStr)
	if nameLen >= 1 && nameLen+1+displayWidth(trimmedPrice) <= cols {
		inlinePrice := trimmedPrice
		if nameLen+1+displayWidth(priceStr) <= cols {
			inlinePrice = priceStr
		}
		if displayWidth(fullName) <= nameLen {
			label := padRight(fullName, nameLen)
			return []string{label + rightAlign(inlinePrice, cols-displayWidth(label))}
		}
		if nameLen >= 6 && nameLen <= cols-4 {
			nameLines := wrapWords(fullName, nameLen)
			firstLine := padRight(nameLines[0], nameLen)
			result := []string{firstLine + rightAlign(inlinePrice, cols-displayWidth(firstLine))}
			for i := 1; i < len(nameLines); i++ {
				result = append(result, "    "+nameLines[i])
			}
			return result
		}
	}
	if displayWidth(fullName)+1+displayWidth(trimmedPrice) <= cols {
		inlinePrice := trimmedPrice
		if displayWidth(fullName)+1+displayWidth(priceStr) <= cols {
			inlinePrice = priceStr
		}
		return []string{fullName + rightAlign(inlinePrice, cols-displayWidth(fullName))}
	}
	nameLines := wrapWords(fullName, cols)
	return append(nameLines, rightAlign(trimmedPrice, cols))
}

func BuildLines(order Order, bill Bill, business Business, opts Options) []string {
	cols := opts.Columns
	if cols <= 0 {
		cols = 48
	}
	lines := []string{"{INIT}"}
	pages := codePageOrder(opts.CodePage)
	prefix := resolveCurrencyPrefix(
		receiptCurrencySymbol(business.Currency, business.Country),
		opts.UseUnicode, pages, true, false, business.Currency,
	)
	if business.ShowName && business.Name != "" {
		lines = append(lines, "{STORE_NAME}{CENTER}{BOLD}{DOUBLE_HEIGHT}{DOUBLE_WIDTH}"+business.Name+"{/DOUBLE_WIDTH}{/DOUBLE_HEIGHT}{/BOLD}{/CENTER}")
	}
	if business.ShowCustomerName && business.CustomerName != "" {
		lines = append(lines, "{CENTER}{FONT_B}"+safeReceiptLine(business.CustomerName)+"{/FONT_B}{/CENTER}")
	}
	if business.ShowCustomerPhone && business.CustomerPhone != "" {
		lines = append(lines, "{CENTER}"+safeReceiptLine(business.CustomerPhone)+"{/CENTER}")
	}
	lines = append(lines, divider(cols))
	if business.ShowLargeOrderNumber {
		clean := strings.TrimPrefix(strings.TrimSpace(order.OrderNumber), "#")
		if clean != "" {
			lines = append(lines, "{CENTER}{BOLD}{DOUBLE_HEIGHT}{DOUBLE_WIDTH}#"+safeReceiptLine(clean)+"{/DOUBLE_WIDTH}{/DOUBLE_HEIGHT}{/BOLD}{/CENTER}")
		}
	}
	if bill.BillNumber != "" {
		lines = append(lines, "{CENTER}Invoice #: "+bill.BillNumber+"{/CENTER}")
	}
	if order.CreatedAt != "" {
		if t, ok := formatTimestamp(order.CreatedAt, business.Timezone, business.Country); ok {
			lines = append(lines, "{CENTER}"+t+"{/CENTER}")
		}
	}
	if business.ShowTable && order.Table.Name != "" {
		lines = append(lines, "{CENTER}Table: "+order.Table.Name+"{/CENTER}")
	}
	lines = append(lines, divider(cols))

	var items []Item
	maxAmountLen := 0
	for _, it := range order.Items {
		if it.Status == "cancelled" || it.Status == "voided" || it.Status == "void_adjustment" {
			continue
		}
		it.ProductName = safeReceiptLine(variantItemHeading(it.ProductName, it.VariantSelection))
		items = append(items, it)
		if l := displayWidth(formatAmountWithPrefix(it.Total, prefix, business)); l+1 > maxAmountLen {
			maxAmountLen = l + 1
		}
		for _, addon := range it.Addons {
			if addon.Price == 0 {
				continue
			}
			addonQty := 1.0
			if addon.Quantity > 0 {
				addonQty = addon.Quantity
			}
			itemQty := it.Quantity
			addonAmount := addon.Price * addonQty * itemQty
			if addonAmount == 0 {
				continue
			}
			if l := displayWidth(formatAmountWithPrefix(addonAmount, prefix, business)); l+1 > maxAmountLen {
				maxAmountLen = l + 1
			}
		}
	}
	amtLen := 10
	if maxAmountLen > amtLen {
		amtLen = maxAmountLen
	}
	if maxAmt := cols - 5; amtLen > maxAmt {
		amtLen = maxAmt
	}
	nameLen := cols - 4 - amtLen
	if nameLen < 1 {
		nameLen = 1
	}
	qtyW := 4
	lines = append(lines, padRight("Item", nameLen)+padRight("Qty", qtyW)+rightAlign("Amount", cols-nameLen-qtyW))
	lines = append(lines, divider(cols))
	for _, it := range items {
		name := it.ProductName
		amount := formatAmountWithPrefix(it.Total, prefix, business)
		qty := fmt.Sprintf("%g", it.Quantity)
		qtyPad := padRight(qty, qtyW)
		qtyPad = padRight(qtyPad, qtyW)
		nameLines := wrapText(name, nameLen-1)
		first := padRight(nameLines[0], nameLen) + qtyPad
		lines = append(lines, first+rightAlign(amount, cols-displayWidth(first)))
		for _, extra := range nameLines[1:] {
			lines = append(lines, extra)
		}
		for _, addon := range it.Addons {
			addonQty := 1.0
			if addon.Quantity > 0 {
				addonQty = addon.Quantity
			}
			addonAmount := addon.Price * addonQty * it.Quantity
			lines = append(lines, addonRows(addon.Name, addonAmount, addonQty, nameLen, cols, business, prefix)...)
		}
	}
	lines = append(lines, divider(cols))
	if bill.PointsRedeemed > 0 {
		lines = append(lines, financialRow("Points Redeemed", "-"+formatPoints(bill.PointsRedeemed)+" pts", cols))
	}
	lines = append(lines, financialRow("Subtotal", formatAmountWithPrefix(bill.Subtotal, prefix, business), cols))
	if bill.DiscountAmount != 0 {
		label := "Discount"
		if bill.CouponCode != "" {
			label += " (" + bill.CouponCode + ")" // shared/print/coupon-label.ts
		}
		lines = append(lines, financialRow(label, "-"+formatAmountWithPrefix(bill.DiscountAmount, prefix, business), cols))
	}
	var taxLines []TaxComponent
	for _, comp := range taxComponents(bill) {
		if comp.Amount != 0 {
			taxLines = append(taxLines, comp)
		}
	}
	// FloCafe renders tax breakdown lines before charges and grand total
	// (main/printers/document-classic.ts:466-469, 903-910).
	if business.ShowTax && len(taxLines) > 0 {
		for _, comp := range taxLines {
			label := comp.Title
			if comp.Rate != 0 {
				label += " @" + fmt.Sprintf("%g", comp.Rate) + "%"
			}
			lines = append(lines, financialRow(label, formatAmountWithPrefix(comp.Amount, prefix, business), cols))
		}
	} else if bill.TaxAmount != 0 {
		lines = append(lines, financialRow("Tax", formatAmountWithPrefix(bill.TaxAmount, prefix, business), cols))
	}
	if bill.ServiceCharge != 0 {
		lines = append(lines, financialRow("Service Charge", formatAmountWithPrefix(bill.ServiceCharge, prefix, business), cols))
	}
	if bill.DeliveryCharge != 0 {
		lines = append(lines, financialRow("Delivery", formatAmountWithPrefix(bill.DeliveryCharge, prefix, business), cols))
	}
	if bill.PackagingCharge != 0 {
		lines = append(lines, financialRow("Packaging", formatAmountWithPrefix(bill.PackagingCharge, prefix, business), cols))
	}
	lines = append(lines, "{BOLD}"+financialRow("TOTAL", formatAmountWithPrefix(bill.Total, prefix, business), cols)+"{/BOLD}")

	var payments []Payment
	if bill.PaymentDetails != "" {
		_ = json.Unmarshal([]byte(bill.PaymentDetails), &payments)
	}
	for _, p := range payments {
		if p.Method == "" {
			continue
		}
		label := strings.ToUpper(p.Method[:1]) + p.Method[1:]
		lines = append(lines, financialRow(label, formatAmountWithPrefix(p.Amount, prefix, business), cols))
		if strings.EqualFold(p.Method, "cash") {
			overTendered := p.TenderedAmount != nil && *p.TenderedAmount > p.Amount
			positiveChange := 0.0
			if p.ChangeAmount != nil && *p.ChangeAmount > 0 {
				positiveChange = *p.ChangeAmount
			}
			if overTendered || positiveChange > 0 {
				tendered := p.Amount
				if p.TenderedAmount != nil {
					tendered = *p.TenderedAmount
				}
				lines = append(lines, financialRow("Cash Received", formatAmountWithPrefix(tendered, prefix, business), cols))
				if positiveChange > 0 {
					lines = append(lines, financialRow("Change Returned", formatAmountWithPrefix(positiveChange, prefix, business), cols))
				}
			}
		}
	}
	if bill.PointsEarned > 0 || (bill.PointsBalance != nil && *bill.PointsBalance != 0) {
		lines = append(lines, divider(cols))
		if bill.PointsEarned > 0 {
			lines = append(lines, financialRow("Points Earned", formatPoints(bill.PointsEarned), cols))
		}
		if bill.PointsBalance != nil && *bill.PointsBalance != 0 {
			lines = append(lines, financialRow("Points Balance", formatPoints(*bill.PointsBalance), cols))
		}
	}
	var footerLines []string
	if business.ShowAddress && business.Address != "" {
		for _, ln := range strings.Split(business.Address, "\n") {
			if ln = strings.TrimSpace(ln); ln != "" {
				footerLines = append(footerLines, "{CENTER}"+ln+"{/CENTER}")
			}
		}
	}
	if business.ShowPhone && business.Phone != "" {
		footerLines = append(footerLines, "{CENTER}Ph: "+business.Phone+"{/CENTER}")
	}
	if business.FooterNote != "" {
		for _, ln := range strings.Split(business.FooterNote, "\n") {
			if ln = strings.TrimSpace(ln); ln != "" {
				footerLines = append(footerLines, "{CENTER}"+ln+"{/CENTER}")
			}
		}
	}
	// FloCafe's classic renderer adds the dash only when footer lines exist
	// (main/printers/document-classic.ts:575-578).
	if len(footerLines) > 0 {
		lines = append(lines, divider(cols))
		lines = append(lines, footerLines...)
	}
	lines = append(lines, "{CENTER}Thank you!{/CENTER}")
	lines = append(lines, "", "")
	lines = append(lines, "{CENTER}{FONT_B}Powered by FloPOS (flopos.com){/FONT_B}{/CENTER}")
	lines = append(lines, "{CUT}")
	return lines
}

func formatTimestamp(ts, timezone, country string) (string, bool) {
	layouts := []string{"2006-01-02 15:04:05", time.RFC3339}
	var parsed time.Time
	var err error
	for _, layout := range layouts {
		parsed, err = time.Parse(layout, ts)
		if err == nil {
			break
		}
	}
	if err != nil {
		return "", false
	}
	loc := time.UTC
	if timezone != "" {
		if l, e := time.LoadLocation(timezone); e == nil {
			loc = l
		}
	}
	t := parsed.In(loc)
	y, mo, d := t.Date()
	hh, mi, ss := t.Clock()
	hour12 := hh % 12
	if hour12 == 0 {
		hour12 = 12
	}
	switch localeForCountry(country) {
	case "en-IN":
		period := "am"
		if hh >= 12 {
			period = "pm"
		}
		return fmt.Sprintf("%02d/%02d/%d %d:%02d:%02d %s", d, int(mo), y, hour12, mi, ss, period), true
	case "en-GB":
		return fmt.Sprintf("%02d/%02d/%d %02d:%02d:%02d", d, int(mo), y, hh, mi, ss), true
	case "ja-JP":
		return fmt.Sprintf("%d/%02d/%02d %d:%02d:%02d", y, int(mo), d, hh, mi, ss), true
	case "ar-AE":
		period := "ص"
		if hh >= 12 {
			period = "م"
		}
		return fmt.Sprintf("%02d\u200f/%02d\u200f/%d %d:%02d:%02d %s", d, int(mo), y, hour12, mi, ss, period), true
	case "de-DE":
		return fmt.Sprintf("%02d.%02d.%d %02d:%02d:%02d", d, int(mo), y, hh, mi, ss), true
	default:
		period := "AM"
		if hh >= 12 {
			period = "PM"
		}
		return fmt.Sprintf("%02d/%02d/%d %d:%02d:%02d %s", int(mo), d, y, hour12, mi, ss, period), true
	}
}

var tokenReplacer = strings.NewReplacer(
	"{STORE_NAME}", "", "{CENTER}", "", "{/CENTER}", "", "{BOLD}", "", "{/BOLD}", "",
	"{DOUBLE_HEIGHT}", "", "{/DOUBLE_HEIGHT}", "", "{DOUBLE_WIDTH}", "", "{/DOUBLE_WIDTH}", "",
	"{FONT_B}", "", "{/FONT_B}", "",
)

func hasNonASCII(s string) bool {
	for _, r := range s {
		if r > 0x7f {
			return true
		}
	}
	return false
}

func isThermalRepresentable(text string, pages []codePage) bool {
	if hasArabicScript(text) {
		return false
	}
	norm := normalizeThermalText(text, pages)
	if hasArabicScript(norm) {
		return false
	}
	for _, r := range norm {
		if r > 0x7f && unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) {
			return false
		}
	}
	return selectCodePage(norm, pages) != nil
}

// BuildEscPos turns renderer lines into ESC/POS bytes, matching FloCafe buildEscPos.
func BuildEscPos(lines []string, cutMode, codePage string) []byte {
	return buildEscPos(lines, cutMode, codePage, false)
}

func buildEscPos(lines []string, cutMode, codePage string, useUnicode bool) []byte {
	pages := codePageOrder(codePage)
	hasNativeCodePage := false
	for _, p := range pages {
		if p.name != "ascii" {
			hasNativeCodePage = true
		}
	}
	active := pages[0]
	var buf []byte
	activeBold := false
	resetAll := func() {
		buf = append(buf, 0x1b, 0x45, 0x00, 0x1b, 0x21, 0x00, 0x1b, 0x61, 0x00)
		activeBold = false
	}
	for _, raw := range lines {
		line := raw
		if strings.TrimSpace(line) == "{INIT}" {
			buf = append(buf, 0x1b, 0x40)
			resetAll()
			if active.name != "ascii" {
				buf = append(buf, 0x1b, 0x74, active.id)
			}
			continue
		}
		if strings.TrimSpace(line) == "{FEED}" {
			buf = append(buf, 0x1b, 0x64, 0x05)
			continue
		}
		if strings.TrimSpace(line) == "{CUT}" {
			buf = append(buf, 0x1b, 0x64, 0x05)
			if cutMode == "partial" {
				buf = append(buf, 0x1d, 0x56, 0x42, 0x00)
			} else {
				buf = append(buf, 0x1d, 0x56, 0x00)
			}
			continue
		}
		line = strings.ReplaceAll(line, "{STORE_NAME}", "")
		printable := tokenReplacer.Replace(line)
		printable = strings.Map(func(r rune) rune {
			if r < 0x20 || r == 0x7f {
				return -1
			}
			return r
		}, printable)
		if !useUnicode && !hasNativeCodePage {
			printable = normalizeCurrencyToAscii(printable)
		}
		printable = normalizeThermalText(printable, pages)
		textWithoutCurrency := stripCurrencyTokens(printable)
		if hasNonASCII(textWithoutCurrency) && !isThermalRepresentable(textWithoutCurrency, pages) {
			continue
		}
		selected := selectCodePage(textWithoutCurrency, pages)
		if selected == nil {
			selected = &pages[0]
		}
		lineBold := strings.Contains(line, "{BOLD}")
		lineDH := strings.Contains(line, "{DOUBLE_HEIGHT}")
		lineDW := strings.Contains(line, "{DOUBLE_WIDTH}")
		lineFontB := strings.Contains(line, "{FONT_B}")
		center := strings.HasPrefix(line, "{CENTER}") && strings.Contains(line, "{/CENTER}")
		buf = append(buf, 0x1b, 0x61)
		if center {
			buf = append(buf, 0x01)
		} else {
			buf = append(buf, 0x00)
		}
		var mode byte
		if lineDH {
			mode |= 0x10
		}
		if lineDW {
			mode |= 0x20
		}
		if lineBold {
			mode |= 0x08
		}
		if lineFontB {
			mode |= 0x01
		}
		buf = append(buf, 0x1b, 0x21, mode)
		if selected.name != active.name {
			buf = append(buf, 0x1b, 0x74, selected.id)
			active = *selected
		}
		if lineBold {
			buf = append(buf, 0x1b, 0x45, 0x01)
			activeBold = true
		} else if activeBold {
			buf = append(buf, 0x1b, 0x45, 0x00)
			activeBold = false
		}
		buf = append(buf, encodeText(printable, *selected)...)
		buf = append(buf, 0x0a)
	}
	return buf
}

func Build(order Order, bill Bill, business Business, opts Options) ([]string, []byte, error) {
	lines := BuildLines(order, bill, business, opts)
	return lines, buildEscPos(lines, opts.CutMode, opts.CodePage, opts.UseUnicode), nil
}
