package data

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"app/internal/testdb"
)

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f"

func setup(t *testing.T) string {
	t.Helper()
	dbFile := testdb.Copy(t)
	root := t.TempDir()
	t.Setenv("FLO_BACKUP_DIR", filepath.Join(root, "backups"))
	t.Setenv("FLO_LOCAL_BACKUP_DIR", filepath.Join(root, "local-backups"))
	t.Setenv("FLO_EXPORT_DIR", filepath.Join(root, "exports"))
	return dbFile
}

func setSetting(t *testing.T, dbFile, key, value string) {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, datetime('now'))
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value); err != nil {
		t.Fatal(err)
	}
}

func getSetting(t *testing.T, dbFile, key string) string {
	t.Helper()
	db, err := sql.Open("sqlite3", "file:"+dbFile)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var v string
	if err := db.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestBackupAndRestoreRoundTrip(t *testing.T) {
	dbFile := setup(t)
	t.Setenv("FLO_PRINTER", "")
	if err := SetMasterPin("", "1234", "1234"); err != nil {
		t.Fatal(err)
	}
	if err := SetMasterPin("9999", "5678", "5678"); err == nil {
		t.Fatal("wrong current PIN must be refused")
	}
	setSetting(t, dbFile, "business_name", "Before Backup")
	setSetting(t, dbFile, "jwt_secret", "old-secret")

	created, err := CreateBackupAs(ownerID, "1234")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(created.Filename, "flo-backup-") {
		t.Fatalf("filename = %q", created.Filename)
	}
	if created.SchemaVersion != testdb.SchemaVersion() {
		t.Fatalf("schema = %d, want %d", created.SchemaVersion, testdb.SchemaVersion())
	}
	if v := SchemaVersionFromBackup(created.Path); v == nil || *v != testdb.SchemaVersion() {
		t.Fatalf("backup metadata schema = %v", v)
	}
	page, err := GetBackupsAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Backups) != 1 || page.Backups[0].Kind != "manual" {
		t.Fatalf("backups = %+v", page.Backups)
	}

	setSetting(t, dbFile, "business_name", "Changed After")
	if _, err := RestoreBackupAs(ownerID, created.Path, "wrong"); err == nil {
		t.Fatal("restore without the phrase must fail")
	}
	res, err := RestoreBackupAs(ownerID, created.Path, RestoreConfirmation)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Success || res.Error != "" {
		t.Fatalf("restore = %+v", res)
	}
	if got := getSetting(t, dbFile, "business_name"); got != "Before Backup" {
		t.Fatalf("business_name after restore = %q", got)
	}
	if got := getSetting(t, dbFile, "jwt_secret"); got == "old-secret" {
		t.Fatal("restore must rotate jwt_secret")
	}
	page, _ = ListBackups()
	if len(page.Backups) < 2 || page.Backups[0].Kind != "auto" || !strings.Contains(page.Backups[0].FileName, "-pre-restore-") {
		t.Fatalf("safety copy missing: %+v", page.Backups)
	}

	if err := DeleteBackupAs(ownerID, created.Filename, "0000"); err == nil {
		t.Fatal("delete with wrong PIN must fail")
	}
	if err := DeleteBackupAs(ownerID, "../evil.db", "1234"); err == nil {
		t.Fatal("delete outside backup dir must fail")
	}
	if err := DeleteBackupAs(ownerID, created.Filename, "1234"); err != nil {
		t.Fatal(err)
	}
	if err := DeleteBackupAs(ownerID, created.Filename, "1234"); err == nil {
		t.Fatal("deleting a missing backup must fail")
	}
}

func TestLocalBackupSettingsAndRetention(t *testing.T) {
	_ = setup(t)
	st, err := GetLocalBackup()
	if err != nil {
		t.Fatal(err)
	}
	if !st.Enabled || st.Retention != 5 {
		t.Fatalf("default local backup = %+v", st)
	}
	path, err := CreateLocalBackup()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := parseLocalBackupTime(filepath.Base(path)); !ok {
		t.Fatalf("local backup name %q does not match FloCafe pattern", filepath.Base(path))
	}
	if _, err := CreateLocalBackup(); err == nil || !strings.Contains(err.Error(), "fresh local backup") {
		t.Fatalf("rapid repeat = %v", err)
	}
	if _, err := SetLocalBackup(false); err != nil {
		t.Fatal(err)
	}
	if st, _ := GetLocalBackup(); st.Enabled {
		t.Fatal("local backup should be off")
	}
	if _, wrote, err := RunLocalAutoBackup(time.Now().Add(48 * time.Hour)); err != nil || wrote {
		t.Fatalf("disabled auto backup wrote=%v err=%v", wrote, err)
	}
	if _, err := SetLocalBackup(true); err != nil {
		t.Fatal(err)
	}
	if _, wrote, err := RunLocalAutoBackup(time.Now().Add(48 * time.Hour)); err != nil || !wrote {
		t.Fatalf("due auto backup wrote=%v err=%v", wrote, err)
	}
	dir := LocalBackupDir()
	just := "flo-backup-2030-01-01T00-00-00-000Z.db"
	pruneLocalBackups(dir, 2, just)
	if got := listLocalBackups(dir, time.Now().UTC()); len(got) > 2 {
		t.Fatalf("prune kept %d backups", len(got))
	}
}

