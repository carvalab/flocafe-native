package money

import (
	"math"
	"sort"
)

// MinorFactor is the number of minor units in one major unit (100 for USD, 1 for JPY).
func MinorFactor(decimals int) int64 { return minorFactor(decimals) }

// AllocateMinorUnits ports FloCafe allocateMinorUnits (main/services/bill-item-projection.ts):
// largest-remainder allocation of integer minor units by weights, ties by index.
func AllocateMinorUnits(sourceMinor int64, weights []float64) []int64 {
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
	type entry struct {
		index     int
		remainder float64
	}
	base := make([]int64, n)
	remainders := make([]entry, n)
	var used int64
	for i := 0; i < n; i++ {
		exact := float64(sourceMinor) * effective[i] / totalWeight
		b := int64(math.Floor(exact))
		base[i] = b
		used += b
		remainders[i] = entry{index: i, remainder: exact - float64(b)}
	}
	left := sourceMinor - used
	sort.SliceStable(remainders, func(i, j int) bool {
		if math.Abs(remainders[j].remainder-remainders[i].remainder) > 1e-9 {
			return remainders[j].remainder > remainders[i].remainder
		}
		return remainders[i].index < remainders[j].index
	})
	for i := int64(0); i < left; i++ {
		base[remainders[int(i)%n].index]++
	}
	return base
}

// AllocateSignedMinorUnits allocates a signed amount, keeping the sign.
func AllocateSignedMinorUnits(sourceMinor int64, weights []float64) []int64 {
	sign := int64(1)
	if sourceMinor < 0 {
		sign = -1
		sourceMinor = -sourceMinor
	}
	out := AllocateMinorUnits(sourceMinor, weights)
	for i := range out {
		out[i] *= sign
	}
	return out
}

// AllocateEqualShares ports FloCafe allocateEqualShares (frontend/src/lib/money.ts):
// the first remainder shares carry one extra minor unit.
func AllocateEqualShares(totalMinor int64, count int) []int64 {
	if count <= 0 {
		return nil
	}
	quotient := totalMinor / int64(count)
	remainder := totalMinor % int64(count)
	out := make([]int64, count)
	for i := range out {
		out[i] = quotient
		if int64(i) < remainder {
			out[i]++
		}
	}
	return out
}
