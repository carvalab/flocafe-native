#!/usr/bin/env bash
# Measure the MVP flow on the dev build with NSGo automation (nsgo mcp).
# The release binary has no automation agent, so this runs `nsgo dev
# -automation` (via `go tool nsgo mcp`) on its own Xvfb display.
# Each run starts the dev build once, waits for the Tables screen, then times
# open table, add 10 items, pay. Writes bench/results/mvp-dev-flow.json.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
SRC_DB="${FLO_SRC_DB:-${FLOCAFE_DIR:-$ROOT/../FloCafe}/flo.db}"
DATA_DIR="$ROOT/bench/data"
WORK="$DATA_DIR/mvp-flow-work"
DISPLAY_NUM="${BENCH_MVP_FLOW_DISPLAY:-:82}"
RUNS="${BENCH_RUNS:-7}"
export CGO_ENABLED=0

if [ ! -f "$SRC_DB" ]; then
  echo "source DB not found: $SRC_DB" >&2
  exit 1
fi
if [ -e "/tmp/.X11-unix/X${DISPLAY_NUM#:}" ]; then
  echo "X display $DISPLAY_NUM is already in use; set BENCH_MVP_FLOW_DISPLAY" >&2
  exit 1
fi

rm -rf "$WORK"
mkdir -p "$WORK" "$ROOT/bench/results"
Xvfb "$DISPLAY_NUM" -screen 0 1280x1024x24 -nolisten tcp > "$DATA_DIR/mvp-flow-xvfb.log" 2>&1 &
XVFB_PID=$!
trap 'kill "$XVFB_PID" 2>/dev/null || true' EXIT
for _ in $(seq 1 100); do
  [ -e "/tmp/.X11-unix/X${DISPLAY_NUM#:}" ] && break
  sleep 0.05
done

cp -f "$SRC_DB" "$DATA_DIR/mvp-flow-src.db"
for i in $(seq 1 "$RUNS"); do
  RUN_DIR="$WORK/run-$i"
  mkdir -p "$RUN_DIR/tickets"
  if ! BENCH_MVP_ROOT="$ROOT" BENCH_DISPLAY="$DISPLAY_NUM" \
    BENCH_FLOW_RUN_DIR="$RUN_DIR" BENCH_FLOW_OUT="$RUN_DIR/flow.json" \
    FLO_SRC_DB="$DATA_DIR/mvp-flow-src.db" \
    timeout 180 python3 "$HERE/flow-dev.py" > "$RUN_DIR/out.log" 2>&1; then
    echo "flow run $i failed:" >&2
    cat "$RUN_DIR/out.log" >&2
    tail -5 "$RUN_DIR/mcp.err" >&2 || true
  else
    echo "flow run $i: $(cat "$RUN_DIR/flow.json" | tr -d '\n')"
  fi
done

python3 - "$WORK" "$ROOT/bench/results/mvp-dev-flow.json" "$SRC_DB" <<'EOF'
import json, os, statistics, sys
work, out, src_db = sys.argv[1], sys.argv[2], sys.argv[3]
runs = []
for name in sorted(os.listdir(work), key=lambda n: int(n.split("-")[1])):
    f = os.path.join(work, name, "flow.json")
    if os.path.exists(f):
        r = json.load(open(f))
        r["run"] = int(name.split("-")[1])
        runs.append(r)

def stats(vals):
    vals = [v for v in vals if isinstance(v, (int, float))]
    if not vals:
        return None
    return {
        "n": len(vals),
        "median": round(statistics.median(vals), 2),
        "min": round(min(vals), 2),
        "max": round(max(vals), 2),
    }

steps = {}
for r in runs:
    for k in r.get("steps", {}):
        steps.setdefault(k, [])
for r in runs:
    for k, v in r.get("steps", {}).items():
        steps[k].append(v)

result = {
    "name": "mvp-dev-flow",
    "timestamp": __import__("datetime").datetime.now(__import__("datetime").timezone.utc).isoformat(timespec="seconds").replace("+00:00", "Z"),
    "method": {
        "build": "nsgo dev -automation (via go tool nsgo mcp), dev build, not the release binary",
        "driver": "bench/mvp/flow-dev.py over MCP stdio: press/type/wait on nsgotest selectors",
        "display": "Xvfb 1280x1024x24, GDK_BACKEND=x11 (software GL)",
        "data": f"fresh copy of {os.path.expanduser('FloCafe's flo.db')} per run",
        "note": "each automation call waits for the app to settle (~100 ms), so step times include settle wait and are not directly comparable to the Electron CDP flow",
    },
    "runs": runs,
    "summary": {k: stats(v) for k, v in steps.items()},
}
json.dump(result, open(out, "w"), indent=2)
print("summary:", json.dumps(result["summary"], indent=1))
EOF
