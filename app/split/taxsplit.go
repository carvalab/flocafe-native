package split

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"app/money"
)

func snapshotHasExclusiveTax(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return false
	}
	var snaps []struct {
		Lines []struct {
			TaxBehavior string `json:"taxBehavior"`
		} `json:"lines"`
	}
	if err := json.Unmarshal([]byte(raw), &snaps); err == nil {
		for _, s := range snaps {
			for _, l := range s.Lines {
				if l.TaxBehavior != "inclusive" && l.TaxBehavior != "exempt" && l.TaxBehavior != "" {
					return true
				}
			}
		}
	}
	return false
}

func mustMarshal(v any) string {
	b, err := json.Marshal(v)
	if err != nil || len(b) == 0 || string(b) == "null" {
		return "[]"
	}
	return string(b)
}

func parseNumber(v string) float64 {
	f, _ := strconv.ParseFloat(v, 64)
	return f
}

// flattenTaxBreakdown reads a flat or per-item nested tax breakdown array
// into one list of components. FloCafe's split children store nested arrays
// (main/routes/bills.ts:2346 allocateTaxBreakdown), so a re-split sees them.
func flattenBreakdownJSON(raw any, out *[]money.TaxBreakdown) {
	switch v := raw.(type) {
	case []any:
		for _, e := range v {
			flattenBreakdownJSON(e, out)
		}
	case map[string]any:
		amount, _ := v["amount"].(float64)
		rate, _ := v["rate"].(float64)
		title, _ := v["title"].(string)
		*out = append(*out, money.TaxBreakdown{Title: title, Rate: rate, Amount: amount})
	}
}

// taxBreakdownWeights ports getTaxBreakdownWeights (main/routes/bills.ts:1799):
// nested source breakdown arrays belong to the order's items, so each outer
// array is allocated by that item's quantity in each check.
func taxBreakdownWeights(raw string, items []SourceItem, checkItems [][]CheckItem) [][]float64 {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		return nil
	}
	var root any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		return nil
	}
	parsed, ok := root.([]any)
	if !ok || len(parsed) == 0 {
		return nil
	}
	if _, nested := parsed[0].([]any); !nested {
		return nil
	}
	out := make([][]float64, len(parsed))
	itemIndex := 0
	for outer := range parsed {
		for itemIndex < len(items) {
			item := items[itemIndex]
			itemIndex++
			if item.Status == "cancelled" || item.Status == "voided" || item.Status == "void_adjustment" || item.Status == "refunded" {
				continue
			}
			var bd any
			if strings.TrimSpace(item.TaxBreakdown) != "" {
				_ = json.Unmarshal([]byte(item.TaxBreakdown), &bd)
			}
			hasBreakdown := false
			if arr, ok := bd.([]any); ok && len(arr) > 0 {
				hasBreakdown = true
			}
			if !hasBreakdown {
				continue
			}
			weights := make([]float64, len(checkItems))
			for ci, ciItems := range checkItems {
				for _, entry := range ciItems {
					if entry.ItemID == item.ID {
						weights[ci] = float64(entry.Quantity)
					}
				}
			}
			out[outer] = weights
			break
		}
	}
	return out
}

