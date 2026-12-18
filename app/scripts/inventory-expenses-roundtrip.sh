#!/bin/sh
# Inventory and expenses oracle: the MVP Go packages write supplies, movements,
# a POS sale, expense categories and expenses on a DB copy; FloCafe's own API
# routes (/api/supplies, /api/inventory, /api/expenses, /api/inventory-csv,
# /api/products, /api/orders) read the same copy and compare every value.
# FloCafe then writes its own supply, category and expense, and the MVP reads
# them back. With FLO_ORACLE_DB=<1-year copy>, it also compares expense summary
# totals for a date range on that copy.
#
# What FloCafe's inventory and expenses do (source: FLOCAFE_DIR at 78635ea7):
#
# | Area | FloCafe behavior |
# |------|------------------|
# | Supplies | name (required, <=200), base_unit each/g/kg/ml/l, stock_quantity, low_stock_threshold (>=0), unit_cost (>=0, per base unit), is_active; soft delete (deleted_at), blocked when a recipe uses it |
# | Supply movements | receive (+) / waste (-) / adjustment (+/-) / count (sets absolute); reason required for adjustment and waste (<=500); unit converts to the base unit; receive with unit_cost/total_cost updates weighted average unit_cost; rows store stock_after and costs |
# | Sale stock | products.track_inventory=1 or inventory_product_id/inventory_deduction_quantity depletes product stock by item quantity x factor; writes inventory_movements (sale, reference order_item, reference_id = order_items.id); insufficient stock rolls the order back; recipes deplete supplies (recipe_depletion) when recipes exist |
# | Inventory CSV | supplies header name,base_unit,opening_stock,low_stock_threshold,is_active (+ flo_csv_encoding=quote-v1); two-step import (dryRun returns reviewToken, commit echoes it); existing names skipped, duplicates and invalid rows reported per line; export lists non-deleted supplies; recipes CSV also exists (not in MVP) |
# | Expense categories | name (required, <=80, unique case-insensitive), is_active; list include_inactive |
# | Expenses | category_id (active), description (<=200), amount_minor (positive integer minor units), currency_code (store currency), incurred_on (YYYY-MM-DD, not future), payee (<=200), notes (<=500), created_by/created_at; status active/voided/replaced |
# | Expense edit/delete | immutable: edit = replace (voids source + inserts replacement with replaces_expense_id, reason required); delete = void (voided_at/by/reason, reason required); both refused when payments exist |
# | Expense reads | list filters from, to, category_id, currency, status (active default; voided, replaced, all), keyset cursor by (incurred_on, id); summary totals and groups per currency/category for active expenses incurred in range (incurred, net paid from payments minus reversals, due) |
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
[ -f "$APP/testdata/flo.db" ] || sh "$APP/scripts/copy-db.sh"
HEAVY=""
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi

cp "$APP/testdata/flo.db" "$TMP/flo.db"
echo "== MVP writes =="
(cd "$APP" && FLO_DB="$TMP/flo.db" go run ./scripts/inventory-expenses-write "$TMP/mvp.json")
echo "== FloCafe routes read MVP rows and write their own =="
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" $HEAVY npx tsx \
  "$APP/scripts/flocafe-inventory-expenses-reader.ts" "$TMP")
echo "== MVP reads FloCafe rows =="
(cd "$APP" && FLO_DB="$TMP/flo.db" go run ./scripts/inventory-expenses-read "$TMP/flocafe.json")

if [ -n "${FLO_ORACLE_DB:-}" ]; then
  echo "== 1-year copy: expense summary totals =="
  sqlite3 "$FLO_ORACLE_DB" ".timeout 5000" ".backup '$TMP/one.db'"
  TODAY="$(date -u +%F)"
  MONTH="$(date -u +%Y-%m)-01"
  UID_ONE="$(sqlite3 "$TMP/one.db" "SELECT id FROM users ORDER BY CASE WHEN role='owner' THEN 0 ELSE 1 END, created_at, id LIMIT 1;")"
  sqlite3 "$TMP/one.db" <<SQL
INSERT OR IGNORE INTO expense_categories (id, name, name_key, is_active, created_by, updated_by, created_at, updated_at)
VALUES ('expcat_seed_a', 'Oracle Rent', 'oracle rent', 1, '$UID_ONE', '$UID_ONE', '${TODAY} 12:00:00', '${TODAY} 12:00:00'),
       ('expcat_seed_b', 'Oracle Supplies', 'oracle supplies', 1, '$UID_ONE', '$UID_ONE', '${TODAY} 12:00:00', '${TODAY} 12:00:00');
INSERT OR REPLACE INTO expenses (id, category_id, category_name, description, amount_minor, currency_code, incurred_on, created_by, created_at, voided_at, voided_by, void_reason)
VALUES ('exp_seed_1', 'expcat_seed_a', 'Oracle Rent', 'Seed rent', 100000, 'INR', '$MONTH', '$UID_ONE', '${TODAY} 12:00:00', NULL, NULL, NULL),
       ('exp_seed_2', 'expcat_seed_b', 'Oracle Supplies', 'Seed supplies', 25000, 'INR', '$MONTH', '$UID_ONE', '${TODAY} 12:00:00', NULL, NULL, NULL),
       ('exp_seed_3', 'expcat_seed_b', 'Oracle Supplies', 'Seed voided', 5000, 'INR', '$MONTH', '$UID_ONE', '${TODAY} 12:00:00', '${TODAY} 12:00:00', '$UID_ONE', 'seed void');
SQL
  (cd "$APP" && FLO_DB="$TMP/one.db" go run ./scripts/inventory-expenses-read summary "$TMP/mvp-summary.json" "$MONTH" "$TODAY")
  (cd "$FLO" && FLO_E2E_DB_PATH="$TMP/one.db" FLOCAFE_DIR="$FLO" $HEAVY npx tsx \
    "$APP/scripts/flocafe-inventory-expenses-reader.ts" summary "$TMP")
fi
