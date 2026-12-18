#!/usr/bin/env bash
# Per-run hook: fresh copy of the DB and an empty ticket dir.
set -euo pipefail
: "${FLO_SRC_DB:?set FLO_SRC_DB}"
: "${BENCH_RUN_DIR:?set BENCH_RUN_DIR}"

cp "$FLO_SRC_DB" "$BENCH_RUN_DIR/flo.db"
rm -f "$BENCH_RUN_DIR/flo.db-wal" "$BENCH_RUN_DIR/flo.db-shm"
mkdir -p "$BENCH_RUN_DIR/tickets"
