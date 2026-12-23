#!/bin/sh
# Build app/testdata/flo.db from the local FloCafe demo DB (read only source),
# migrated to the newest schema by FloCafe's own code.
set -eu
export CGO_ENABLED=0
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$ROOT/../../FloCafe}"
SRC="$FLO/flo.db"
DST="$ROOT/testdata/flo.db"
mkdir -p "$ROOT/testdata"
rm -f "$DST-wal" "$DST-shm"
cp "$SRC" "$DST"
HEAVY=""
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi
(cd "$FLO" && FLOCAFE_DIR="$FLO" FLO_E2E_DB_PATH="$DST" $HEAVY npx tsx "$ROOT/scripts/flocafe-migrate-db.ts")
rm -f "$DST-wal" "$DST-shm"
# The source can be a DB that registered with FloCafe's cloud: keep that identity out
# of the test DB. FloCafe makes new device values when it needs them.
sqlite3 "$DST" "DELETE FROM settings WHERE key IN ('cloud_api_key', 'cloud_device_secret', 'cloud_pos_hash',
  'cloud_store_id', 'cloud_device_created_at', 'cloud_registration_status', 'cloud_connected', 'telemetry_anon_id',
  'jwt_secret', 'mobile_pairing_code', 'mobile_pairing_code_expires_at'); VACUUM;"
# FloCafe's dev DB has no PIN hashes. Give Demo Owner PIN 1234 for local login and tests.
# Hash made by scripts/pin-hash-from-flocafe.ts 1234 (FloCafe's bcryptjs, 10 rounds).
PIN_HASH='$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC'
sqlite3 "$DST" "UPDATE users SET pin_hash = '$PIN_HASH' WHERE id = 'f6b9ae83-0e5e-49aa-acf9-d867be72185f';"
echo "copied and migrated $SRC -> $DST"
echo -n "schema user_version: "
sqlite3 "$DST" 'PRAGMA user_version;'
