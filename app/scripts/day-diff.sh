#!/bin/sh
# One full business day through the MVP Go functions and through FloCafe's own
# HTTP routes, on two copies of the same starting DB. Prints the diff table and
# exits non-zero when any value differs.
# Usage: day-diff.sh [db-path]   (default app/testdata/flo.db)
set -eu
export CGO_ENABLED=0
APP="$(cd "$(dirname "$0")/.." && pwd)"
FLO="${FLOCAFE_DIR:-$APP/../../FloCafe}"
SRC_DB="${1:-$APP/testdata/flo.db}"
if [ ! -f "$SRC_DB" ]; then
  if [ "$SRC_DB" = "$APP/testdata/flo.db" ]; then
    sh "$APP/scripts/copy-db.sh"
  else
    echo "day-diff: DB not found: $SRC_DB" >&2
    exit 2
  fi
fi
TMP="$(mktemp -d)"
trap '[ "${DAY_DIFF_KEEP:-}" = "1" ] && echo "kept $TMP" || rm -rf "$TMP"' EXIT
mkdir -p "$TMP/tickets-mvp" "$TMP/tickets-flow"
TODAY="$(TZ=Asia/Kolkata date +%F)"

# Same starting DB copy, then the shared configuration seed once.
sqlite3 "$SRC_DB" ".timeout 5000" ".backup '$TMP/base.db'"
(cd "$APP" && FLO_DB="$TMP/base.db" go run ./scripts/day-diff-write seed-config)
cp "$TMP/base.db" "$TMP/mvp.db"
cp "$TMP/base.db" "$TMP/flow.db"

echo "== MVP day (Go functions) =="
(cd "$APP" && FLO_DB="$TMP/mvp.db" FLO_PRINTER= FLO_TICKET_DIR="$TMP/tickets-mvp" \
  DAY_DIFF_TODAY="$TODAY" go run ./scripts/day-diff-write run "$TMP/mvp.json")

echo "== FloCafe day (HTTP routes) =="
(cd "$FLO" && FLO_E2E_DB_PATH="$TMP/flow.db" FLOCAFE_DIR="$FLO" \
  APP_DIR="$APP" npx tsx "$APP/scripts/flocafe-day-diff.ts" "$TMP/flow.json" "$TODAY")

echo "== Diff (MVP vs FloCafe, $SRC_DB) =="
(cd "$APP" && go run ./scripts/day-diff-write diff "$TMP/mvp.json" "$TMP/flow.json" \
  "$TMP/mvp.db" "$TMP/flow.db" "$TODAY")
