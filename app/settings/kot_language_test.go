package settings

import (
	"database/sql"
	"strings"
	"testing"

	"app/store"
)

func setSetting(t *testing.T, db *sql.DB, key, value string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, store.NowDB()); err != nil {
		t.Fatal(err)
	}
}

func TestKOTLanguagePolicyResolution(t *testing.T) {
	dbFile := copyDB(t)
	db, err := sql.Open("sqlite3", "file:"+dbFile+"?_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	setSetting(t, db, "language", "de")
	if got, err := KOTLanguage(); err != nil || got != "de" {
		t.Fatalf("inherited language = %q, %v; want de", got, err)
	}
	if got, err := SetKOTLanguage("es"); err != nil || got != "es" {
		t.Fatalf("SetKOTLanguage(es) = %q, %v", got, err)
	}
	var stored string
	if err := db.QueryRow(`SELECT value FROM settings WHERE key = 'kot_language_policy'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stored, `"mode":"fixed"`) || !strings.Contains(stored, `"language":"es"`) {
		t.Fatalf("stored policy = %s", stored)
	}
	if got, err := KOTLanguage(); err != nil || got != "es" {
		t.Fatalf("fixed language = %q, %v; want es", got, err)
	}
	if _, err := SetKOTLanguage("xx"); err == nil || !strings.Contains(err.Error(), "not a registered selectable language") {
		t.Fatalf("invalid language error = %v", err)
	}
	if got, err := SetKOTLanguage(""); err != nil || got != "de" {
		t.Fatalf("inherit after clear = %q, %v; want de", got, err)
	}
	setSetting(t, db, "kot_language_policy", "{not json")
	if got, err := KOTLanguage(); err != nil || got != "de" {
		t.Fatalf("malformed policy = %q, %v; want de", got, err)
	}
	setSetting(t, db, "language", "xx")
	if got, err := KOTLanguage(); err != nil || got != "en" {
		t.Fatalf("unknown language = %q, %v; want en", got, err)
	}
}
