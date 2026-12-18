package data

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type fakeCloud struct {
	connected bool
	prefs     [2]any
	uploads   []string
	remote    []RemoteBackup
	restore   map[string]string
}

func (f *fakeCloud) Name() string { return "google_drive" }
func (f *fakeCloud) Status() (ProviderStatus, error) {
	st := ProviderStatus{Configured: true, Connected: f.connected, Frequency: "daily", RetentionCount: 7}
	if f.connected {
		email := "fake@example.com"
		st.AccountEmail = &email
	}
	if len(f.uploads) > 0 {
		status := "success"
		at := time.Now().UTC().Format(time.RFC3339)
		st.LastBackupStatus = &status
		st.LastBackupAt = &at
	}
	return st, nil
}
func (f *fakeCloud) Connect() (ProviderStatus, error) {
	f.connected = true
	return f.Status()
}
func (f *fakeCloud) Disconnect() (ProviderStatus, error) {
	f.connected = false
	return f.Status()
}
func (f *fakeCloud) BackupNow(sourcePath string) (ProviderStatus, error) {
	if _, err := os.Stat(sourcePath); err != nil {
		return ProviderStatus{}, err
	}
	data, err := os.ReadFile(sourcePath)
	if err != nil {
		return ProviderStatus{}, err
	}
	f.uploads = append(f.uploads, sourcePath)
	f.remote = append(f.remote, RemoteBackup{ID: "remote-1", Name: filepath.Base(sourcePath), Kind: "manual", Bytes: int64(len(data)), Compatible: true})
	st, _ := f.Status()
	return st, nil
}
func (f *fakeCloud) ListBackups() ([]RemoteBackup, error) { return f.remote, nil }
func (f *fakeCloud) Restore(remoteID string) (string, error) {
	path := f.restore[remoteID]
	if path == "" {
		return "", errors.New("not found")
	}
	return path, nil
}
func (f *fakeCloud) UpdatePrefs(frequency string, retention int) (ProviderStatus, error) {
	f.prefs = [2]any{frequency, retention}
	return f.Status()
}

func TestCloudBackupWithFakeProvider(t *testing.T) {
	dbFile := setup(t)
	fake := &fakeCloud{restore: map[string]string{}}
	restoreDrive := SetCloudProviderForTest("google_drive", fake)
	defer restoreDrive()
	restoreDropbox := SetCloudProviderForTest("dropbox", fake)
	defer restoreDropbox()

	status, err := GetCloudBackupAs(ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if !status.Providers["google_drive"].Configured || status.Providers["google_drive"].Connected {
		t.Fatalf("drive status = %+v", status.Providers["google_drive"])
	}
	// Unacknowledged cloud backup connects are refused like FloCafe's confirm.
	if _, err := ConnectCloudAs(ownerID, "google_drive", false); err == nil || err.Error() != "warning_acknowledgement_required" {
		t.Fatalf("connect without ack = %v", err)
	}
	conn, err := ConnectCloudAs(ownerID, "google_drive", true)
	if err != nil || !conn.Connected {
		t.Fatalf("connect = %+v, %v", conn, err)
	}
	if st, _ := GetLocalBackup(); !st.Enabled {
		t.Fatal("local safety copies must stay on")
	}

	setSetting(t, dbFile, "business_name", "Cloud Marker")
	backed, err := BackupCloudNowAs(ownerID, "google_drive", true)
	if err != nil || backed.LastBackupAt == nil {
		t.Fatalf("backup now = %+v, %v", backed, err)
	}
	if len(fake.uploads) != 1 {
		t.Fatalf("uploads = %v", fake.uploads)
	}
	if got := storeSettingValue(t, dbFile, "google_drive_last_backup_status"); got != "success" {
		t.Fatalf("last backup status setting = %q", got)
	}
	remote, err := ListCloudBackupsAs(ownerID, "google_drive")
	if err != nil || len(remote) != 1 || remote[0].ID != "remote-1" {
		t.Fatalf("remote = %+v, %v", remote, err)
	}
	if _, err := UpdateCloudPrefsAs(ownerID, "google_drive", "daily", 0); err == nil {
		t.Fatal("retention 0 must be refused")
	}
	if _, err := UpdateCloudPrefsAs(ownerID, "google_drive", "weekly", 14); err != nil {
		t.Fatal(err)
	}
	if got := storeSettingValue(t, dbFile, DriveFrequencyKey); got != "weekly" {
		t.Fatalf("frequency setting = %q", got)
	}
	if got := storeSettingValue(t, dbFile, DriveRetentionKey); got != "14" {
		t.Fatalf("retention setting = %q", got)
	}

	// Restore a remote copy through the same validated restore path.
	setSetting(t, dbFile, "business_name", "Changed After Cloud")
	fake.restore["remote-1"] = fake.uploads[0]
	if _, err := RestoreCloudBackupAs(ownerID, "google_drive", "remote-1", "wrong"); err == nil {
		t.Fatal("wrong confirmation must fail")
	}
	res, err := RestoreCloudBackupAs(ownerID, "google_drive", "remote-1", "RESTORE GOOGLE DRIVE BACKUP")
	if err != nil || !res.Success {
		t.Fatalf("cloud restore = %+v, %v", res, err)
	}
	if got := storeSettingValue(t, dbFile, "business_name"); got != "Cloud Marker" {
		t.Fatalf("business_name after cloud restore = %q", got)
	}
}

func storeSettingValue(t *testing.T, dbFile, key string) string {
	t.Helper()
	return getSetting(t, dbFile, key)
}
