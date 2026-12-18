package money

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"app/tax"

	"github.com/shopspring/decimal"
)

func allocateDocumentTaxRounding(items []rollupItem, chargeTaxes chargeTaxSummary, currency string, ratio decimal.Decimal) ([]itemTaxResult, chargeTaxSummary, error) {
	isScaled := !ratio.Equal(decimal.NewFromInt(1))
	itemOutputs := make([]itemTaxResult, len(items))
	nextCharges := chargeTaxSummary{
		TaxAmount: chargeTaxes.TaxAmount, ExclusiveTaxAmount: chargeTaxes.ExclusiveTaxAmount,
		Breakdowns:   append([][]TaxBreakdown(nil), chargeTaxes.Breakdowns...),
		SnapshotJSON: append([]string(nil), chargeTaxes.SnapshotJSON...),
	}
	type entry struct {
		snap      *snapshotData
		line      *snapshotLine
		comp      *snapshotComponent
		raw       decimal.Decimal
		rounded   decimal.Decimal
		remainder decimal.Decimal
		orderIdx  int
	}
	type group struct {
		taxRounding   tax.TaxRounding
		currency      string
		components    []*entry
		itemIndices   []int
		chargeIndices []int
	}
	groups := map[string]*group{}
	var groupOrder []string
	itemSnapshots := map[int]*snapshotData{}
	chargeSnapshots := map[int]*snapshotData{}
	orderCounter := 0
	getGroup := func(snap *snapshotData) *group {
		key := fmt.Sprintf("%s\x00%v", snap.PackID, snap.TaxRounding)
		g, ok := groups[key]
		if !ok {
			g = &group{taxRounding: snap.TaxRounding, currency: snap.Currency}
			groups[key] = g
			groupOrder = append(groupOrder, key)
		}
		return g
	}
	for idx, item := range items {
		if item.Snapshot == "" {
			continue
		}
		var snap snapshotData
		if err := json.Unmarshal([]byte(item.Snapshot), &snap); err != nil {
			continue
		}
		if snap.TaxRounding.Scope != "document" || len(snap.Lines) == 0 {
			continue
		}
		itemSnapshots[idx] = &snap
		line := &snap.Lines[0]
		if item.LineIDOverride != "" {
			line.LineID = item.LineIDOverride
		}
		places := tax.CurrencyDecimals(currency)
		if snap.Currency != "" {
			places = tax.CurrencyDecimals(snap.Currency)
		} else if currency == "" {
			places = snap.TaxRounding.DecimalPlaces
		}
		if isScaled {
			scaleLine := func(v string) string {
				if v == "" {
					return v
				}
				d, err := decimal.NewFromString(v)
				if err != nil {
					return v
				}
				return tax.RoundSignificant(d.Mul(ratio), 20).Round(int32(places)).StringFixed(int32(places))
			}
			line.GrossAmount = scaleLine(line.GrossAmount)
			line.TaxableBase = scaleLine(line.TaxableBase)
		}
		g := getGroup(&snap)
		g.itemIndices = append(g.itemIndices, idx)
		for ci := range line.Components {
			comp := &line.Components[ci]
			amt, _ := decimal.NewFromString(comp.Amount)
			rem, _ := decimal.NewFromString(comp.RoundingRemainder)
			unscaledRaw := amt.Add(rem)
			raw := unscaledRaw
			if isScaled {
				raw = tax.RoundSignificant(unscaledRaw.Mul(ratio), 20)
			}
			g.components = append(g.components, &entry{snap: &snap, line: line, comp: comp, raw: raw, orderIdx: orderCounter})
			orderCounter++
		}
	}
	for cIdx, raw := range nextCharges.SnapshotJSON {
		var snap snapshotData
		if err := json.Unmarshal([]byte(raw), &snap); err != nil {
			continue
		}
		if snap.TaxRounding.Scope != "document" || len(snap.Lines) == 0 {
			continue
		}
		chargeSnapshots[cIdx] = &snap
		line := &snap.Lines[0]
		g := getGroup(&snap)
		g.chargeIndices = append(g.chargeIndices, cIdx)
		for ci := range line.Components {
			comp := &line.Components[ci]
			amt, _ := decimal.NewFromString(comp.Amount)
			rem, _ := decimal.NewFromString(comp.RoundingRemainder)
			rawv := amt.Add(rem)
			g.components = append(g.components, &entry{snap: &snap, line: line, comp: comp, raw: rawv, orderIdx: orderCounter})
			orderCounter++
		}
	}
	for _, key := range groupOrder {
		g := groups[key]
		places := tax.CurrencyDecimals(g.currency)
		if g.currency == "" {
			places = g.taxRounding.DecimalPlaces
		}
		quantum := decimal.New(1, int32(-places))
		sumRaw := decimal.Zero
		for _, e := range g.components {
			sumRaw = sumRaw.Add(e.raw)
		}
		target := roundMethod(sumRaw, places, g.taxRounding.Method)
		for _, e := range g.components {
			e.rounded = e.raw.RoundFloor(int32(places))
			e.remainder = e.raw.Sub(e.rounded)
		}
		sumRounded := decimal.Zero
		for _, e := range g.components {
			sumRounded = sumRounded.Add(e.rounded)
		}
		units := target.Sub(sumRounded).Div(quantum).Round(0)
		ordered := append([]*entry(nil), g.components...)
		sort.SliceStable(ordered, func(i, j int) bool {
			if cmp := ordered[j].remainder.Cmp(ordered[i].remainder); cmp != 0 {
				return cmp < 0
			}
			if cmp := strings.Compare(ordered[i].comp.RuleID, ordered[j].comp.RuleID); cmp != 0 {
				return cmp < 0
			}
			if cmp := strings.Compare(ordered[i].line.LineID, ordered[j].line.LineID); cmp != 0 {
				return cmp < 0
			}
			return ordered[i].orderIdx < ordered[j].orderIdx
		})
		idx := 0
		for units.GreaterThan(decimal.Zero) && len(ordered) > 0 {
			e := ordered[idx%len(ordered)]
			e.rounded = e.rounded.Add(quantum)
			units = units.Sub(decimal.NewFromInt(1))
			idx++
		}
		for _, e := range g.components {
			e.comp.Amount = e.rounded.StringFixed(int32(places))
			e.comp.RoundingRemainder = canonicalStr(e.raw.Sub(e.rounded))
		}
		for _, itemIdx := range g.itemIndices {
			snap := itemSnapshots[itemIdx]
			if snap == nil || len(snap.Lines) == 0 {
				continue
			}
			line := &snap.Lines[0]
			lineTax := decimal.Zero
			breakdown := []TaxBreakdown{}
			for _, c := range line.Components {
				amt, _ := decimal.NewFromString(c.Amount)
				lineTax = lineTax.Add(amt)
				rate, _ := strconv.ParseFloat(valueOrZero(c.Rate), 64)
				af, _ := amt.Float64()
				breakdown = append(breakdown, TaxBreakdown{Title: c.Label, Rate: rate, Amount: af})
			}
			line.TaxAmount = lineTax.StringFixed(int32(places))
			b, _ := json.Marshal(snap)
			itemOutputs[itemIdx] = itemTaxResult{
				TaxAmount: lineTax.InexactFloat64(), TaxBreakdown: breakdown,
				TaxType: taxTypeForSnapshotLine(line.TaxBehavior), Snapshot: string(b),
			}
		}
		for _, cIdx := range g.chargeIndices {
			snap := chargeSnapshots[cIdx]
			if snap == nil || len(snap.Lines) == 0 {
				continue
			}
			line := &snap.Lines[0]
			lineTax := decimal.Zero
			breakdown := []TaxBreakdown{}
			for _, c := range line.Components {
				amt, _ := decimal.NewFromString(c.Amount)
				lineTax = lineTax.Add(amt)
				rate, _ := strconv.ParseFloat(valueOrZero(c.Rate), 64)
				af, _ := amt.Float64()
				breakdown = append(breakdown, TaxBreakdown{Title: c.Label, Rate: rate, Amount: af})
			}
			line.TaxAmount = lineTax.StringFixed(int32(places))
			b, _ := json.Marshal(snap)
			nextCharges.SnapshotJSON[cIdx] = string(b)
			nextCharges.Breakdowns[cIdx] = breakdown
		}
	}
	if len(chargeSnapshots) > 0 && len(nextCharges.SnapshotJSON) > 0 {
		chargeAmount := decimal.Zero
		chargeExclusive := decimal.Zero
		for _, raw := range nextCharges.SnapshotJSON {
			var snap snapshotData
			if err := json.Unmarshal([]byte(raw), &snap); err != nil {
				continue
			}
			for _, line := range snap.Lines {
				lt, _ := decimal.NewFromString(line.TaxAmount)
				chargeAmount = chargeAmount.Add(lt)
				if line.TaxBehavior != "inclusive" {
					chargeExclusive = chargeExclusive.Add(lt)
				}
			}
		}
		nextCharges.TaxAmount = chargeAmount.InexactFloat64()
		nextCharges.ExclusiveTaxAmount = chargeExclusive.InexactFloat64()
	}
	return itemOutputs, nextCharges, nil
}

