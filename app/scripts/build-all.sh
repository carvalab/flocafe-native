#!/bin/sh
# Cross-build the MVP for Windows, macOS and Linux into dist/ (gitignored).
# Same plain go build fallback that docs/bench.md used for the Windows and
# macOS sizes: nsgo build refuses the local replace module (missing license
# text), and its packages are not needed for a first hardware check.
# Usage (from the repo root or anywhere): sh app/scripts/build-all.sh
set -eu
export CGO_ENABLED=0
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT/app"
mkdir -p "$ROOT/dist"

build() {
	os="$1"
	arch="$2"
	out="$ROOT/dist/app-$os-$arch"
	if [ "$os" = "windows" ]; then out="$out.exe"; fi
	# -p 2 keeps the build under a 2 GB memory cap on shared machines.
	GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -p 2 -trimpath -ldflags='-s -w' -o "$out" .
	bytes=$(wc -c <"$out" | tr -d ' ')
	mb=$(awk "BEGIN { printf \"%.2f\", $bytes / 1048576 }")
	printf '%-28s %s MB (%s bytes)\n' "dist/$(basename "$out")" "$mb" "$bytes"
}

build windows amd64
build darwin arm64
build darwin amd64
build linux amd64
