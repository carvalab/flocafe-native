// Package testdb gives each Go test its own copy of the FloCafe schema DB.
package testdb

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Source returns the FloCafe demo DB copy made by scripts/copy-db.sh.
func Source() (string, error) {
	var roots []string
	if _, file, _, ok := runtime.Caller(0); ok {
		roots = append(roots, filepath.Dir(filepath.Dir(filepath.Dir(file)))) // app/internal/testdb/testdb.go
	}
	if wd, err := os.Getwd(); err == nil {
		for dir := wd; ; dir = filepath.Dir(dir) {
			roots = append(roots, dir)
			if filepath.Dir(dir) == dir {
				break
			}
		}
	}
	for _, root := range roots {
		p := filepath.Join(root, "testdata", "flo.db")
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("testdata/flo.db not found (run scripts/copy-db.sh)")
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o600)
}

// Copy copies the chosen schema DB into t.TempDir(), sets FLO_DB, and returns the copy.
func Copy(t testing.TB) string {
	t.Helper()
	src, err := Source()
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "flo.db")
	if err := copyFile(src, dst); err != nil {
		t.Fatalf("copy %s: %v", src, err)
	}
	// DELETE journal: a late background goroutine (bill-paid automation) that
	// reads the DB after the test ends cannot leave -wal/-shm behind in the
	// temp dir and break its cleanup.
	if db, err := sql.Open("sqlite3", "file:"+dst); err == nil {
		_, _ = db.Exec("PRAGMA journal_mode = DELETE")
		db.Close()
	}
	t.Setenv("FLO_DB", dst)
	return dst
}

// SchemaVersion returns the PRAGMA user_version of the test DB source.
func SchemaVersion() int {
	src, err := Source()
	if err != nil {
		return 0
	}
	db, err := sql.Open("sqlite3", "file:"+src+"?mode=ro")
	if err != nil {
		return 0
	}
	defer db.Close()
	var v int
	if err := db.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
		return 0
	}
	return v
}

// Main prepares a fresh DB copy and ticket dir for one test binary's run.
func Main(m *testing.M) int {
	src, err := Source()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	dir, err := os.MkdirTemp("", "flo-test-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer os.RemoveAll(dir)
	dst := filepath.Join(dir, "flo.db")
	if err := copyFile(src, dst); err != nil {
		fmt.Fprintf(os.Stderr, "copy %s: %v\n", src, err)
		return 1
	}
	if err := SeedAddonFixture(dst); err != nil {
		fmt.Fprintf(os.Stderr, "seed addons: %v\n", err)
		return 1
	}
	if err := SeedServerUser(dst); err != nil {
		fmt.Fprintf(os.Stderr, "seed server user: %v\n", err)
		return 1
	}
	os.Setenv("FLO_DB", dst)
	os.Setenv("FLO_TICKET_DIR", filepath.Join(dir, "tickets"))
	return m.Run()
}
