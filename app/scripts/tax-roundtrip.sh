#!/bin/sh
# Writes full Tax settings with the MVP Go package into a DB copy, then reads
# the pack, overrides and a test calculation through FloCafe's own API routes
# and tax services and checks that both apps see the same values.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"

run_case() {
  name="$1"
  echo "== $name =="
  rm -f "$TMP/flo.db" "$TMP/flo.db-wal" "$TMP/flo.db-shm" "$TMP/mvp.json"
  cp "$APP/testdata/flo.db" "$TMP/flo.db"
  cat > "$TMP/input.json"
  (cd "$APP" && FLO_DB="$TMP/flo.db" FLO_PRINTER= go run ./scripts/tax-write "$TMP/input.json" "$TMP/mvp.json")
  cp "$TMP/input.json" "$TMP/test.json"
  (cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" npx tsx "$APP/scripts/flocafe-tax-reader.ts" "$TMP")
}

PRODUCT="$(sqlite3 "$APP/testdata/flo.db" "SELECT id FROM products WHERE deleted_at IS NULL ORDER BY name LIMIT 1;")"

run_case "manual groups exclusive with overrides" <<JSON
{
  "mode": "manual",
  "inclusive": false,
  "groups": [
    { "id": "g1", "label": "Standard", "components": [
      { "label": "GST", "type": "percent", "value": "10" },
      { "label": "Levy", "type": "fixed", "value": "2" }
    ] },
    { "id": "g2", "label": "Reduced", "components": [{ "label": "", "type": "percent", "value": "5" }] }
  ],
  "defaults": { "product": "g1", "packaging": "g1", "delivery": "g2", "serviceCharge": "g1" },
  "overrides": [
    { "entityType": "product", "entityId": "$PRODUCT", "categoryId": "reduced" },
    { "entityType": "packaging", "categoryId": "reduced" }
  ],
  "testCategoryId": "standard",
  "testAmount": "100",
  "testBehavior": "inclusive"
}
JSON

run_case "manual inclusive decimal rate" <<'JSON'
{
  "mode": "manual",
  "inclusive": true,
  "groups": [
    { "id": "g1", "label": "Standard", "components": [{ "label": "VAT", "type": "percent", "value": "7.5" }] }
  ],
  "defaults": { "product": "g1", "packaging": "g1", "delivery": "g1", "serviceCharge": "g1" },
  "testCategoryId": "standard",
  "testAmount": "112.5",
  "testBehavior": "country_default"
}
JSON
