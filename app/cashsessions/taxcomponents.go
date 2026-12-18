package cashsessions

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// TaxComponent is FloCafe's DisplayTaxComponent (main/services/tax-components.ts:5):
// the receipt and Z-report tax rows.
type TaxComponent struct {
	Title  string   `json:"title"`
	Rate   *float64 `json:"rate"`
	Amount float64  `json:"amount"`
}

type decComponent struct {
	title  string
	rate   *decimal.Decimal
	amount decimal.Decimal
}

type taxSource struct {
	TaxSnapshot  any
	TaxBreakdown any
	Status       string
}

type taxDocument struct {
	taxSource
	TaxAmount any
	Items     []taxSource
}

const splitTaxSnapshotVersion = "minor-unit-v1"

func parseJSONLoose(v any) any {
	s, ok := v.(string)
	if !ok {
		return v
	}
	var out any
	dec := json.NewDecoder(strings.NewReader(s))
	dec.UseNumber()
	if err := dec.Decode(&out); err != nil {
		return s
	}
	return out
}

func decimalOrNil(v any) (decimal.Decimal, bool) {
	switch x := v.(type) {
	case json.Number:
		d, err := decimal.NewFromString(x.String())
		return d, err == nil
	case string:
		d, err := decimal.NewFromString(x)
		return d, err == nil
	case float64:
		return decimal.NewFromFloat(x), true
	case int64:
		return decimal.NewFromInt(x), true
	case decimal.Decimal:
		return x, true
	}
	return decimal.Zero, false
}

func decPtrString(d *decimal.Decimal) string {
	if d == nil {
		return ""
	}
	return d.String()
}

func hasSplitAllocatedSnapshot(value any) bool {
	parsed := parseJSONLoose(value)
	if arr, ok := parsed.([]any); ok {
		for _, e := range arr {
			if hasSplitAllocatedSnapshot(e) {
				return true
			}
		}
		return false
	}
	m, ok := parsed.(map[string]any)
	if !ok {
		return false
	}
	if m["splitAllocation"] != splitTaxSnapshotVersion {
		return false
	}
	_, ok = m["lines"].([]any)
	return ok
}

func flattenSnapshots(value any, onlyCharge bool) (bool, []decComponent) {
	parsed := parseJSONLoose(value)
	if arr, ok := parsed.([]any); ok {
		present := false
		var comps []decComponent
		for _, e := range arr {
			p, c := flattenSnapshots(e, onlyCharge)
			present = present || p
			comps = append(comps, c...)
		}
		return present, comps
	}
	m, ok := parsed.(map[string]any)
	if !ok {
		return false, nil
	}
	lines, ok := m["lines"].([]any)
	if !ok {
		return false, nil
	}
	if onlyCharge {
		if _, ok := m["chargeKind"].(string); !ok {
			return false, nil
		}
	}
	var comps []decComponent
	for _, ln := range lines {
		line, ok := ln.(map[string]any)
		if !ok {
			continue
		}
		lineComps, ok := line["components"].([]any)
		if !ok {
			continue
		}
		for _, c := range lineComps {
			raw, ok := c.(map[string]any)
			if !ok {
				continue
			}
			amount, ok := decimalOrNil(raw["amount"])
			if !ok {
				continue
			}
			rate, hasRate := decimalOrNil(raw["rate"])
			var ratePtr *decimal.Decimal
			if hasRate {
				ratePtr = &rate
			}
			title := firstString(raw["label"], raw["title"], raw["name"], raw["ruleId"], "Tax")
			comps = append(comps, decComponent{title: title, rate: ratePtr, amount: amount})
		}
	}
	return true, comps
}

func firstString(vals ...any) string {
	for _, v := range vals {
		if s, ok := v.(string); ok && s != "" {
			return s
		}
	}
	return ""
}

