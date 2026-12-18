#!/bin/sh
# Two-process waiter proof: a hub process with a DB copy, then a headless waiter
# process that logs in, sends a table 1 order with an add-on, and the hub DB
# copy shows the order and its KOT.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
cd "$APP"
sh scripts/copy-db.sh >/dev/null
TMP="$(mktemp -d)"
HUB_PID=""
cleanup() {
  [ -n "$HUB_PID" ] && kill "$HUB_PID" 2>/dev/null || true
  rm -rf "$TMP"
}
trap cleanup EXIT
cp testdata/flo.db "$TMP/flo.db"
go run ./scripts/waiter-seed "$TMP/flo.db"
PIN_HASH='$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC'
sqlite3 "$TMP/flo.db" "INSERT OR REPLACE INTO users (id, name, email, password, role, pin_hash, is_active)
  VALUES ('u-waiter-proof', 'Proof Waiter', 'proof@local', 'x', 'server', '$PIN_HASH', 1);"
go build -trimpath -o "$TMP/flocafe" .
FLO_ROLE=pos FLO_HEADLESS=1 FLO_DB="$TMP/flo.db" FLO_DATA_DIR="$TMP/hubdata" \
  FLO_HUB_LISTEN=127.0.0.1:0 FLO_TICKET_DIR="$TMP/tickets" FLO_PRINTER= \
  "$TMP/flocafe" >"$TMP/hub.log" 2>&1 &
HUB_PID=$!
for i in $(seq 1 100); do
  grep -q '^HUB_PORT=' "$TMP/hub.log" 2>/dev/null && break
  sleep 0.1
done
PORT=$(sed -n 's/^HUB_PORT=//p' "$TMP/hub.log" | head -1)
if [ -z "$PORT" ]; then
  echo "hub did not start:" >&2
  cat "$TMP/hub.log" >&2
  exit 1
fi
echo "hub process: port $PORT"
FLO_ROLE=waiter FLO_HEADLESS=1 FLO_STAFF_ID=u-waiter-proof FLO_PIN=1234 \
  FLO_HUB_ADDR="127.0.0.1:$PORT" FLO_NO_MDNS=1 FLO_DATA_DIR="$TMP/waiterdata" \
  FLO_WAITER_SEND=1 "$TMP/flocafe" | tee "$TMP/waiter.log"
echo '--- hub DB copy: order ---'
sqlite3 -header -column "$TMP/flo.db" \
  "SELECT id, order_number, table_id, type, status, total FROM orders ORDER BY id DESC LIMIT 1;"
echo '--- hub DB copy: item and add-on ---'
sqlite3 -header -column "$TMP/flo.db" \
  "SELECT id, product_name, quantity, status, special_instructions, variant_selection
     FROM order_items WHERE order_id = (SELECT MAX(id) FROM orders);
   SELECT order_item_id, addon_name, price, quantity
     FROM order_item_addons WHERE order_item_id IN
       (SELECT id FROM order_items WHERE order_id = (SELECT MAX(id) FROM orders));"
KOT=$(sed -n 's/.*"path":"\([^"]*\)".*/\1/p' "$TMP/waiter.log" | head -1)
echo "--- KOT file: $KOT ---"
ls -l "$KOT"
strings "$KOT" | sed -n '1,30p'