func TestExportRedactsSecretsAndImportsOverwrite(t *testing.T) {
	dbFile := setup(t)
	t.Setenv("FLO_PRINTER", "")
	setSetting(t, dbFile, "business_name", "Export Cafe")
	setSetting(t, dbFile, "jwt_secret", "super-secret")
	setSetting(t, dbFile, "google_drive_account_email", "owner@example.com")

	path, payload, err := ExportToFile()
	if err != nil {
		t.Fatal(err)
	}
	if payload.App != "FloDesktop" || payload.Version != 1 {
		t.Fatalf("export header = %+v", payload)
	}
	if payload.SchemaVersion != itoa(testdb.SchemaVersion()) {
		t.Fatalf("schema_version = %q", payload.SchemaVersion)
	}
	for _, row := range payload.Data["settings"] {
		if row["key"] == "jwt_secret" && row["value"] != "[REDACTED]" {
			t.Fatalf("jwt_secret not redacted: %v", row["value"])
		}
		if row["key"] == "google_drive_account_email" && row["value"] != "[REDACTED]" {
			t.Fatalf("drive key not redacted: %v", row["value"])
		}
	}
	for _, row := range payload.Data["users"] {
		for _, col := range []string{"password", "pin", "pin_hash"} {
			if _, ok := row[col]; ok {
				t.Fatalf("users exported %s", col)
			}
		}
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}

	if err := SetMasterPin("", "4321", "4321"); err != nil {
		t.Fatal(err)
	}
	setSetting(t, dbFile, "business_name", "Changed Later")
	if _, err := ImportFile(path, true, "0000"); err == nil {
		t.Fatal("overwrite import with wrong PIN must fail")
	}
	res, err := ImportFile(path, true, "4321")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Success {
		t.Fatalf("import = %+v", res)
	}
	if got := getSetting(t, dbFile, "business_name"); got != "Export Cafe" {
		t.Fatalf("business_name after import = %q", got)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b []byte
	for n > 0 {
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	return string(b)
}

func TestHealthCheckAndTables(t *testing.T) {
	_ = setup(t)
	tables, err := TableInfoList()
	if err != nil || len(tables) == 0 {
		t.Fatalf("tables = %v err=%v", tables, err)
	}
	report, err := RunHealthCheckAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if report.LiveSchemaVersion != testdb.SchemaVersion() {
		t.Fatalf("live version = %d", report.LiveSchemaVersion)
	}
	if report.Findings == nil {
		t.Fatal("findings must be a slice")
	}
	if _, err := RunHealthCheckAs("cashier-test"); err == nil {
		t.Fatal("non-owner must not run the health check")
	}
}

func TestMasterPinRateLimitLocksAfterFiveWrongTries(t *testing.T) {
	_ = setup(t)
	t.Setenv("FLO_PRINTER", "")
	resetMasterPinRateLimitForTests()
	defer resetMasterPinRateLimitForTests()
	if err := SetMasterPin("", "1234", "1234"); err != nil {
		t.Fatal(err)
	}
	// FloCafe main/services/master-pin.ts:8-9, 118-168: five wrong tries lock the key.
	for i := 0; i < 4; i++ {
		if err := VerifyMasterPin("0000"); err == nil || err.Error() != "Invalid Master PIN" {
			t.Fatalf("wrong try %d err = %v", i+1, err)
		}
	}
	if err := VerifyMasterPin("0000"); err == nil ||
		err.Error() != "Too many incorrect Master PIN attempts. Try again later." {
		t.Fatalf("fifth wrong try err = %v", err)
	}
	if err := VerifyMasterPin("1234"); err == nil ||
		err.Error() != "Too many incorrect Master PIN attempts. Try again later." {
		t.Fatalf("locked correct try err = %v", err)
	}
	// Changing the PIN uses the same gate (main/routes/database-tools.ts:175-180).
	if err := SetMasterPin("1234", "5678", "5678"); err == nil ||
		err.Error() != "Too many incorrect Master PIN attempts. Try again later." {
		t.Fatalf("locked change err = %v", err)
	}
	resetMasterPinRateLimitForTests()
	if err := VerifyMasterPin("1234"); err != nil {
		t.Fatalf("after reset: %v", err)
	}
	// A bad format is refused without counting a failure (master-pin.ts:151-153).
	if err := VerifyMasterPin("12"); err == nil || err.Error() != "Invalid Master PIN" {
		t.Fatalf("bad format err = %v", err)
	}
	if err := VerifyMasterPin("1234"); err != nil {
		t.Fatalf("valid after format refusal: %v", err)
	}
}
