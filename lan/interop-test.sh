#!/usr/bin/env bash
# Real-host interop proof: FloCafe's bonjour-service advertise/browse, our Go
# host/client, avahi-browse, and the UDP 5353 RFC capture.
set -euo pipefail
cd "$(dirname "$0")"
B=$(mktemp -d "${HOME}/.cache/lan-interop.XXXXXX")
trap 'rm -rf "$B"' EXIT
CGO_ENABLED=0 go build -o "$B/" ./cmd/...
W=$B/work; mkdir -p "$W"
FLO="${FLOCAFE_DIR:-$PWD/../../FloCafe}"
FLOCAFE_PID=""; HOST=""; CAP=""
cleanup() {
  [ -n "$FLOCAFE_PID" ] && kill -TERM "$FLOCAFE_PID" 2>/dev/null || true
  [ -n "$HOST" ] && kill -TERM "$HOST" 2>/dev/null || true
  [ -n "$CAP" ] && kill "$CAP" 2>/dev/null || true
  wait 2>/dev/null || true
}
trap cleanup EXIT

node interop/flocafe-advertise.mjs > "$W/flo.out" 2> "$W/flo.err" &
FLOCAFE_PID=$!
for _ in $(seq 1 30); do grep -q ADVERTISING "$W/flo.out" 2>/dev/null && break; sleep 0.1; done
sleep 0.4

"$B/client" -browse _http._tcp -browse-timeout 3s > "$W/go-finds-flocafe.jsonl" 2> "$W/go-finds-flocafe.err"
jq -e 'select(.instance == "Flo" and .port == 34567 and .txt.version == "9.9.9-probe" and .txt.kds_port == "3002")' "$W/go-finds-flocafe.jsonl" >/dev/null \
  || { echo "FAIL: our Go browser did not find FloCafe"; cat "$W/go-finds-flocafe.jsonl" "$W/go-finds-flocafe.err"; exit 1; }
echo "PASS our Go browser found FloCafe's bonjour-service _http._tcp (Flo, port 34567, TXT)"

IFACE=$(ip -4 -o addr show scope global | awk 'NR==1{split($4,a,"/"); print $2}')
CAP_IFACE=${LAN_CAPTURE_IFACE:-$IFACE}
"$B/capture" -iface "$CAP_IFACE" -timeout 30s -stop-after-goodbye 2s -verify \
  > "$W/capture.jsonl" 2> "$W/capture.err" &
CAP=$!
sleep 0.3
"$B/host" -db "$W/lan.db" -addr 0.0.0.0:0 > "$W/host.out" 2> "$W/host.err" &
HOST=$!
for _ in $(seq 1 40); do grep -q '^QR=' "$W/host.out" 2>/dev/null && break; sleep 0.1; done
QR=$(grep '^QR=' "$W/host.out" | cut -d= -f2-)
[ -n "$QR" ] || { echo "FAIL: host QR"; cat "$W/host.err"; exit 1; }
HOST_ID=$(grep '^HOST_ID=' "$W/host.out" | cut -d= -f2-)
PORT=$(grep '^ADDR=' "$W/host.out" | sed 's/.*://')
sleep 0.5

FLO_TYPE=flocafe FLO_BROWSE_MS=3000 node interop/flocafe-browse.mjs > "$W/flocafe-finds-go.json" 2> "$W/flocafe-browse.err"
jq -e --arg id "$HOST_ID" --argjson port "$PORT" 'map(select((.name | startswith("FloCafe-")) and .port == $port and .txt.host == $id and .txt.schema == "1" and (.txt.version | length > 0))) | length >= 1' "$W/flocafe-finds-go.json" >/dev/null \
  || { echo "FAIL: FloCafe browse code did not find our host"; cat "$W/flocafe-finds-go.json" "$W/flocafe-browse.err"; exit 1; }
echo "PASS FloCafe's browse code (bonjour-service) found our Go host (TXT host/schema/version)"

timeout 4 avahi-browse -rt _flocafe._tcp > "$W/avahi.txt" 2>&1 || true
grep -q "flocafe-$HOST_ID.local" "$W/avahi.txt" && grep -q "port = \[$PORT\]" "$W/avahi.txt" && grep -q "host=$HOST_ID" "$W/avahi.txt" \
  || { echo "FAIL: avahi-browse did not resolve our host"; head -30 "$W/avahi.txt"; exit 1; }
echo "PASS avahi-browse -rt _flocafe._tcp resolved the host on the real network"

"$B/client" -qr "$QR" -name interop -orders 1 -discover -wait 4s -wait-event > "$W/client.json" 2> "$W/client.err" \
  || { echo "FAIL: Go client against Go host"; cat "$W/client.err"; exit 1; }
jq -e '.source == "mdns" and .event == "ok" and .orders == 1' "$W/client.json" >/dev/null \
  || { echo "FAIL: Go client result"; cat "$W/client.json"; exit 1; }
echo "PASS Go client found the host by DNS-SD, paired, posted 1 order and got the SSE event"

kill -TERM "$FLOCAFE_PID"; wait "$FLOCAFE_PID" 2>/dev/null || true; FLOCAFE_PID=""
kill -TERM "$HOST"; wait "$HOST" 2>/dev/null || true; HOST=""
if ! wait "$CAP"; then echo "FAIL: capture"; cat "$W/capture.err"; exit 1; fi
CAP=""
cat "$W/capture.err"
grep -q '^VERIFY .*announce=true goodbye=true ptr_ttl_4500_srv_txt_a_120=true cache_flush=true txt_keys=true ip_ttl_255=true' "$W/capture.err" \
  || { echo "FAIL: RFC check"; cat "$W/capture.err"; exit 1; }
echo "PASS UDP 5353 capture on $CAP_IFACE: announce, goodbye, TTL, cache-flush, TXT, IP TTL"
echo "INTEROP TESTS PASSED"
