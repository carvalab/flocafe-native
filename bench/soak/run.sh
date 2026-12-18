#!/usr/bin/env bash
# Soak one app over a scripted shift on a copy of a DB, hidden on Xvfb, with a
# memory cap, sampling every 30 s.
# Usage: bench/soak/run.sh <electron|mvp> <minutes> <db>
# Output: bench/results/soak-<app>-<db-label>.csv and .json
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
APP="${1:-}"
MINUTES="${2:-}"
DB="${3:-}"
if { [ "$APP" != "electron" ] && [ "$APP" != "mvp" ]; } || [ -z "$MINUTES" ] || [ -z "$DB" ]; then
  echo "usage: bench/soak/run.sh <electron|mvp> <minutes> <db>" >&2
  exit 2
fi
if [ ! -f "$DB" ]; then
  echo "db not found: $DB" >&2
  exit 1
fi
DB_LABEL="$(basename "$DB")"
DB_LABEL="${DB_LABEL%.db}"
WORK="$ROOT/bench/data/soak-$APP"
RESULTS="$ROOT/bench/results"
mkdir -p "$WORK" "$RESULTS"
rm -rf "$WORK"
mkdir -p "$WORK/tickets"

# Copy the DB and its WAL; the source is never opened by the app.
cp --reflink=auto "$DB" "$WORK/flo.db"
for suffix in -wal -shm; do
  [ -f "$DB$suffix" ] && cp --reflink=auto "$DB$suffix" "$WORK/flo.db$suffix"
done
# A read-only source copies as read-only; the app and the PIN update need write.
chmod u+w "$WORK/flo.db" "$WORK/flo.db-wal" "$WORK/flo.db-shm" 2>/dev/null || true

free -m > "$WORK/free-before.txt"

# Hidden display: first free X display from 90 up.
DISPLAY_NUM=""
for n in $(seq 90 130); do
  if [ ! -e "/tmp/.X11-unix/X$n" ]; then
    DISPLAY_NUM=":$n"
    break
  fi
done
if [ -z "$DISPLAY_NUM" ]; then
  echo "no free X display in :90-:130" >&2
  exit 1
fi
Xvfb "$DISPLAY_NUM" -screen 0 1280x1024x24 -nolisten tcp > "$WORK/xvfb.log" 2>&1 &
XVFB_PID=$!
for _ in $(seq 1 100); do
  [ -e "/tmp/.X11-unix/X${DISPLAY_NUM#:}" ] && break
  sleep 0.05
done
if [ ! -e "/tmp/.X11-unix/X${DISPLAY_NUM#:}" ]; then
  echo "Xvfb did not start on $DISPLAY_NUM" >&2
  kill "$XVFB_PID" 2>/dev/null || true
  exit 1
fi

UNIT="soak-$APP-$$"
SAMP_PID=""
cleanup() {
  if [ -n "$SAMP_PID" ] && kill -0 "$SAMP_PID" 2>/dev/null; then
    kill -TERM "$SAMP_PID" 2>/dev/null || true
    wait "$SAMP_PID" 2>/dev/null || true
  fi
  systemctl --user stop "$UNIT.scope" 2>/dev/null || true
  # A stray app process that left the scope: only those holding this run's DB.
  for p in /proc/[0-9]*; do
    pid="${p#/proc/}"
    [ "$pid" = "$$" ] && continue
    if ls -l "$p/fd" 2>/dev/null | grep -q "$WORK/flo.db"; then
      kill -TERM "$pid" 2>/dev/null || true
    fi
  done
  sleep 0.5
  for p in /proc/[0-9]*; do
    pid="${p#/proc/}"
    [ "$pid" = "$$" ] && continue
    if ls -l "$p/fd" 2>/dev/null | grep -q "$WORK/flo.db"; then
      kill -KILL "$pid" 2>/dev/null || true
    fi
  done
  kill "$XVFB_PID" 2>/dev/null || true
}
trap cleanup EXIT

export DISPLAY="$DISPLAY_NUM"
export CGO_ENABLED=0
START_EPOCH="$(date +%s.%N)"
READY_FILE="$WORK/ready.ms"
RUNS_JSON="$WORK/runs.json"

start_sampler() {
  local app="$1"
  shift
  python3 "$HERE/sample.py" --unit "$UNIT" --unit-file "$WORK/unit" --app "$app" --out "$WORK/mem.csv" \
    --ready-file "$READY_FILE" --start-epoch "$START_EPOCH" "$@" > "$WORK/sampler.log" 2>&1 &
  SAMP_PID=$!
}

