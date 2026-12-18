#!/usr/bin/env bash
# Rootless network-namespace test for the LAN prototype:
#   3 PCs on one bridge, 1 PC with multicast blocked (fallback), host IP change,
#   20 clients x 50 orders, UDP 5353 RFC capture, and a SQLite duplicate check.
set -euo pipefail
cd "$(dirname "$0")"

if [ "${LAN_NETNS_INNER:-0}" != "1" ]; then
  BIN=$(mktemp -d "${HOME}/.cache/lan-netns.XXXXXX")
  trap 'rm -rf "$BIN"' EXIT
  CGO_ENABLED=0 go build -o "$BIN/" ./cmd/...
  status=0
  LAN_NETNS_INNER=1 LAN_BIN="$BIN" unshare -rn bash "$0" "$@" || status=$?
  exit "$status"
fi

B=$LAN_BIN
W=$B/work
mkdir -p "$W"
HOST=""
CAP=""
NS_PIDS=()

cleanup() {
  for pid in "${NS_PIDS[@]:-}"; do kill "$pid" 2>/dev/null || true; done
  [ -n "$HOST" ] && kill -TERM "$HOST" 2>/dev/null || true
  [ -n "$CAP" ] && kill "$CAP" 2>/dev/null || true
  wait 2>/dev/null || true
}
trap cleanup EXIT

nsrun() { local pid=$1; shift; nsenter -t "$pid" -n "$@"; }
ns_of() { cat "$W/ns_$1.pid"; }

ip link set lo up
ip link add br0 type bridge
ip link set br0 up
ip addr add 10.99.0.1/24 dev br0
ip link set br0 type bridge mcast_snooping 0

NAMES=(pc1 pc2 pc3 blocked load)
IPS=(10.99.0.11 10.99.0.12 10.99.0.13 10.99.0.14 10.99.0.15)
for name in "${NAMES[@]}"; do
  unshare -n sleep 180 &
  echo $! > "$W/ns_$name.pid"
  NS_PIDS+=($!)
done
sleep 0.4

idx=1
i=0
for name in "${NAMES[@]}"; do
  pid=$(ns_of "$name")
  ip link add "veth$idx" type veth peer name eth0 netns "$pid"
  ip link set "veth$idx" master br0
  ip link set "veth$idx" up
  nsrun "$pid" ip link set lo up
  nsrun "$pid" ip link set eth0 up
  nsrun "$pid" ip addr add "${IPS[$i]}/24" dev eth0
  idx=$((idx+1)); i=$((i+1))
done
# Simulated guest Wi-Fi / AP isolation: unicast TCP works, mDNS is blocked.
# Dropping only multicast is not enough: Pion queries from an ephemeral port, so
# a responder answers unicast (RFC 6762 legacy query). Block UDP 5353 too.
nsrun "$(ns_of blocked)" nft add table inet lanblock
nsrun "$(ns_of blocked)" nft "add chain inet lanblock input { type filter hook input priority 0; }"
nsrun "$(ns_of blocked)" nft "add rule inet lanblock input ip daddr 224.0.0.251 drop"
nsrun "$(ns_of blocked)" nft "add rule inet lanblock input udp sport 5353 drop"

"$B/capture" -iface br0 -timeout 60s -stop-after-goodbye 2s -verify \
  > "$W/capture.jsonl" 2> "$W/capture.err" &
CAP=$!
sleep 0.3

"$B/host" -db "$W/lan.db" -qr-addr 10.99.0.1:0 > "$W/host.out" 2> "$W/host.err" &
HOST=$!
for _ in $(seq 1 40); do grep -q '^QR=' "$W/host.out" 2>/dev/null && break; sleep 0.1; done
QR=$(grep '^QR=' "$W/host.out" | cut -d= -f2-)
[ -n "$QR" ] || { echo "FAIL: host did not print QR"; cat "$W/host.err"; exit 1; }
echo "PASS host up: $QR"

wait_for_clients() {
  local label=$1; shift
  local failed=0
  local pids=("$@")
  for p in "${pids[@]}"; do
    if ! wait "$p"; then failed=1; fi
  done
  if [ "$failed" != 0 ]; then
    echo "FAIL: $label"
    for f in "$W"/"$label"*.err; do [ -f "$f" ] && { echo "--- $f"; cat "$f"; }; done
    exit 1
  fi
}

# --- 3 PCs on the bridge, found by DNS-SD, concurrent writes, SSE check ---
PIDS=()
for name in pc1 pc2 pc3; do
  pid=$(ns_of "$name")
  nsrun "$pid" "$B/client" -qr "$QR" -name "$name" -orders 2 -discover -wait 4s -wait-event \
    > "$W/$name.json" 2> "$W/$name.err" &
  PIDS+=($!)
done
wait_for_clients pc "${PIDS[@]}"
for name in pc1 pc2 pc3; do
  jq -e '.source == "mdns" and .orders == 2 and .event == "ok"' "$W/$name.json" >/dev/null \
    || { echo "FAIL: $name result"; cat "$W/$name.json" "$W/$name.err"; exit 1; }
done
echo "PASS 3 PCs found the host by DNS-SD and posted 2 orders each (SSE ok)"

