#!/usr/bin/env bash
# Electron baseline benchmark: 7 cold starts on a fresh copy of flo.db.
# Env: FLO_APP_DIR (built FloCafe checkout, default ~/flocafe-bench),
#      FLO_SRC_DB (source flo.db, default FloCafe's flo.db),
#      BENCH_RUNS (default 7), BENCH_BUILDER_TIMEOUT_MS (default 600000).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
APP_DIR="${FLO_APP_DIR:-$HOME/flocafe-bench}"
SRC_DB="${FLO_SRC_DB:-${FLOCAFE_DIR:-$ROOT/../FloCafe}/flo.db}"
DATA_DIR="$ROOT/bench/data"

if [ ! -f "$APP_DIR/dist/main/index.js" ] || [ ! -d "$APP_DIR/frontend/out" ]; then
  echo "FloCafe build missing in $APP_DIR (need npm ci, npm run build:frontend, npm run build)" >&2
  exit 1
fi
if [ ! -f "$SRC_DB" ]; then
  echo "source DB not found: $SRC_DB" >&2
  exit 1
fi

mkdir -p "$DATA_DIR" "$ROOT/bench/results"
cp -f "$SRC_DB" "$DATA_DIR/flo.db"

export FLO_APP_DIR="$APP_DIR"
export FLO_SRC_DB="$DATA_DIR/flo.db"
export BENCH_APP_PORT="${BENCH_APP_PORT:-3411}"
export BENCH_KDS_PORT="${BENCH_KDS_PORT:-3412}"
export BENCH_SERVER_APP_PORT="${BENCH_SERVER_APP_PORT:-3413}"
export BENCH_CDP_PORT="${BENCH_CDP_PORT:-9411}"
export FLO_BENCH_EMAIL="${FLO_BENCH_EMAIL:-owner@demo.local}"
export FLO_BENCH_PASSWORD="${FLO_BENCH_PASSWORD:-bench-pass-123}"
export BENCH_RUNS="${BENCH_RUNS:-7}"
export BENCH_WORK_ROOT="$DATA_DIR/work"
export BENCH_OUT="$ROOT/bench/results/electron-baseline.json"
export BENCH_META_FILE="$DATA_DIR/meta.json"
export BENCH_PROBE="node \"$HERE/probe.mjs\""
export BENCH_PREPARE="bash \"$HERE/prepare.sh\""
export BENCH_FLOW="node \"$HERE/flow.mjs\""

node "$HERE/meta.mjs" > "$BENCH_META_FILE"

# Timings first, with no build activity competing for the CPU.
bash "$ROOT/bench/measure.sh" electron-baseline -- "exec bash \"$HERE/launch.sh\""

# Install sizes after the timing runs.
BENCH_SIZE_OUT="$ROOT/bench/results/electron-install-size.json" node "$HERE/sizes.mjs"
