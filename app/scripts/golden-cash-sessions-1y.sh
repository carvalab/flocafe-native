#!/bin/sh
# Golden: the MVP's expected cash equals FloCafe's GET /api/cash-sessions/current
# on the same 1-year DB copy for 3 fresh sessions.
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
SRC="${FLO_1Y_DB:-$APP/../bench/data/flo-1y.db}"
CACHE="${HOME}/.cache/flo-bench"
mkdir -p "$CACHE"
DB="$CACHE/cash-golden-$$.db" # per run: parallel workers shared one file and mixed sessions
rm -f "$DB" "$DB-wal" "$DB-shm"
cp --reflink=auto "$SRC" "$DB"
chmod u+w "$DB"
TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"; rm -f "$DB" "$DB-wal" "$DB-shm"' EXIT
HEAVY=""
if command -v systemd-run >/dev/null 2>&1; then
  HEAVY="systemd-run --user --scope -q -p MemoryMax=2G -p MemorySwapMax=0 --"
fi
# The 1-year DB is an older v161 copy; FloCafe's own code migrates the copy.
(cd "$FLO" && FLO_E2E_DB_PATH="$DB" FLOCAFE_DIR="$FLO" $HEAVY npx tsx "$APP/scripts/flocafe-migrate-db.ts")
for i in 1 2 3; do
  echo "== session $i =="
  (cd "$APP" && FLO_DB="$DB" $HEAVY go run ./scripts/cash-golden-step open "$TMP/step$i.json")
  (cd "$FLO" && FLO_E2E_DB_PATH="$DB" FLOCAFE_DIR="$FLO" $HEAVY npx tsx "$APP/scripts/flocafe-cash-golden-reader.ts" "$TMP/step$i.json")
  (cd "$APP" && FLO_DB="$DB" $HEAVY go run ./scripts/cash-golden-step close "$TMP/step$i.json")
done
echo "cash session golden passed for 3 sessions"
