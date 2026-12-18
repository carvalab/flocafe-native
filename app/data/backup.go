// Package data ports FloCafe's Data settings tab: local backups, backup
// history, restore, export/import, health check and cloud backups.
package data

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"app/store"
)

const (
	LocalBackupSettingKey = "local_backup_enabled"
	LocalBackupRetention  = 5
	SessionBackupMinAge   = time.Hour
	ManualBackupMinAge    = 5 * time.Minute
	RestoreConfirmation   = "RESTORE BACKUP"
	InitializePhrase      = "INITIALIZE"
)

// Paths follow FloCafe: backups live beside the app data (userData/backups,
// main/db.ts:695-698) and automatic copies in Documents/FloCafe/Backups
// (main/services/local-backup.ts:25-33). Env overrides keep tests isolated.
func BackupDir() string {
	if d := os.Getenv("FLO_BACKUP_DIR"); d != "" {
		return d
	}
	return filepath.Join(filepath.Dir(store.DBPath()), "backups")
}

func LocalBackupDir() string {
	if d := os.Getenv("FLO_LOCAL_BACKUP_DIR"); d != "" {
		return d
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Documents", "FloCafe", "Backups")
	}
	return filepath.Join(filepath.Dir(store.DBPath()), "Backups")
}

func ExportDir() string {
	if d := os.Getenv("FLO_EXPORT_DIR"); d != "" {
		return d
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, "Downloads")
	}
	return filepath.Dir(store.DBPath())
}

func storeOpen() (*sql.DB, error) { return store.Open() }

func storeSetting(db *sql.DB, key string) string {
	var v string
	if err := db.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&v); err != nil {
		return ""
	}
	return v
}

func storeUpsert(db *sql.DB, key, value string) error {
	_, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, key, value, store.NowDB())
	return err
}

func openDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "file:"+path+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func openReadOnly(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	return db, nil
}

func isSafeIdentifier(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		if c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (i > 0 && c >= '0' && c <= '9') {
			continue
		}
		return false
	}
	return true
}