if [ "$APP" = "electron" ]; then
  APP_DIR="${FLO_APP_DIR:-$HOME/flocafe-bench}"
  if [ ! -x "$APP_DIR/node_modules/electron/dist/electron" ]; then
    echo "FloCafe build missing in $APP_DIR" >&2
    exit 1
  fi
  export FLO_APP_DIR="$APP_DIR"
  export BENCH_APP_PORT="${SOAK_ELECTRON_PORT:-3611}"
  export BENCH_KDS_PORT="${SOAK_ELECTRON_KDS_PORT:-3612}"
  export BENCH_SERVER_APP_PORT="${SOAK_ELECTRON_SERVER_PORT:-3613}"
  export BENCH_CDP_PORT="${SOAK_ELECTRON_CDP_PORT:-9611}"
  export FLO_BENCH_EMAIL="${FLO_BENCH_EMAIL:-owner@demo.local}"
  export FLO_BENCH_PASSWORD="${FLO_BENCH_PASSWORD:-bench-pass-123}"
  export BENCH_RUN_DIR="$WORK"
  # Render on the Xvfb display, not the session's Wayland compositor.
  export BENCH_ELECTRON_OZONE=x11
  unset WAYLAND_DISPLAY XDG_SESSION_TYPE
  node "$ROOT/bench/electron/reset-password.cjs" > "$WORK/prepare.log" 2>&1
  # The 1y seed stores billing_type=postpaid; the scripted shift pays cash at
  # the point of sale (as FloCafe does on the dev DB), so set prepaid on the copy.
  if [ "$(sqlite3 "$WORK/flo.db" "SELECT value FROM settings WHERE key='billing_type';")" = "postpaid" ]; then
    sqlite3 "$WORK/flo.db" "UPDATE settings SET value='prepaid' WHERE key='billing_type';"
    printf '%s' "settings.billing_type set to prepaid on the copy (the DB stored postpaid)" > "$WORK/db-note"
  fi

  if ss -ltn 2>/dev/null | grep -q ":$BENCH_APP_PORT "; then
    echo "port $BENCH_APP_PORT is already in use; stop the other app first" >&2
    exit 1
  fi
  # Electron main moves itself into an uncapped app-flo-desktop-<pid>.scope
  # (Chromium's systemd integration). Move it back under the 3G cap.
  CG_APP_SLICE="/sys/fs/cgroup/user.slice/user-$(id -u).slice/user@$(id -u).service/app.slice"
  printf '%s' "$UNIT" > "$WORK/unit"
  start_sampler electron

  PROBE_OK=0
  for launch in 1 2 3; do
    UNIT="soak-electron-$$-l$launch"
    printf '%s' "$UNIT" > "$WORK/unit"
    systemd-run --user --scope -q --unit="$UNIT" \
      -p MemoryMax=3G -p MemorySwapMax=0 -- \
      bash "$ROOT/bench/electron/launch.sh" > "$WORK/app.log" 2>&1 &
    APP_PID=$!
    MAIN_PID=""
    for _ in $(seq 1 250); do
      MAIN_PID="$(ss -ltnp 2>/dev/null | grep ":$BENCH_APP_PORT " | grep -o 'pid=[0-9]*' | head -1 | cut -d= -f2 || true)"
      [ -n "$MAIN_PID" ] && break
      sleep 0.2
    done
    if [ -z "$MAIN_PID" ]; then
      echo "electron launch $launch did not listen on $BENCH_APP_PORT" >&2
    else
      echo "$MAIN_PID" > "$CG_APP_SLICE/$UNIT.scope/cgroup.procs" 2>/dev/null || echo "warning: could not move pid $MAIN_PID into $UNIT.scope" >&2
      echo "electron launch $launch: main pid $MAIN_PID in $(cat /proc/$MAIN_PID/cgroup | cut -d: -f3)"
    fi
    # Wait for the window page to mount. A first-run cache clear can leave it
    # stuck at the root URL; wait-page.mjs navigates it once in that case.
    if BENCH_APP_PORT="$BENCH_APP_PORT" BENCH_CDP_PORT="$BENCH_CDP_PORT" \
      node "$HERE/wait-page.mjs" > "$WORK/wait-page.log" 2>&1; then
      if BENCH_READY_FILE="$READY_FILE" \
        BENCH_DEADLINE_MS="$(( $(date +%s%3N) + 150000 ))" \
        node "$ROOT/bench/electron/probe.mjs" >> "$WORK/probe.log" 2>&1; then
        PROBE_OK=1
        break
      fi
      echo "electron launch $launch: probe failed; restarting the app" >&2
    else
      echo "electron launch $launch: page did not load; restarting the app" >&2
    fi
    systemctl --user stop "$UNIT.scope" 2>/dev/null || true
    for p in /proc/[0-9]*; do
      pid="${p#/proc/}"
      [ "$pid" = "$$" ] && continue
      if ls -l "$p/fd" 2>/dev/null | grep -q "$WORK/flo.db"; then
        kill -TERM "$pid" 2>/dev/null || true
      fi
    done
    sleep 2
  done
  if [ "$PROBE_OK" != "1" ]; then
    echo "electron probe failed:" >&2
    tail -n 10 "$WORK/probe.log" >&2
    echo '{"app":"electron","loops":0,"errors":1,"error_samples":["probe failed"],"done":false}' > "$RUNS_JSON"
  else
    SOAK_MINUTES="$MINUTES" SOAK_OUT="$RUNS_JSON" \
      timeout "$(( ${MINUTES%.*} * 60 + 240 ))" node "$HERE/drive-electron.mjs" > "$WORK/drive.log" 2>&1 || true
    if [ ! -f "$RUNS_JSON" ]; then
      echo '{"app":"electron","loops":0,"errors":1,"error_samples":["drive did not write runs json"],"done":false}' > "$RUNS_JSON"
    fi
  fi
