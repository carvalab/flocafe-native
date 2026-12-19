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
		trimmed := strings.TrimSpace(raw)
		if strings.Contains(trimmed, "|") && !strings.HasPrefix(raw, "| app/screens/") &&
			!strings.HasPrefix(trimmed, "| File |") && !strings.HasPrefix(trimmed, "|---") {
			t.Fatalf("%s: malformed row %q: must start with | app/screens/<name> |", rawControlsDoc, raw)
		}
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

var nsgoUIImportRe = regexp.MustCompile(`import\s*\{([^}]*)\}\s*from\s*"nsgo/ui"`)

// readNsgoUIAllowlist reads the names under "## nsgo/ui allowlist" in
// docs/ux/kit-audit.md: the upstream nsgo/ui parts a screen may import.
func readNsgoUIAllowlist(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile("../docs/ux/kit-audit.md")
	if err != nil {
		t.Fatalf("read ../docs/ux/kit-audit.md: %v", err)
	}
	doc := string(data)
	const marker = "## nsgo/ui allowlist"
	i := strings.Index(doc, marker)
	if i < 0 {
		t.Fatalf("docs/ux/kit-audit.md has no %q section", marker)
	}
	rest := doc[i+len(marker):]
	if j := strings.Index(rest, "\n## "); j >= 0 {
		rest = rest[:j]
	}
	allowed := map[string]bool{}
	for _, line := range strings.Split(rest, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "- `") || !strings.HasSuffix(line, "`") {
			continue
		}
		allowed[strings.TrimSuffix(strings.TrimPrefix(line, "- `"), "`")] = true
	}
	if len(allowed) == 0 {
		t.Fatalf("docs/ux/kit-audit.md %q lists no allowed names", marker)
	}
	return allowed
}

// TestNsgoUIImportsAllowlist keeps screens and app roots on the allowlist of
// upstream nsgo/ui parts the per-OS theme styles; every other control comes
// from app/ui/ (docs/ux/kit-audit.md).
func TestNsgoUIImportsAllowlist(t *testing.T) {
	allowed := readNsgoUIAllowlist(t)
	files, err := filepath.Glob("screens/*.tsx")
	if err != nil {
		t.Fatalf("glob screens/*.tsx: %v", err)
	}
	roots, err := filepath.Glob("*.tsx")
	if err != nil {
		t.Fatalf("glob *.tsx: %v", err)
	}
	checked := 0
	for _, file := range append(files, roots...) {
		if strings.HasSuffix(file, ".test.tsx") {
			continue
		}
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		for _, m := range nsgoUIImportRe.FindAllStringSubmatch(string(src), -1) {
			for _, name := range strings.Split(m[1], ",") {
				name = strings.TrimSpace(name)
				if name != "" && !allowed[name] {
					t.Errorf("%s imports %s from nsgo/ui; not on the allowlist in docs/ux/kit-audit.md (use app/ui/)", file, name)
				}
				checked++
			}
		}
	}
	if checked == 0 {
		t.Fatalf("no nsgo/ui imports found to check")
	}
}

// TestKitAuditMatrixHasEveryKitFile fails when app/ui/ gains a .tsx with no
// row in the recommendation matrix of docs/ux/kit-audit.md.
func TestKitAuditMatrixHasEveryKitFile(t *testing.T) {
	data, err := os.ReadFile("../docs/ux/kit-audit.md")
	if err != nil {
		t.Fatalf("read ../docs/ux/kit-audit.md: %v", err)
	}
	doc := string(data)
	const start = "## 3. Recommendation matrix"
	i := strings.Index(doc, start)
	if i < 0 {
		t.Fatalf("docs/ux/kit-audit.md has no %q section", start)
	}
	sec := doc[i+len(start):]
	if j := strings.Index(sec, "\n## "); j >= 0 {
		sec = sec[:j]
	}
	rows := map[string]bool{}
	for _, line := range strings.Split(sec, "\n") {
		if !strings.HasPrefix(line, "| `") {
			continue
		}
		name := strings.TrimSpace(strings.Split(strings.Trim(line, "|"), "|")[0])
		name = strings.Trim(name, "`")
		rows[strings.TrimSuffix(name, ".tsx")] = true
	}
	files, err := filepath.Glob("ui/*.tsx")
	if err != nil {
		t.Fatalf("glob ui/*.tsx: %v", err)
	}
	for _, file := range files {
		base := strings.TrimSuffix(filepath.Base(file), ".tsx")
		if !rows[base] {
			t.Errorf("%s has no row in the %q matrix of docs/ux/kit-audit.md", file, start)
		}
	}
}

// TestKitRulesDocs keeps the kit decision (docs/ux/kit-audit.md) and the
// order of choice in CONTRIBUTING.md in step with each other.
func TestKitRulesDocs(t *testing.T) {
	contrib, err := os.ReadFile("../CONTRIBUTING.md")
	if err != nil {
		t.Fatalf("read ../CONTRIBUTING.md: %v", err)
	}
	for _, want := range []string{
		"Use an `nsgo/ui` component directly",
		"wrap it thinly in `app/ui/`",
		"Only if no upstream component fits",
		"cite the upstream file and line",
		"Never import `Button` from `nsgo/ui`",
	} {
		if !strings.Contains(string(contrib), want) {
			t.Errorf("CONTRIBUTING.md: order of choice is missing %q", want)
		}
	}
	audit, err := os.ReadFile("../docs/ux/kit-audit.md")
	if err != nil {
		t.Fatalf("read ../docs/ux/kit-audit.md: %v", err)
	}
	const marker = "## Decision"
	i := strings.Index(string(audit), marker)
	if i < 0 {
		t.Fatalf("docs/ux/kit-audit.md has no %q section", marker)
	}
	decision := string(audit)[i:]
	for _, want := range []string{
		"Adopted now", "per-OS Theme", "<TitleBar>", "Switch",
		"Deferred", "Button", "Chip", "Field",
		"Kept", "Sheet", "NumPad", "PageHeader", "ErrorBanner", "accent.ts",
	} {
		if !strings.Contains(decision, want) {
			t.Errorf("docs/ux/kit-audit.md Decision: missing %q", want)
		}
	}
}