# --- Multicast-blocked PC: browse fails, falls back to the QR address ---
nsrun "$(ns_of blocked)" "$B/client" -qr "$QR" -name blocked -orders 2 -discover -wait 1s \
  > "$W/blocked.json" 2> "$W/blocked.err" || { echo "FAIL: blocked fallback"; cat "$W/blocked.err"; exit 1; }
jq -e '.source == "fallback" and .orders == 2' "$W/blocked.json" >/dev/null \
  || { echo "FAIL: blocked client result"; cat "$W/blocked.json"; exit 1; }
echo "PASS multicast-blocked PC used the QR address fallback"

# --- Host IP change: watcher re-announces, a new client finds the new address ---
OLD_IP=10.99.0.1
NEW_IP=10.99.0.200
ip addr del "$OLD_IP/24" dev br0
ip addr add "$NEW_IP/24" dev br0
sleep 2.5
nsrun "$(ns_of pc1)" "$B/client" -qr "$QR" -name pc4 -orders 1 -discover -wait 4s \
  > "$W/pc4.json" 2> "$W/pc4.err" || { echo "FAIL: after IP change"; cat "$W/pc4.err"; exit 1; }
jq -e '.source == "mdns" and .orders == 1 and (.base | contains("10.99.0.200"))' "$W/pc4.json" >/dev/null \
  || { echo "FAIL: after IP change result"; cat "$W/pc4.json" "$W/pc4.err"; exit 1; }
grep -q 'IP changed' "$W/host.err" || { echo "FAIL: host did not log IP change"; cat "$W/host.err"; exit 1; }
echo "PASS host IP change $OLD_IP -> $NEW_IP: mDNS followed it"

# Fallback still works when the QR address is updated by re-scanning (multicast stays blocked).
QR2=$(printf '%s' "$QR" | sed "s#flocafe://$OLD_IP:#flocafe://$NEW_IP:#")
nsrun "$(ns_of blocked)" "$B/client" -qr "$QR2" -name blocked2 -orders 1 -discover -fallback -wait 1s \
  > "$W/blocked2.json" 2> "$W/blocked2.err" || { echo "FAIL: fallback after IP change"; cat "$W/blocked2.err"; exit 1; }
jq -e '.source == "fallback" and .orders == 1' "$W/blocked2.json" >/dev/null \
  || { echo "FAIL: fallback after IP change result"; cat "$W/blocked2.json"; exit 1; }
echo "PASS fallback with updated QR address after IP change"

# --- Load: 20 clients x 50 orders ---
PIDS=()
for i in $(seq 1 20); do
  pid=$(ns_of load)
  nsrun "$pid" "$B/client" -qr "$QR" -name "load$i" -orders 50 -discover -wait 8s \
    > "$W/load$i.json" 2> "$W/load$i.err" &
  PIDS+=($!)
done
wait_for_clients load "${PIDS[@]}"
echo "PASS 20 load clients finished"

python3 - "$W" <<'PY' | tee "$W/load-summary.txt"
import glob, json, math, sys, os
w = sys.argv[1]
lat, sources, total = [], set(), 0
for path in sorted(glob.glob(os.path.join(w, "load*.json"))):
    d = json.load(open(path))
    lat.extend(d["latency_ms"]); sources.add(d["source"]); total += d["orders"]
lat.sort()
def pct(p):
    return lat[max(0, min(len(lat)-1, math.ceil(p*len(lat))-1))]
print(f"LOAD clients={len(glob.glob(os.path.join(w, 'load*.json')))} orders={total} sources={sorted(sources)} write_ms_p50={pct(0.50):.3f} write_ms_p95={pct(0.95):.3f} min={lat[0]:.3f} max={lat[-1]:.3f}")
PY
jq -e '.orders == 50 and .source == "mdns"' "$W/load1.json" >/dev/null || { echo "FAIL: load1 result"; cat "$W/load1.json"; exit 1; }

# --- Stop host: goodbye, then check SQLite invariants ---
kill -TERM "$HOST"
wait "$HOST" 2>/dev/null || true
HOST=""
if ! wait "$CAP"; then
  echo "FAIL: capture verify"; cat "$W/capture.err"; exit 1
fi
CAP=""
cat "$W/capture.err"
grep -q '^VERIFY .*announce=true goodbye=true ptr_ttl_4500_srv_txt_a_120=true cache_flush=true txt_keys=true ip_ttl_255=true' "$W/capture.err" \
  || { echo "FAIL: RFC capture check"; cat "$W/capture.err"; exit 1; }
echo "PASS UDP 5353 capture: announce, goodbye, TTL, cache-flush, TXT, IP TTL"
if grep -q '^FAIL:' "$W/capture.err"; then cat "$W/capture.err"; exit 1; fi

# Expected: 3*2 + 2 blocked + 1 pc4 + 1 blocked2 + 1000 load = 1010.
"$B/dbcheck" -db "$W/lan.db" -expect-total 1010 -client-prefix load -expect-per-client 50
echo "PASS SQLite: 1010 orders, every load client 50, no duplicate ids"
echo "ALL NETNS TESTS PASSED"
