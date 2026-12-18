package money

import (
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"strings"

	"app/tax"

	"github.com/shopspring/decimal"
)

func jsNumberString(v float64) string {
	if v == math.Trunc(v) && math.Abs(v) < 1e21 {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// roundToFixed mimics Number(x.toFixed(decimals)) for positive money values.
func roundToFixed(v float64, decimals int) float64 {
	d := decimal.NewFromFloat(v).Round(int32(decimals))
	f, _ := d.Float64()
	return f
}

func computeDiscountTaxRatio(discountedSubtotal, subtotal float64) decimal.Decimal {
	base := decimal.NewFromFloat(subtotal)
	if base.LessThanOrEqual(decimal.Zero) {
		return decimal.NewFromInt(1)
	}
	discounted := decimal.NewFromFloat(discountedSubtotal)
	if discounted.LessThan(decimal.Zero) {
		discounted = decimal.Zero
	}
	if discounted.GreaterThan(base) {
		discounted = base
	}
	return discounted.Div(base)
}

// ---------- scaling / rollup (port of main/services/tax.ts) ----------

func aggregateTaxBreakdown(breakdowns [][]TaxBreakdown, minorFactor int64) []TaxBreakdown {
	type entry struct {
		title string
		rate  float64
		amt   decimal.Decimal
	}
	merged := map[string]*entry{}
	order := []string{}
	for _, breakdown := range breakdowns {
		for _, line := range breakdown {
			key := line.Title + "_" + jsNumberString(line.Rate)
			e, ok := merged[key]
			if !ok {
				e = &entry{title: line.Title, rate: line.Rate}
				merged[key] = e
				order = append(order, key)
			}
			sum := e.amt.Add(decimal.NewFromFloat(line.Amount))
			e.amt = decimal.NewFromFloat(tsRound(sum.InexactFloat64(), 4))
			_ = sum
		}
	}
	decimals := int(math.Round(math.Log10(float64(minorFactor))))
	out := []TaxBreakdown{}
	for _, key := range order {
		e := merged[key]
		out = append(out, TaxBreakdown{Title: e.title, Rate: e.rate, Amount: tsRound(e.amt.InexactFloat64(), decimals)})
	}
	return out
}

// tsRound is main/services/tax.ts round() using the string exponent trick.
func tsRound(value float64, decimals int) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	d := decimal.NewFromFloat(value).Shift(int32(decimals)).Round(0)
	r, _ := d.Shift(-int32(decimals)).Float64()
	return r
}

type scaleEntry struct {
	outer     int
	inner     int
	title     string
	comp      *snapshotComponent
	raw       decimal.Decimal
	rounded   decimal.Decimal
	remainder decimal.Decimal
}

func scaleTaxBreakdowns(breakdowns [][]TaxBreakdown, ratio decimal.Decimal, targetTaxAmount float64, minorFactor int64) [][]TaxBreakdown {
	decimals := int(math.Round(math.Log10(float64(minorFactor))))
	cloned := make([][]TaxBreakdown, len(breakdowns))
	for i := range breakdowns {
		cloned[i] = append([]TaxBreakdown(nil), breakdowns[i]...)
	}
	var entries []*scaleEntry
	scale := ratio
	for oi := range cloned {
		for ii := range cloned[oi] {
			c := &cloned[oi][ii]
			raw := tax.RoundSignificant(decimal.NewFromFloat(c.Amount).Mul(scale), 20)
			rounded := raw.Round(int32(decimals))
			entries = append(entries, &scaleEntry{
				outer: oi, inner: ii, title: c.Title,
				raw: raw, rounded: rounded, remainder: raw.Sub(rounded),
			})
		}
	}
	if len(entries) == 0 {
		return cloned
	}
	roundedTotal := decimal.Zero
	for _, e := range entries {
		roundedTotal = roundedTotal.Add(e.rounded)
	}
	minorDelta := decimal.NewFromFloat(targetTaxAmount).Sub(roundedTotal).
		Mul(decimal.NewFromInt(minorFactor)).Round(0).IntPart()
	direction := int64(1)
	if minorDelta < 0 {
		direction = -1
	} else if minorDelta == 0 {
		direction = 0
	}
	if minorDelta < 0 {
		minorDelta = -minorDelta
	}
	order := append([]*scaleEntry(nil), entries...)
	sort.SliceStable(order, func(i, j int) bool {
		var cmp int
		if direction >= 0 {
			cmp = order[j].remainder.Cmp(order[i].remainder)
		} else {
			cmp = order[i].remainder.Cmp(order[j].remainder)
		}
		if cmp != 0 {
			return cmp < 0
		}
		if tc := strings.Compare(order[i].title, order[j].title); tc != 0 {
			return tc < 0
		}
		if order[i].outer != order[j].outer {
			return order[i].outer < order[j].outer
		}
		return order[i].inner < order[j].inner
	})
	if len(order) > 0 {
		step := decimal.NewFromInt(direction).Div(decimal.NewFromInt(minorFactor))
		for index := int64(0); index < minorDelta; index++ {
			e := order[int(index)%len(order)]
			e.rounded = e.rounded.Add(step)
		}
	}
	for _, e := range entries {
		f, _ := e.rounded.Float64()
		cloned[e.outer][e.inner].Amount = f
	}
	return cloned
}

func scaleTaxSnapshots(snapshotsJSON []string, ratio decimal.Decimal, minorFactor int64) []string {
	decimals := int(math.Round(math.Log10(float64(minorFactor))))
	var snapshots []snapshotData
	for _, raw := range snapshotsJSON {
		if raw == "" {
			continue
		}
		var s snapshotData
		if err := json.Unmarshal([]byte(raw), &s); err == nil && s.Lines != nil {
			snapshots = append(snapshots, s)
		}
	}
	if ratio.Equal(decimal.NewFromInt(1)) {
		out := make([]string, len(snapshots))
		for i, s := range snapshots {
			b, _ := json.Marshal(s)
			out[i] = string(b)
		}
		return out
	}
	type entry struct {
		snap      *snapshotData
		line      *snapshotLine
		comp      *snapshotComponent
		raw       decimal.Decimal
		rounded   decimal.Decimal
		remainder decimal.Decimal
	}
	var entries []*entry
	for si := range snapshots {
		for li := range snapshots[si].Lines {
			line := &snapshots[si].Lines[li]
			for ci := range line.Components {
				c := &line.Components[ci]
				amount, _ := decimal.NewFromString(valueOrZero(&c.Amount))
				raw := tax.RoundSignificant(amount.Mul(ratio), 20)
				rounded := raw.Round(int32(decimals))
				entries = append(entries, &entry{snap: &snapshots[si], line: line, comp: c, raw: raw, rounded: rounded, remainder: raw.Sub(rounded)})
			}
		}
	}
	if len(entries) > 0 {
		total := decimal.Zero
		for _, e := range entries {
			amt, _ := decimal.NewFromString(valueOrZero(&e.comp.Amount))
			total = total.Add(amt)
		}
		target := tax.RoundSignificant(total.Mul(ratio), 20).Round(int32(decimals))
		roundedTotal := decimal.Zero
		for _, e := range entries {
			roundedTotal = roundedTotal.Add(e.rounded)
		}
		delta := target.Sub(roundedTotal).Mul(decimal.NewFromInt(minorFactor)).Round(0).IntPart()
		direction := int64(1)
		if delta < 0 {
			direction = -1
			delta = -delta
		} else if delta == 0 {
			direction = 0
		}
		order := append([]*entry(nil), entries...)
		sort.SliceStable(order, func(i, j int) bool {
			var cmp int
			if direction >= 0 {
				cmp = order[j].remainder.Cmp(order[i].remainder)
			} else {
				cmp = order[i].remainder.Cmp(order[j].remainder)
			}
			if cmp != 0 {
				return cmp < 0
			}
			li := order[i].comp.Label + order[i].comp.RuleID
			lj := order[j].comp.Label + order[j].comp.RuleID
			if c := strings.Compare(li, lj); c != 0 {
				return c < 0
			}
			return order[i].line.LineID < order[j].line.LineID
		})
		if len(order) > 0 {
			step := decimal.NewFromInt(direction).Div(decimal.NewFromInt(minorFactor))
			for index := int64(0); index < delta; index++ {
				e := order[int(index)%len(order)]
				e.rounded = e.rounded.Add(step)
			}
		}
		for _, e := range entries {
			e.comp.Amount = e.rounded.StringFixed(int32(decimals))
			e.comp.RoundingRemainder = e.raw.Sub(e.rounded).String()
		}
	}
	for si := range snapshots {
		for li := range snapshots[si].Lines {
			line := &snapshots[si].Lines[li]
			scaleVal := func(v string) string {
				if v == "" {
					return v
				}
				d, err := decimal.NewFromString(v)
				if err != nil {
					return v
				}
				return tax.RoundSignificant(d.Mul(ratio), 20).Round(int32(decimals)).StringFixed(int32(decimals))
			}
			line.GrossAmount = scaleVal(line.GrossAmount)
			line.TaxableBase = scaleVal(line.TaxableBase)
			sum := decimal.Zero
			for _, c := range line.Components {
				d, _ := decimal.NewFromString(c.Amount)
				sum = sum.Add(d)
			}
			line.TaxAmount = sum.StringFixed(int32(decimals))
		}
	}
	out := make([]string, len(snapshots))
	for i, s := range snapshots {
		b, _ := json.Marshal(s)
		out[i] = string(b)
	}
	return out
}

type rollupItem struct {
	TaxAmount      float64
	TaxType        string
	Breakdown      []TaxBreakdown
	Snapshot       string
	LineIDOverride string
}

type taxRollup struct {
	TaxAmount          float64
	ExclusiveTaxAmount float64
	Breakdowns         [][]TaxBreakdown
	SnapshotJSON       string
}

func combineItemAndChargeTaxes(itemTaxAmount, itemExclusiveTaxAmount float64, itemBreakdowns [][]TaxBreakdown, itemSnapshots []string, itemTaxRatio decimal.Decimal, chargeTaxes chargeTaxSummary, minorFactor int64) taxRollup {
	scaledBreakdowns := scaleTaxBreakdowns(itemBreakdowns, itemTaxRatio, itemTaxAmount, minorFactor)
	scaledSnapshots := scaleTaxSnapshots(itemSnapshots, itemTaxRatio, minorFactor)
	nonEmpty := [][]TaxBreakdown{}
	for _, b := range scaledBreakdowns {
		if len(b) > 0 {
			nonEmpty = append(nonEmpty, b)
		}
	}
	for _, b := range chargeTaxes.Breakdowns {
		if len(b) > 0 {
			nonEmpty = append(nonEmpty, b)
		}
	}
	totalTax := decimal.NewFromFloat(itemTaxAmount).Add(decimal.NewFromFloat(chargeTaxes.TaxAmount))
	exclusive := decimal.NewFromFloat(itemExclusiveTaxAmount).Add(decimal.NewFromFloat(chargeTaxes.ExclusiveTaxAmount))
	allSnapshots := append(append([]string{}, scaledSnapshots...), chargeTaxes.SnapshotJSON...)
	var snapshotJSON string
	parsed := []json.RawMessage{}
	for _, raw := range allSnapshots {
		if raw == "" {
			continue
		}
		var v json.RawMessage
		if err := json.Unmarshal([]byte(raw), &v); err == nil {
			parsed = append(parsed, v)
		}
	}
	if len(parsed) > 0 {
		b, _ := json.Marshal(parsed)
		snapshotJSON = string(b)
	}
	return taxRollup{
		TaxAmount: totalTax.InexactFloat64(), ExclusiveTaxAmount: exclusive.InexactFloat64(),
		Breakdowns: nonEmpty, SnapshotJSON: snapshotJSON,
	}
}

// allocateDocumentTaxRounding ports the document-scope part of allocateDocumentTaxRounding.
