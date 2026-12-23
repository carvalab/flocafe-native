#!/usr/bin/env bash
# NSGo MVP benchmark: 7 cold starts on a fresh copy of flo.db, Xvfb hidden.
# Env: FLO_SRC_DB (source flo.db, default FloCafe's flo.db),
#      BENCH_RUNS (default 7), BENCH_MVP_DISPLAY (default :87),
#      BENCH_PKG_TIMEOUT_MS (default 600000).
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
SRC_DB="${FLO_SRC_DB:-${FLOCAFE_DIR:-$ROOT/../FloCafe}/flo.db}"
DATA_DIR="$ROOT/bench/data"
BUILD_DIR="${BENCH_MVP_BUILD_DIR:-$DATA_DIR/mvp-build}"
DISPLAY_NUM="${BENCH_MVP_DISPLAY:-:87}"
export CGO_ENABLED=0

if [ ! -f "$SRC_DB" ]; then
  echo "source DB not found: $SRC_DB" >&2
  exit 1
fi
if [ ! -f "$ROOT/bench/mvp/probe.py" ]; then
  echo "missing probe: $ROOT/bench/mvp/probe.py" >&2
  exit 1
fi
if ! python3 -c 'import PIL' 2>/dev/null; then
  echo "python3 Pillow (PIL) is needed for bench/mvp/probe.py" >&2
  exit 1
fi
if [ -e "/tmp/.X11-unix/X${DISPLAY_NUM#:}" ]; then
  echo "X display $DISPLAY_NUM is already in use; set BENCH_MVP_DISPLAY" >&2
  exit 1
fi

mkdir -p "$DATA_DIR" "$ROOT/bench/results"

# Release binary, built outside the repo (app/ and printer/ are copied, then
# nsgo build runs with the local printer module's missing license allowed).
BENCH_MVP_BUILD_DIR="$BUILD_DIR" bash "$HERE/build.sh"
APP_BIN="$(find "$BUILD_DIR/app/dist" -maxdepth 2 -type f -name FloCafe | head -1)"
if [ -z "$APP_BIN" ]; then
  echo "release binary not found under $BUILD_DIR/app/dist" >&2
  exit 1
fi
BENCH_APP_BIN="$APP_BIN" BENCH_MVP_ROOT="$ROOT" node "$HERE/meta.mjs" > "$DATA_DIR/mvp-meta.json"

# One Xvfb for all runs, outside the measured app tree.
Xvfb "$DISPLAY_NUM" -screen 0 1280x1024x24 -nolisten tcp > "$DATA_DIR/xvfb.log" 2>&1 &
XVFB_PID=$!
cleanup() {
  kill "$XVFB_PID" 2>/dev/null || true
}
trap cleanup EXIT
for _ in $(seq 1 100); do
  [ -e "/tmp/.X11-unix/X${DISPLAY_NUM#:}" ] && break
  sleep 0.05
done
if [ ! -e "/tmp/.X11-unix/X${DISPLAY_NUM#:}" ]; then
  echo "Xvfb did not start on $DISPLAY_NUM" >&2
  exit 1
fi

cp -f "$SRC_DB" "$DATA_DIR/flo.db"
export FLO_SRC_DB="$DATA_DIR/flo.db"
export BENCH_APP_BIN="$APP_BIN"
export BENCH_DISPLAY="$DISPLAY_NUM"
export BENCH_MVP_ROOT="$ROOT"
export BENCH_MVP_BUILD_DIR="$BUILD_DIR"
export BENCH_RUNS="${BENCH_RUNS:-7}"
export BENCH_WORK_ROOT="$DATA_DIR/mvp-work"
export BENCH_OUT="$ROOT/bench/results/mvp-baseline.json"
export BENCH_META_FILE="$DATA_DIR/mvp-meta.json"
export BENCH_PROBE="python3 \"$HERE/probe.py\""
export BENCH_PREPARE="bash \"$HERE/prepare.sh\""
unset BENCH_FLOW

# Timings first, with no build activity competing for the CPU.
bash "$ROOT/bench/measure.sh" mvp-baseline -- "exec bash \"$HERE/launch.sh\""

# Sizes and package builds after the timing runs.
BENCH_SIZE_OUT="$ROOT/bench/results/mvp-install-size.json" node "$HERE/sizes.mjs"
