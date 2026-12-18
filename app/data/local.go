package data

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"app/perm"
	"app/store"
)

// ─── Local automatic backups (main/services/local-backup.ts) ───────────────

type LocalBackupStatus struct {
	Enabled      bool    `json:"enabled"`
	Directory    string  `json:"directory"`
	Retention    int     `json:"retention"`
	LastBackupAt *string `json:"lastBackupAt"`
}

var localFilePattern = regexp.MustCompile(`^flo-backup-(\d{4})-(\d{2})-(\d{2})T(\d{2})-(\d{2})-(\d{2})(?:-(\d{3}))?Z\.db$`)

func parseLocalBackupTime(name string) (time.Time, bool) {
	m := localFilePattern.FindStringSubmatch(name)
	if m == nil {
		return time.Time{}, false
	}
	var ms int
	if m[7] != "" {
		_, _ = fmt.Sscanf(m[7], "%d", &ms)
	}
	var y, mo, d, h, mi, s int
	_, _ = fmt.Sscanf(m[1], "%d", &y)
	_, _ = fmt.Sscanf(m[2], "%d", &mo)
	_, _ = fmt.Sscanf(m[3], "%d", &d)
	_, _ = fmt.Sscanf(m[4], "%d", &h)
	_, _ = fmt.Sscanf(m[5], "%d", &mi)
	_, _ = fmt.Sscanf(m[6], "%d", &s)
	return time.Date(y, time.Month(mo), d, h, mi, s, ms*int(time.Millisecond), time.UTC), true
}

// listLocalBackups lists only files this service wrote, newest first; files
// dated ahead of the clock sort last (main/services/local-backup.ts:72-85).
func listLocalBackups(dir string, now time.Time) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	type item struct {
		name string
		at   time.Time
	}
	var items []item
	for _, e := range entries {
		if at, ok := parseLocalBackupTime(e.Name()); ok {
			items = append(items, item{e.Name(), at})
		}
	}
	sort.Slice(items, func(i, j int) bool {
		fi, fj := items[i].at.After(now), items[j].at.After(now)
		if fi != fj {
			return !fi
		}
		if !items[i].at.Equal(items[j].at) {
			return items[i].at.After(items[j].at)
		}
		return items[i].name > items[j].name
	})
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.name
	}
	return out
}

func localBackupEnabled(db *sql.DB) bool {
	var v string
	err := db.QueryRow("SELECT value FROM settings WHERE key = ?", LocalBackupSettingKey).Scan(&v)
	if err != nil {
		return true
	}
	return v != "false"
}

func GetLocalBackup() (LocalBackupStatus, error) {
	db, err := store.Open()
	if err != nil {
		return LocalBackupStatus{}, err
	}
	defer db.Close()
	st := LocalBackupStatus{Enabled: localBackupEnabled(db), Directory: LocalBackupDir(), Retention: LocalBackupRetention}
	if newest := listLocalBackups(st.Directory, time.Now().UTC()); len(newest) > 0 {
		if at, ok := parseLocalBackupTime(newest[0]); ok {
			s := at.Format(time.RFC3339)
			st.LastBackupAt = &s
		}
	}
	return st, nil
}

