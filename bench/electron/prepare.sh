#!/usr/bin/env bash
# Per-run hook: fresh copy of the DB into the throwaway profile and a known
# owner password for the probe (the copy only; the source DB is never changed).
set -euo pipefail
: "${FLO_SRC_DB:?set FLO_SRC_DB}"
: "${FLO_APP_DIR:?set FLO_APP_DIR}"
: "${BENCH_RUN_DIR:?set BENCH_RUN_DIR}"

cp "$FLO_SRC_DB" "$BENCH_RUN_DIR/flo.db"
rm -f "$BENCH_RUN_DIR/flo.db-wal" "$BENCH_RUN_DIR/flo.db-shm"
node "$(cd "$(dirname "$0")" && pwd)/reset-password.cjs"
