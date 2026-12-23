package cashsessions

import (
	"math"
	"strconv"
	"strings"
)

// maxSafeInteger is JS Number.MAX_SAFE_INTEGER, the largest tolerance FloCafe accepts.
const maxSafeInteger = 1<<53 - 1

// varianceTolerance reads the tolerance in minor units; ok is false until the
// owner sets one, and then no shift is flagged (main/services/cash-variance.ts:28-34).
func varianceTolerance(m map[string]string) (cents int64, ok bool) {
	raw := strings.TrimSpace(m["cash_variance_tolerance_cents"])
	if raw == "" || strings.Trim(raw, "0123456789") != "" {
		return 0, false
	}
	cents, err := strconv.ParseInt(raw, 10, 64)
	return cents, err == nil && cents <= maxSafeInteger
}

// varianceFlag names a drawer outside the tolerance: "over", "short" or "".
// A system close never flags (main/services/cash-variance.ts:36-52).
func varianceFlag(m map[string]string, varianceCents int64, systemClosed bool) string {
	tolerance, ok := varianceTolerance(m)
	if !ok || systemClosed || math.Abs(float64(varianceCents)) <= float64(tolerance) {
		return ""
	}
	if varianceCents > 0 {
		return "over"
	}
	return "short"
}
