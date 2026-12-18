package flows

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"app/machine"
)

func TestWriteDiagrams(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}
	repoRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
	outDir := filepath.Join(repoRoot, "docs", "state-machines")

	files := []struct {
		file   string
		id     string
		m      string
		note   string
		legacy map[string]string
	}{
		{"order.md", "order", Order.Mermaid(), "", nil},
		{"item.md", "item", Item.Mermaid(), "", map[string]string{"completed": "legacy read-only state (no writer)"}},
		{"bill.md", "bill", Bill.Mermaid(), "", map[string]string{"partially_paid": "legacy alias of partial (no writer)"}},
		{"cash-session.md", "cash_session", CashSession.Mermaid(), "", nil},
		{"pairing.md", "pairing", Pairing.Mermaid(), "Design only, from docs/intent/migration.md and docs/lan.md H6. It has no FloCafe oracle.\n", nil},
		{"table.md", "table", Table.Mermaid(), "Guards: `set_*` needs an active table, refuses a target other than `occupied` while an active order exists, and refuses a target other than `held` while a held order exists; `archive` refuses active or held orders; `hold` refuses an inactive table or an active order.\n", nil},
	}
	for _, f := range files {
		var b strings.Builder
		fmt.Fprintf(&b, "# %s flow\n\n", f.id)
		fmt.Fprintf(&b, "Generated from `app/flows` by `go test ./flows -run TestWriteDiagrams`.\n")
		fmt.Fprintf(&b, "FloCafe oracle: `docs/state-machines/flocafe-transitions.md`.\n\n")
		if f.note != "" {
			b.WriteString(f.note + "\n")
		}
		diagram := f.m
		if len(f.legacy) > 0 {
			lines := strings.Split(diagram, "\n")
			var marked []string
			for _, line := range lines {
				marked = append(marked, line)
				if strings.Contains(line, "[*] -->") {
					for _, state := range []string{"partially_paid", "completed"} {
						if note, ok := f.legacy[state]; ok {
							marked = append(marked, fmt.Sprintf("    note right of %s : %s", state, note))
						}
					}
				}
			}
			diagram = strings.Join(marked, "\n")
		}
		b.WriteString("```mermaid\n")
		b.WriteString(diagram)
		b.WriteString("```\n\n")
		for state, note := range f.legacy {
			fmt.Fprintf(&b, "Legacy state `%s`: %s.\n\n", state, note)
		}
		b.WriteString("## Odd edges\n\n")
		count := 0
		for _, oe := range oddEdges {
			if oe.Flow != f.id {
				continue
			}
			fmt.Fprintf(&b, "- `%s` %s -> %s (`%s`): %s\n", oe.Flow, oe.From, oe.To, oe.Event, oe.Ref)
			count++
		}
		if count == 0 {
			b.WriteString("None.\n")
		}
		path := filepath.Join(outDir, f.file)
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(got), "[*] -->") {
			t.Errorf("%s has no initial state arrow", f.file)
		}
	}
}

func TestEveryFlowHasMermaid(t *testing.T) {
	for _, d := range []string{Order.Mermaid(), Item.Mermaid(), Bill.Mermaid(), CashSession.Mermaid(), Pairing.Mermaid(), Table.Mermaid()} {
		if !strings.HasPrefix(d, "stateDiagram-v2\n") {
			t.Fatalf("bad diagram header: %q", d)
		}
	}
	_ = machine.Event{}
}
