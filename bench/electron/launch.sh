#!/usr/bin/env bash
# Start the production FloCafe Electron app hidden on its own throwaway profile.
# Execs Electron so the pid owned by measure.mjs is the Electron main process.
set -euo pipefail
: "${FLO_APP_DIR:?set FLO_APP_DIR}"
: "${BENCH_RUN_DIR:?set BENCH_RUN_DIR}"

export FLO_E2E_USER_DATA_DIR="$BENCH_RUN_DIR"
export FLO_E2E_DB_PATH="$BENCH_RUN_DIR/flo.db"
export FLO_E2E_HIDDEN_WINDOW=1
export FLO_E2E_SKIP_OPTIONAL_NETWORK=1
export FLO_MATRIX_OFFLINE=1
export JWT_SECRET="${JWT_SECRET:-bench-local-secret-not-a-real-key}"
export PORT="${BENCH_APP_PORT:-3411}"
export KDS_PORT="${BENCH_KDS_PORT:-3412}"
export SERVER_APP_PORT="${BENCH_SERVER_APP_PORT:-3413}"
unset ELECTRON_RUN_AS_NODE

ELECTRON="$FLO_APP_DIR/node_modules/electron/dist/electron"
if [ ! -x "$ELECTRON" ]; then
  echo "missing Electron binary at $ELECTRON (run npm ci in $FLO_APP_DIR)" >&2
  exit 1
fi
cd "$FLO_APP_DIR"
# Optional Ozone platform (the soak sets x11 so the hidden window uses its Xvfb).
OZONE_ARGS=()
if [ -n "${BENCH_ELECTRON_OZONE:-}" ]; then
  OZONE_ARGS=("--ozone-platform=${BENCH_ELECTRON_OZONE}")
fi
exec "$ELECTRON" . --remote-debugging-port="${BENCH_CDP_PORT:-9411}" "${OZONE_ARGS[@]}"
