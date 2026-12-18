#!/bin/sh
# Writes settings with the MVP Go package into a DB copy, then reads them
# through FloCafe's own API routes and checks that both apps see the same values.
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
  (cd "$APP" && FLO_DB="$TMP/flo.db" FLO_PRINTER= go run ./scripts/settings-write "$TMP/input.json" "$TMP/mvp.json")
  cat "$TMP/mvp.json"
  (cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" npx tsx "$APP/scripts/flocafe-settings-reader.ts" "$TMP")
}

run_case "generic-escpos-58 ascii, inclusive 21" <<'JSON'
{
  "business": { "name": "Café Muñoz", "address": "12 Main St", "phone": "+54 11 5555 0100", "currency": "ARS" },
  "tax": { "mode": "inclusive", "rate": "21" },
  "printer": { "target": "tcp://127.0.0.1:19100", "paperWidth": "cols-32", "profileId": "generic-escpos-58" },
  "kitchen": { "kdsEnabled": false, "kotPrintingEnabled": true, "autoPrintKot": true }
}
JSON

run_case "xprinter-xp-v320m-v330m cp437, exclusive 7.5" <<'JSON'
{
  "business": { "name": "Demo Cafe", "address": "5 Market Rd", "phone": "+91 98765 43210", "currency": "INR" },
  "tax": { "mode": "exclusive", "rate": "7.5" },
  "printer": { "target": "queue://EPSON TM-T20III", "paperWidth": "cols-42", "profileId": "xprinter-xp-v320m-v330m" },
  "kitchen": { "kdsEnabled": true, "kotPrintingEnabled": false, "autoPrintKot": false }
}
JSON

run_case "tabs: appearance, order flow, POS workflow, discounts, privacy, counters" <<'JSON'
{
  "business": { "name": "Demo Cafe", "address": "5 Market Rd", "phone": "+91 98765 43210", "currency": "INR" },
  "tax": { "mode": "exclusive", "rate": "7.5" },
  "printer": { "target": "queue://EPSON TM-T20III", "paperWidth": "cols-42", "profileId": "xprinter-xp-v320m-v330m" },
  "kitchen": { "kdsEnabled": true, "kotPrintingEnabled": true, "autoPrintKot": false },
  "appearance": { "themeMode": "dark", "ordersLayout": "cards", "posCategorySort": "name", "posItemSort": "price_desc" },
  "orderFlow": {
    "orderNumberPrefix": "A1", "orderNumberIncludeDate": true, "orderNumberResetDaily": true,
    "invoiceNumberPrefix": "B2", "invoiceNumberIncludePeriod": true, "invoiceNumberResetPeriod": "monthly",
    "invoiceFinancialYearStartMonth": 7, "invoiceFinancialYearStartDay": 1, "businessDayStartTime": "04:30"
  },
  "posWorkflow": {
    "autoLockMinutes": "15", "scheduledOrdersEnabled": true,
    "refundManagerEnabled": false, "refundManagerWindow": "same_business_day"
  },
  "discounts": { "maxPercentage": 40, "maxAmount": 1500, "mode": "both", "requiresApproval": true },
  "privacy": { "analyticsLevel": "anonymous", "diagnosticsConsent": false },
  "loyalty": { "loyaltyEnabled": true, "globalCashbackPercent": 7.5 },
  "counters": { "enabled": true, "add": [
    { "name": "Counter 1", "role": "ordering", "isActive": true, "sortOrder": 10 },
    { "name": "Till", "role": "payment", "isActive": false, "sortOrder": 20 }
  ] }
}
JSON
