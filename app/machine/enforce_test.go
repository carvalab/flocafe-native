package machine

import (
	"bufio"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// The allowlist names app-relative Go files that still write a status column
// directly. It must reach zero when the flows move to app/machine.
const (
	allowlistFile = "status_writers.txt"
	runnerFile    = "flows/runner.go"
)

var (
	reUpdate = regexp.MustCompile(`(?is)\bupdate\s+[a-z_][a-z0-9_]*\s+set\s+(.*)$`)
	reSetCol = regexp.MustCompile(`(?i)\b(payment_)?status\s*=`)
	reInsert = regexp.MustCompile(`(?is)\binsert\s+into\s+[a-z_][a-z0-9_]*\s*\(([^)]*)\)`)
	reCol    = regexp.MustCompile(`(?i)\b(payment_)?status\b`)
)

func sqlWritesStatus(sql string) (update, insert bool) {
	if m := reUpdate.FindStringSubmatch(sql); m != nil {
		set := m[1]
		if i := strings.Index(strings.ToLower(set), " where "); i >= 0 {
			set = set[:i]
		}
		if reSetCol.MatchString(set) {
			update = true
		}
	}
	if m := reInsert.FindStringSubmatch(sql); m != nil {
		if reCol.MatchString(m[1]) {
			insert = true
		}
	}
	return update, insert
}

// isDynamicStatusColumn catches split/save.go style colVal{"payment_status", ...}
// column builders, where the SQL text and the column name live apart.
func isDynamicStatusColumn(lit *ast.CompositeLit) bool {
	if len(lit.Elts) != 2 {
		return false
	}
	first, ok := lit.Elts[0].(*ast.BasicLit)
	if !ok || first.Kind != token.STRING {
		return false
	}
	if _, kv := lit.Elts[1].(*ast.KeyValueExpr); kv {
		return false
	}
	v, err := strconv.Unquote(first.Value)
	if err != nil {
		return false
	}
	return v == "status" || v == "payment_status"
}

type fileWrites struct {
	updates []int
	inserts []int
}

// scanStatusWriters returns app-relative paths of non-test Go files that write
// a status column, with the source line of each match.
func scanStatusWriters(root string) (map[string]fileWrites, error) {
	out := map[string]fileWrites{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			name := d.Name()
			if name == ".git" || name == "node_modules" || name == "testdata" || name == "dist" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		w := out[rel]
		ast.Inspect(file, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.BasicLit:
				if x.Kind != token.STRING {
					return true
				}
				v, err := strconv.Unquote(x.Value)
				if err != nil {
					return true
				}
				u, ins := sqlWritesStatus(v)
				line := fset.Position(x.Pos()).Line
				if u {
					w.updates = append(w.updates, line)
				}
				if ins {
					w.inserts = append(w.inserts, line)
				}
			case *ast.CompositeLit:
				if isDynamicStatusColumn(x) {
					w.inserts = append(w.inserts, fset.Position(x.Pos()).Line)
				}
			}
			return true
		})
		if len(w.updates) > 0 || len(w.inserts) > 0 {
			sort.Ints(w.updates)
			sort.Ints(w.inserts)
			out[rel] = w
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func loadAllowlist(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out[filepath.ToSlash(line)] = true
	}
	return out, sc.Err()
}

// enforceStatusRules returns files that break the status write rules.
func enforceStatusRules(writers map[string]fileWrites, allowed map[string]bool) (newOffenders, insertOffenders, stale []string) {
	for file, w := range writers {
		if allowed[file] {
			continue // grandfathered until the wiring workers empty the list
		}
		if file != runnerFile {
			newOffenders = append(newOffenders, file+": "+formatLines(w.updates, w.inserts))
			continue
		}
		if len(w.inserts) > 0 {
			insertOffenders = append(insertOffenders, file+": "+formatLines(nil, w.inserts))
		}
	}
	for file := range allowed {
		if _, ok := writers[file]; !ok {
			stale = append(stale, file)
		}
	}
	sort.Strings(newOffenders)
	sort.Strings(insertOffenders)
	sort.Strings(stale)
	return newOffenders, insertOffenders, stale
}

func TestScannerClassifiesSQL(t *testing.T) {
	if u, ins := sqlWritesStatus("UPDATE orders SET status = 'pending' WHERE id = ?"); !u || ins {
		t.Fatalf("update classify = %v,%v", u, ins)
	}
	if u, ins := sqlWritesStatus("INSERT INTO order_items (order_id, status) VALUES (?, 'pending')"); u || !ins {
		t.Fatalf("insert classify = %v,%v", u, ins)
	}
	if u, ins := sqlWritesStatus("SELECT status FROM orders WHERE id = ?"); u || ins {
		t.Fatalf("select classify = %v,%v", u, ins)
	}
	if u, ins := sqlWritesStatus("UPDATE orders SET subtotal = ?, status = 'cancelled' WHERE id = ?"); !u || ins {
		t.Fatalf("mixed update classify = %v,%v", u, ins)
	}
}

func TestStatusRulesUnit(t *testing.T) {
	writers := map[string]fileWrites{
		runnerFile:     {updates: []int{10}},
		"flows/x.go":   {updates: []int{3}},
		"old/allow.go": {inserts: []int{5}},
	}
	allowed := map[string]bool{"old/allow.go": true, "old/gone.go": true}
	newOff, insOff, stale := enforceStatusRules(writers, allowed)
	if len(newOff) != 1 || !strings.HasPrefix(newOff[0], "flows/x.go:") {
		t.Fatalf("new offenders = %v", newOff)
	}
	if len(insOff) != 0 {
		t.Fatalf("insert offenders = %v, want none", insOff)
	}
	if len(stale) != 1 || stale[0] != "old/gone.go" {
		t.Fatalf("stale = %v", stale)
	}
	writers[runnerFile] = fileWrites{inserts: []int{12}}
	_, insOff, _ = enforceStatusRules(writers, allowed)
	if len(insOff) != 1 || !strings.HasPrefix(insOff[0], runnerFile+":") {
		t.Fatalf("runner insert offenders = %v", insOff)
	}
}

func TestOnlyAllowedFilesWriteStatus(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate test file")
	}
	pkgDir := filepath.Dir(thisFile)
	appRoot := filepath.Dir(pkgDir)

	writers, err := scanStatusWriters(appRoot)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	allowed, err := loadAllowlist(filepath.Join(pkgDir, allowlistFile))
	if err != nil {
		t.Fatalf("read %s: %v", allowlistFile, err)
	}

	newOffenders, insertOffenders, stale := enforceStatusRules(writers, allowed)
	if len(newOffenders) > 0 {
		t.Errorf("new Go code writes a status column; route it through app/flows:\n%s",
			strings.Join(newOffenders, "\n"))
	}
	if len(insertOffenders) > 0 {
		t.Errorf("an INSERT sets a status column; omit it and call flows.Init instead:\n%s",
			strings.Join(insertOffenders, "\n"))
	}
	if len(stale) > 0 {
		t.Errorf("%s lists files that no longer write a status column; remove them:\n%s",
			allowlistFile, strings.Join(stale, "\n"))
	}
}

func formatLines(a, b []int) string {
	parts := make([]string, 0, len(a)+len(b))
	for _, n := range a {
		parts = append(parts, "update:"+strconv.Itoa(n))
	}
	for _, n := range b {
		parts = append(parts, "insert:"+strconv.Itoa(n))
	}
	return strings.Join(parts, ",")
}
