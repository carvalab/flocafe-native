#!/bin/sh
# Saves every POS sort setting combination through the MVP packages, then reads
# the settings and sorts the catalog through FloCafe's own API route and
# frontend/src/lib/pos-sort.ts, comparing every order.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"

cp "$APP/testdata/flo.db" "$TMP/flo.db"
(cd "$APP" && FLO_DB="$TMP/flo.db" go run ./scripts/pos-sort-write "$TMP/mvp.json")
HEAVY=""
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" $HEAVY npx tsx "$APP/scripts/flocafe-pos-sort-reader.ts" "$TMP")
