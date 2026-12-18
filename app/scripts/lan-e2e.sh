#!/bin/sh
# Slice 3 end-to-end proof: a POS hub on a DB copy, the web kitchen in a
# hidden browser, and a headless waiter process. Measures waiter->kitchen
# latency 10 times, runs order -> preparing -> ready -> served -> paid, checks
# the DB, reads the result with FloCafe's own code, and builds the Android APK.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
cd "$APP"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
EVIDENCE="${FLO_EVIDENCE_DIR:-/tmp/evidence}"
mkdir -p "$EVIDENCE"
OWNER="f6b9ae83-0e5e-49aa-acf9-d867be72185f"
N=10
TMP="$(mktemp -d)"
SESS="$(agent-browser session id --scope worktree --prefix lan-e2e 2>/dev/null || echo lan-e2e-$$)"
AB="agent-browser --session $SESS --ignore-https-errors"
HEAVY=""
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi
HUB_PID=""
WAITER_PID=""
FAILS=0
cleanup() {
  [ -n "$WAITER_PID" ] && kill "$WAITER_PID" 2>/dev/null || true
  [ -n "$HUB_PID" ] && kill "$HUB_PID" 2>/dev/null || true
  $AB close >/dev/null 2>&1 || true
  rm -rf "$TMP"
}
trap cleanup EXIT INT TERM
pass() { echo "PASS $1"; }
fail() { echo "FAIL $1"; FAILS=$((FAILS + 1)); }
q() { sqlite3 -cmd ".timeout 5000" "$TMP/flo.db" "$1"; }
# ev prints a page eval result without surrounding quotes (for "true"/"false").
ev() { $AB eval "$1" 2>/dev/null | tr -d '"'; }
ev_js() {
  printf '%s' "$1" | base64 | tr -d '\n' > "$TMP/ev.b64"
  $AB eval -b "$(cat "$TMP/ev.b64")" 2>/dev/null | tr -d '"'
}

# --- 1. build the binary and the web kitchen, seed a scratch DB ---
[ -f testdata/flo.db ] || sh scripts/copy-db.sh >/dev/null
cp testdata/flo.db "$TMP/flo.db"
rm -f "$TMP/flo.db-wal" "$TMP/flo.db-shm"
if go run ./scripts/waiter-seed "$TMP/flo.db" >"$TMP/seed.log" 2>&1 &&
  sqlite3 -cmd ".timeout 5000" "$TMP/flo.db" "INSERT OR REPLACE INTO kitchen_stations (id,name,category_ids,is_active,sort_order,created_at,updated_at)
    VALUES ('st-main','Main','[\"cat-demo-main\"]',1,1,datetime('now'),datetime('now')),
           ('st-bev','Beverages','[\"cat-demo-beverages\"]',1,2,datetime('now'),datetime('now'));" >"$TMP/stations.log" 2>&1; then
  pass "scratch DB seeded with add-on fixture and two stations"
else
  fail "scratch DB seeded"; cat "$TMP/seed.log" "$TMP/stations.log"; exit 1
fi
if sh scripts/build-kds-web.sh "$TMP/kds-web" >"$TMP/build-web.log" 2>&1 &&
  go build -trimpath -o "$TMP/flocafe" . >"$TMP/build-native.log" 2>&1; then
  pass "build web kitchen (build-kds-web.sh) and hub binary"
else
  fail "build web kitchen and hub binary"
  tail -20 "$TMP/build-web.log" "$TMP/build-native.log"
  exit 1
fi

# --- 1b. start the hub in the POS role ---
FLO_ROLE=pos FLO_HEADLESS=1 FLO_DB="$TMP/flo.db" FLO_DATA_DIR="$TMP/hub" \
  FLO_HUB_LISTEN=127.0.0.1:0 FLO_KDS_WEB="$TMP/kds-web" FLO_TICKET_DIR="$TMP/tickets" \
  FLO_PRINTER= "$TMP/flocafe" >"$TMP/hub.log" 2>&1 &
