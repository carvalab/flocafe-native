package data

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// Private settings keys owned by the cloud backup services, copied verbatim
// from FloCafe main/db.ts:597-640 so both apps clear and redact the same rows.
var googleDrivePrivateKeys = []string{
	"google_drive_account_subject", "google_drive_account_email",
	"google_drive_destination_folder_id", "google_drive_destination_folder_name",
	"google_drive_folder_id", "google_drive_owned_destinations",
	"google_drive_last_backup_at", "google_drive_last_backup_status",
	"google_drive_last_automatic_backup_at", "google_drive_last_attempt_at",
	"google_drive_last_success_at", "google_drive_last_success_kind",
	"google_drive_next_retry_at", "google_drive_retention_status",
	"google_drive_retention_retry_count", "google_drive_last_error_code",
	"google_drive_pending_upload", "google_drive_job", "google_drive_revoke_status",
	"google_drive_revoke_cleanup_pending", "google_drive_menu_folder_id",
	"google_drive_menu_file_id", "google_drive_menu_sharing_enabled",
	"google_drive_menu_source", "google_drive_menu_updated_at",
	"google_drive_menu_file_name", "google_drive_menu_web_view_link",
}

var dropboxPrivateKeys = []string{
	"dropbox_account_id", "dropbox_account_email", "dropbox_account_name",
	"dropbox_used_bytes", "dropbox_allocated_bytes", "dropbox_last_attempt_at",
	"dropbox_last_backup_at", "dropbox_last_backup_status", "dropbox_last_error_code",
	"dropbox_consecutive_failures", "dropbox_job", "dropbox_last_automatic_reason",
}

const (
	DriveWarningSetting   = "google_drive_warning_acknowledged"
	DropboxWarningSetting = "dropbox_warning_acknowledged"
	DriveFrequencyKey     = "google_drive_frequency"
	DriveRetentionKey     = "google_drive_retention_count"
)

// CloudProvider is the one interface every cloud backup provider implements.
// Real Drive and Dropbox drivers are not built in the MVP; tests inject a fake
// with SetCloudProviderForTest.
type CloudProvider interface {
	Name() string
	Status() (ProviderStatus, error)
	Connect() (ProviderStatus, error)
	Disconnect() (ProviderStatus, error)
	BackupNow(sourcePath string) (ProviderStatus, error)
	ListBackups() ([]RemoteBackup, error)
	Restore(remoteID string) (string, error)
	UpdatePrefs(frequency string, retention int) (ProviderStatus, error)
}

type CloudJob struct {
	ID        string `json:"id"`
	Operation string `json:"operation"`
	State     string `json:"state"`
	ErrorCode string `json:"errorCode,omitempty"`
}

type ProviderStatus struct {
	Configured             bool      `json:"configured"`
	Connected              bool      `json:"connected"`
	AccountEmail           *string   `json:"accountEmail"`
	WarningAcknowledged    bool      `json:"warningAcknowledged"`
	WarningRequired        bool      `json:"warningRequired"`
	Frequency              string    `json:"frequency"`
	RetentionCount         int       `json:"retentionCount"`
	DestinationFolderName  *string   `json:"destinationFolderName"`
	LastBackupAt           *string   `json:"lastBackupAt"`
	LastBackupStatus       *string   `json:"lastBackupStatus"`
	LastError              *string   `json:"lastError"`
	Job                    *CloudJob `json:"job"`
	SecureStorageAvailable bool      `json:"secureStorageAvailable"`
}

type RemoteBackup struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Kind          string `json:"kind"`
	CreatedAt     string `json:"createdAt"`
	Bytes         int64  `json:"bytes"`
	Sha256        string `json:"sha256"`
	SchemaVersion int    `json:"schemaVersion"`
	AppVersion    string `json:"appVersion"`
	Compatible    bool   `json:"compatible"`
}

// unavailableProvider is the production driver: configured=false, like
// FloCafe's Google Drive card when OAuth credentials are absent.
type unavailableProvider struct{ name string }

func (p unavailableProvider) Name() string { return p.name }
func (p unavailableProvider) Status() (ProviderStatus, error) {
	return ProviderStatus{Configured: false, Frequency: "daily", RetentionCount: 7}, nil
}
func (p unavailableProvider) Connect() (ProviderStatus, error) {
	return p.Status()
}
func (p unavailableProvider) Disconnect() (ProviderStatus, error) {
	return p.Status()
}
func (p unavailableProvider) BackupNow(string) (ProviderStatus, error) {
	return p.Status()
}
func (p unavailableProvider) ListBackups() ([]RemoteBackup, error) {
	return []RemoteBackup{}, nil
}
func (p unavailableProvider) Restore(string) (string, error) {
	return "", errors.New("Cloud provider is not configured")
}
func (p unavailableProvider) UpdatePrefs(string, int) (ProviderStatus, error) {
	return p.Status()
}

var cloudProviders = map[string]CloudProvider{
	"google_drive": unavailableProvider{"google_drive"},
	"dropbox":      unavailableProvider{"dropbox"},
}

// SetCloudProviderForTest replaces a provider and returns a restore function.
func SetCloudProviderForTest(name string, p CloudProvider) func() {
	prev := cloudProviders[name]
	cloudProviders[name] = p
	return func() { cloudProviders[name] = prev }
}

func provider(name string) (CloudProvider, error) {
	p, ok := cloudProviders[name]
	if !ok {
		return nil, fmt.Errorf("unknown cloud provider %s", name)
	}
	return p, nil
}

type LocalCloudStatus struct {
	Enabled      bool    `json:"enabled"`
	Folder       string  `json:"folder"`
	LastBackupAt *string `json:"lastBackupAt"`
}

