#!/usr/bin/env bash
# Build the NSGo TSX MVP as NSGo builds a release app, without editing the repo:
# copy app/ and printer/ to a scratch dir and allow the root printer module's
# missing license text (it is a local replace, not a third-party download).
# Output: $BENCH_MVP_BUILD_DIR/app/dist/<name>-<version>-linux_x64/app
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
BUILD_DIR="${BENCH_MVP_BUILD_DIR:-$ROOT/bench/data/mvp-build}"
export CGO_ENABLED=0

rm -rf "$BUILD_DIR/app" "$BUILD_DIR/printer"
mkdir -p "$BUILD_DIR"
cp -r "$ROOT/app" "$BUILD_DIR/app"
cp -r "$ROOT/printer" "$BUILD_DIR/printer"
rm -rf "$BUILD_DIR/app/dist" "$BUILD_DIR/app/.nsgo"

python3 - "$BUILD_DIR/app/nsgo.yaml" <<'EOF'
import sys
p = sys.argv[1]
s = open(p).read()
if "licenses:" not in s:
    s = s.replace("version: 0.1.0\n", "version: 0.1.0\nlicenses:\n  unknown: warn\n", 1)
    open(p, "w").write(s)
EOF

cd "$BUILD_DIR/app"
go tool nsgo build -target linux_x64 -installers=false 2>&1 | tee "$BUILD_DIR/build.log"
BIN="$(find "$BUILD_DIR/app/dist" -maxdepth 2 -type f -name FloCafe | head -1)"
if [ -z "$BIN" ]; then
  echo "build produced no binary under $BUILD_DIR/app/dist" >&2
  exit 1
fi
echo "release binary: $BIN"
