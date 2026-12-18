#!/usr/bin/env bash
# Generic desktop-app benchmark driver.
# Usage: bench/measure.sh <name> -- <start command>
# See docs/bench.md for the probe and hook contract.
set -euo pipefail
exec node "$(cd "$(dirname "$0")" && pwd)/measure.mjs" "$@"