// SetLocalBackup stores local_backup_enabled like setLocalBackupEnabled
// (main/services/local-backup.ts:41-47).
func SetLocalBackup(enabled bool) (LocalBackupStatus, error) {
	db, err := store.Open()
	if err != nil {
		return LocalBackupStatus{}, err
	}
	defer db.Close()
	v := "false"
	if enabled {
		v = "true"
	}
	if _, err := db.Exec(`INSERT INTO settings (key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, LocalBackupSettingKey, v, store.NowDB()); err != nil {
		return LocalBackupStatus{}, err
	}
	return GetLocalBackup()
}

func hasBusinessData(db *sql.DB) bool {
	for _, t := range []string{"orders", "products", "customers"} {
		var one int
		if err := db.QueryRow("SELECT 1 FROM " + quoteIdent(t) + " LIMIT 1").Scan(&one); err == nil {
			return true
		}
	}
	return false
}

func pruneLocalBackups(dir string, keep int, justWritten string) {
	listed := listLocalBackups(dir, time.Now().UTC())
	ranked := listed
	if justWritten != "" {
		ranked = []string{justWritten}
		for _, n := range listed {
			if n != justWritten {
				ranked = append(ranked, n)
			}
		}
	}
	for i := keep; i < len(ranked); i++ {
		_ = os.Remove(filepath.Join(dir, ranked[i]))
	}
}

func writeLocalBackup(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	// FloCafe stages then links under the first free name; keep the same
	// collision handling by trying one millisecond at a time.
	start := time.Now().UTC()
	for stamp := start; ; stamp = stamp.Add(time.Millisecond) {
		name := "flo-backup-" + isoStamp(stamp) + ".db"
		full := filepath.Join(dir, name)
		if _, err := os.Stat(full); err == nil {
			continue
		}
		tmp := filepath.Join(dir, ".flo-backup-"+randomHex(8)+".tmp")
		if _, _, err := CreateBackup(tmp); err != nil {
			return "", err
		}
		if err := os.Link(tmp, full); err != nil {
			if os.IsExist(err) {
				_ = os.Remove(tmp)
				continue
			}
			// Filesystem without hard links: rename instead.
			if err := os.Rename(tmp, full); err != nil {
				_ = os.Remove(tmp)
				return "", err
			}
		} else {
			_ = os.Remove(tmp)
		}
		return name, nil
	}
}

// CreateLocalBackup writes a manual local backup, refusing an empty database
// and rapid repeats like createManualBackup (main/services/local-backup.ts:250-310).
func CreateLocalBackup() (string, error) {
	db, err := store.Open()
	if err != nil {
		return "", err
	}
	empty := !hasBusinessData(db)
	db.Close()
	if empty {
		return "", errors.New("Cannot create a local backup from an empty database.")
	}
	dir := LocalBackupDir()
	newest := listLocalBackups(dir, time.Now().UTC())
	if len(newest) > 0 {
		if at, ok := parseLocalBackupTime(newest[0]); ok {
			age := time.Since(at)
			if age >= 0 && age < ManualBackupMinAge {
				return "", errors.New("A fresh local backup was already created recently.")
			}
		}
	}
	name, err := writeLocalBackup(dir)
	if err != nil {
		return "", err
	}
	pruneLocalBackups(dir, LocalBackupRetention, name)
	return filepath.Join(dir, name), nil
}

// RunLocalAutoBackup writes one automatic backup when enabled, business data
// exists and the newest backup is at least a day old
// (main/services/local-backup.ts:237-246).
func RunLocalAutoBackup(now time.Time) (string, bool, error) {
	db, err := store.Open()
	if err != nil {
		return "", false, err
	}
	enabled := localBackupEnabled(db)
	hasData := hasBusinessData(db)
	db.Close()
	if !enabled || !hasData {
		return "", false, nil
	}
	dir := LocalBackupDir()
	newest := listLocalBackups(dir, now)
	if len(newest) > 0 {
		if at, ok := parseLocalBackupTime(newest[0]); ok && !at.After(now) && now.Sub(at) < 24*time.Hour {
			return "", false, nil
		}
	}
	name, err := writeLocalBackup(dir)
	if err != nil {
		return "", false, err
	}
	pruneLocalBackups(dir, LocalBackupRetention, name)
	return filepath.Join(dir, name), true, nil
}

// ─── Tables and health check ───────────────────────────────────────────────

type TableInfo struct {
	Name string `json:"name"`
	Rows int64  `json:"rows"`
}

// TableInfoList counts rows per table like GET /db/tables (main/routes/database.ts:928-947).
func TableInfoList() ([]TableInfo, error) {
	db, err := store.Open()
	if err != nil {
		return nil, err
	}
	defer db.Close()
	names, err := tablesOf(db)
	if err != nil {
		return nil, err
	}
	out := []TableInfo{}
	for _, name := range names {
		if !isSafeIdentifier(name) {
			continue
		}
		var count int64
		if err := db.QueryRow("SELECT COUNT(*) FROM " + quoteIdent(name)).Scan(&count); err != nil {
			return nil, err
		}
		out = append(out, TableInfo{Name: name, Rows: count})
	}
	return out, nil
}

type HealthFinding struct {
	ID             string `json:"id"`
	Table          string `json:"table"`
	Column         string `json:"column,omitempty"`
	Index          string `json:"index,omitempty"`
	Trigger        string `json:"trigger,omitempty"`
	Kind           string `json:"kind"`
	Risk           string `json:"risk"`
	AutoApplicable bool   `json:"autoApplicable"`
	Description    string `json:"description"`
	SuggestedDDL   string `json:"suggestedDdl,omitempty"`
	CurrentState   string `json:"currentState,omitempty"`
	IdealState     string `json:"idealState,omitempty"`
}

type HealthSummary struct {
	SafeCount         int `json:"safeCount"`
	ManualReviewCount int `json:"manualReviewCount"`
}

type HealthReport struct {
	GeneratedAt        string          `json:"generatedAt"`
	LiveSchemaVersion  int             `json:"liveSchemaVersion"`
	IdealSchemaVersion int             `json:"idealSchemaVersion"`
	Findings           []HealthFinding `json:"findings"`
	Summary            HealthSummary   `json:"summary"`
}

// RunHealthCheck ports the checks the MVP can run without FloCafe's migration
// registry: SQLite integrity, foreign keys and the core backup tables.
// Schema drift compared with FloCafe's ideal schema is a known gap.
func RunHealthCheck() (HealthReport, error) {
	db, err := store.Open()
	if err != nil {
		return HealthReport{}, err
	}
	defer db.Close()
	version, _ := pragmaUserVersion(db)
	report := HealthReport{
		GeneratedAt: time.Now().UTC().Format(time.RFC3339), LiveSchemaVersion: version,
		IdealSchemaVersion: version, Findings: []HealthFinding{},
	}
	if rows, err := db.Query("PRAGMA integrity_check"); err == nil {
		for rows.Next() {
			var line string
			if err := rows.Scan(&line); err == nil && line != "ok" {
				report.Findings = append(report.Findings, HealthFinding{
					ID: "integrity_check", Table: "_database", Kind: "integrity_check", Risk: "manual_review",
					Description: "SQLite integrity check failed: " + line, CurrentState: line, IdealState: "ok",
				})
			}
		}
		rows.Close()
	}
	if rows, err := db.Query("PRAGMA foreign_key_check"); err == nil {
		seen := map[string]bool{}
		for rows.Next() {
			var table string
			var rowid sql.NullInt64
			var parent string
			var fkid int
			if err := rows.Scan(&table, &rowid, &parent, &fkid); err == nil && !seen[table] {
				seen[table] = true
				report.Findings = append(report.Findings, HealthFinding{
					ID: "foreign_key:" + table, Table: table, Kind: "foreign_key_violation", Risk: "manual_review",
					Description: "Rows in \"" + table + "\" point to missing rows in \"" + parent + "\".",
				})
			}
		}
		rows.Close()
	}
	tables, _ := tablesOf(db)
	tableSet := map[string]bool{}
	for _, t := range tables {
		tableSet[t] = true
	}
	for _, t := range coreBackupTables {
		if !tableSet[t] {
			report.Findings = append(report.Findings, HealthFinding{
				ID: "missing_table:" + t, Table: t, Kind: "missing_table", Risk: "manual_review",
				Description: "Table \"" + t + "\" is missing.",
			})
		}
	}
	if version >= 85 && !tableSet["inventory_movements"] {
		report.Findings = append(report.Findings, HealthFinding{
			ID: "missing_table:inventory_movements", Table: "inventory_movements", Kind: "missing_table", Risk: "manual_review",
			Description: "Table \"inventory_movements\" is missing.",
		})
	}
	for _, f := range report.Findings {
		if f.Risk == "safe" {
			report.Summary.SafeCount++
		} else {
			report.Summary.ManualReviewCount++
		}
	}
	return report, nil
}

type ApplyFixesResult struct {
	Applied []string `json:"applied"`
	Skipped []string `json:"skipped"`
	Errors  []struct {
		ID    string `json:"id"`
		Error string `json:"error"`
	} `json:"errors"`
}

// ApplySafeFixes returns no changes because the MVP health check has no
// auto-applicable findings yet.
func ApplySafeFixes(findingIDs []string) (ApplyFixesResult, error) {
	res := ApplyFixesResult{Applied: []string{}, Skipped: []string{}}
	if findingIDs != nil {
		res.Skipped = findingIDs
	}
	return res, nil
}

// ─── Master PIN (main/services/master-pin.ts) ──────────────────────────────

type MasterPinStatus struct {
	Available     bool `json:"available"`
	IsSet         bool `json:"isSet"`
	SchemaVersion int  `json:"schemaVersion"`
}

type masterPinBlob struct {
	Hash      string `json:"hash"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func masterPinPath() string {
	return filepath.Join(filepath.Dir(store.DBPath()), "master-pin.json")
}

// MasterPinStatusNow reports the file-backed Master PIN; FloCafe uses
// Electron safeStorage, which the MVP does not have.
func MasterPinStatusNow() (MasterPinStatus, error) {
	db, err := store.Open()
	if err != nil {
		return MasterPinStatus{}, err
	}
	defer db.Close()
	version, _ := pragmaUserVersion(db)
	_, statErr := os.Stat(masterPinPath())
	return MasterPinStatus{Available: true, IsSet: statErr == nil, SchemaVersion: version}, nil
}

func readMasterPin() (masterPinBlob, bool) {
	raw, err := os.ReadFile(masterPinPath())
	if err != nil {
		return masterPinBlob{}, false
	}
	var blob masterPinBlob
	if json.Unmarshal(raw, &blob) != nil || blob.Hash == "" {
		return masterPinBlob{}, false
	}
	return blob, true
}

var pinPattern = regexp.MustCompile(`^\d{4}$`)

const (
	masterPinMaxAttempts = 5
	masterPinWindow      = 15 * time.Minute
	// The MVP has one local caller, like FloCafe's per-IP key
	// (main/middleware/master-pin.ts:14, main/routes/auth.ts:1443).
	masterPinRateKey = "master-pin:local"
)

type masterPinEntry struct {
	count   int
	resetAt time.Time
}

var masterPinAttempts = struct {
	sync.Mutex
	entries map[string]masterPinEntry
}{entries: map[string]masterPinEntry{}}

// isMasterPinRateLimited, recordMasterPinFailure and resetMasterPinRateLimit
// port main/services/master-pin.ts:8-105: five failures per key in 15 minutes.
func isMasterPinRateLimited(key string) bool {
	masterPinAttempts.Lock()
	defer masterPinAttempts.Unlock()
	entry, ok := masterPinAttempts.entries[key]
	if !ok {
		return false
	}
	if time.Now().After(entry.resetAt) {
		delete(masterPinAttempts.entries, key)
		return false
	}
	return entry.count >= masterPinMaxAttempts
}

func recordMasterPinFailure(key string) bool {
	masterPinAttempts.Lock()
	defer masterPinAttempts.Unlock()
	now := time.Now()
	entry, ok := masterPinAttempts.entries[key]
	if !ok || now.After(entry.resetAt) {
		masterPinAttempts.entries[key] = masterPinEntry{count: 1, resetAt: now.Add(masterPinWindow)}
		return true
	}
	if entry.count >= masterPinMaxAttempts {
		return false
	}
	entry.count++
	masterPinAttempts.entries[key] = entry
	return true
}

func resetMasterPinRateLimit(key string) {
	masterPinAttempts.Lock()
	defer masterPinAttempts.Unlock()
	delete(masterPinAttempts.entries, key)
}

func resetMasterPinRateLimitForTests() {
	masterPinAttempts.Lock()
	defer masterPinAttempts.Unlock()
	masterPinAttempts.entries = map[string]masterPinEntry{}
}

// authorizeMasterPin ports authorizeMasterPin (main/services/master-pin.ts:118-168).
func authorizeMasterPin(pin string) error {
	blob, isSet := readMasterPin()
	if !isSet {
		return errors.New("Master PIN is not set on this device yet. Set one in Settings first.")
	}
	if isMasterPinRateLimited(masterPinRateKey) {
		return errors.New("Too many incorrect Master PIN attempts. Try again later.")
	}
	if !pinPattern.MatchString(pin) {
		return errors.New("Invalid Master PIN")
	}
	if !verifyPin(pin, blob.Hash) {
		recordMasterPinFailure(masterPinRateKey)
		if isMasterPinRateLimited(masterPinRateKey) {
			return errors.New("Too many incorrect Master PIN attempts. Try again later.")
		}
		return errors.New("Invalid Master PIN")
	}
	resetMasterPinRateLimit(masterPinRateKey)
	return nil
}

// SetMasterPin sets or changes the four-digit PIN; a change requires the
// current PIN (main/routes/database-tools.ts:167-190).
func SetMasterPin(currentPin, pin, confirmPin string) error {
	blob, isSet := readMasterPin()
	if isSet {
		if err := authorizeMasterPin(currentPin); err != nil {
			return err
		}
	}
	if pin != confirmPin {
		return errors.New("PINs do not match")
	}
	if !pinPattern.MatchString(pin) {
		return errors.New("PIN must be exactly 4 digits")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pin), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	blob.Hash = string(hash)
	if blob.CreatedAt == "" {
		blob.CreatedAt = now
	}
	blob.UpdatedAt = now
	raw, _ := json.Marshal(blob)
	if err := os.WriteFile(masterPinPath(), raw, 0o600); err != nil {
		return err
	}
	return nil
}

func verifyPin(pin, hash string) bool {
	if !pinPattern.MatchString(pin) {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pin)) == nil
}

// VerifyMasterPin checks a PIN with the same refusal messages as
// authorizeMasterPin, including its lockout (main/services/master-pin.ts:98-168).
func VerifyMasterPin(pin string) error {
	return authorizeMasterPin(pin)
}

// ─── Permissions ───────────────────────────────────────────────────────────

func filepathBase(p string) string { return filepath.Base(p) }

func fmtErrorf(format string, a ...any) error { return fmt.Errorf(format, a...) }

func requireDatabaseManage(actorID string) error {
	_, err := perm.Require(actorID, "database.manage")
	return err
}
