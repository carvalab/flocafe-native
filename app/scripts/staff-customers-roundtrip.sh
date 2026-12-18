#!/bin/sh
# Staff, Customers and PIN sign-in oracle: the MVP packages write on a DB copy,
# then FloCafe's own API routes read the same migrated copy and compare values.
#
# FloCafe behavior the oracle checks (read at FLOCAFE_DIR 78635ea7):
# | Area | FloCafe behavior |
# | Staff fields | users: id, name, email, password (bcrypt 10), role owner/manager/cashier/server/chef, pin_hash (bcrypt 10, PIN 4-6 digits), is_active |
# | Staff rules | staff.view and staff.operational.manage default to owner+manager; credentials reset and privileged manage are owner-only; last active owner cannot be deactivated or demoted; staff are deactivated, never deleted |
# | Customer fields | customers: id, name, email, phone (E.164), country_code, address (default max 300), notes, is_active; phone unique by digits; inactive customer with same phone is reactivated on create |
# | Customer search | GET /api/customers?search= matches name/email; phone-like search also matches phone_digits; returns visits_count, total_spent, wallet_balance, last_visit_at; order by name, default limit 200 |
# | Customer detail | GET /api/customers/:id returns walletBalance, loyaltyHistory (50), recentOrders (10) |
# | Lockout | main/middleware/security.ts: 5 failed PIN attempts per IP+user lock 15 minutes; success resets; locked attempt answers 429 with wait minutes |
# | Auth audit | auth_audit_log rows: user_id, event_type 'pin_login', outcome success/failure/rate_limited, ip_address, details_json, created_at; success {role}, failure {reason, attempts_remaining}, rate_limited {wait_minutes} |
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"

cp "$APP/testdata/flo.db" "$TMP/flo.db"
(cd "$APP" && FLO_DB="$TMP/flo.db" go run ./scripts/staff-customers-write roundtrip "$TMP/mvp.json")
(cd "$APP" && FLO_DB="$TMP/flo.db" go run ./scripts/staff-customers-write lockout "$TMP/mvp.json" "$TMP/mvp-audit.json")
cat "$TMP/mvp.json"
cat "$TMP/mvp-audit.json"
HEAVY=""
# The machine ran out of RAM once; keep FloCafe's Node routes inside 2G.
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" $HEAVY npx tsx "$APP/scripts/flocafe-staff-customers-reader.ts" "$TMP")
