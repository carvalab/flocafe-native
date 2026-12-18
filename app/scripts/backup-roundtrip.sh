#!/bin/sh
# Proves both backup directions through FloCafe's own backup code:
# 1. FloCafe creates a backup -> the MVP restores it.
# 2. The MVP creates a backup -> FloCafe restores it.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"

reset_db() {
  rm -f "$TMP/flo.db-wal" "$TMP/flo.db-shm"
  cp "$APP/testdata/flo.db" "$TMP/flo.db"
}
setting() { sqlite3 "$TMP/flo.db" "SELECT value FROM settings WHERE key='business_name';"; }
put_setting() {
  sqlite3 "$TMP/flo.db" "INSERT INTO settings (key, value, updated_at) VALUES ('business_name', '$1', datetime('now'))
    ON CONFLICT(key) DO UPDATE SET value = excluded.value;"
}

echo "== FloCafe backup -> MVP restore =="
reset_db
put_setting "Oracle Backup"
mkdir -p "$TMP/backups"
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" npx tsx "$APP/scripts/flocafe-backup-roundtrip.ts" create "$TMP/from-flocafe.db")
put_setting "Changed After FloCafe Backup"
(cd "$APP" && FLO_DB="$TMP/flo.db" FLO_BACKUP_DIR="$TMP/backups" FLO_LOCAL_BACKUP_DIR="$TMP/local" go run ./scripts/data-backup restore "$TMP/from-flocafe.db")
[ "$(setting)" = "Oracle Backup" ] || { echo "MVP restore did not bring back FloCafe data: $(setting)"; exit 1; }
echo "PASS FloCafe backup restored in MVP"

echo "== MVP backup -> FloCafe restore =="
reset_db
put_setting "MVP Backup Marker"
(cd "$APP" && FLO_DB="$TMP/flo.db" FLO_BACKUP_DIR="$TMP/backups" FLO_LOCAL_BACKUP_DIR="$TMP/local" go run ./scripts/data-backup create "$TMP/from-mvp.db")
put_setting "Changed After MVP Backup"
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" npx tsx "$APP/scripts/flocafe-backup-roundtrip.ts" restore "$TMP/from-mvp.db")
[ "$(setting)" = "MVP Backup Marker" ] || { echo "FloCafe restore did not bring back MVP data: $(setting)"; exit 1; }
echo "PASS MVP backup restored in FloCafe"
echo "backup round-trip passed"
