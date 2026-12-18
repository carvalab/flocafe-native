package store

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A restore holds LockFile while it replaces the live file. New Open and
// OpenRead calls must wait for the release and then read the replaced file.
func TestOpenWaitsWhileTheFileIsLocked(t *testing.T) {
	for name, open := range map[string]func() (*sql.DB, error){"Open": Open, "OpenRead": OpenRead} {
		t.Run(name, func(t *testing.T) {
			dbFile := copyDB(t)

			restored := filepath.Join(t.TempDir(), "restored.db")
			raw, err := os.ReadFile(dbFile)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(restored, raw, 0o644); err != nil {
				t.Fatal(err)
			}
			seed, err := sql.Open("sqlite3", "file:"+restored)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := seed.Exec(`INSERT INTO settings (key, value, updated_at)
				VALUES ('business_name', 'Restored', datetime('now'))
				ON CONFLICT(key) DO UPDATE SET value = excluded.value`); err != nil {
				t.Fatal(err)
			}
			seed.Close()

			type opened struct {
				db  *sql.DB
				err error
			}
			done := make(chan opened, 1)
			release := LockFile()
			go func() {
				db, err := open()
				done <- opened{db, err}
			}()
			select {
			case <-done:
				release()
				t.Fatal("Open returned while the file was locked for a restore")
			case <-time.After(150 * time.Millisecond):
			}
			if err := os.Rename(restored, dbFile); err != nil {
				release()
				t.Fatal(err)
			}
			release()
			select {
			case got := <-done:
				if got.err != nil {
					t.Fatal(got.err)
				}
				defer got.db.Close()
				var name string
				if err := got.db.QueryRow("SELECT value FROM settings WHERE key = 'business_name'").Scan(&name); err != nil {
					t.Fatal(err)
				}
				if name != "Restored" {
					t.Fatalf("business_name = %q, want the restored value", name)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("Open did not return after the lock was released")
			}
		})
	}
}