func quoteIdent(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

func pragmaUserVersion(db *sql.DB) (int, error) {
	var v int
	err := db.QueryRow("PRAGMA user_version").Scan(&v)
	return v, err
}

func tablesOf(db *sql.DB) ([]string, error) {
	rows, err := db.Query(`SELECT name FROM sqlite_master WHERE type='table'
		AND (sql NOT LIKE 'CREATE VIRTUAL TABLE%' OR sql IS NULL)
		AND name NOT LIKE 'sqlite_%' AND name NOT LIKE '%\_fts\_%' ESCAPE '\'
		AND name NOT LIKE '%\_fts' ESCAPE '\' AND name <> '_flo_meta' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func columnSet(db *sql.DB, table string) (map[string]bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + quoteIdent(table) + ")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &typ, &notnull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols[name] = true
	}
	return cols, rows.Err()
}

// SchemaVersionFromBackup reads the metadata stamp or SQLite header like
// FloCafe's getSchemaVersionFromBackup (main/db.ts:7077-7098).
func SchemaVersionFromBackup(path string) *int {
	db, err := openReadOnly(path)
	if err != nil {
		return nil
	}
	defer db.Close()
	var one int
	var value string
	err = db.QueryRow("SELECT 1 FROM sqlite_master WHERE type='table' AND name='_flo_meta'").Scan(&one)
	if err == nil {
		if err := db.QueryRow("SELECT value FROM _flo_meta WHERE key='schema_version'").Scan(&value); err == nil {
			if v, ok := parseCanonicalVersion(value); ok && v > 0 {
				return &v
			}
			return nil
		}
	}
	var pragma int
	if err := db.QueryRow("PRAGMA user_version").Scan(&pragma); err != nil || pragma <= 0 {
		return nil
	}
	return &pragma
}

var canonicalVersion = regexp.MustCompile(`^(?:0|[1-9]\d*)$`)

func parseCanonicalVersion(s string) (int, bool) {
	if !canonicalVersion.MatchString(s) {
		return 0, false
	}
	var v int
	if _, err := fmt.Sscanf(s, "%d", &v); err != nil {
		return 0, false
	}
	return v, true
}

func isoStamp(t time.Time) string {
	return strings.NewReplacer(":", "-", ".", "-").Replace(t.UTC().Format("2006-01-02T15:04:05.000Z"))
}

func backupFileName(t time.Time, suffix string) string {
	if suffix != "" {
		suffix = "-" + suffix
	}
	return "flo-backup-" + isoStamp(t) + suffix + ".db"
}

// CreateBackup writes a checkpointed, self-contained SQLite copy and stamps
// _flo_meta like FloCafe's createBackupUnlocked (main/db.ts:3110-3220).
func CreateBackup(targetPath string) (string, int, error) {
	livePath := store.DBPath()
	live, err := store.Open()
	if err != nil {
		return "", 0, err
	}
	defer live.Close()
	version, err := pragmaUserVersion(live)
	if err != nil {
		return "", 0, err
	}
	final := targetPath
	if final == "" {
		// Remove the old backup naming suffix; FloCafe uses a random hex suffix.
		suffix := randomHex(4)
		final = filepath.Join(BackupDir(), "flo-backup-"+isoStamp(time.Now())+"-"+suffix+".db")
	}
	absFinal, _ := filepath.Abs(final)
	absLive, _ := filepath.Abs(livePath)
	if absFinal == absLive || absFinal == absLive+"-wal" || absFinal == absLive+"-shm" {
		return "", 0, errors.New("Backup target cannot be the live database or its SQLite sidecars")
	}
	if err := os.MkdirAll(filepath.Dir(final), 0o755); err != nil {
		return "", 0, err
	}
	tmp := filepath.Join(filepath.Dir(final), "."+filepath.Base(final)+".tmp-"+randomHex(4))
	_ = os.Remove(tmp)
	quoted := "'" + strings.ReplaceAll(tmp, "'", "''") + "'"
	if _, err := live.Exec("VACUUM INTO " + quoted); err != nil {
		_ = os.Remove(tmp)
		return "", 0, fmt.Errorf("backup failed: %w", err)
	}
	bdb, err := openDB(tmp)
	if err != nil {
		_ = os.Remove(tmp)
		return "", 0, err
	}
	defer bdb.Close()
	if _, err := bdb.Exec("PRAGMA journal_mode = DELETE"); err != nil {
		_ = os.Remove(tmp)
		return "", 0, err
	}
	if _, err := bdb.Exec(`CREATE TABLE IF NOT EXISTS _flo_meta (key TEXT PRIMARY KEY, value TEXT)`); err != nil {
		_ = os.Remove(tmp)
		return "", 0, err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for _, kv := range [][2]string{
		{"schema_version", fmt.Sprint(version)},
		{"backup_created_at", now},
		{"app_version", "0.1.0"},
	} {
		if _, err := bdb.Exec(`INSERT OR REPLACE INTO _flo_meta (key, value) VALUES (?, ?)`, kv[0], kv[1]); err != nil {
			_ = os.Remove(tmp)
			return "", 0, err
		}
	}
	if err := bdb.Close(); err != nil {
		_ = os.Remove(tmp)
		return "", 0, err
	}
	_ = os.Remove(final + "-wal")
	_ = os.Remove(final + "-shm")
	if err := os.Rename(tmp, final); err != nil {
		_ = os.Remove(tmp)
		return "", 0, err
	}
	return final, version, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

type BackupInfo struct {
	FileName      string `json:"fileName"`
	Path          string `json:"path"`
	SizeBytes     int64  `json:"sizeBytes"`
	CreatedAt     string `json:"createdAt"`
	Kind          string `json:"kind"`
	SchemaVersion *int   `json:"schemaVersion"`
}

type BackupPage struct {
	Backups    []BackupInfo `json:"backups"`
	NextCursor *string      `json:"nextCursor"`
	HasMore    bool         `json:"hasMore"`
}

// ListBackups lists managed backups newest first like listBackupsPage
// (main/db.ts:3754-3817).
func ListBackups() (BackupPage, error) {
	dir := BackupDir()
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return BackupPage{Backups: []BackupInfo{}}, nil
	}
	if err != nil {
		return BackupPage{}, err
	}
	backups := []BackupInfo{}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, "flo-backup-") || !strings.HasSuffix(name, ".db") || !e.Type().IsRegular() {
			continue
		}
		full := filepath.Join(dir, name)
		info, err := e.Info()
		if err != nil {
			continue
		}
		kind := "manual"
		if strings.Contains(name, "-pre-v") || strings.Contains(name, "-pre-restore-") {
			kind = "auto"
		}
		backups = append(backups, BackupInfo{
			FileName: name, Path: full, SizeBytes: info.Size(),
			CreatedAt: info.ModTime().UTC().Format(time.RFC3339Nano), Kind: kind,
			SchemaVersion: SchemaVersionFromBackup(full),
		})
	}
	sort.Slice(backups, func(i, j int) bool {
		if backups[i].CreatedAt != backups[j].CreatedAt {
			return backups[i].CreatedAt > backups[j].CreatedAt
		}
		return backups[i].FileName > backups[j].FileName
	})
	return BackupPage{Backups: backups}, nil
}

var backupNamePattern = regexp.MustCompile(`^flo-backup-[\w.-]+\.db$`)

// DeleteBackup removes a managed backup after validating the name
// (main/db.ts:3829-3846).
func DeleteBackup(fileName string) error {
	if !backupNamePattern.MatchString(fileName) {
		return errors.New("Invalid backup file name")
	}
	full := filepath.Join(BackupDir(), fileName)
	if filepath.Dir(full) != filepath.Clean(BackupDir()) {
		return errors.New("Invalid backup file name")
	}
	if err := os.Remove(full); err != nil {
		if os.IsNotExist(err) {
			return errors.New("Backup not found")
		}
		return err
	}
	return nil
}

var coreBackupTables = []string{"settings", "users", "categories", "products", "orders", "order_items", "bills"}

type RestoreResult struct {
	Success        bool   `json:"success"`
	Mode           string `json:"mode"`
	BackupVersion  int    `json:"backupVersion"`
	CurrentVersion int    `json:"currentVersion"`
	TablesRestored int    `json:"tablesRestored"`
	SafetyCopy     string `json:"safetyCopy"`
	CleanupPending bool   `json:"cleanupPending"`
	Error          string `json:"error,omitempty"`
}

// RestoreBackup validates and replaces the live database, following
// restoreBackup (main/db.ts:6410-6800): readable SQLite, matching metadata
// stamp, version <= current, integrity, foreign keys and core tables.
func RestoreBackup(backupPath string) (RestoreResult, error) {
	result := RestoreResult{Mode: "direct"}
	livePath := store.DBPath()
	live, err := store.Open()
	if err != nil {
		return result, err
	}
	currentVersion, err := pragmaUserVersion(live)
	live.Close()
	if err != nil {
		return result, err
	}
	result.CurrentVersion = currentVersion
	if _, err := os.Stat(backupPath); err != nil {
		return result, fmt.Errorf("Backup file no longer exists")
	}
	if _, err := os.Stat(backupPath); err != nil {
		return result, err
	}
	staged, err := os.CreateTemp(filepath.Dir(livePath), ".restore-*.db")
	if err != nil {
		return result, err
	}
	stagedPath := staged.Name()
	staged.Close()
	defer os.Remove(stagedPath)
	raw, err := os.ReadFile(backupPath)
	if err != nil {
		return result, err
	}
	if err := os.WriteFile(stagedPath, raw, 0o600); err != nil {
		return result, err
	}
	if err := os.Chmod(stagedPath, 0o644); err != nil {
		return result, err
	}
	sdb, err := openReadOnly(stagedPath)
	if err != nil {
		result.Error = "Restore source is not a readable Flo database file"
		return result, nil
	}
	var metaValue string
	var hasMeta bool
	var metaErr error
	var one int
	if err := sdb.QueryRow("SELECT 1 FROM sqlite_master WHERE type='table' AND name='_flo_meta'").Scan(&one); err == nil {
		metaErr = sdb.QueryRow("SELECT value FROM _flo_meta WHERE key='schema_version'").Scan(&metaValue)
		hasMeta = metaErr == nil
	}
	var pragmaVersion int
	if err := sdb.QueryRow("PRAGMA user_version").Scan(&pragmaVersion); err != nil {
		sdb.Close()
		result.Error = "Restore source is not a readable Flo database file"
		return result, nil
	}
	metaVersion := 0
	if hasMeta {
		if v, ok := parseCanonicalVersion(metaValue); ok {
			metaVersion = v
		}
	}
	if hasMeta && (metaVersion <= 0 || metaVersion != pragmaVersion) {
		sdb.Close()
		result.BackupVersion = metaVersion
		result.Error = "Backup schema metadata does not match the SQLite header"
		return result, nil
	}
	backupVersion := pragmaVersion
	if metaVersion > 0 {
		backupVersion = metaVersion
	}
	result.BackupVersion = backupVersion
	if pragmaVersion > currentVersion {
		sdb.Close()
		result.Mode = "direct"
		result.Error = fmt.Sprintf("Direct restore rejected: backup schema v%d is newer than supported schema v%d", pragmaVersion, currentVersion)
		return result, nil
	}
	if backupVersion < 1 {
		sdb.Close()
		result.Error = "Backup does not contain an initialized Flo Cafe schema"
		return result, nil
	}
	if backupVersion < currentVersion {
		sdb.Close()
		result.Mode = "data_only"
		result.Error = fmt.Sprintf("Restoring a v%d backup into a v%d store is not ported yet", backupVersion, currentVersion)
		return result, nil
	}
	rows, err := sdb.Query("PRAGMA integrity_check")
	if err != nil {
		sdb.Close()
		return result, err
	}
	var bad []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			rows.Close()
			sdb.Close()
			return result, err
		}
		if line != "ok" {
			bad = append(bad, line)
		}
	}
	rows.Close()
	if len(bad) > 0 {
		sdb.Close()
		result.Error = "Backup integrity check failed: " + strings.Join(bad, "; ")
		return result, nil
	}
	fkRows, err := sdb.Query("PRAGMA foreign_key_check")
	if err == nil {
		fkCount := 0
		for fkRows.Next() {
			fkCount++
		}
		fkRows.Close()
		if fkCount > 0 {
			sdb.Close()
			result.Error = fmt.Sprintf("Backup contains %d foreign-key violation(s)", fkCount)
			return result, nil
		}
	}
	tables, err := tablesOf(sdb)
	if err != nil {
		sdb.Close()
		return result, err
	}
	tableSet := map[string]bool{}
	for _, t := range tables {
		tableSet[t] = true
	}
	var missing []string
	for _, t := range coreBackupTables {
		if !tableSet[t] {
			missing = append(missing, t)
		}
	}
	if len(missing) > 0 {
		sdb.Close()
		result.Error = "Backup is missing required Flo Cafe table(s): " + strings.Join(missing, ", ")
		return result, nil
	}
	if backupVersion >= 85 && !tableSet["inventory_movements"] {
		sdb.Close()
		result.Error = "Backup is missing required table(s): inventory_movements"
		return result, nil
	}
	sdb.Close()

	safety, _, err := CreateBackup("")
	if err != nil {
		return result, fmt.Errorf("safety backup failed: %w", err)
	}
	safetyPath := filepath.Join(BackupDir(), "flo-backup-"+isoStamp(time.Now())+"-pre-restore-v"+fmt.Sprint(currentVersion)+".db")
	if err := os.Rename(safety, safetyPath); err == nil {
		result.SafetyCopy = safetyPath
		pruneSafetyCopies(3)
	} else {
		result.SafetyCopy = safety
	}
	// No screen may open the database while its file is replaced. A screen that
	// already holds it open is handled by the retry inside replaceLiveFile.
	release := store.LockFile()
	err = replaceLiveFile(livePath, stagedPath, result.SafetyCopy, os.Remove, restoreRetryWait)
	release()
	if err != nil {
		return result, err
	}
	fresh, err := store.Open()
	if err != nil {
		return result, err
	}
	defer fresh.Close()
	if err := postRestoreCleanup(fresh); err != nil {
		return result, err
	}
	result.Success = true
	return result, nil
}

func pruneSafetyCopies(keep int) {
	dir := BackupDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, "flo-backup-") && strings.Contains(n, "-pre-restore-") && strings.HasSuffix(n, ".db") {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	for len(names) > keep {
		_ = os.Remove(filepath.Join(dir, names[0]))
		names = names[1:]
	}
}

// restoreRetryWait is how long a restore waits for another handle on the live
// file to close. Windows refuses to remove a file that is still open.
const restoreRetryWait = 3 * time.Second

// replaceLiveFile removes the live database and moves the validated copy into
// its place. The remove is retried for wait while a handle another screen has
// open keeps the file locked. remove is injected so the retry is testable on
// every OS. On failure the live database is unchanged, or copied back from
// safetyPath, and the error says which.
func replaceLiveFile(livePath, stagedPath, safetyPath string, remove func(string) error, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		for _, side := range []string{livePath + "-wal", livePath + "-shm", livePath + "-journal"} {
			_ = remove(side)
		}
		err := remove(livePath)
		if err == nil || os.IsNotExist(err) {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("could not replace the live database, it is unchanged (%w); the safety copy is at %s", err, safetyPath)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if err := os.Rename(stagedPath, livePath); err != nil {
		// The live file is gone: put the safety copy back so no data is lost.
		if rec := copyFile(safetyPath, livePath); rec != nil {
			return fmt.Errorf("could not move the restored database into place (%w) and the safety copy at %s could not be copied back (%v)", err, safetyPath, rec)
		}
		return fmt.Errorf("could not move the restored database into place (%w); the live database was copied back from the safety copy at %s", err, safetyPath)
	}
	return nil
}

func copyFile(src, dst string) error {
	b, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, b, 0o644)
}

// postRestoreCleanup mirrors the credential rotation after a restore
// (main/db.ts:6660-6700).
func postRestoreCleanup(db *sql.DB) error {
	secret := randomHex(32)
	now := store.NowDB()
	cols, _ := columnSet(db, "settings")
	if cols["key"] {
		_, _ = db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES ('jwt_secret', ?, ?)
			ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, secret, now)
		_, _ = db.Exec(`DELETE FROM settings WHERE key = 'auth_clock_high_water_ms'`)
	}
	ucols, _ := columnSet(db, "users")
	if ucols["tokens_valid_after"] {
		_, _ = db.Exec(`UPDATE users SET tokens_valid_after = ?, updated_at = ?`, now, now)
	}
	for _, t := range []string{"kds_pairing_tokens", "customer_display_tokens"} {
		if ok, _ := tableExists(db, t); ok {
			_, _ = db.Exec("DELETE FROM " + quoteIdent(t))
		}
	}
	for _, key := range append(append([]string{}, googleDrivePrivateKeys...), dropboxPrivateKeys...) {
		_, _ = db.Exec(`DELETE FROM settings WHERE key = ?`, key)
	}
	_, _ = db.Exec(`DELETE FROM _flo_meta WHERE key = 'backup_created_at'`)
	return nil
}

func tableExists(db *sql.DB, name string) (bool, error) {
	var one int
	err := db.QueryRow("SELECT 1 FROM sqlite_master WHERE type='table' AND name=?", name).Scan(&one)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}
