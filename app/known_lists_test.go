package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Ceilings for the known lists (docs/ux/cold-contributor-1.md item 3).
// A list may only shrink: lower its ceiling when entries are removed.
// Raising a ceiling is a review decision, made by changing the constant in
// the pull request.
const (
	a11yKnownCeiling     = 40  // docs/ux/a11y.md: len(a11yKnown)
	probeFailuresCeiling = 74  // docs/ux/layout-probe.md: failure lines
	rawControlsCeiling   = 96  // docs/ux/raw-controls.md: total of all files
	lookReadsCeiling     = 360 // look.* reads in screens and app roots (docs/ux/architecture.md)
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

// Screens name a theme colour as a class (text-text-secondary) and take the
// rest of the look from app/ui, so their look.* reads only go down
// (docs/ux/architecture.md).
func TestScreenLookReadsNeverGrow(t *testing.T) {
	files, err := filepath.Glob("screens/*.tsx")
	if err != nil {
		t.Fatal(err)
	}
	roots, err := filepath.Glob("*.tsx")
	if err != nil {
		t.Fatal(err)
	}
	reads := 0
	for _, file := range append(files, roots...) {
		if strings.HasSuffix(file, ".test.tsx") || strings.HasPrefix(file, "zz-") {
			continue
		}
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		reads += strings.Count(string(data), "look.")
	}
	if reads > lookReadsCeiling {
		t.Errorf("screens read look.* %d times (ceiling %d): text with no colour class is primary; use text-text-secondary, text-text-muted or a component from app/ui", reads, lookReadsCeiling)
	}
	if reads < lookReadsCeiling {
		t.Errorf("screens read look.* %d times: lower lookReadsCeiling from %d", reads, lookReadsCeiling)
	}
}
