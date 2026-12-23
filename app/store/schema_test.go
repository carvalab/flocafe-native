package store

import (
	"crypto/sha256"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"

	"app/internal/testdb"
)

func setUserVersion(t *testing.T, path string, v int) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(fmt.Sprintf("PRAGMA user_version = %d", v)); err != nil {
		t.Fatal(err)
	}
}

func fileHash(t *testing.T, path string) [32]byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(b)
}

func TestOpenRefusesOlderSchemaAndWritesNothing(t *testing.T) {
	p := testdb.Copy(t)
	setUserVersion(t, p, 80)
	before := fileHash(t, p)

	db, err := Open()
	if err == nil {
		db.Close()
		t.Fatal("Open accepted a v80 database")
	}
	want := "This database uses an older FloCafe schema (v80; this app needs v169). Open it once in the latest FloCafe to upgrade it, then try again."
	if err.Error() != want {
		t.Fatalf("Open error = %q, want %q", err, want)
	}
	if after := fileHash(t, p); after != before {
		t.Fatal("Open changed the older database file")
	}
	rdb, err := OpenRead()
	if err == nil {
		rdb.Close()
		t.Fatal("OpenRead accepted a v80 database")
	}
	if err.Error() != want {
		t.Fatalf("OpenRead error = %q, want %q", err, want)
	}
	if after := fileHash(t, p); after != before {
		t.Fatal("OpenRead changed the older database file")
	}
}

func TestOpenRefusesNewerSchema(t *testing.T) {
	p := testdb.Copy(t)
	setUserVersion(t, p, 170)
	before := fileHash(t, p)

	db, err := Open()
	if err == nil {
		db.Close()
		t.Fatal("Open accepted a v170 database")
	}
	want := "This database uses a newer FloCafe schema (v170; this app supports v169). Update the app to open it."
	if err.Error() != want {
		t.Fatalf("Open error = %q, want %q", err, want)
	}
	if after := fileHash(t, p); after != before {
		t.Fatal("Open changed the newer database file")
	}
	if _, err := OpenRead(); err == nil || !strings.Contains(err.Error(), "(v170;") {
		t.Fatalf("OpenRead error = %v, want newer-schema refusal", err)
	}
}

func TestOpenAcceptsSupportedSchema(t *testing.T) {
	p := testdb.Copy(t)
	db, err := Open()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	v, err := SchemaVersion(db)
	if err != nil || v != SupportedSchemaVersion {
		t.Fatalf("schema = %d, %v; want %d", v, err, SupportedSchemaVersion)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatal(err)
	}
}