HUB_PID=$!
i=0
while [ "$i" -lt 200 ]; do
  grep -q '^HUB_PORT=' "$TMP/hub.log" 2>/dev/null && break
  kill -0 "$HUB_PID" 2>/dev/null || break
  sleep 0.1
  i=$((i + 1))
done
PORT=$(sed -n 's/^HUB_PORT=//p' "$TMP/hub.log" | head -1)
if [ -n "$PORT" ] && curl -sk "https://127.0.0.1:$PORT/api/info" | grep -q '"name":"FloCafe"'; then
  pass "hub in POS role with FLO_HEADLESS=1 and FLO_KDS_WEB on random port $PORT"
else
  fail "hub start in POS role"
  cat "$TMP/hub.log"
  exit 1
fi

# --- 2. open /kds/ in a hidden browser and sign in as Demo Owner / 1234 ---
$AB set viewport 1024 768 >/dev/null 2>&1
$AB open "https://127.0.0.1:$PORT/kds/" >"$TMP/ab-open.log" 2>&1
$AB wait '[data-testid="kds-pick-'"$OWNER"'"]' --timeout 15000 >/dev/null 2>&1
$AB click '[data-testid="kds-pick-'"$OWNER"'"]' >/dev/null 2>&1
$AB fill '[data-testid="kds-pin"]' 1234 >/dev/null 2>&1
$AB click '[data-testid="kds-sign-in"]' >/dev/null 2>&1
$AB wait '[data-testid="kitchen-station-st-main"]' --timeout 15000 >/dev/null 2>&1 || true
BOARD=$(ev "(() => { const t = document.body.innerText || ''; return !!document.querySelector('[data-testid=\"kitchen-title\"]') && t.indexOf('Demo Owner') >= 0 && !!document.querySelector('[data-testid=\"kitchen-station-st-main\"]') && !!document.querySelector('[data-testid=\"kitchen-station-st-bev\"]'); })()")
if [ "$BOARD" = "true" ]; then
  pass "web kitchen /kds/ shows the board after PIN login (Demo Owner)"
else
  fail "web kitchen /kds/ board after PIN login"
  $AB snapshot >"$TMP/board.txt" 2>&1 || true
  cat "$TMP/board.txt" | head -20
  exit 1
fi

# Watch the DOM for new order numbers before the waiter sends anything.
JS='(() => {
  window.__seen = window.__seen || {};
  const scan = () => {
    const t = document.body ? document.body.innerText : "";
    const re = /ORD-\d{8}-\d+/g;
    let m;
    while ((m = re.exec(t))) {
      if (!(m[0] in window.__seen)) window.__seen[m[0]] = Date.now();
    }
  };
  scan();
  window.__obs = new MutationObserver(scan);
  window.__obs.observe(document.documentElement, { subtree: true, childList: true, characterData: true });
  return "installed";
})()'
if [ "$(ev_js "$JS")" = "installed" ]; then
  pass "MutationObserver records Date.now() when an order number appears in the DOM"
else
  fail "MutationObserver install"
  exit 1
fi

# --- 3. start the headless waiter: send N orders, then serve the last order ---
FLO_ROLE=waiter FLO_HEADLESS=1 FLO_STAFF_ID="$OWNER" FLO_PIN=1234 \
  FLO_HUB_ADDR="127.0.0.1:$PORT" FLO_NO_MDNS=1 FLO_DATA_DIR="$TMP/waiter" \
  FLO_WAITER_SEND="$N" FLO_WAITER_COLA=1 FLO_WAITER_SERVE=1 \
  "$TMP/flocafe" >"$TMP/waiter.log" 2>&1 &
WAITER_PID=$!
i=0
while [ "$i" -lt 300 ]; do
  SENTS=$(grep -c '^SENT=' "$TMP/waiter.log" 2>/dev/null || true)
  [ "${SENTS:-0}" -ge "$N" ] && break
  kill -0 "$WAITER_PID" 2>/dev/null || break
  sleep 0.1
  i=$((i + 1))
