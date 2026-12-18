#!/bin/sh
# Order actions, refunds and cash session oracle: the MVP packages write on a DB
# copy, then FloCafe's own routes read the same migrated copy and compare rows.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"

cp "$APP/testdata/flo.db" "$TMP/flo.db"
(cd "$APP" && FLO_DB="$TMP/flo.db" go run ./scripts/pos-actions-write "$TMP/mvp.json")
cat "$TMP/mvp.json"
HEAVY=""
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" $HEAVY npx tsx "$APP/scripts/flocafe-pos-actions-reader.ts" "$TMP")