func flattenLegacyBreakdown(value any) []decComponent {
	parsed := parseJSONLoose(value)
	arr, ok := parsed.([]any)
	if !ok {
		return nil
	}
	var comps []decComponent
	for _, entry := range arr {
		if _, isArr := entry.([]any); isArr {
			comps = append(comps, flattenLegacyBreakdown(entry)...)
			continue
		}
		raw, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		amount, ok := decimalOrNil(raw["amount"])
		if !ok || amount.IsZero() {
			continue
		}
		rate, hasRate := decimalOrNil(raw["rate"])
		var ratePtr *decimal.Decimal
		if hasRate {
			ratePtr = &rate
		}
		title := firstString(raw["title"], raw["name"], "Tax")
		comps = append(comps, decComponent{title: title, rate: ratePtr, amount: amount})
	}
	return comps
}

func compKey(c decComponent) string {
	return c.title + "\x00" + decPtrString(c.rate)
}

func round6(d decimal.Decimal) decimal.Decimal {
	return d.Round(6)
}

func rateFloat(d *decimal.Decimal) *float64 {
	if d == nil {
		return nil
	}
	f, _ := d.Float64()
	return &f
}

func mergeDecComponents(components []decComponent) []TaxComponent {
	type entry struct {
		title string
		rate  *decimal.Decimal
		amt   decimal.Decimal
	}
	merged := map[string]*entry{}
	var order []string
	for _, c := range components {
		key := compKey(c)
		e, ok := merged[key]
		if !ok {
			rateCopy := c.rate
			e = &entry{title: c.title, rate: rateCopy}
			merged[key] = e
			order = append(order, key)
		}
		e.amt = e.amt.Add(c.amount)
	}
	out := make([]TaxComponent, 0, len(order))
	for _, key := range order {
		e := merged[key]
		amt, _ := round6(e.amt).Float64()
		out = append(out, TaxComponent{Title: e.title, Rate: rateFloat(e.rate), Amount: amt})
	}
	return out
}

func toDecComponents(list []TaxComponent) []decComponent {
	out := make([]decComponent, len(list))
	for i, c := range list {
		var rate *decimal.Decimal
		if c.Rate != nil {
			d := decimal.NewFromFloat(*c.Rate)
			rate = &d
		}
		out[i] = decComponent{title: c.Title, rate: rate, amount: decimal.NewFromFloat(c.Amount)}
	}
	return out
}

func reconcileTotal(components []TaxComponent, targetValue any) []TaxComponent {
	target, ok := decimalOrNil(targetValue)
	if !ok {
		return components
	}
	if len(components) == 0 {
		if target.IsZero() {
			return []TaxComponent{}
		}
		amt, _ := round6(target).Float64()
		return []TaxComponent{{Title: "Tax", Rate: nil, Amount: amt}}
	}
	current := decimal.Zero
	for _, c := range components {
		current = current.Add(decimal.NewFromFloat(c.Amount))
	}
	if current.Equal(target) {
		return components
	}
	if current.IsZero() {
		if target.IsZero() {
			return components
		}
		amt, _ := round6(target).Float64()
		return []TaxComponent{{Title: "Tax", Rate: nil, Amount: amt}}
	}
	ratio := target.Div(current)
	reconciled := make([]TaxComponent, len(components))
	for i, c := range components {
		amt := round6(decimal.NewFromFloat(c.Amount).Mul(ratio))
		f, _ := amt.Float64()
		reconciled[i] = TaxComponent{Title: c.Title, Rate: c.Rate, Amount: f}
	}
	allocated := decimal.Zero
	for _, c := range reconciled {
		allocated = allocated.Add(decimal.NewFromFloat(c.Amount))
	}
	last := len(reconciled) - 1
	finalAmt, _ := round6(decimal.NewFromFloat(reconciled[last].Amount).Add(target.Sub(allocated))).Float64()
	reconciled[last].Amount = finalAmt
	return reconciled
}

func isTerminalStatus(status string) bool {
	switch status {
	case "cancelled", "voided", "void_adjustment", "refunded":
		return true
	}
	return false
}