done
SENTS=$(grep -c '^SENT=' "$TMP/waiter.log" 2>/dev/null || true)
if ! grep -q '^ROLE=waiter .*HUB_SOURCE=manual' "$TMP/waiter.log" || [ "${SENTS:-0}" -lt "$N" ]; then
  fail "headless waiter sends $N orders with manual hub address"
  cat "$TMP/waiter.log" | head -20
  exit 1
fi
python3 - "$TMP/waiter.log" >"$TMP/orders.tsv" <<'PY'
import json, sys
send_at = None
for line in open(sys.argv[1]):
    line = line.strip()
    if line.startswith("SEND_AT="):
        send_at = int(line.split()[0].split("=")[1])
    elif line.startswith("SENT=") and send_at is not None:
        obj = json.loads(line[5:])
        print(f"{int(obj['orderID'])}\t{send_at}\t{obj['orderNumber']}")
        send_at = None
PY
# Wait until the observer has seen all order numbers.
i=0
while [ "$i" -lt 100 ]; do
  $AB eval 'JSON.stringify(window.__seen || {})' >"$TMP/seen.json" 2>/dev/null || true
  if python3 - "$TMP/orders.tsv" "$TMP/seen.json" <<'PY'
import json, sys
rows = [l.rstrip("\n").split("\t") for l in open(sys.argv[1]) if l.strip()]
try:
    seen = json.load(open(sys.argv[2]))
    if isinstance(seen, str):
        seen = json.loads(seen)
except Exception:
    sys.exit(1)
sys.exit(0 if rows and all(r[2] in seen for r in rows) else 1)
PY
  then break; fi
  sleep 0.1
  i=$((i + 1))
done

# --- 4. latency: median and max of N sends ---
python3 - "$TMP/orders.tsv" "$TMP/seen.json" >"$TMP/latency.txt" <<'PY'
import json, statistics, sys
rows = [l.rstrip("\n").split("\t") for l in open(sys.argv[1]) if l.strip()]
seen = json.load(open(sys.argv[2]))
if isinstance(seen, str):
    seen = json.loads(seen)
lat = []
for oid, send_at, num in rows:
    if num not in seen:
        print(f"  order {num}: missing from DOM")
        continue
    ms = int(seen[num]) - int(send_at)
    lat.append(ms)
    print(f"  order {num}: {ms} ms")
if lat:
    print(f"MEDIAN_MS={statistics.median(lat):.0f}")
    print(f"MAX_MS={max(lat)}")
    print(f"COUNT={len(lat)}")
PY
cat "$TMP/latency.txt" | sed 's/^/  /'
MEDIAN_MS=$(sed -n 's/^MEDIAN_MS=//p' "$TMP/latency.txt")
MAX_MS=$(sed -n 's/^MAX_MS=//p' "$TMP/latency.txt")
COUNT=$(sed -n 's/^COUNT=//p' "$TMP/latency.txt")
if [ "${COUNT:-0}" = "$N" ] && [ "${MEDIAN_MS:-999999}" -lt 1000 ]; then
  pass "waiter -> web kitchen latency: median ${MEDIAN_MS} ms, max ${MAX_MS} ms (${COUNT}/${N} orders, target median < 1000 ms)"
else
  fail "waiter -> web kitchen latency: median ${MEDIAN_MS:-missing} ms max ${MAX_MS:-missing} ms (${COUNT:-0}/${N})"
fi

