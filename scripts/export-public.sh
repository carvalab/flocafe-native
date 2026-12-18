#!/usr/bin/env bash
# Build a clean public repository from one ref of this repo.
# Usage: scripts/export-public.sh <source-ref> <out-dir>
# The new repo has fresh commits (author Pablo Carvajal), one per feature
# slice, and no private history. It never writes to this repo.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: $0 <source-ref> <out-dir>" >&2
  exit 2
fi
REF="$1"
OUT="$2"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
AUTHOR_NAME="Pablo Carvajal"
AUTHOR_EMAIL="vivacarvajalito@gmail.com"
export GIT_EDITOR=true
export GOFLAGS="${GOFLAGS:--p=4}"
export CGO_ENABLED=0

if [ -e "$OUT" ] && [ -n "$(ls -A "$OUT" 2>/dev/null || true)" ]; then
  echo "export-public: output directory is not empty: $OUT" >&2
  exit 2
fi
mkdir -p "$OUT"

echo "== export tree from $REF =="
git -C "$ROOT" archive "$REF" | tar -x -C "$OUT"

# Excluded paths: raw PostHog and scc CSV exports, DB files, old binaries.
rm -f "$OUT"/docs/data/*.csv
find "$OUT" -type f \( -name '*.db' -o -name '*.db-wal' -o -name '*.db-shm' \) -delete
rm -f "$OUT/app/day-diff-write"

git -C "$OUT" init -q -b main
git -C "$OUT" config user.name "$AUTHOR_NAME"
git -C "$OUT" config user.email "$AUTHOR_EMAIL"

# Feature slices in dependency order. Tests, fixtures and goldens come after
# all package code, so every earlier slice passes `go build ./...` alone.
slice_of() {
  p="$1"
  case "$p" in
    app/nsgo.yaml|app/updater_testconfig.go|app/updater_noconfig.go|app/updates-tab.test.tsx|docs/intent/updates.md) echo 13 ;;
    app/scripts/*|seed/*|bench/*) echo 17 ;;
    app/testdata/*|app/flows/testdata/*) echo 16 ;;
    app/*.test.tsx|app/*_test.go|app/*/*_test.go) echo 16 ;;
    app/main.go|app/headless.go|app/kds_web.go|app/App.tsx|app/Device.tsx|app/Kds.tsx|app/nsgo.yaml|app/README.md|app/screens/*|app/ui/*) echo 15 ;;
    app/hub/*|app/access/*|app/role/*|lan/*) echo 14 ;;
    app/data/*|app/updates/*) echo 13 ;;
    app/dashboard/*|app/tables/*) echo 12 ;;
    app/refunds/*|app/expenses/*) echo 11 ;;
    app/split/*) echo 10 ;;
    app/pos/*) echo 9 ;;
    app/whatsapp/*|app/cloud/*) echo 8 ;;
    app/kitchen/*|app/orders/*) echo 7 ;;
    app/cashsessions/*) echo 6 ;;
    app/receipt/*|app/settings/*|app/stations/*) echo 5 ;;
    app/auth/*|app/staff/*) echo 4 ;;
    app/inventory/*) echo 3 ;;
    app/catalog/*|app/customers/*|app/payments/*|app/loyalty/*) echo 2 ;;
    printer/*|app/go.mod|app/go.sum|app/tsconfig.json|app/.gitignore|.gitignore|app/internal/*|app/tax/*|app/money/*|app/machine/*|app/flows/*|app/perm/*|app/store/*) echo 1 ;;
    docs/*|LICENSE|README.md|THIRD_PARTY_NOTICES.txt|licenses/*) echo 18 ;;
    .github/*|scripts/*|.gitleaks.toml) echo 19 ;;
    *) echo 0 ;;
  esac
}
slice_title() {
  case "$1" in
    1) echo "core: modules, store, schema, tax, money and shared packages" ;;
    2) echo "catalog, customers, payment methods and loyalty" ;;
    3) echo "inventory, recipes and supplies" ;;
    4) echo "auth and staff" ;;
    5) echo "receipts, settings and kitchen stations" ;;
    6) echo "cash sessions and shift close" ;;
    7) echo "kitchen display and orders" ;;
    8) echo "WhatsApp and cloud" ;;
    9) echo "POS checkout, cart and quote" ;;
    10) echo "split checks" ;;
    11) echo "refunds and expenses" ;;
    12) echo "dashboard and tables" ;;
    13) echo "data backup and updates" ;;
    14) echo "kitchen and waiter LAN, access and roles" ;;
    15) echo "app shell, screens and UI helpers" ;;
    16) echo "tests, fixtures and goldens" ;;
    17) echo "oracle scripts, seed and bench" ;;
    18) echo "docs and licensing" ;;
    19) echo "CI, export tooling and secret-scan config" ;;
  esac
}

declare -a files=()
while IFS= read -r f; do
  files+=("$f")
done < <(cd "$OUT" && find . -type f -not -path './.git/*' | sed 's|^\./||' | sort)

declare -A bucket=()
for f in "${files[@]}"; do
  s="$(slice_of "$f")"
  if [ "$s" = 0 ]; then
    echo "export-public: unclassified file: $f" >&2
    exit 1
  fi
  bucket["$s"]="${bucket[$s]:-}${f}"$'\n'
done

build_check() {
  local what="$1"
  if [ -f "$OUT/printer/go.mod" ]; then
    (cd "$OUT/printer" && go build ./...)
  fi
  if [ -f "$OUT/lan/go.mod" ]; then
    (cd "$OUT/lan" && go build ./...)
  fi
  if [ -f "$OUT/app/go.mod" ]; then
    (cd "$OUT/app" && go build ./...)
  fi
  echo "  build ok: $what"
}

for s in $(seq 1 19); do
  list="${bucket[$s]:-}"
  [ -n "$list" ] || continue
  while IFS= read -r f; do
    [ -n "$f" ] || continue
    mkdir -p "$OUT/$(dirname "$f")"
  done <<< "$list"
  while IFS= read -r f; do
    [ -n "$f" ] || continue
    git -C "$OUT" add -- "$f"
  done <<< "$list"
  title="$(slice_title "$s")"
  git -C "$OUT" commit -q -m "$title"
  build_check "$s $title"
done

echo "== result =="
git -C "$OUT" log --oneline
du -sh "$OUT/.git"
git -C "$OUT" status --short

echo "== secret scan on the exported repo =="
GL="$(command -v gitleaks || true)"
[ -n "$GL" ] || GL="$HOME/go/bin/gitleaks"
if [ ! -x "$GL" ]; then
  echo "export-public: gitleaks not found" >&2
  exit 1
fi
"$GL" git --config "$OUT/.gitleaks.toml" --log-opts="--all" --no-banner "$OUT"
echo "export-public: OK ($OUT)"
