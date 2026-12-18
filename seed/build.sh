#!/usr/bin/env bash
# Build bench/data/flo-1y.db from zero with FloCafe's own init + migration code.
# Read-only source: copies FLOCAFE_DIR/main and shared into bench/data/flocafe-src.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
FLO_SRC="${FLO_SRC:-${FLOCAFE_DIR:-$ROOT/../FloCafe}}"
SRC="$ROOT/bench/data/flocafe-src"
DB="$ROOT/bench/data/flo-1y.db"
OUT="$ROOT/bench/results/seed-summary.json"
START_MS=$(node -e 'console.log(Date.now())')

if [ ! -f "$FLO_SRC/main/db.ts" ] || [ ! -d "$FLO_SRC/node_modules" ]; then
  echo "FloCafe source or node_modules not found at $FLO_SRC" >&2
  exit 1
fi

rm -rf "$SRC"
mkdir -p "$SRC" "$ROOT/bench/data/build-profile" "$ROOT/bench/results"
cp -a "$FLO_SRC/main" "$FLO_SRC/shared" "$FLO_SRC/package.json" "$FLO_SRC/tsconfig.json" "$SRC/"

mkdir -p "$SRC/node_modules/electron"
for p in "$FLO_SRC"/node_modules/* "$FLO_SRC"/node_modules/.bin; do
  [ -e "$p" ] || continue
  n="$(basename "$p")"
  [ "$n" = "electron" ] && continue
  [ -e "$SRC/node_modules/$n" ] || ln -s "$p" "$SRC/node_modules/$n"
done
cat > "$SRC/node_modules/electron/package.json" <<'JSON'
{"name":"electron","version":"0.0.0-shim","main":"index.js"}
JSON
cat > "$SRC/node_modules/electron/index.js" <<'JS'
const path = require('path');
const dir = process.env.FLO_SHIM_USER_DATA || path.join(process.cwd(), '.shim-user-data');
module.exports = {
  app: {
    isPackaged: false,
    getPath: () => dir,
    getVersion: () => '3.18.0',
    getName: () => 'FloCafe',
    getAppPath: () => process.cwd(),
  },
  ipcMain: { handle() {}, on() {} },
};
JS

cp "$ROOT/seed/generate.ts" "$SRC/seed-gen.ts"
cp "$ROOT/seed/cafe-setup.ts" "$SRC/cafe-setup.ts"
cp "$ROOT/seed/cafe-closures.ts" "$SRC/cafe-closures.ts"

cd "$SRC"
export FLO_E2E_DB_PATH="$DB"
export FLO_SHIM_USER_DATA="$ROOT/bench/data/build-profile"
export SEED_SUMMARY_PATH="$OUT"
export BUILD_START_MS="$START_MS"
export FLO_SOURCE_COMMIT="${FLO_SOURCE_COMMIT:-78635ea7}"
NODE_ARGS=(--max-old-space-size=1536 --expose-gc)
if command -v systemd-run >/dev/null 2>&1; then
  systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 -- node "${NODE_ARGS[@]}" --import tsx "$SRC/seed-gen.ts"
else
  node "${NODE_ARGS[@]}" --import tsx "$SRC/seed-gen.ts"
fi