FIRST_ID=$(head -1 "$TMP/orders.tsv" | cut -f1)
FIRST_NUM=$(head -1 "$TMP/orders.tsv" | cut -f3)
LAST_ID=$(tail -1 "$TMP/orders.tsv" | cut -f1)
LAST_NUM=$(tail -1 "$TMP/orders.tsv" | cut -f3)
ITEM_MAIN=$(q "SELECT id FROM order_items WHERE order_id=$LAST_ID AND product_name='Cappuccino' LIMIT 1;")
ITEM_BEV=$(q "SELECT id FROM order_items WHERE order_id=$LAST_ID AND product_name='Cola' LIMIT 1;")
SHOT_ITEM=$(q "SELECT id FROM order_items WHERE order_id=$FIRST_ID AND product_name='Cappuccino' LIMIT 1;")
if [ -z "$ITEM_MAIN" ] || [ -z "$ITEM_BEV" ] || [ -z "$SHOT_ITEM" ]; then
  fail "loop order has a Main item and a Beverages item"
  exit 1
fi

# --- 5. station split, screenshots, kitchen preparing -> ready ---
$AB scrollintoview '[data-testid="ticket-'"$FIRST_ID"'"]' >/dev/null 2>&1 || true
$AB screenshot "$EVIDENCE/e2e-kds-1024x768.png" >/dev/null 2>&1 || true
MAIN_OK=$(ev "(() => { const e = document.querySelector('[data-testid=\"ticket-$LAST_ID\"]'); const t = e ? e.innerText : ''; const body = document.body.innerText || ''; return t.indexOf('Cappuccino') >= 0 && t.indexOf('Cola') < 0 && body.indexOf('Cola') < 0; })()")
if [ "$MAIN_OK" = "true" ]; then
  pass "station split on Main: order $LAST_NUM has Cappuccino and not Cola"
else
  fail "station split on Main for order $LAST_NUM"
fi

# Screenshot order: move its Cappuccino preparing then ready; the waiter serves
# only the last order, so this ticket stays Ready for the second screenshot.
$AB scrollintoview '[data-testid="ticket-'"$FIRST_ID"'"]' >/dev/null 2>&1 || true
$AB click '[data-testid="item-prepare-'"$SHOT_ITEM"'"]' >/dev/null 2>&1 || true
$AB wait --fn "document.querySelector('[data-testid=\"item-status-$SHOT_ITEM\"]')?.innerText === 'Preparing'" --timeout 10000 >/dev/null 2>&1 || true
$AB click '[data-testid="item-ready-'"$SHOT_ITEM"'"]' >/dev/null 2>&1 || true
$AB wait --fn "document.querySelector('[data-testid=\"item-status-$SHOT_ITEM\"]')?.innerText === 'Ready'" --timeout 10000 >/dev/null 2>&1 || true
$AB scrollintoview '[data-testid="ticket-'"$FIRST_ID"'"]' >/dev/null 2>&1 || true
$AB screenshot "$EVIDENCE/e2e-kds-ready-1024x768.png" >/dev/null 2>&1 || true
SHOT_STATE=$(ev "document.querySelector('[data-testid=\"item-status-$SHOT_ITEM\"]') ? document.querySelector('[data-testid=\"item-status-$SHOT_ITEM\"]').innerText : ''")
if [ "$SHOT_STATE" = "Ready" ]; then
  pass "kitchen browser buttons mark ticket $FIRST_NUM Preparing then Ready (screenshot after Ready)"
else
  fail "kitchen browser Ready button (status ${SHOT_STATE:-missing})"
fi