type CloudBackupStatus struct {
	Local         LocalCloudStatus           `json:"local"`
	Providers     map[string]*ProviderStatus `json:"providers"`
	FailureBanner bool                       `json:"failureBanner"`
}

// GetCloudBackupStatus mirrors getCloudBackupStatus
// (main/services/cloud-backup.ts:121-139).
func GetCloudBackupStatus() (CloudBackupStatus, error) {
	local, err := GetLocalBackup()
	if err != nil {
		return CloudBackupStatus{}, err
	}
	out := CloudBackupStatus{
		Local:     LocalCloudStatus{Enabled: local.Enabled, Folder: local.Directory, LastBackupAt: local.LastBackupAt},
		Providers: map[string]*ProviderStatus{},
	}
	failures := 0
	for _, name := range []string{"google_drive", "dropbox"} {
		st, err := cloudProviders[name].Status()
		if err != nil {
			continue
		}
		st.WarningRequired = !st.WarningAcknowledged
		out.Providers[name] = &st
		if st.LastBackupStatus != nil && *st.LastBackupStatus == "error" {
			failures++
		}
	}
	out.FailureBanner = failures >= 3
	return out, nil
}

func acknowledgeWarning(name string) error {
	key := DriveWarningSetting
	if name == "dropbox" {
		key = DropboxWarningSetting
	}
	db, err := storeOpen()
	if err != nil {
		return err
	}
	defer db.Close()
	return storeUpsert(db, key, "true")
}

func warningAcknowledged(name string) bool {
	key := DriveWarningSetting
	if name == "dropbox" {
		key = DropboxWarningSetting
	}
	db, err := storeOpen()
	if err != nil {
		return false
	}
	defer db.Close()
	return storeSetting(db, key) == "true"
}

// ConnectCloud requires the unencrypted-backup acknowledgement once, like the
// confirm dialog in CloudBackupCard.tsx:100-104.
func ConnectCloud(name string, acknowledged bool) (*ProviderStatus, error) {
	p, err := provider(name)
	if err != nil {
		return nil, err
	}
	if !acknowledged && !warningAcknowledged(name) {
		return nil, errors.New("warning_acknowledgement_required")
	}
	if err := acknowledgeWarning(name); err != nil {
		return nil, err
	}
	st, err := p.Connect()
	if err != nil {
		return nil, err
	}
	st.WarningAcknowledged = true
	return &st, nil
}

func DisconnectCloud(name string) (*ProviderStatus, error) {
	p, err := provider(name)
	if err != nil {
		return nil, err
	}
	st, err := p.Disconnect()
	if err != nil {
		return nil, err
	}
	return &st, nil
}

// BackupNowCloud creates a local snapshot first (safety copies stay local,
// CloudBackupCard.tsx:227) and hands it to the provider.
func BackupNowCloud(name string, acknowledged bool) (*ProviderStatus, error) {
	p, err := provider(name)
	if err != nil {
		return nil, err
	}
	if !acknowledged && !warningAcknowledged(name) {
		return nil, errors.New("warning_acknowledgement_required")
	}
	path, _, err := CreateBackup("")
	if err != nil {
		return nil, err
	}
	st, err := p.BackupNow(path)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	statusKey := "google_drive_last_backup_status"
	atKey := "google_drive_last_backup_at"
	if name == "dropbox" {
		statusKey = "dropbox_last_backup_status"
		atKey = "dropbox_last_backup_at"
	}
	db, err := storeOpen()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	_ = storeUpsert(db, statusKey, "success")
	_ = storeUpsert(db, atKey, now)
	st.LastBackupAt = &now
	status := "success"
	st.LastBackupStatus = &status
	return &st, nil
}

func ListCloudBackups(name string) ([]RemoteBackup, error) {
	p, err := provider(name)
	if err != nil {
		return nil, err
	}
	return p.ListBackups()
}

// RestoreCloudBackup downloads a remote backup and restores it through the
// same validated restore path. Confirmation phrases match FloCafe's Drive
// constant (main/services/google-drive.ts:48); Dropbox uses its own phrase.
func RestoreCloudBackup(name, remoteID, confirmation string) (RestoreResult, error) {
	p, err := provider(name)
	if err != nil {
		return RestoreResult{}, err
	}
	want := "RESTORE GOOGLE DRIVE BACKUP"
	if name == "dropbox" {
		want = "RESTORE DROPBOX BACKUP"
	}
	if confirmation != want {
		return RestoreResult{}, fmt.Errorf("Type %q to confirm", want)
	}
	path, err := p.Restore(remoteID)
	if err != nil {
		return RestoreResult{}, err
	}
	defer func() {
		if path != "" && path != BackupDir() {
			_ = os.Remove(path)
		}
	}()
	return RestoreBackup(path)
}

// UpdateCloudPrefs stores the Drive frequency and retention keys with
// FloCafe's defaults and bounds (google-drive.ts:1455-1475, UI min 1 max 100).
func UpdateCloudPrefs(name, frequency string, retention int) (*ProviderStatus, error) {
	if frequency != "daily" && frequency != "weekly" {
		return nil, errors.New("frequency must be daily or weekly")
	}
	if retention < 1 || retention > 100 {
		return nil, errors.New("retention_count must be a whole number between 1 and 100")
	}
	db, err := storeOpen()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := storeUpsert(db, DriveFrequencyKey, frequency); err != nil {
		return nil, err
	}
	if err := storeUpsert(db, DriveRetentionKey, fmt.Sprint(retention)); err != nil {
		return nil, err
	}
	p, err := provider(name)
	if err != nil {
		return nil, err
	}
	st, err := p.UpdatePrefs(frequency, retention)
	if err != nil {
		return nil, err
	}
	st.Frequency = frequency
	st.RetentionCount = retention
	return &st, nil
}
