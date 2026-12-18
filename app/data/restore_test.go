package data

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"app/store"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A screen that refreshes on a timer can hold the live DB open at the moment of
// the restore. Windows refuses to remove an open file, so the restore must wait
// for that handle to close and then succeed.
func TestRestoreBackupWaitsForAnOpenHandle(t *testing.T) {
	dbFile := setup(t)
	setSetting(t, dbFile, "business_name", "Before Backup")
	created, _, err := CreateBackup("")
	if err != nil {
		t.Fatal(err)
	}
	setSetting(t, dbFile, "business_name", "Changed After")

	held, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(200 * time.Millisecond)
		held.Close()
	}()

	res, err := RestoreBackup(created)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Success || res.Error != "" {
		t.Fatalf("restore = %+v", res)
	}
	if got := getSetting(t, dbFile, "business_name"); got != "Before Backup" {
		t.Fatalf("business_name after restore = %q", got)
	}
}

// Windows shares the file, not the bytes: a remove fails with a sharing
// violation while another process or handle still has the file open. Injected
// here so the retry is proven on every OS.
func TestReplaceLiveFileRetriesWhileTheFileIsInUse(t *testing.T) {
	dir := t.TempDir()
	live := filepath.Join(dir, "flo.db")
	staged := filepath.Join(dir, ".restore-1.db")
	safety := filepath.Join(dir, "flo-backup-pre-restore.db")
	writeFile(t, live, "old live")
	writeFile(t, staged, "restored")
	writeFile(t, safety, "old live")

	attempts := 0
	remove := func(p string) error {
		if p == live {
			attempts++
			if attempts <= 3 {
				return &os.PathError{Op: "remove", Path: p,
					Err: errors.New("The process cannot access the file because it is being used by another process.")}
			}
		}
		return os.Remove(p)
	}
	if err := replaceLiveFile(live, staged, safety, remove, 3*time.Second); err != nil {
		t.Fatal(err)
	}
	if attempts != 4 {
		t.Fatalf("remove attempts = %d, want 4", attempts)
	}
	if b, err := os.ReadFile(live); err != nil || string(b) != "restored" {
		t.Fatalf("live = %q, %v; want %q", b, err, "restored")
	}
	if _, err := os.Stat(staged); !os.IsNotExist(err) {
		t.Fatalf("staged file still present: %v", err)
	}
}

// When the file stays held past the wait, the live DB must be untouched, the
// staged copy intact, and the error must name the safety copy.
func TestReplaceLiveFileKeepsTheLiveDBWhenItStaysInUse(t *testing.T) {
	dir := t.TempDir()
	live := filepath.Join(dir, "flo.db")
	staged := filepath.Join(dir, ".restore-1.db")
	safety := filepath.Join(dir, "flo-backup-pre-restore.db")
	writeFile(t, live, "old live")
	writeFile(t, staged, "restored")
	writeFile(t, safety, "old live")

	busy := func(p string) error {
		if p == live {
			return &os.PathError{Op: "remove", Path: p,
				Err: errors.New("The process cannot access the file because it is being used by another process.")}
		}
		return os.Remove(p)
	}
	err := replaceLiveFile(live, staged, safety, busy, 150*time.Millisecond)
	if err == nil {
		t.Fatal("replace of a file that stayed in use must fail")
	}
	if !strings.Contains(err.Error(), safety) {
		t.Fatalf("error must name the safety copy %s: %v", safety, err)
	}
	if b, _ := os.ReadFile(live); string(b) != "old live" {
		t.Fatalf("live = %q, want the old database", b)
	}
	if b, _ := os.ReadFile(staged); string(b) != "restored" {
		t.Fatalf("staged = %q, want the restored database", b)
	}
}

// A screen that opens the store while a restore replaces the file must wait for
// the restore and then read the restored data, never a missing or partial file.
func TestOpenDuringRestoreSeesRestoredData(t *testing.T) {
	dbFile := setup(t)
	setSetting(t, dbFile, "business_name", "Before Backup")
	created, _, err := CreateBackup("")
	if err != nil {
		t.Fatal(err)
	}
	setSetting(t, dbFile, "business_name", "Changed After")

	held, err := store.Open()
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(200 * time.Millisecond)
		held.Close()
	}()

	stop := make(chan struct{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	var openErrs []error
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
			}
			db, err := store.OpenRead()
			if err != nil {
				mu.Lock()
				openErrs = append(openErrs, err)
				mu.Unlock()
				continue
			}
			var name string
			if err := db.QueryRow("SELECT value FROM settings WHERE key = 'business_name'").Scan(&name); err != nil {
				mu.Lock()
				openErrs = append(openErrs, err)
				mu.Unlock()
			}
			db.Close()
		}
	}()

	res, err := RestoreBackup(created)
	close(stop)
	wg.Wait()
	if err != nil {
		t.Fatal(err)
	}
	if !res.Success || res.Error != "" {
		t.Fatalf("restore = %+v", res)
	}
	if len(openErrs) > 0 {
		t.Fatalf("OpenRead failed during the restore: %v", openErrs)
	}
	if got := getSetting(t, dbFile, "business_name"); got != "Before Backup" {
		t.Fatalf("business_name after restore = %q", got)
	}
}
