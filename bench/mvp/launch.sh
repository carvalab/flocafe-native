#!/usr/bin/env bash
# Start the NSGo MVP release binary on the Xvfb display, on the run's DB copy.
# Execs the app so the pid owned by measure.mjs is the app process itself.
set -euo pipefail
: "${BENCH_APP_BIN:?set BENCH_APP_BIN (run bench/mvp/build.sh)}"
: "${BENCH_RUN_DIR:?set BENCH_RUN_DIR}"
: "${BENCH_DISPLAY:?set BENCH_DISPLAY (the Xvfb display)}"

export DISPLAY="$BENCH_DISPLAY"
export GDK_BACKEND=x11
# No HOME/XDG override: the app keeps its state in the DB, and a fresh HOME
# costs ~0.4 s in fontconfig cache rebuild, which the Electron runs did not pay.
export FLO_DB="$BENCH_RUN_DIR/flo.db"
export FLO_TICKET_DIR="$BENCH_RUN_DIR/tickets"
export NO_AT_BRIDGE=1
exec "$BENCH_APP_BIN"
