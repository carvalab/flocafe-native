package data

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"app/store"
)

// Export settings redaction, copied from main/routes/database.ts:52-103.
var exportRedactKeys = map[string]bool{
	"jwt_secret": true, "auth_clock_high_water_ms": true, "cloud_api_key": true,
	"cloud_device_secret": true, "cloud_pos_hash": true, "mobile_pairing_code": true,
	"mobile_pairing_code_expires_at": true, "connect_enabled": true, "connect_server_url": true,
	"connect_store_id": true, "connect_enrolled_origin": true, "connect_claim_log": true,
	"connect_stop": true, "gateway_url": true, "gateway_domain": true, "gateway_store_id": true,
	"gateway_dns": true, "gateway_expose_api": true, "online_payment_provider": true,
	"online_payment_enabled": true, "online_payment_auto_accept": true,
	"online_payment_credential_id": true, "cloud_deletion_status_token": true,
	"cloud_last_error": true,
}

var exportRedactTables = map[string]bool{
	"cloud_sync_outbox": true, "support_ticket_outbox": true, "store_diagnostics_outbox": true,
	"diagnostics_hourly_aggregates": true, "diagnostics_delivery_gaps": true,
	"local_diagnostics": true, "kds_pairing_tokens": true, "customer_display_tokens": true,
	"revoked_tokens": true, "integration_events": true, "audit_prune_window": true,
	"api_keys": true, "integration_idempotency": true, "webhook_endpoints": true,
	"webhook_deliveries": true,
}

var importBlockedTables = map[string]bool{
	"audit_log": true, "role_permission_overrides": true, "user_permission_overrides": true,
	"authorization_audit_log": true, "auth_audit_log": true, "api_keys": true,
	"integration_idempotency": true, "webhook_endpoints": true, "webhook_deliveries": true,
}

var (
	secretKeyRe    = regexp.MustCompile(`(?i)(^|[-_])(pin|password|passwd|secret|token|api[-_]?key|credentials?|authorization|hash|cvv|cvc|card[-_]?number|pan)($|[-_])|(password|secret|token|apikey|pin[-_]?hash|credential)`)
	secretExempt   = regexp.MustCompile(`(?i)[-_](id|set|enabled|count|at|required|required[-_]at)$`)
	secretPrefixes = []string{}
)

func isSecretKey(key string) bool {
	return secretKeyRe.MatchString(key) && !secretExempt.MatchString(key)
}

func isRedactedSetting(key string) bool {
	if key == "posthog_project_token" {
		return false
	}
	if exportRedactKeys[key] || strings.HasPrefix(key, "ai_") || isSecretKey(key) {
		return true
	}
	for _, k := range googleDrivePrivateKeys {
		if k == key {
			return true
		}
	}
	for _, k := range dropboxPrivateKeys {
		if k == key {
			return true
		}
	}
	return false
}

type ExportPayload struct {
	Version        int                         `json:"version"`
	App            string                      `json:"app"`
	ExportedAt     string                      `json:"exported_at"`
	SchemaVersion  string                      `json:"schema_version"`
	RedactedFields []string                    `json:"redacted_fields"`
	Data           map[string][]map[string]any `json:"data"`
}

