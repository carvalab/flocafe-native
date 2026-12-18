#!/bin/sh
# Runs the MVP orders/dashboard Go functions and FloCafe's own API routes on the
# same DB copy for today, last 7 days and a past month, and compares the numbers.
# Set FLO_ORACLE_DB to another DB (for example the 1-year DB) to use that copy.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT
SRC_DB="${FLO_ORACLE_DB:-$APP/testdata/flo.db}"
[ -f "$SRC_DB" ] || sh "$APP/scripts/copy-db.sh"

# Back up the source into the scratch copy without writing to the original.
sqlite3 "$SRC_DB" ".timeout 5000" ".backup '$TMP/flo.db'"

TODAY="$(date -u +%F)"
D6="$(date -u -d "$TODAY -6 days" +%F)"
PM_START="$(date -u -d "$(date -u +%Y-%m-01) -1 month" +%Y-%m-01)"
PM_END="$(date -u -d "$PM_START +1 month -1 day" +%F)"
PM10="${PM_START%??}10"
PM20="${PM_START%??}20"

if [ "$(sqlite3 "$TMP/flo.db" 'SELECT COUNT(*) FROM orders;')" = "0" ]; then
  # The dev DB has no orders. Seed a small realistic fixture on the scratch copy
  # so both apps compute non-zero numbers for the three ranges.
  TBL="$(sqlite3 "$TMP/flo.db" "SELECT id FROM tables LIMIT 1;")"
  USER_ID="$(sqlite3 "$TMP/flo.db" "SELECT id FROM users LIMIT 1;")"
  P1="$(sqlite3 "$TMP/flo.db" "SELECT id FROM products WHERE name = 'Butter Chicken' LIMIT 1;")"
  P2="$(sqlite3 "$TMP/flo.db" "SELECT id FROM products WHERE name = 'Paneer Tikka' LIMIT 1;")"
  P3="$(sqlite3 "$TMP/flo.db" "SELECT id FROM products WHERE name = 'Dal Makhani' LIMIT 1;")"
  [ -n "$TBL" ] || TBL="tbl-oracle"
  [ -n "$USER_ID" ] || USER_ID="owner-test-001"
  [ -n "$P1" ] || P1="prod-oracle-1"
  [ -n "$P2" ] || P2="prod-oracle-2"
  [ -n "$P3" ] || P3="prod-oracle-3"
  sqlite3 "$TMP/flo.db" <<SQL
INSERT INTO orders (order_number, table_id, type, status, subtotal, tax_amount, tax_breakdown,
  discount_amount, total, created_at, updated_at)
VALUES
  ('ORACLE-1', '$TBL', 'dine_in', 'completed', 640, 40, '[]', 0, 680, '${TODAY} 12:00:00', '${TODAY} 12:00:00'),
  ('ORACLE-2', '$TBL', 'takeaway', 'completed', 240, 10, '[]', 0, 250, '${TODAY} 12:00:00', '${TODAY} 12:00:00'),
  ('ORACLE-3', '$TBL', 'dine_in', 'completed', 220, 0, '[]', 20, 200, '$(date -u -d "$TODAY -1 day" +%F) 12:00:00', '$(date -u -d "$TODAY -1 day" +%F) 12:00:00'),
  ('ORACLE-4', '$TBL', 'dine_in', 'pending', 320, 0, '[]', 0, 320, '$(date -u -d "$TODAY -3 days" +%F) 12:00:00', '$(date -u -d "$TODAY -3 days" +%F) 12:00:00'),
  ('ORACLE-5', '$TBL', 'takeaway', 'completed', 150, 0, '[]', 0, 150, '${D6} 12:00:00', '${D6} 12:00:00'),
  ('ORACLE-6', '$TBL', 'dine_in', 'completed', 500, 25, '[]', 0, 525, '${PM10} 12:00:00', '${PM10} 12:00:00'),
  ('ORACLE-7', '$TBL', 'dine_in', 'completed', 300, 0, '[]', 0, 300, '${PM20} 12:00:00', '${PM20} 12:00:00');
