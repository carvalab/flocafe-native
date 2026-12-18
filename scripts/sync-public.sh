#!/usr/bin/env bash
# Copy one ref's tree into an existing clone of the public repo and make one
# commit with the public author, then run gitleaks over the clone's full
# history. It never pushes and never writes to this repo.
# Usage: scripts/sync-public.sh <source-ref> <public-clone-dir> "<message>"
set -euo pipefail

if [ "$#" -ne 3 ]; then
  echo "usage: $0 <source-ref> <public-clone-dir> <message>" >&2
  exit 2
fi
REF="$1"
CLONE="$2"
MESSAGE="$3"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
AUTHOR_NAME="Pablo Carvajal"
AUTHOR_EMAIL="vivacarvajalito@gmail.com"
export GIT_EDITOR=true

if [ ! -d "$CLONE/.git" ] && ! git -C "$CLONE" rev-parse --git-dir >/dev/null 2>&1; then
  echo "sync-public: not a git clone: $CLONE" >&2
  exit 2
fi
if ! git -C "$ROOT" rev-parse --verify --quiet "$REF^{commit}" >/dev/null; then
  echo "sync-public: unknown source ref: $REF" >&2
  exit 2
fi

echo "== copy tree from $REF =="
# Replace the clone's working tree, keeping its .git history and config.
find "$CLONE" -mindepth 1 -maxdepth 1 ! -name .git -exec rm -rf {} +
git -C "$ROOT" archive "$REF" | tar -x -C "$CLONE"
. "$ROOT/scripts/public-excludes.sh"
exclude_public_tree "$CLONE"

echo "== commit =="
git -C "$CLONE" add -A
GIT_AUTHOR_NAME="$AUTHOR_NAME" GIT_AUTHOR_EMAIL="$AUTHOR_EMAIL" \
  GIT_COMMITTER_NAME="$AUTHOR_NAME" GIT_COMMITTER_EMAIL="$AUTHOR_EMAIL" \
  git -C "$CLONE" commit -q --allow-empty -m "$MESSAGE"
git -C "$CLONE" show --stat --oneline HEAD | head -20

echo "== secret scan on the clone's full history =="
GL="$(command -v gitleaks || true)"
[ -n "$GL" ] || GL="$HOME/go/bin/gitleaks"
if [ ! -x "$GL" ]; then
  echo "sync-public: gitleaks not found" >&2
  exit 1
fi
"$GL" git --config "$CLONE/.gitleaks.toml" --log-opts="--all" --no-banner "$CLONE"
echo "sync-public: OK ($CLONE); not pushed"