// allocateTaxBreakdown allocates each tax component across checks in minor
// units, then reconciles the flat group to the check tax amounts like FloCafe
// (main/routes/bills.ts:1332). A nested source keeps FloCafe's per-item nested
// shape on every child bill.
func allocateTaxBreakdown(raw string, checkTaxMinors []int64, weights []float64,
	componentWeights [][]float64, factor int64) ([][]money.TaxBreakdown, []string) {
	rawTrim := strings.TrimSpace(raw)
	emptyFlat := make([][]money.TaxBreakdown, len(weights))
	if rawTrim == "" || rawTrim == "null" {
		out := make([]string, len(weights))
		for i := range out {
			out[i] = raw
		}
		return emptyFlat, out
	}
	var root any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		out := make([]string, len(weights))
		for i := range out {
			out[i] = raw
		}
		return emptyFlat, out
	}
	parsed, ok := root.([]any)
	if !ok || len(parsed) == 0 {
		out := make([]string, len(weights))
		for i := range out {
			out[i] = raw
		}
		return emptyFlat, out
	}
	_, nested := parsed[0].([]any)
	if !nested {
		// Flat source: flatten, allocate, reconcile to the check tax amounts.
		var flatSrc []money.TaxBreakdown
		flattenBreakdownJSON(root, &flatSrc)
		if len(flatSrc) == 0 {
			out := make([]string, len(weights))
			for i := range out {
				out[i] = raw
			}
			return emptyFlat, out
		}
		allocs := make([][]int64, len(flatSrc))
		sums := make([]int64, len(weights))
		for ci, comp := range flatSrc {
			allocs[ci] = money.AllocateSignedMinorUnits(sourceMinor(comp.Amount, factor), weights)
			for i := range allocs[ci] {
				sums[i] += allocs[ci][i]
			}
		}
		for i := range weights {
			delta := checkTaxMinors[i] - sums[i]
			if delta != 0 && len(flatSrc) > 0 {
				allocs[0][i] += delta
			}
		}
		flatOut := make([][]money.TaxBreakdown, len(weights))
		jsonOut := make([]string, len(weights))
		for i := range weights {
			flatOut[i] = make([]money.TaxBreakdown, len(flatSrc))
			for ci, comp := range flatSrc {
				flatOut[i][ci] = money.TaxBreakdown{Title: comp.Title, Rate: comp.Rate, Amount: minorToFloat(allocs[ci][i], factor)}
			}
			jsonOut[i] = mustMarshal(flatOut[i])
		}
		return flatOut, jsonOut
	}

	type compRef struct {
		outerIdx int
		innerIdx int
		minor    int64
	}
	var refs []compRef
	refIndex := map[[2]int]int{}
	for oi, outer := range parsed {
		arr, ok := outer.([]any)
		if !ok {
			continue
		}
		for ii, entry := range arr {
			m, ok := entry.(map[string]any)
			if !ok {
				continue
			}
			amount, _ := m["amount"].(float64)
			refIndex[[2]int{oi, ii}] = len(refs)
			refs = append(refs, compRef{outerIdx: oi, innerIdx: ii, minor: sourceMinor(amount, factor)})
		}
	}
	if len(refs) == 0 {
		out := make([]string, len(weights))
		for i := range out {
			out[i] = raw
		}
		return emptyFlat, out
	}
	ownerWeightsOf := func(c compRef) []float64 {
		if componentWeights == nil || c.outerIdx >= len(componentWeights) {
			return nil
		}
		candidate := componentWeights[c.outerIdx]
		if len(candidate) != len(weights) {
			return nil
		}
		for _, w := range candidate {
			if w > 0 {
				return candidate
			}
		}
		return nil
	}
	allocWeightsOf := func(c compRef) []float64 {
		if ow := ownerWeightsOf(c); ow != nil {
			return ow
		}
		return weights
	}
	compAllocs := make([][]int64, len(refs))
	for ci, ref := range refs {
		compAllocs[ci] = money.AllocateSignedMinorUnits(ref.minor, allocWeightsOf(ref))
	}
	type group struct {
		entries     [][]int64
		weights     []float64
		sourceMinor int64
	}
	groups := map[int]*group{}
	var groupOrder []int
	for ci, ref := range refs {
		g, ok := groups[ref.outerIdx]
		if !ok {
			g = &group{weights: allocWeightsOf(ref)}
			groups[ref.outerIdx] = g
			groupOrder = append(groupOrder, ref.outerIdx)
		}
		g.entries = append(g.entries, compAllocs[ci])
		g.sourceMinor += ref.minor
	}
	for _, oi := range groupOrder {
		g := groups[oi]
		target := money.AllocateSignedMinorUnits(g.sourceMinor, g.weights)
		reconcileAllocs(g.entries, target)
	}
	flatOut := make([][]money.TaxBreakdown, len(weights))
	jsonOut := make([]string, len(weights))
	for k := 0; k < len(weights); k++ {
		cloned := make([]any, len(parsed))
		for oi, outer := range parsed {
			arr, ok := outer.([]any)
			if !ok {
				cloned[oi] = outer
				continue
			}
			clonedArr := make([]any, len(arr))
			for ii, entry := range arr {
				m, ok := entry.(map[string]any)
				if !ok {
					clonedArr[ii] = entry
					continue
				}
				amount, _ := m["amount"].(float64)
				minor := sourceMinor(amount, factor)
				if idx, found := refIndex[[2]int{oi, ii}]; found {
					minor = compAllocs[idx][k]
				}
				next := make(map[string]any, len(m))
				for key, val := range m {
					next[key] = val
				}
				next["amount"] = minorToFloat(minor, factor)
				clonedArr[ii] = next
				flatOut[k] = append(flatOut[k], money.TaxBreakdown{Title: fmt.Sprint(next["title"]),
					Rate: toFloatAny(next["rate"]), Amount: minorToFloat(minor, factor)})
			}
			cloned[oi] = clonedArr
		}
		jsonOut[k] = mustMarshal(cloned)
	}
	return flatOut, jsonOut
}