func legacyItemComponents(document taxDocument) []decComponent {
	var out []decComponent
	for _, item := range document.Items {
		if isTerminalStatus(item.Status) {
			continue
		}
		present, _ := flattenSnapshots(item.TaxSnapshot, false)
		if present {
			continue
		}
		out = append(out, flattenLegacyBreakdown(item.TaxBreakdown)...)
	}
	return out
}

func documentLegacyComponents(document taxDocument, covered []decComponent) []decComponent {
	remaining := map[string]decimal.Decimal{}
	addRemaining := func(c decComponent) {
		key := compKey(c)
		remaining[key] = remaining[key].Add(c.amount)
	}
	for _, c := range append(legacyItemComponents(document), covered...) {
		addRemaining(c)
	}
	var out []decComponent
	for _, component := range flattenLegacyBreakdown(document.TaxBreakdown) {
		key := compKey(component)
		itemAmount := remaining[key]
		sameSign := itemAmount.IsZero() || component.amount.IsZero() ||
			itemAmount.IsPositive() == component.amount.IsPositive()
		consumed := decimal.Zero
		if sameSign {
			consumed = decimal.Min(itemAmount.Abs(), component.amount.Abs())
			if component.amount.IsNegative() {
				consumed = consumed.Neg()
			}
		}
		residual := component.amount.Sub(consumed)
		remaining[key] = itemAmount.Sub(consumed)
		if !residual.IsZero() {
			c := component
			c.amount = residual
			out = append(out, c)
		}
	}
	return out
}

func mergeComponentsDec(components []decComponent) []TaxComponent {
	return mergeDecComponents(components)
}

func componentsToDec(list []TaxComponent) []decComponent {
	return toDecComponents(list)
}

// resolveTaxComponents ports main/services/tax-components.ts:257.
func resolveTaxComponents(document taxDocument) []TaxComponent {
	if hasSplitAllocatedSnapshot(document.TaxSnapshot) {
		present, splitComps := flattenSnapshots(document.TaxSnapshot, false)
		if present {
			hasItemSnapshot := false
			for _, item := range document.Items {
				if p, _ := flattenSnapshots(item.TaxSnapshot, false); p {
					hasItemSnapshot = true
					break
				}
			}
			snapshotComps := splitComps
			if !hasItemSnapshot {
				filtered := make([]decComponent, 0, len(splitComps))
				for _, c := range splitComps {
					if !c.amount.IsZero() {
						filtered = append(filtered, c)
					}
				}
				snapshotComps = filtered
			}
			represented := mergeComponentsDec(append(snapshotComps, legacyItemComponents(document)...))
			target, hasTarget := decimalOrNil(document.TaxAmount)
			representedTotal := decimal.Zero
			for _, c := range represented {
				representedTotal = representedTotal.Add(decimal.NewFromFloat(c.Amount))
			}
			needsResidual := !hasTarget ||
				(!target.IsZero() && ((target.IsNegative() && representedTotal.GreaterThan(target)) ||
					(!target.IsNegative() && representedTotal.LessThan(target))))
			all := componentsToDec(represented)
			if needsResidual {
				all = append(all, documentLegacyComponents(document, snapshotComps)...)
			}
			return reconcileTotal(mergeComponentsDec(all), document.TaxAmount)
		}
	}
	var activeItems []taxSource
	for _, item := range document.Items {
		if !isTerminalStatus(item.Status) {
			activeItems = append(activeItems, item)
		}
	}
	if len(activeItems) > 0 {
		var components []decComponent
		var itemSnapshotComponents []decComponent
		hasItemTaxEvidence := false
		hasSnapshotEvidence := false
		for _, item := range activeItems {
			present, snapComps := flattenSnapshots(item.TaxSnapshot, false)
			var legacy []decComponent
			if !present {
				legacy = flattenLegacyBreakdown(item.TaxBreakdown)
			}
			if present {
				hasSnapshotEvidence = true
			}
			if present || len(legacy) > 0 {
				hasItemTaxEvidence = true
			}
			if present {
				components = append(components, snapComps...)
				itemSnapshotComponents = append(itemSnapshotComponents, snapComps...)
			} else {
				components = append(components, legacy...)
			}
		}
		if hasItemTaxEvidence {
			chargePresent, chargeComps := flattenSnapshots(document.TaxSnapshot, true)
			if !hasSnapshotEvidence && !chargePresent {
				if docLegacy := flattenLegacyBreakdown(document.TaxBreakdown); len(docLegacy) > 0 {
					return mergeDecComponents(docLegacy)
				}
			}
			if chargePresent {
				chargeComponents := mergeComponentsDec(chargeComps)
				chargeTotal := decimal.Zero
				for _, c := range chargeComponents {
					chargeTotal = chargeTotal.Add(decimal.NewFromFloat(c.Amount))
				}
				var itemTarget any
				if docTotal, ok := decimalOrNil(document.TaxAmount); ok {
					itemTarget = docTotal.Sub(chargeTotal).String()
				}
				combined := componentsToDec(reconcileTotal(mergeComponentsDec(components), itemTarget))
				combined = append(combined, componentsToDec(chargeComponents)...)
				combined = append(combined, documentLegacyComponents(document,
					append(itemSnapshotComponents, chargeComps...))...)
				return mergeComponentsDec(combined)
			}
			legacyItems := legacyItemComponents(document)
			var documentResidual []decComponent
			if hasSnapshotEvidence && ((document.TaxAmount != nil) || len(legacyItems) > 0) {
				documentResidual = documentLegacyComponents(document, itemSnapshotComponents)
			}
			return reconcileTotal(mergeComponentsDec(append(components, documentResidual...)), document.TaxAmount)
		}
	}
	present, snapComps := flattenSnapshots(document.TaxSnapshot, false)
	var merged []TaxComponent
	if present {
		merged = mergeComponentsDec(append(snapComps, documentLegacyComponents(document, snapComps)...))
	} else {
		merged = mergeComponentsDec(flattenLegacyBreakdown(document.TaxBreakdown))
	}
	if present || len(merged) == 0 {
		return reconcileTotal(merged, document.TaxAmount)
	}
	return reconcileTotal(merged, nil)
}

