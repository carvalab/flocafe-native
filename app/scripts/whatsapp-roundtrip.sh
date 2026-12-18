#!/bin/sh
# Writes WhatsApp settings, automation config, blocklist and one message row
# with the MVP Go package into a DB copy, then reads them through FloCafe's own
# modules and compares.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"
cp "$APP/testdata/flo.db" "$TMP/flo.db"
cat > "$TMP/input.json" <<'JSON'
{
  "filterGroups": false,
  "automation": {"safety": {"quietHoursStart": "23:00", "quietHoursEnd": "08:00", "maxPerCustomerPerWeek": 7, "feedbackLink": "http://example.com/fb"}},
  "blockPhone": "+919876543210",
  "blockReason": "roundtrip",
  "message": {"customerId": "cust-demo-1", "phone": "+919876543211", "kind": "manual_reply", "body": "Round trip hello"}
}
JSON
(cd "$APP" && FLO_DB="$TMP/flo.db" FLO_PRINTER= go run ./scripts/whatsapp-write "$TMP/input.json" "$TMP/mvp.json")
cat "$TMP/mvp.json"
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" npx tsx "$APP/scripts/flocafe-whatsapp-reader.ts" "$TMP")