func toFloatAny(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case json.Number:
		f, _ := x.Float64()
		return f
	case string:
		return parseNumber(x)
	}
	return 0
}

// reconcileAllocs ports reconcileSnapshotAllocations (main/routes/bill-item-projection.ts:79).
func reconcileAllocs(entries [][]int64, targets []int64) {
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

// allocateTaxSnapshots scales each snapshot line and component by the check
// weights and stamps splitAllocation, matching FloCafe's child snapshots.
func allocateTaxSnapshots(raw string, weights []float64, factor int64) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "null" {
		out := make([]string, len(weights))
		return out
	}
	out := make([]string, len(weights))
	for i := range weights {
		out[i] = allocateSnapshotForChild(raw, weights, i, factor)
	}
	return out
}

func allocateSnapshotForChild(raw string, weights []float64, child int, factor int64) string {
	var root any
	if err := json.Unmarshal([]byte(raw), &root); err != nil {
		return raw
	}
	snapshots, ok := root.([]any)
	if !ok {
		snapshots = []any{root}
	}
	for si, s := range snapshots {
		m, ok := s.(map[string]any)
		if !ok {
			continue
		}
		m["splitAllocation"] = "minor-unit-v1"
		lines, _ := m["lines"].([]any)
		for _, ln := range lines {
			line, ok := ln.(map[string]any)
			if !ok {
				continue
			}
			for _, field := range []string{"grossAmount", "taxableBase"} {
				if v, ok := line[field]; ok {
					line[field] = allocSnapshotValue(v, weights, child, factor)
				}
			}
			comps, _ := line["components"].([]any)
			var compSum int64
			allAllocated := len(comps) > 0
			for _, cn := range comps {
				comp, ok := cn.(map[string]any)
				if !ok {
					allAllocated = false
					continue
				}
				if v, has := comp["amount"]; has {
					before := snapshotMinor(v, factor)
					alloc := money.AllocateSignedMinorUnits(before, weights)[child]
					comp["amount"] = formatSnapshotAmount(v, alloc, factor)
					compSum += alloc
				} else {
					allAllocated = false
				}
			}
			if allAllocated {
				if tv, has := line["taxAmount"]; has {
					line["taxAmount"] = formatSnapshotAmount(tv, compSum, factor)
				}
			}
		}
		snapshots[si] = m
	}
	b, err := json.Marshal(snapshots)
	if err != nil {
		return raw
	}
	return string(b)
}

func allocSnapshotValue(v any, weights []float64, child int, factor int64) any {
	minor := snapshotMinor(v, factor)
	alloc := money.AllocateSignedMinorUnits(minor, weights)
	if child >= len(alloc) {
		return v
	}
	return formatSnapshotAmount(v, alloc[child], factor)
}

func snapshotMinor(v any, factor int64) int64 {
	switch n := v.(type) {
	case string:
		return sourceMinor(parseNumber(n), factor)
	case float64:
		return sourceMinor(n, factor)
	}
	return 0
}

func formatSnapshotAmount(original any, minor int64, factor int64) any {
	amount := float64(minor) / float64(factor)
	if _, isString := original.(string); isString {
		return strconv.FormatFloat(amount, 'f', decimalsOfFactor(factor), 64)
	}
	return amount
}

func decimalsOfFactor(factor int64) int {
	switch factor {
	case 1:
		return 0
	case 1000:
		return 3
	default:
		return 2
	}
}
