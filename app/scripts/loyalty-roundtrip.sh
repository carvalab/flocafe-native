#!/bin/sh
# Prepares a loyalty DB copy, runs the MVP payment path and FloCafe's own bill
# payment route on identical copies, then compares points and ledger rows.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"
cp "$APP/testdata/flo.db" "$TMP/base.db"
(cd "$APP" && FLO_DB="$TMP/base.db" go run ./scripts/loyalty-write prep)
cp "$TMP/base.db" "$TMP/mvp.db"
cp "$TMP/base.db" "$TMP/flo.db"
(cd "$APP" && FLO_DB="$TMP/mvp.db" go run ./scripts/loyalty-write pay "$TMP/mvp.json")
cat "$TMP/mvp.json"
HEAVY=""
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" $HEAVY npx tsx "$APP/scripts/flocafe-loyalty-reader.ts" "$TMP")
