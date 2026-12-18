#!/bin/sh
# Writes the Server App settings with the MVP Go package into a DB copy, reads
# them through FloCafe's own settings routes, then writes them back through
# FloCafe and checks that the MVP sees the new values.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"
cp "$APP/testdata/flo.db" "$TMP/flo.db"
rm -f "$TMP/flo.db-wal" "$TMP/flo.db-shm"
cat > "$TMP/input.json" <<'JSON'
{ "serverApp": { "enabled": false, "billPrinting": true } }
JSON
(cd "$APP" && FLO_DB="$TMP/flo.db" go run ./scripts/access-write "$TMP/input.json" "$TMP/mvp.json")
cat "$TMP/mvp.json"
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" npx tsx "$APP/scripts/flocafe-access-reader.ts" "$TMP")
cat > "$TMP/read.json" <<'JSON'
{}
JSON
(cd "$APP" && FLO_DB="$TMP/flo.db" go run ./scripts/access-write "$TMP/read.json" "$TMP/back.json")
cat "$TMP/back.json"
python3 - "$TMP/back.json" <<'PY'
import json, sys
got = json.load(open(sys.argv[1]))["serverApp"]
if got != {"enabled": True, "billPrinting": False}:
    print("MVP read back wrong values after FloCafe wrote them:", got)
    sys.exit(1)
print("MVP access round-trip passed")
PY