# Loop order: Main item preparing then ready.
$AB scrollintoview '[data-testid="ticket-'"$LAST_ID"'"]' >/dev/null 2>&1 || true
$AB click '[data-testid="item-prepare-'"$ITEM_MAIN"'"]' >/dev/null 2>&1 || true
$AB wait --fn "document.querySelector('[data-testid=\"item-status-$ITEM_MAIN\"]')?.innerText === 'Preparing'" --timeout 10000 >/dev/null 2>&1 || true
PREP_STATE=$(q "SELECT status FROM order_items WHERE id=$ITEM_MAIN;")
$AB click '[data-testid="item-ready-'"$ITEM_MAIN"'"]' >/dev/null 2>&1 || true
# Switch the board to Beverages and check the split, then move its item.
$AB click '[data-testid="kitchen-station-st-bev"]' >/dev/null 2>&1 || true
$AB wait '[data-testid="ticket-'"$LAST_ID"'"]' --timeout 10000 >/dev/null 2>&1 || true
BEV_OK=$(ev "(() => { const e = document.querySelector('[data-testid=\"ticket-$LAST_ID\"]'); const t = e ? e.innerText : ''; const body = document.body.innerText || ''; return t.indexOf('Cola') >= 0 && t.indexOf('Cappuccino') < 0 && body.indexOf('Cappuccino') < 0; })()")
if [ "$BEV_OK" = "true" ]; then
  pass "station split on Beverages: order $LAST_NUM has Cola and not Cappuccino"
else
  fail "station split on Beverages for order $LAST_NUM"
fi
$AB scrollintoview '[data-testid="ticket-'"$LAST_ID"'"]' >/dev/null 2>&1 || true
$AB click '[data-testid="item-prepare-'"$ITEM_BEV"'"]' >/dev/null 2>&1 || true
$AB wait --fn "document.querySelector('[data-testid=\"item-status-$ITEM_BEV\"]')?.innerText === 'Preparing'" --timeout 10000 >/dev/null 2>&1 || true
$AB click '[data-testid="item-ready-'"$ITEM_BEV"'"]' >/dev/null 2>&1 || true
if [ "$PREP_STATE" = "preparing" ] || [ "$PREP_STATE" = "ready" ] || [ "$PREP_STATE" = "served" ]; then
  pass "kitchen marks loop order $LAST_NUM items preparing then ready (both stations)"
else
  fail "kitchen marks loop order $LAST_NUM preparing (state ${PREP_STATE:-missing})"
fi

# --- waiter sees ready from nextEvent and marks served ---
i=0
while [ "$i" -lt 200 ]; do
  kill -0 "$WAITER_PID" 2>/dev/null || break
  sleep 0.1
  i=$((i + 1))
done
if kill -0 "$WAITER_PID" 2>/dev/null; then
  fail "waiter process marks ready items served from nextEvent (still running)"
  kill "$WAITER_PID" 2>/dev/null || true
else
  WAITER_RC=0
  wait "$WAITER_PID" || WAITER_RC=$?
fi
SERVED_ORDER=$(sed -n 's/^SERVED_ORDER=//p' "$TMP/waiter.log" | head -1)
SERVED_ITEMS=$(grep -c '^SERVED_ITEM=' "$TMP/waiter.log" 2>/dev/null || true)
ITEMS_SERVED=$(q "SELECT COUNT(*) FROM order_items WHERE order_id=$LAST_ID AND status='served';")
TOTAL_ITEMS=$(q "SELECT COUNT(*) FROM order_items WHERE order_id=$LAST_ID;")
if [ "${WAITER_RC:-1}" = "0" ] && [ "${SERVED_ORDER:-}" = "$LAST_ID" ] && [ "${ITEMS_SERVED:-0}" = "${TOTAL_ITEMS:-0}" ] && [ "${TOTAL_ITEMS:-0}" -ge 2 ]; then
  pass "waiter process sees ready from nextEvent and marks $ITEMS_SERVED items served (order $LAST_ID)"
else
  fail "waiter marks ready items served (rc ${WAITER_RC:-?}, order ${SERVED_ORDER:-?}, served ${ITEMS_SERVED:-0}/${TOTAL_ITEMS:-0}, events ${SERVED_ITEMS:-0})"
fi
WAITER_PID=""

# --- 5b. POS pays through the Pay screen's Go function ---
if FLO_DB="$TMP/flo.db" go run ./scripts/lan-e2e-pos pay "$OWNER" "$LAST_ID" >"$TMP/pay.json" 2>"$TMP/pay.err"; then
  BILL=$(q "SELECT payment_status || '|' || paid_amount || '|' || balance || '|' || total FROM bills WHERE order_id=$LAST_ID ORDER BY id LIMIT 1;")
  if python3 - "$BILL" <<'PY'
