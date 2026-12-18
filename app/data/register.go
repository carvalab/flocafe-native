package data

import (
	"app/internal/fn"
	"app/perm"
)

func init() {
	fn.Register("app/data", map[string]any{
		"getBackups":         fn.Actor(GetBackupsAs),
		"createBackup":       fn.Actor(CreateBackupAs),
		"restoreBackup":      fn.Actor(RestoreBackupAs),
		"deleteBackup":       fn.Actor(DeleteBackupAs),
		"getLocalBackup":     fn.Actor(GetLocalBackupAs),
		"setLocalBackup":     fn.Actor(SetLocalBackupAs),
		"createLocalBackup":  fn.Actor(CreateLocalBackupAs),
		"exportDatabase":     fn.Actor(ExportDatabaseAs),
		"importDatabase":     fn.Actor(ImportDatabaseAs),
		"listTables":         fn.Actor(ListTablesAs),
		"runHealthCheck":     fn.Actor(RunHealthCheckAs),
		"applySafeFixes":     fn.Actor(ApplySafeFixesAs),
		"masterPinStatus":    fn.Actor(MasterPinStatusAs),
		"setMasterPin":       fn.Actor(SetMasterPinAs),
		"initializeDatabase": fn.Actor(InitializeDatabaseAs),
		"getCloudBackup":     fn.Actor(GetCloudBackupAs),
		"connectCloud":       fn.Actor(ConnectCloudAs),
		"disconnectCloud":    fn.Actor(DisconnectCloudAs),
		"backupCloudNow":     fn.Actor(BackupCloudNowAs),
		"listCloudBackups":   fn.Actor(ListCloudBackupsAs),
		"restoreCloudBackup": fn.Actor(RestoreCloudBackupAs),
		"updateCloudPrefs":   fn.Actor(UpdateCloudPrefsAs),
	})
}

func GetBackupsAs(actorID string) (BackupPage, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return BackupPage{}, err
	}
	return ListBackups()
}

type CreateBackupResult struct {
	Path          string `json:"path"`
	Filename      string `json:"filename"`
	SchemaVersion int    `json:"schemaVersion"`
}

// CreateBackupAs requires the Master PIN like POST /db/backup
// (main/routes/database.ts:820-845).
func CreateBackupAs(actorID, masterPin string) (CreateBackupResult, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return CreateBackupResult{}, err
	}
	if err := VerifyMasterPin(masterPin); err != nil {
		return CreateBackupResult{}, err
	}
	path, version, err := CreateBackup("")
	if err != nil {
		return CreateBackupResult{}, err
	}
	return CreateBackupResult{Path: path, Filename: filepathBase(path), SchemaVersion: version}, nil
}

func RestoreBackupAs(actorID, path, confirmation string) (RestoreResult, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return RestoreResult{}, err
	}
	if err := RestoreConfirmationCheck(confirmation); err != nil {
		return RestoreResult{}, err
	}
	return RestoreBackup(path)
}

// RestoreConfirmationCheck keeps FloCafe's typed phrase check
// (main/routes/database.ts:854-856).
func RestoreConfirmationCheck(confirmation string) error {
	if confirmation != RestoreConfirmation {
		return fmtErrorf("Type %q to confirm", RestoreConfirmation)
	}
	return nil
}

func DeleteBackupAs(actorID, fileName, masterPin string) error {
	if err := requireDatabaseManage(actorID); err != nil {
		return err
	}
	if err := VerifyMasterPin(masterPin); err != nil {
		return err
	}
	return DeleteBackup(fileName)
}

func GetLocalBackupAs(actorID string) (LocalBackupStatus, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return LocalBackupStatus{}, err
	}
	return GetLocalBackup()
}

func SetLocalBackupAs(actorID string, enabled bool) (LocalBackupStatus, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return LocalBackupStatus{}, err
	}
	return SetLocalBackup(enabled)
}

func CreateLocalBackupAs(actorID string) (string, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return "", err
	}
	return CreateLocalBackup()
}

type ExportResult struct {
	Path          string `json:"path"`
	SchemaVersion string `json:"schemaVersion"`
	RedactedCount int    `json:"redactedCount"`
}

func ExportDatabaseAs(actorID string) (ExportResult, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return ExportResult{}, err
	}
	path, payload, err := ExportToFile()
	if err != nil {
		return ExportResult{}, err
	}
	return ExportResult{Path: path, SchemaVersion: payload.SchemaVersion, RedactedCount: len(payload.RedactedFields)}, nil
}

func ImportDatabaseAs(actorID, path string, overwrite bool, masterPin string) (ImportResult, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return ImportResult{}, err
	}
	return ImportFile(path, overwrite, masterPin)
}

func ListTablesAs(actorID string) ([]TableInfo, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return nil, err
	}
	return TableInfoList()
}

func RunHealthCheckAs(actorID string) (HealthReport, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return HealthReport{}, err
	}
	return RunHealthCheck()
}

func ApplySafeFixesAs(actorID string, findingIDs []string) (ApplyFixesResult, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return ApplyFixesResult{}, err
	}
	return ApplySafeFixes(findingIDs)
}

func MasterPinStatusAs(actorID string) (MasterPinStatus, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return MasterPinStatus{}, err
	}
	return MasterPinStatusNow()
}

func SetMasterPinAs(actorID, currentPin, pin, confirmPin string) error {
	if err := requireDatabaseManage(actorID); err != nil {
		return err
	}
	return SetMasterPin(currentPin, pin, confirmPin)
}

// InitializeDatabaseAs keeps FloCafe's phrase and Master PIN gates
// (main/routes/database-tools.ts:339-345); the fresh schema reset is a gap.
func InitializeDatabaseAs(actorID, phrase, masterPin string) error {
	if err := requireDatabaseManage(actorID); err != nil {
		return err
	}
	if phrase != InitializePhrase {
		return fmtErrorf("Type %q to confirm", InitializePhrase)
	}
	if err := VerifyMasterPin(masterPin); err != nil {
		return err
	}
	return fmtErrorf("Initialize is not available in the MVP yet: it needs FloCafe's fresh schema setup")
}

func GetCloudBackupAs(actorID string) (CloudBackupStatus, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return CloudBackupStatus{}, err
	}
	return GetCloudBackupStatus()
}

func ConnectCloudAs(actorID, provider string, acknowledged bool) (*ProviderStatus, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return nil, err
	}
	return ConnectCloud(provider, acknowledged)
}

func DisconnectCloudAs(actorID, provider string) (*ProviderStatus, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return nil, err
	}
	return DisconnectCloud(provider)
}

func BackupCloudNowAs(actorID, provider string, acknowledged bool) (*ProviderStatus, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return nil, err
	}
	return BackupNowCloud(provider, acknowledged)
}

func ListCloudBackupsAs(actorID, provider string) ([]RemoteBackup, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return nil, err
	}
	return ListCloudBackups(provider)
}

func RestoreCloudBackupAs(actorID, provider, remoteID, confirmation string) (RestoreResult, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return RestoreResult{}, err
	}
	return RestoreCloudBackup(provider, remoteID, confirmation)
}

func UpdateCloudPrefsAs(actorID, provider, frequency string, retention int) (*ProviderStatus, error) {
	if err := requireDatabaseManage(actorID); err != nil {
		return nil, err
	}
	return UpdateCloudPrefs(provider, frequency, retention)
}

var _ = perm.Require
