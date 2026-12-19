package main

import (
	"os"
	"strings"
	"testing"
)

// Ceilings for the known lists (docs/ux/cold-contributor-1.md item 3).
// A list may only shrink: lower its ceiling when entries are removed.
// Raising a ceiling is a review decision, made by changing the constant in
// the pull request.
const (
	a11yKnownCeiling     = 45  // docs/ux/a11y.md: len(a11yKnown)
	probeFailuresCeiling = 74  // docs/ux/layout-probe.md: failure lines
	rawControlsCeiling   = 116 // docs/ux/raw-controls.md: total of all files
)

func TestKnownListsNeverGrow(t *testing.T) {
	if n := len(a11yKnown); n > a11yKnownCeiling {
		t.Errorf("a11y known list grew to %d entries (ceiling %d): fix the screen so the failure is gone; list: docs/ux/a11y.md", n, a11yKnownCeiling)
	}

	data, err := os.ReadFile(probeDocPath)
	if err != nil {
		t.Fatalf("read %s: %v", probeDocPath, err)
	}
	probeLines := 0
	for _, raw := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		if strings.HasPrefix(raw, "- ") {
			probeLines++
		}
	}
	if probeLines > probeFailuresCeiling {
		t.Errorf("layout probe known list grew to %d failure lines (ceiling %d): fix the screen so the failure is gone; list: docs/ux/layout-probe.md", probeLines, probeFailuresCeiling)
	}

	rawTotal := 0
	for _, c := range readRawControlsKnown(t) {
		rawTotal += c.total()
	}
	if rawTotal > rawControlsCeiling {
		t.Errorf("raw controls known total grew to %d (ceiling %d): fix the screen with app/ui components; list: docs/ux/raw-controls.md", rawTotal, rawControlsCeiling)
	}
}
