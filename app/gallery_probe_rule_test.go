package main

import "testing"

// probeNarrowCanvas (G11) fails when a screen's visible content leaves more
// than 40% of the content area's width blank.
func TestProbeNarrowCanvas(t *testing.T) {
	area := uxFrame{X: 0, Y: 0, W: 1000, H: 800}
	cases := []struct {
		name   string
		screen string
		views  []uxFrame
		fail   bool
	}{
		{
			name:   "content fills 65% of the width passes",
			screen: "Cash",
			views:  []uxFrame{{X: 0, Y: 0, W: 650, H: 100}},
		},
		{
			name:   "content fills 50% of the width fails",
			screen: "Cash",
			views:  []uxFrame{{X: 0, Y: 0, W: 500, H: 100}},
			fail:   true,
		},
		{
			name:   "a centered 50% column fails unless the audit exempts it",
			screen: "Cash",
			views:  []uxFrame{{X: 250, Y: 0, W: 500, H: 100}},
			fail:   true,
		},
		{
			name:   "a blank middle band counts as blank width",
			screen: "Inventory",
			views:  []uxFrame{{X: 0, Y: 0, W: 200, H: 100}, {X: 800, Y: 0, W: 200, H: 100}},
			fail:   true,
		},
		{
			name:   "the greeter screen is an exception",
			screen: "Login",
			views:  []uxFrame{{X: 276, Y: 0, W: 448, H: 100}},
		},
		{
			name:   "a dialog sheet is an exception",
			screen: "PosDiscountSheet",
			views:  []uxFrame{{X: 244, Y: 0, W: 512, H: 100}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := probeNarrowCanvas(tc.screen, area, tc.views)
			if tc.fail && got == nil {
				t.Fatal("want a narrow-canvas failure, got nil")
			}
			if !tc.fail && got != nil {
				t.Fatalf("want no failure, got %s", got.line())
			}
			if got != nil && got.Rule != "narrow-canvas" {
				t.Fatalf("want rule narrow-canvas, got %q", got.Rule)
			}
		})
	}
}