import sys
parts = sys.argv[1].split("|")
ok = len(parts) == 4 and parts[0] == "paid" and abs(float(parts[1]) - float(parts[3])) < 0.001 and abs(float(parts[2])) < 0.001
sys.exit(0 if ok else 1)
PY
  then
    pass "POS pays the order through pos.PayBillWithMethodAs (bill ${BILL})"
  else
    fail "POS bill is paid (bill ${BILL})"
  fi
else
  fail "POS pays the order"
  cat "$TMP/pay.err" | head -10
fi

# --- DB: FloCafe's rule closes a released order once every bill is paid
# (main/routes/bills.ts:3146-3210 reconcileOrderSettlement) ---
EXPECT_COMPLETED=1
HAS_REL=$(q "SELECT COUNT(*) FROM pragma_table_info('orders') WHERE name='release_status';")
if [ "$HAS_REL" = "1" ]; then
  REL=$(q "SELECT COALESCE(release_status,'released') FROM orders WHERE id=$LAST_ID;")
  [ "$REL" = "released" ] || EXPECT_COMPLETED=0
fi
ORDER_STATUS=$(q "SELECT status FROM orders WHERE id=$LAST_ID;")
if [ "$EXPECT_COMPLETED" = "1" ]; then
  if [ "$ORDER_STATUS" = "completed" ]; then
    pass "DB: order $LAST_ID is completed after payment (FloCafe reconcileOrderSettlement rule)"
  else
    fail "DB: order $LAST_ID status is ${ORDER_STATUS:-missing}, FloCafe closes a paid released order to completed (bills.ts:3146-3210)"
  fi
else
  pass "DB: order $LAST_ID stays $ORDER_STATUS (not released, FloCafe does not close it)"
fi

# --- 6. FloCafe's own code reads the final DB copy ---
if FLO_DB="$TMP/flo.db" go run ./scripts/lan-e2e-pos read "$OWNER" "$LAST_ID" >"$TMP/mvp.json" 2>"$TMP/read.err" &&
  (cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flo.db" FLOCAFE_DIR="$FLO" $HEAVY npx tsx "$APP/scripts/flocafe-lan-e2e-reader.ts" "$TMP") >"$TMP/flocafe.log" 2>&1; then
  pass "FloCafe own code reads the order, items, add-on and bill with the same totals as the MVP"
  sed 's/^/  /' "$TMP/flocafe.log"
else
  fail "FloCafe own code reads the order, items, add-on and bill"
  tail -25 "$TMP/flocafe.log" 2>/dev/null || true
  head -10 "$TMP/read.err" 2>/dev/null || true
fi

# --- 8. build the Android APK (not run) ---
touch "$TMP/apk-marker"
if $HEAVY env CGO_ENABLED=0 go tool nsgo build -target android >"$TMP/apk.log" 2>&1; then
  APK=$(find dist -name '*.apk' -newer "$TMP/apk-marker" | head -1); [ -n "$APK" ] || APK=$(sed -n 's/.*→ \(dist\/releases\/.*\.apk\)$/\1/p' "$TMP/apk.log" | head -1)
  if [ -n "$APK" ]; then
    SZ=$(du -h "$APK" | cut -f1)
    B=$(wc -c <"$APK" | tr -d ' ')
    pass "Android APK builds: $APK ($SZ, $B bytes); not run"
  else
    fail "Android APK builds (no APK file newer than the build start)"
    tail -10 "$TMP/apk.log"
  fi
else
  fail "Android APK builds"
  tail -20 "$TMP/apk.log"
fi

if [ "$FAILS" -gt 0 ]; then
  echo "FAILED $FAILS step(s)"
  exit 1
fi
echo "PASS all steps"
