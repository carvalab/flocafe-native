// Package store owns the SQLite file: open, schema and sequences.
package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ncruces/go-sqlite3"
	_ "github.com/ncruces/go-sqlite3/driver"
	"github.com/ncruces/go-sqlite3/ext/fts5"
)

// FloCafe schema v162 has FTS5 triggers on orders, customers and audit_log; without
// the module every insert there fails with "no such module: fts5".
func init() { sqlite3.AutoExtension(fts5.Register) }

// SupportedSchemaVersion is the FloCafe schema this app reads and writes:
// main/db-extra-migrations.ts:628 (migration150To162) is the newest migration.
const SupportedSchemaVersion = 162

func DBPath() string {
	if p := os.Getenv("FLO_DB"); p != "" {
		return p
	}
	return filepath.Join("testdata", "flo.db")
}

// fileGate holds new Open and OpenRead calls while data.RestoreBackup replaces
// the live file. Windows refuses to remove a file another handle holds open, and
// an open that starts mid-replace would read a half-written database.
var fileGate sync.RWMutex

// LockFile makes new Open and OpenRead calls wait until the returned release
// function is called. The caller then replaces the live database file itself.
// It must not call Open or OpenRead before it releases.
func LockFile() (release func()) {
	fileGate.Lock()
	return fileGate.Unlock
}

func Open() (*sql.DB, error) {
	fileGate.RLock()
	defer fileGate.RUnlock()
	p := DBPath()
	if _, err := os.Stat(p); err != nil {
		return nil, fmt.Errorf("database not found at %s (run scripts/copy-db.sh): %w", p, err)
	}
	// mode=rw: never create an empty file when the DB is removed mid-call.
	db, err := sql.Open("sqlite3", "file:"+p+"?mode=rw&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := checkSchemaVersion(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// OpenRead opens a read-only pool so independent read queries can run together.
func OpenRead() (*sql.DB, error) {
	fileGate.RLock()
	defer fileGate.RUnlock()
	p := DBPath()
	if _, err := os.Stat(p); err != nil {
		return nil, fmt.Errorf("database not found at %s (run scripts/copy-db.sh): %w", p, err)
	}
	db, err := sql.Open("sqlite3", "file:"+p+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(6)
	if err := checkSchemaVersion(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// checkSchemaVersion reads PRAGMA user_version and refuses a DB another FloCafe
// schema version owns. This app does not migrate: FloCafe main/db.ts:11220
// refuses a newer DB and migrates an older one.
func checkSchemaVersion(db *sql.DB) error {
	v, err := SchemaVersion(db)
	if err != nil {
		return err
	}
	if v < SupportedSchemaVersion {
		return fmt.Errorf("This database uses an older FloCafe schema (v%d; this app needs v%d). Open it once in the latest FloCafe to upgrade it, then try again.", v, SupportedSchemaVersion)
	}
	if v > SupportedSchemaVersion {
		return fmt.Errorf("This database uses a newer FloCafe schema (v%d; this app supports v%d). Update the app to open it.", v, SupportedSchemaVersion)
	}
	return nil
}

func SchemaVersion(db *sql.DB) (int, error) {
	var v int
	err := db.QueryRow("PRAGMA user_version").Scan(&v)
	return v, err
}

func FirstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func NowDB() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05")
}

func DateStamp(timezone string) string {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC
	}
	return time.Now().In(loc).Format("20060102")
}

func NextNumber(db *sql.DB, sequence, bucket, prefix, date string, includeDate bool) (string, error) {
	head := ""
	if prefix != "" {
		head = prefix
		if includeDate && date != "" {
			head += "-" + date
		}
		head += "-"
	}
	tx, err := db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	var current int
	err = tx.QueryRow("SELECT current_value FROM sequences WHERE name = ? AND date = ?", sequence, bucket).Scan(&current)
	if err == sql.ErrNoRows {
		current = 0
	} else if err != nil {
		return "", err
	}
	for {
		current++
		candidate := fmt.Sprintf("%s%04d", head, current)
		var exists int
		if sequence == "bills" {
			_ = tx.QueryRow("SELECT 1 FROM bills WHERE bill_number = ?", candidate).Scan(&exists)
		} else {
			_ = tx.QueryRow("SELECT 1 FROM orders WHERE order_number = ?", candidate).Scan(&exists)
		}
		if exists == 0 {
			_, err = tx.Exec(`INSERT INTO sequences (name, date, current_value) VALUES (?, ?, ?)
				ON CONFLICT(name, date) DO UPDATE SET current_value = excluded.current_value`, sequence, bucket, current)
			if err != nil {
				return "", err
			}
			if err := tx.Commit(); err != nil {
				return "", err
			}
			return candidate, nil
		}
	}
}

func ColumnSet(db *sql.DB, table string) (map[string]bool, error) {
	rows, err := db.Query("PRAGMA table_info(" + table + ")")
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
