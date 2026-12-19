package main

import "testing"

// Tab order follows reading order (WCAG 2.4.3): down a column, left to right
// in a row, and from the end of one column to the top of the next column to
// its right (a sidebar, then its content, as macOS System Settings does).
func TestTabOrderRule(t *testing.T) {
	nav := uxFrame{X: 24, Y: 700, W: 224, H: 44}
	for _, tc := range []struct {
		name string
		cur  uxFrame
		want bool
	}{
		{"next row down", uxFrame{X: 24, Y: 760, W: 224, H: 44}, false},
		{"right in the same row", uxFrame{X: 260, Y: 700, W: 80, H: 44}, false},
		{"top of the next column to the right", uxFrame{X: 264, Y: 24, W: 600, H: 44}, false},
		{"up in the same column", uxFrame{X: 24, Y: 300, W: 224, H: 44}, true},
		{"left in the same row", uxFrame{X: 0, Y: 700, W: 20, H: 44}, true},
		{"up to a box that overlaps the column", uxFrame{X: 200, Y: 24, W: 600, H: 44}, true},
	} {
		if got := tabOrderBroken(nav, tc.cur); got != tc.want {
			t.Errorf("%s: tabOrderBroken = %v, want %v", tc.name, got, tc.want)
		}
	}
}