func mergeDisplayTaxComponents(lists [][]TaxComponent) []TaxComponent {
	var all []decComponent
	for _, list := range lists {
		all = append(all, componentsToDec(list)...)
	}
	return mergeComponentsDec(all)
}

func roundComponentsToMinorUnits(components []TaxComponent, minorFactor int64) ([]int64, int64) {
	factor := decimal.NewFromInt(minorFactor)
	exact := make([]decimal.Decimal, len(components))
	allIntegers := true
	for i, c := range components {
		exact[i] = decimal.NewFromFloat(c.Amount).Mul(factor)
		if !exact[i].IsInteger() {
			allIntegers = false
		}
	}
	if allIntegers {
		compMinors := make([]int64, len(components))
		var total int64
		for i, m := range exact {
			compMinors[i] = m.IntPart()
			total += compMinors[i]
		}
		return compMinors, total
	}
	totalExact := decimal.Zero
	for _, m := range exact {
		totalExact = totalExact.Add(m)
	}
	totalMinor := totalExact.Round(0).IntPart()
	compMinors := make([]int64, len(components))
	var sum int64
	for i, m := range exact {
		if m.IsNegative() {
			compMinors[i] = m.Ceil().IntPart()
		} else {
			compMinors[i] = m.Floor().IntPart()
		}
		sum += compMinors[i]
	}
	delta := totalMinor - sum
	if delta != 0 && len(compMinors) > 0 {
		sign := int64(1)
		if delta < 0 {
			sign = -1
		}
		type rankedEntry struct {
			index     int
			remainder decimal.Decimal
		}
		ranked := make([]rankedEntry, len(exact))
		for i, m := range exact {
			var rem decimal.Decimal
			if sign > 0 {
				rem = m.Sub(decimal.NewFromInt(compMinors[i]))
			} else {
				rem = decimal.NewFromInt(compMinors[i]).Sub(m)
			}
			ranked[i] = rankedEntry{index: i, remainder: rem}
		}
		// Stable sort by remainder descending, ties by original index.
		for i := 1; i < len(ranked); i++ {
			for j := i; j > 0; j-- {
				a, b := ranked[j-1], ranked[j]
				diff := b.remainder.Sub(a.remainder)
				if diff.IsPositive() || (diff.IsZero() && b.index < a.index) {
					ranked[j-1], ranked[j] = ranked[j], ranked[j-1]
				} else {
					break
				}
			}
		}
		absDelta := delta
		if absDelta < 0 {
			absDelta = -absDelta
		}
		for i := int64(0); i < absDelta; i++ {
			compMinors[ranked[int(i)%len(ranked)].index] += sign
		}
	}
	return compMinors, totalMinor
}

