#!/bin/sh
# Creates, edits and deletes a category, products (one with a variant), custom
# payment methods and a bill paid with a custom method using the MVP packages.
# Then FloCafe's own routes read the same DB copy and compare every value.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"

cp "$APP/testdata/flo.db" "$TMP/flo.db"
(cd "$APP" && FLO_DB="$TMP/flo.db" go run ./scripts/catalog-write "$TMP/mvp.json")
cat "$TMP/mvp.json"
HEAVY=""
# The machine ran out of RAM once; keep FloCafe's Node routes inside 2G.
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" $HEAVY npx tsx "$APP/scripts/flocafe-catalog-reader.ts" "$TMP")