else
  # MVP: set a known PIN on the copy for one owner user and remember which one.
  UID_ROW="$(sqlite3 "$WORK/flo.db" "SELECT id FROM users WHERE email='owner@demo.local' LIMIT 1;")"
  if [ -z "$UID_ROW" ]; then
    UID_ROW="$(sqlite3 "$WORK/flo.db" "SELECT id FROM users WHERE role='owner' LIMIT 1;")"
  fi
  if [ -z "$UID_ROW" ]; then
    UID_ROW="$(sqlite3 "$WORK/flo.db" "SELECT id FROM users LIMIT 1;")"
  fi
  if [ -z "$UID_ROW" ]; then
    echo "no user row in $DB" >&2
    exit 1
  fi
  PIN_HASH='$2b$10$JZhgxdjZc3bTOQOIkyhgv.KOX8/bbsHSNm0b.R6/WsixCwyZqh7vC'
  sqlite3 "$WORK/flo.db" "UPDATE users SET pin_hash = '$PIN_HASH' WHERE id = '$UID_ROW';"
  printf '%s' "$UID_ROW" > "$WORK/mvp-user-id"
  # The MVP Go sqlite driver has no fts5 module; the 1y DB has FTS5 search
  # triggers on orders, customers and audit_log that fail every insert.
  # Drop those triggers on the copy only (the MVP never uses the FTS index).
  FTS_TRIGGERS="$(sqlite3 "$WORK/flo.db" "SELECT name FROM sqlite_master WHERE type='trigger' AND sql LIKE '%_fts%';")"
  FTS_DROPPED=0
  for t in $FTS_TRIGGERS; do
    sqlite3 "$WORK/flo.db" "DROP TRIGGER \"$t\";"
    FTS_DROPPED=$((FTS_DROPPED + 1))
  done
  printf '%s' "$FTS_DROPPED" > "$WORK/mvp-fts-triggers-dropped"
  if [ "$FTS_DROPPED" != "0" ]; then
    echo "note: dropped $FTS_DROPPED FTS triggers on the MVP DB copy (Go sqlite driver has no fts5)" >&2
  fi
  export BENCH_MVP_ROOT="$ROOT"
  export BENCH_DISPLAY="$DISPLAY_NUM"
  export BENCH_FLOW_RUN_DIR="$WORK"
  export BENCH_FLOW_OUT="$WORK/flow.json"
  export FLO_DB="$WORK/flo.db"
  export FLO_TICKET_DIR="$WORK/tickets"
  export SOAK_MINUTES="$MINUTES"
  export SOAK_OUT="$RUNS_JSON"
  export SOAK_READY_FILE="$READY_FILE"
  export SOAK_MVP_USER_ID_FILE="$WORK/mvp-user-id"
  export GDK_BACKEND=x11
  export NO_AT_BRIDGE=1

  printf '%s' "$UNIT" > "$WORK/unit"
  start_sampler mvp --app-exe "$ROOT/app/.nsgo/"
  systemd-run --user --scope -q --unit="$UNIT" \
    -p MemoryMax=3G -p MemorySwapMax=0 -- \
    timeout "$(( ${MINUTES%.*} * 60 + 480 ))" python3 "$HERE/drive-mvp.py" \
    > "$WORK/drive.log" 2>&1 &
  DRIVE_PID=$!
  DEADLINE=$(( $(date +%s) + ${MINUTES%.*} * 60 + 520 ))
  while kill -0 "$DRIVE_PID" 2>/dev/null; do
    if [ "$(date +%s)" -ge "$DEADLINE" ]; then
      echo "mvp driver did not finish in time" >&2
      break
    fi
    sleep 2
  done
  if [ ! -f "$RUNS_JSON" ]; then
    echo '{"app":"mvp","loops":0,"errors":1,"error_samples":["drive did not write runs json"],"done":false}' > "$RUNS_JSON"
  fi
