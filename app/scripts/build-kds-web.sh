#!/bin/sh
# Build the web kitchen page (Kds.tsx, no DB code) into app/dist/kds-web.
# The hub serves that folder at /kds. Point FLO_KDS_WEB at it, or copy it next
# to the hub binary as kds-web/. Everything under dist/ is git-ignored.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
OUT="${1:-$APP/dist/kds-web}"
HEAVY=""
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi
cd "$APP"
$HEAVY go tool nsgo build -target web >&2
SRC=$(ls -dt "$APP"/dist/FloCafe-*-web 2>/dev/null | head -1)
if [ -z "$SRC" ] || [ ! -f "$SRC/index.html" ]; then
  echo "no web build in $APP/dist" >&2
  exit 1
fi
rm -rf "$OUT"
mkdir -p "$OUT"
cp -R "$SRC"/. "$OUT"/
echo "$OUT"
du -sh "$OUT"
ls -l "$OUT"/*.wasm "$OUT"/*.wasm.br "$OUT"/*.wasm.gz 2>/dev/null || true