INSERT INTO order_items (order_id, product_id, product_name, product_sku, unit_price, quantity,
  subtotal, tax_amount, tax_breakdown, tax_type, discount_amount, total, status, created_at, updated_at)
SELECT id, '$P1', 'Butter Chicken', 'BC', 320, 2, 640, 40, '[]', 'none', 20, 640, 'served', '${TODAY} 12:00:00', '${TODAY} 12:00:00' FROM orders WHERE order_number = 'ORACLE-1';
INSERT INTO order_items (order_id, product_id, product_name, product_sku, unit_price, quantity,
  subtotal, tax_amount, tax_breakdown, tax_type, discount_amount, total, status, created_at, updated_at)
SELECT id, '$P2', 'Paneer Tikka', 'PT', 80, 3, 240, 10, '[]', 'none', 0, 240, 'served', '${TODAY} 12:00:00', '${TODAY} 12:00:00' FROM orders WHERE order_number = 'ORACLE-2';
INSERT INTO order_items (order_id, product_id, product_name, product_sku, unit_price, quantity,
  subtotal, tax_amount, tax_breakdown, tax_type, discount_amount, total, status, created_at, updated_at)
SELECT id, '$P3', 'Dal Makhani', 'DM', 220, 1, 220, 0, '[]', 'none', 0, 220, 'served', '$(date -u -d "$TODAY -1 day" +%F) 12:00:00', '$(date -u -d "$TODAY -1 day" +%F) 12:00:00' FROM orders WHERE order_number = 'ORACLE-3';
INSERT INTO order_items (order_id, product_id, product_name, product_sku, unit_price, quantity,
  subtotal, tax_amount, tax_breakdown, tax_type, discount_amount, total, status, created_at, updated_at)
SELECT id, '$P1', 'Butter Chicken', 'BC', 320, 1, 320, 0, '[]', 'none', 0, 320, 'pending', '$(date -u -d "$TODAY -3 days" +%F) 12:00:00', '$(date -u -d "$TODAY -3 days" +%F) 12:00:00' FROM orders WHERE order_number = 'ORACLE-4';
INSERT INTO order_items (order_id, product_id, product_name, product_sku, unit_price, quantity,
  subtotal, tax_amount, tax_breakdown, tax_type, discount_amount, total, status, created_at, updated_at)
SELECT id, '$P2', 'Paneer Tikka', 'PT', 150, 1, 150, 0, '[]', 'none', 0, 150, 'served', '${D6} 12:00:00', '${D6} 12:00:00' FROM orders WHERE order_number = 'ORACLE-5';
INSERT INTO order_items (order_id, product_id, product_name, product_sku, unit_price, quantity,
  subtotal, tax_amount, tax_breakdown, tax_type, discount_amount, total, status, created_at, updated_at)
SELECT id, '$P1', 'Butter Chicken', 'BC', 500, 1, 500, 25, '[]', 'none', 0, 500, 'served', '${PM10} 12:00:00', '${PM10} 12:00:00' FROM orders WHERE order_number = 'ORACLE-6';
INSERT INTO order_items (order_id, product_id, product_name, product_sku, unit_price, quantity,
  subtotal, tax_amount, tax_breakdown, tax_type, discount_amount, total, status, created_at, updated_at)
SELECT id, '$P3', 'Dal Makhani', 'DM', 300, 1, 300, 0, '[]', 'none', 0, 300, 'served', '${PM20} 12:00:00', '${PM20} 12:00:00' FROM orders WHERE order_number = 'ORACLE-7';

INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown, discount_amount,
  total, paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
SELECT 'ORACLE-B1', id, 640, 40, '[]', 0, 680, 680, 0, 'paid',
  '[{"method":"cash","amount":680,"timestamp":"${TODAY} 12:00:00"}]', '${TODAY} 12:00:00', '${TODAY} 12:00:00', '${TODAY} 12:00:00' FROM orders WHERE order_number = 'ORACLE-1';
INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown, discount_amount,
  total, paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
SELECT 'ORACLE-B2', id, 240, 10, '[]', 0, 250, 250, 0, 'paid',
  '[{"method":"card","amount":250,"timestamp":"${TODAY} 12:00:00"}]', '${TODAY} 12:00:00', '${TODAY} 12:00:00', '${TODAY} 12:00:00' FROM orders WHERE order_number = 'ORACLE-2';
INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown, discount_amount,
  total, paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
SELECT 'ORACLE-B3', id, 220, 0, '[]', 20, 200, 200, 0, 'paid',
  '[{"method":"cash","amount":200,"timestamp":"$(date -u -d "$TODAY -1 day" +%F) 12:00:00"}]', '$(date -u -d "$TODAY -1 day" +%F) 12:00:00', '$(date -u -d "$TODAY -1 day" +%F) 12:00:00', '$(date -u -d "$TODAY -1 day" +%F) 12:00:00' FROM orders WHERE order_number = 'ORACLE-3';
INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown, discount_amount,
  total, paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
SELECT 'ORACLE-B4', id, 320, 0, '[]', 0, 320, 0, 320, 'unpaid', NULL, NULL, '$(date -u -d "$TODAY -3 days" +%F) 12:00:00', '$(date -u -d "$TODAY -3 days" +%F) 12:00:00' FROM orders WHERE order_number = 'ORACLE-4';
INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown, discount_amount,
  total, paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
SELECT 'ORACLE-B5', id, 150, 0, '[]', 0, 150, 150, 0, 'paid',
  '[{"method":"cash","amount":150,"timestamp":"${D6} 12:00:00"}]', '${D6} 12:00:00', '${D6} 12:00:00', '${D6} 12:00:00' FROM orders WHERE order_number = 'ORACLE-5';
INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown, discount_amount,
  total, paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
SELECT 'ORACLE-B6', id, 500, 25, '[]', 0, 525, 525, 0, 'paid',
  '[{"method":"cash","amount":525,"timestamp":"${PM10} 12:00:00"}]', '${PM10} 12:00:00', '${PM10} 12:00:00', '${PM10} 12:00:00' FROM orders WHERE order_number = 'ORACLE-6';
INSERT INTO bills (bill_number, order_id, subtotal, tax_amount, tax_breakdown, discount_amount,
  total, paid_amount, balance, payment_status, payment_details, paid_at, created_at, updated_at)
SELECT 'ORACLE-B7', id, 300, 0, '[]', 0, 300, 300, 0, 'paid',
  '[{"method":"upi","amount":300,"timestamp":"${PM20} 12:00:00"}]', '${PM20} 12:00:00', '${PM20} 12:00:00', '${PM20} 12:00:00' FROM orders WHERE order_number = 'ORACLE-7';

INSERT INTO refunds (bill_id, order_item_id, amount_cents, method, reason, approved_by, created_by, created_at)
SELECT id, NULL, 5000, 'cash', 'oracle', '$USER_ID', '$USER_ID', '${TODAY} 13:00:00' FROM bills WHERE bill_number = 'ORACLE-B1';
SQL
fi

echo "== MVP Go (orders + dashboard) =="
(cd "$APP" && FLO_DB="$TMP/flo.db" FLO_PRINTER= go run ./scripts/orders-dashboard-read "$TMP/mvp.json" \
  "$TODAY" "$TODAY" "$D6" "$TODAY" "$PM_START" "$PM_END")

echo "== FloCafe routes vs MVP =="
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" npx tsx \
  "$APP/scripts/flocafe-orders-dashboard-reader.ts" "$TMP" \
  "$TODAY" "$TODAY" "$D6" "$TODAY" "$PM_START" "$PM_END")