fi

# Scope still up before we stop it? A missing scope with errors means the cap killed it.
SCOPE_ALIVE=0
if [ -d "/sys/fs/cgroup/user.slice/user-$(id -u).slice/user@$(id -u).service/app.slice/$UNIT.scope" ]; then
  SCOPE_ALIVE=1
fi
free -m > "$WORK/free-after.txt"

# Stop the sampler so it writes its final sample while the app is still up.
if [ -n "$SAMP_PID" ] && kill -0 "$SAMP_PID" 2>/dev/null; then
  kill -TERM "$SAMP_PID" 2>/dev/null || true
  wait "$SAMP_PID" 2>/dev/null || true
fi
SAMP_PID=""
systemctl --user stop "$UNIT.scope" 2>/dev/null || true
for p in /proc/[0-9]*; do
  pid="${p#/proc/}"
  [ "$pid" = "$$" ] && continue
  if ls -l "$p/fd" 2>/dev/null | grep -q "$WORK/flo.db"; then
    kill -TERM "$pid" 2>/dev/null || true
  fi
done
sleep 0.5
kill "$XVFB_PID" 2>/dev/null || true

cp "$WORK/mem.csv" "$RESULTS/soak-$APP-$DB_LABEL.csv"
python3 - "$WORK" "$RUNS_JSON" "$RESULTS/soak-$APP-$DB_LABEL.json" "$DB" "$APP" "$MINUTES" "$DB_LABEL" "$SCOPE_ALIVE" <<'PY'
import json, os, sys
work, runs_path, out_path, db, app, minutes, label, alive = sys.argv[1:9]
try:
    data = json.load(open(runs_path))
except Exception as e:
    data = {"app": app, "loops": 0, "errors": 1, "error_samples": [f"no runs json: {e}"], "done": False}

def free_mb(path):
    try:
        lines = open(path).read().splitlines()
        mem = next(l for l in lines if l.startswith("Mem:"))
        swap = next(l for l in lines if l.startswith("Swap:"))
        m = mem.split()[1:]
        s = swap.split()[1:]
        return {"total": int(m[0]), "used": int(m[1]), "available": int(m[-1]), "swap_used": int(s[1])}
    except Exception:
        return None

fts_path = os.path.join(work, "mvp-fts-triggers-dropped")
fts_dropped = None
if app == "mvp" and os.path.exists(fts_path):
    try:
        fts_dropped = int(open(fts_path).read().strip())
    except ValueError:
        fts_dropped = None
note_path = os.path.join(work, "db-note")
note = open(note_path).read().strip() if os.path.exists(note_path) else None
adjustments = [a for a in (
    f"dropped {fts_dropped} FTS triggers on the copy (Go sqlite driver has no fts5)" if fts_dropped else None,
    note,
) if a]

data.update({
    "db": os.path.abspath(db),
    "db_adjustment": "; ".join(adjustments) if adjustments else None,
    "db_label": label,
    "minutes_planned": float(minutes),
    "csv": f"bench/results/soak-{app}-{label}.csv",
    "free_before_mb": free_mb(os.path.join(work, "free-before.txt")),
    "free_after_mb": free_mb(os.path.join(work, "free-after.txt")),
    "scope_alive_at_end": alive == "1",
    "capped": alive != "1" and not data.get("done", False),
})
json.dump(data, open(out_path, "w"), indent=2)
open(out_path, "a").write("\n")
print(f"soak {app} {label}: loops={data.get('loops')} errors={data.get('errors')} capped={data['capped']}")
PY
echo "wrote $RESULTS/soak-$APP-$DB_LABEL.csv"