func scanRows(rows *sql.Rows) ([]map[string]any, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	out := []map[string]any{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make(map[string]any, len(cols))
		for i, c := range cols {
			if b, ok := vals[i].([]byte); ok {
				row[c] = string(b)
			} else {
				row[c] = vals[i]
			}
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

// BuildExport returns the FloCafe export JSON document (main/routes/database.ts:163-262).
func BuildExport() (ExportPayload, error) {
	db, err := store.Open()
	if err != nil {
		return ExportPayload{}, err
	}
	defer db.Close()
	version, _ := pragmaUserVersion(db)
	tables, err := tablesOf(db)
	if err != nil {
		return ExportPayload{}, err
	}
	payload := ExportPayload{
		Version: 1, App: "FloDesktop", ExportedAt: time.Now().UTC().Format(time.RFC3339Nano),
		SchemaVersion: fmt.Sprint(version), RedactedFields: []string{},
		Data: map[string][]map[string]any{},
	}
	if _, err := db.Exec("BEGIN"); err != nil {
		return ExportPayload{}, err
	}
	defer db.Exec("ROLLBACK")
	for _, table := range tables {
		if !isSafeIdentifier(table) {
			continue
		}
		if exportRedactTables[table] {
			payload.RedactedFields = append(payload.RedactedFields, "table:"+table)
			continue
		}
		cols, err := columnSet(db, table)
		if err != nil {
			return ExportPayload{}, err
		}
		rows, err := db.Query("SELECT * FROM " + quoteIdent(table))
		if err != nil {
			return ExportPayload{}, err
		}
		list, err := scanRows(rows)
		rows.Close()
		if err != nil {
			return ExportPayload{}, err
		}
		clean := make([]map[string]any, 0, len(list))
		for _, row := range list {
			sanitized := make(map[string]any, len(row))
			for k, v := range row {
				if cols[k] {
					sanitized[k] = v
				}
			}
			switch table {
			case "settings":
				key := fmt.Sprint(sanitized["key"])
				if isRedactedSetting(key) {
					sanitized["value"] = "[REDACTED]"
					payload.RedactedFields = append(payload.RedactedFields, "settings."+key)
				}
			case "users":
				for _, col := range []string{"password", "pin", "pin_hash"} {
					if _, ok := sanitized[col]; ok {
						delete(sanitized, col)
						payload.RedactedFields = append(payload.RedactedFields, "users."+col)
					}
				}
			}
			clean = append(clean, sanitized)
		}
		payload.Data[table] = clean
	}
	return payload, nil
}

// ExportToFile writes the JSON export into the export folder like the browser
// download in DatabaseSettingsTab.tsx.
func ExportToFile() (string, ExportPayload, error) {
	payload, err := BuildExport()
	if err != nil {
		return "", ExportPayload{}, err
	}
	raw, err := json.MarshalIndent(payload, "", " ")
	if err != nil {
		return "", ExportPayload{}, err
	}
	if err := os.MkdirAll(ExportDir(), 0o755); err != nil {
		return "", ExportPayload{}, err
	}
	name := "flo-export-" + time.Now().UTC().Format("2006-01-02T15-04-05") + ".json"
	full := filepath.Join(ExportDir(), name)
	if err := os.WriteFile(full, append(raw, '\n'), 0o644); err != nil {
		return "", ExportPayload{}, err
	}
	return full, payload, nil
}

type ImportResult struct {
	Success               bool   `json:"success"`
	BackupPath            string `json:"backupPath"`
	SchemaVersionMismatch bool   `json:"schemaVersionMismatch"`
	ImportedSchemaVersion int    `json:"importedSchemaVersion"`
	CurrentSchemaVersion  int    `json:"currentSchemaVersion"`
	CleanupPending        bool   `json:"cleanupPending"`
}

func parseImportVersion(v any) int {
	s := fmt.Sprint(v)
	if _, ok := parseCanonicalVersion(s); !ok {
		return -1
	}
	n := 0
	_, _ = fmt.Sscanf(s, "%d", &n)
	return n
}

// ImportFile applies an export JSON document like POST /db/import
// (main/routes/database.ts:265-720). Overwrite or a schema version mismatch
// requires the Master PIN.
func ImportFile(path string, overwrite bool, masterPin string) (ImportResult, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ImportResult{}, err
	}
	var payload struct {
		App           string                      `json:"app"`
		SchemaVersion any                         `json:"schema_version"`
		Data          map[string][]map[string]any `json:"data"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ImportResult{}, errors.New("Invalid import file format")
	}
	if payload.App != "" && payload.App != "FloDesktop" {
		return ImportResult{}, errors.New("invalidExportFile")
	}
	if payload.Data == nil {
		return ImportResult{}, errors.New("Invalid import file format")
	}
	for _, required := range []string{"settings", "categories", "products", "users"} {
		rows, ok := payload.Data[required]
		if !ok {
			return ImportResult{}, fmt.Errorf("Missing required tables: %s", required)
		}
		if rows == nil {
			return ImportResult{}, fmt.Errorf("Import tables must be arrays: %s", required)
		}
	}
	db, err := store.Open()
	if err != nil {
		return ImportResult{}, err
	}
	currentVersion, err := pragmaUserVersion(db)
	db.Close()
	if err != nil {
		return ImportResult{}, err
	}
	importVersion := parseImportVersion(payload.SchemaVersion)
	mismatch := importVersion != currentVersion
	if overwrite || mismatch {
		if err := VerifyMasterPin(masterPin); err != nil {
			return ImportResult{}, err
		}
	}
	backupPath, _, err := CreateBackup("")
	if err != nil {
		return ImportResult{}, err
	}
	result := ImportResult{
		BackupPath: backupPath, SchemaVersionMismatch: mismatch,
		ImportedSchemaVersion: importVersion, CurrentSchemaVersion: currentVersion,
	}
	livePath := store.DBPath()
	db, err = openDB(livePath)
	if err != nil {
		return result, err
	}
	defer db.Close()
	allowedTables, err := tablesOf(db)
	if err != nil {
		return result, err
	}
	allowed := map[string]bool{}
	for _, t := range allowedTables {
		allowed[t] = true
	}
	baselineFK := countForeignKeyViolations(db)
	prevFK := 0
	var fk int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&fk); err == nil {
		prevFK = fk
	}
	_, _ = db.Exec("PRAGMA foreign_keys = OFF")
	tx, err := db.Begin()
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	now := store.NowDB()
	for table, rows := range payload.Data {
		if table == "users" || !isSafeIdentifier(table) || !allowed[table] || exportRedactTables[table] || importBlockedTables[table] {
			continue
		}
		cols, err := columnSetTx(tx, table)
		if err != nil {
			continue
		}
		if (overwrite || mismatch) && len(rows) == 0 {
			if table == "settings" {
				clearImportableSettings(tx)
			} else {
				_, _ = tx.Exec("DELETE FROM " + quoteIdent(table))
			}
			continue
		}
		if len(rows) == 0 {
			continue
		}
		if overwrite || mismatch {
			if table == "settings" {
				clearImportableSettings(tx)
			} else {
				_, _ = tx.Exec("DELETE FROM " + quoteIdent(table))
			}
		}
		for _, row := range rows {
			if table == "settings" && isRedactedSetting(fmt.Sprint(row["key"])) {
				continue
			}
			var names []string
			var vals []any
			for k, v := range row {
				if cols[k] && isSafeIdentifier(k) {
					names = append(names, quoteIdent(k))
					vals = append(vals, v)
				}
			}
			if len(names) == 0 {
				continue
			}
			marks := strings.TrimSuffix(strings.Repeat("?, ", len(names)), ", ")
			if _, err := tx.Exec("INSERT INTO "+quoteIdent(table)+" ("+strings.Join(names, ", ")+") VALUES ("+marks+")", vals...); err != nil {
				return result, fmt.Errorf("import %s: %w", table, err)
			}
		}
	}
	if _, err := tx.Exec(`DELETE FROM settings WHERE key LIKE 'google\_drive\_%' ESCAPE '\'`); err != nil {
		return result, err
	}
	if _, err := tx.Exec(`DELETE FROM settings WHERE key LIKE 'dropbox\_%' ESCAPE '\'`); err != nil {
		return result, err
	}
	for _, t := range []string{"kds_pairing_tokens", "customer_display_tokens"} {
		if allowed[t] {
			if _, err := tx.Exec("DELETE FROM " + quoteIdent(t)); err != nil {
				return result, err
			}
		}
	}
	_ = now
	if err := tx.Commit(); err != nil {
		return result, err
	}
	_, _ = db.Exec(fmt.Sprintf("PRAGMA foreign_keys = %d", prevFK))
	if countForeignKeyViolations(db) > baselineFK {
		return result, errors.New("Import introduced new foreign-key violations")
	}
	result.Success = true
	return result, nil
}

func columnSetTx(tx *sql.Tx, table string) (map[string]bool, error) {
	rows, err := tx.Query("PRAGMA table_info(" + quoteIdent(table) + ")")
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

func clearImportableSettings(tx *sql.Tx) {
	rows, err := tx.Query("SELECT key FROM settings")
	if err != nil {
		return
	}
	var keys []string
	for rows.Next() {
		var key string
		if rows.Scan(&key) == nil && !isRedactedSetting(key) {
			keys = append(keys, key)
		}
	}
	rows.Close()
	for _, key := range keys {
		_, _ = tx.Exec("DELETE FROM settings WHERE key = ?", key)
	}
}

func countForeignKeyViolations(db *sql.DB) int {
	rows, err := db.Query("PRAGMA foreign_key_check")
	if err != nil {
		return 0
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		n++
	}
	return n
}

var _ = secretPrefixes