func allocateSignedMinorUnits(sourceMinor int64, weights []float64) []int64 {
	sign := int64(1)
	abs := sourceMinor
	if abs < 0 {
		sign = -1
		abs = -abs
	}
	base := allocateMinorUnits(abs, weights)
	for i := range base {
		base[i] *= sign
	}
	return base
}

func allocateMinorUnits(sourceMinor int64, weights []float64) []int64 {
	n := len(weights)
	if n == 0 {
		return nil
	}
	totalWeight := 0.0
	for _, w := range weights {
		totalWeight += w
	}
	effective := weights
	if totalWeight == 0 {
		effective = make([]float64, n)
		for i := range effective {
			effective[i] = 1
		}
		totalWeight = float64(n)
	}
	base := make([]int64, n)
	remainders := make([]float64, n)
	var used int64
	for i := 0; i < n; i++ {
		exact := float64(sourceMinor) * effective[i] / totalWeight
		b := int64(exact)
		if exact < 0 {
			b = -int64(-exact)
		}
		base[i] = b
		used += b
		remainders[i] = exact - float64(b)
	}
	left := sourceMinor - used
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	for i := 1; i < n; i++ {
		for j := i; j > 0; j-- {
			a, b := order[j-1], order[j]
			if remainders[b] > remainders[a]+1e-9 || (absFloat(remainders[b]-remainders[a]) <= 1e-9 && b < a) {
				order[j-1], order[j] = order[j], order[j-1]
			} else {
				break
			}
		}
	}
	for i := int64(0); i < left; i++ {
		base[order[int(i)%n]]++
	}
	return base
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

func reconcileSnapshotAllocations(entries [][]int64, targets []int64) {
	if len(entries) == 0 || len(targets) == 0 {
		return
	}
	deltas := make([]int64, len(targets))
	for i, target := range targets {
		var sum int64
		for _, e := range entries {
			if i < len(e) {
				sum += e[i]
			}
		}
		deltas[i] = target - sum
	}
	for {
		deficit, excess := -1, -1
		for i, d := range deltas {
			if d > 0 && deficit == -1 {
				deficit = i
			}
			if d < 0 && excess == -1 {
				excess = i
			}
		}
		if deficit == -1 || excess == -1 {
			return
		}
		moved := false
		for _, e := range entries {
			if excess < len(e) && e[excess] > 0 {
				e[excess]--
				if deficit < len(e) {
					e[deficit]++
				}
				moved = true
				break
			}
		}
		if !moved {
			for _, e := range entries {
				if deficit < len(e) && e[deficit] < 0 {
					e[deficit]++
					if excess < len(e) {
						e[excess]--
					}
					moved = true
					break
				}
			}
		}
		if !moved {
			return
		}
		deltas[excess]++
		deltas[deficit]--
	}
}

func parseFloatSettingLoose(m map[string]string, key, fallback string) float64 {
	v := strings.TrimSpace(m[key])
	if v == "" {
		v = fallback
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0
	}
	return f
}
