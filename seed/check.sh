#!/usr/bin/env bash
# Verify schema v-current, schema health, FloCafe HTTP oracle totals for 2 dates,
# and deterministic row counts/revenue across two builds.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DB="$ROOT/bench/data/flo-1y.db"
SRC="$ROOT/bench/data/flocafe-src"
WORK="$ROOT/bench/data/check-work"

fingerprint() {
  node -e '
    const Database = require(process.argv[2]);
    const db = new Database(process.argv[1], { readonly: true });
    const version = db.pragma("user_version", { simple: true });
    const integrity = db.pragma("integrity_check", { simple: true });
    const names = db.prepare("SELECT name FROM sqlite_master WHERE type = ? AND name NOT LIKE ? ORDER BY name")
      .all("table", "sqlite_%").map((r) => r.name).filter((n) => !/_fts_(config|data|docsize|idx)$/.test(n));
    const counts = {};
    for (const n of names) counts[n] = db.prepare(`SELECT COUNT(*) AS c FROM "${n.replace(/"/g, "\"\"")}"`).get().c;
    const rev = db.prepare("SELECT ROUND(COALESCE(SUM(total),0),2) AS v FROM orders WHERE status != ?").get("cancelled").v;
    const billed = db.prepare("SELECT ROUND(COALESCE(SUM(total),0),2) AS v FROM bills").get().v;
    const collected = db.prepare("SELECT ROUND(COALESCE(SUM(paid_amount),0),2) AS v FROM bills").get().v;
    db.close();
    console.log(JSON.stringify({ version, integrity, counts, rev, billed, collected }));
  ' "$1" "$SRC/node_modules/better-sqlite3"
}

if [ ! -f "$DB" ]; then
  bash "$ROOT/seed/build.sh"
fi
BEFORE="$(fingerprint "$DB")"
if [ -n "${SEED_SECOND_DB:-}" ]; then
  # Verification shortcut for already-built parallel second build.
  AFTER="$(fingerprint "$SEED_SECOND_DB")"
else
  bash "$ROOT/seed/build.sh"
  AFTER="$(fingerprint "$DB")"
fi
if [ "$BEFORE" != "$AFTER" ]; then
  echo "determinism check FAILED: second build differs from first" >&2
  node -e '
    const a = JSON.parse(process.argv[1]), b = JSON.parse(process.argv[2]);
    for (const k of ["version","integrity","rev","billed","collected"]) if (a[k] !== b[k]) console.log(k, a[k], "!=", b[k]);
    for (const k of new Set([...Object.keys(a.counts), ...Object.keys(b.counts)])) if (a.counts[k] !== b.counts[k]) console.log("count", k, a.counts[k], "!=", b.counts[k]);
  ' "$BEFORE" "$AFTER"
  exit 1
fi
echo "[check] deterministic across two builds: $(node -e 'const f=JSON.parse(process.argv[1]); console.log(`v${f.version} ${Object.keys(f.counts).length} tables revenue=${f.rev}`)' "$AFTER")"

# Schema health + HTTP oracle on a throwaway copy.
rm -rf "$WORK"; mkdir -p "$WORK"
cp "$DB" "$WORK/flo.db"
cp "$ROOT/seed/check-api.ts" "$SRC/seed-check-api.ts"
cd "$SRC"
node --max-old-space-size=1536 --import tsx "$SRC/seed-check-api.ts" "$WORK/flo.db" "$WORK/profile"
echo "[check] all checks passed"
