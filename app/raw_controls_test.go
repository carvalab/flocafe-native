package main

// Guard for the component rule (docs/spec/ux-polish.md, CONTRIBUTING.md):
// screens use the NSGo TSX components in app/ui/, not hand-made controls or
// per-OS checks. The known counts live in docs/ux/raw-controls.md and may
// only go down. The path is read from app/ because Go tests run there.

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var rawControlChecks = []struct {
	name string
	re   *regexp.Regexp
	fix  string
}{
	{`role="button"`, regexp.MustCompile(`role="button"`), `use Button, Chip or ListRow from app/ui`},
	{`raw input`, regexp.MustCompile(`<Input\b`), `use Field from app/ui`},
	{`OS check`, regexp.MustCompile(`platform\.os|look\.os|platform\.select|lookFor\(`), `move the per-OS look into the component in app/ui`},
}

const rawControlsDoc = "../docs/ux/raw-controls.md"

type rawCounts struct {
	buttons, inputs, osChecks int
}

func (c rawCounts) total() int { return c.buttons + c.inputs + c.osChecks }
func (c rawCounts) equal(o rawCounts) bool {
	return c.buttons == o.buttons && c.inputs == o.inputs && c.osChecks == o.osChecks
}

// rawCountsOf counts the hand-made controls and OS checks in one TSX file.
func rawCountsOf(src string) rawCounts {
	return rawCounts{
		buttons:  len(rawControlChecks[0].re.FindAllStringIndex(src, -1)),
		inputs:   len(rawControlChecks[1].re.FindAllStringIndex(src, -1)),
		osChecks: len(rawControlChecks[2].re.FindAllStringIndex(src, -1)),
	}
}

// readRawControlsKnown parses docs/ux/raw-controls.md: table rows
// | app/screens/<name>.tsx | buttons | inputs | os checks |. "\r" is removed so
// a Windows checkout reads the same as a Linux one.
func readRawControlsKnown(t *testing.T) map[string]rawCounts {
	t.Helper()
	data, err := os.ReadFile(rawControlsDoc)
	if err != nil {
		t.Fatalf("read %s: %v", rawControlsDoc, err)
	}
	known := map[string]rawCounts{}
	for _, raw := range strings.Split(strings.ReplaceAll(string(data), "\r", ""), "\n") {
		if !strings.HasPrefix(raw, "| app/screens/") {
			continue
		}
		cols := strings.Split(strings.Trim(raw, "|"), "|")
		if len(cols) != 4 {
			t.Fatalf("%s: bad row %q: want 4 columns", rawControlsDoc, raw)
		}
		file := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(cols[0]), "app/"))
		parse := func(s string) int {
			n, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil || n < 0 {
				t.Fatalf("%s: bad count %q in row %q", rawControlsDoc, s, raw)
			}
			return n
		}
		known[file] = rawCounts{buttons: parse(cols[1]), inputs: parse(cols[2]), osChecks: parse(cols[3])}
	}
	return known
}

func TestRawControls(t *testing.T) {
	known := readRawControlsKnown(t)
	files, err := filepath.Glob("screens/*.tsx")
	if err != nil {
		t.Fatalf("glob screens/*.tsx: %v", err)
	}
	current := map[string]rawCounts{}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		c := rawCountsOf(string(src))
		if c.total() > 0 {
			current[filepath.ToSlash(file)] = c // Glob gives screens\x.tsx on Windows
		}
	}

	var added, grown, stale []string
	for file, c := range current {
		k, ok := known[file]
		switch {
		case !ok:
			added = append(added, file+": "+rawCountsLine(c))
		case !c.equal(k):
			if c.total() > k.total() || c.buttons > k.buttons || c.inputs > k.inputs || c.osChecks > k.osChecks {
				grown = append(grown, file+": now "+rawCountsLine(c)+", list has "+rawCountsLine(k))
			} else if c.total() < k.total() {
				stale = append(stale, file+": now "+rawCountsLine(c)+", list still has "+rawCountsLine(k))
			} else {
				// Same total but one column moved: count that as grown so the guard fails.
				grown = append(grown, file+": now "+rawCountsLine(c)+", list has "+rawCountsLine(k))
			}
		}
	}
	for file, k := range known {
		if _, ok := current[file]; !ok {
			stale = append(stale, file+": now 0 raw controls, list still has "+rawCountsLine(k))
		}
	}

	sort.Strings(added)
	sort.Strings(grown)
	sort.Strings(stale)
	var fails []string
	if len(added) > 0 {
		fails = append(fails, "new screens with hand-made controls (use app/ui components, see CONTRIBUTING.md):\n  "+strings.Join(added, "\n  "))
	}
	if len(grown) > 0 {
		fails = append(fails, "raw controls went up (use app/ui components: Button, Chip, ListRow, Field, Sheet, PageHeader; see CONTRIBUTING.md and docs/ux/kit.md):\n  "+strings.Join(grown, "\n  "))
	}
	if len(stale) > 0 {
		fails = append(fails, "raw controls went down but "+rawControlsDoc+" was not lowered (the known list only shrinks):\n  "+strings.Join(stale, "\n  "))
	}
	if len(fails) > 0 {
		t.Fatal(strings.Join(fails, "\n"))
	}
	t.Logf("raw controls: %d files known, %d files still have them", len(known), len(current))
}

func rawCountsLine(c rawCounts) string {
	return `role="button" ` + strconv.Itoa(c.buttons) + `, raw input ` + strconv.Itoa(c.inputs) + `, OS checks ` + strconv.Itoa(c.osChecks)
}

// TestRawControlsFixLines keeps each check's fix hint in CONTRIBUTING.md terms.
func TestRawControlsFixLines(t *testing.T) {
	for _, c := range rawControlChecks {
		if !strings.Contains(c.fix, "app/ui") {
			t.Errorf("check %s: fix hint %q must point to app/ui", c.name, c.fix)
		}
	}
}