func taxTypeForSnapshotLine(behavior string) string {
	if behavior == "exempt" {
		return "none"
	}
	if behavior == "" {
		return "none"
	}
	return behavior
}

func canonicalStr(d decimal.Decimal) string {
	if d.IsZero() {
		return "0"
	}
	return d.String()
}

func roundMethod(v decimal.Decimal, places int, method tax.RoundingMethod) decimal.Decimal {
	switch method {
	case tax.HalfEven:
		return v.RoundBank(int32(places))
	case tax.Floor:
		return v.RoundFloor(int32(places))
	case tax.Ceiling:
		return v.RoundCeil(int32(places))
	default:
		return v.Round(int32(places))
	}
}

func rollupOrderTaxes(items []rollupItem, chargeTaxes chargeTaxSummary, currency string, decimals int, minor int64, itemTaxRatio decimal.Decimal, taxesEnabled bool) (float64, float64, taxRollup, error) {
	toSnapshotString := func(snap, override string) string {
		if snap == "" {
			return ""
		}
		if override == "" {
			return snap
		}
		var parsed snapshotData
		if err := json.Unmarshal([]byte(snap), &parsed); err == nil && len(parsed.Lines) > 0 {
			parsed.Lines[0].LineID = override
			b, _ := json.Marshal(parsed)
			return string(b)
		}
		return snap
	}
	if itemTaxRatio.Equal(decimal.NewFromInt(1)) {
		totalTax := decimal.Zero
		exclusiveTax := decimal.Zero
		breakdowns := [][]TaxBreakdown{}
		snapshots := []string{}
		for _, item := range items {
			it := decimal.NewFromFloat(item.TaxAmount)
			totalTax = totalTax.Add(it)
			if item.TaxType != "inclusive" {
				exclusiveTax = exclusiveTax.Add(it)
			}
			if len(item.Breakdown) > 0 {
				breakdowns = append(breakdowns, item.Breakdown)
			}
			if s := toSnapshotString(item.Snapshot, item.LineIDOverride); s != "" {
				snapshots = append(snapshots, s)
			}
		}
		itemTaxAmount := totalTax.InexactFloat64()
		itemExclusive := exclusiveTax.InexactFloat64()
		return itemTaxAmount, itemExclusive, combineItemAndChargeTaxes(itemTaxAmount, itemExclusive, breakdowns, snapshots, decimal.NewFromInt(1), chargeTaxes, minor), nil
	}
	var discountedAllocItems []itemTaxResult
	rollupChargeTaxes := chargeTaxes
	if taxesEnabled {
		var err error
		discountedAllocItems, rollupChargeTaxes, err = allocateDocumentTaxRounding(items, chargeTaxes, currency, itemTaxRatio)
		if err != nil {
			return 0, 0, taxRollup{}, err
		}
	}
	docTotal := decimal.Zero
	docExclusive := decimal.Zero
	nonDocTotal := decimal.Zero
	nonDocExclusive := decimal.Zero
	var nonDocBreakdowns [][]TaxBreakdown
	var nonDocSnapshots []string
	var nonDocBreakdownSlots []int
	var nonDocSnapshotSlots []int
	var combinedBreakdowns [][]TaxBreakdown
	var combinedSnapshots []string
	for idx, item := range items {
		var out itemTaxResult
		if idx < len(discountedAllocItems) {
			out = discountedAllocItems[idx]
		}
		if out.Snapshot != "" && out.TaxType != "" {
			it := decimal.NewFromFloat(out.TaxAmount)
			docTotal = docTotal.Add(it)
			if item.TaxType != "inclusive" {
				docExclusive = docExclusive.Add(it)
			}
			if len(out.TaxBreakdown) > 0 {
				combinedBreakdowns = append(combinedBreakdowns, out.TaxBreakdown)
			}
			combinedSnapshots = append(combinedSnapshots, out.Snapshot)
		} else {
			it := decimal.NewFromFloat(item.TaxAmount)
			nonDocTotal = nonDocTotal.Add(it)
			if item.TaxType != "inclusive" {
				nonDocExclusive = nonDocExclusive.Add(it)
			}
			if len(item.Breakdown) > 0 {
				nonDocBreakdownSlots = append(nonDocBreakdownSlots, len(combinedBreakdowns))
				combinedBreakdowns = append(combinedBreakdowns, []TaxBreakdown{})
				nonDocBreakdowns = append(nonDocBreakdowns, item.Breakdown)
			}
			nonDocSnapshotSlots = append(nonDocSnapshotSlots, len(combinedSnapshots))
			combinedSnapshots = append(combinedSnapshots, "")
			nonDocSnapshots = append(nonDocSnapshots, toSnapshotString(item.Snapshot, item.LineIDOverride))
		}
	}
	scaledNonDocTax := tax.RoundSignificant(nonDocTotal.Mul(itemTaxRatio), 20).Round(int32(decimals))
	scaledNonDocExclusive := tax.RoundSignificant(nonDocExclusive.Mul(itemTaxRatio), 20).Round(int32(decimals))
	if len(nonDocBreakdownSlots) > 0 {
		scaled := scaleTaxBreakdowns(nonDocBreakdowns, itemTaxRatio, scaledNonDocTax.InexactFloat64(), minor)
		for i, slot := range nonDocBreakdownSlots {
			if i < len(scaled) {
				combinedBreakdowns[slot] = scaled[i]
			}
		}
	}
	if len(nonDocSnapshotSlots) > 0 {
		scaledSnaps := scaleTaxSnapshots(nonDocSnapshots, itemTaxRatio, minor)
		cursor := 0
		for i, slot := range nonDocSnapshotSlots {
			if i < len(nonDocSnapshots) && nonDocSnapshots[i] != "" && cursor < len(scaledSnaps) {
				combinedSnapshots[slot] = scaledSnaps[cursor]
				cursor++
			} else {
				combinedSnapshots[slot] = ""
			}
		}
	}
	itemTaxAmount := docTotal.Add(scaledNonDocTax).InexactFloat64()
	itemExclusive := docExclusive.Add(scaledNonDocExclusive).InexactFloat64()
	return itemTaxAmount, itemExclusive, combineItemAndChargeTaxes(itemTaxAmount, itemExclusive, combinedBreakdowns, combinedSnapshots, decimal.NewFromInt(1), rollupChargeTaxes, minor), nil
}

// ComputeOrder is the single order totals entry point.
