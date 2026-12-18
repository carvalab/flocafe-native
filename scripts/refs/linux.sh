#!/usr/bin/env bash
# Reference screenshots of GNOME's own apps at 1366x768, light and dark.
# Run under: xvfb-run -a -s "-screen 0 1366x768x24" dbus-run-session -- bash scripts/refs/linux.sh
# Ubuntu 24.04 ships /usr/bin/adwaita-1-demo in libadwaita-1-examples
# (https://packages.ubuntu.com/noble/amd64/libadwaita-1-examples/filelist).
# libadwaita reads the color scheme from ADW_DEBUG_COLOR_SCHEME=default|prefer-light|prefer-dark
# (libadwaita 1.5.0 src/adw-settings.c:93-106, https://github.com/GNOME/libadwaita/blob/1.5.0/src/adw-settings.c).
# GNOME Settings (gnome-control-center) is captured when it is installed; the
# nsgo ci-linux image does not install it.
set -euo pipefail
out="${REF_OUT:-scripts/refs/out}/linux"
demo="${ADWAITA_DEMO:-adwaita-1-demo}"
command -v "$demo" >/dev/null || { echo "linux.sh: $demo is not installed" >&2; exit 1; }
command -v xdotool >/dev/null || { echo "linux.sh: xdotool is not installed" >&2; exit 1; }
command -v import >/dev/null || { echo "linux.sh: ImageMagick import is not installed" >&2; exit 1; }
mkdir -p "$out/light" "$out/dark"

capture() { # scheme AppName outfile command...
  local scheme=$1 app=$2 file=$3; shift 3
  local theme="Adwaita" color="prefer-light"
  if [ "$scheme" = dark ]; then theme="Adwaita:dark"; color="prefer-dark"; fi
  env GTK_THEME="$theme" ADW_DEBUG_COLOR_SCHEME="$color" GDK_BACKEND=x11 GSK_RENDERER=cairo "$@" >/dev/null 2>&1 &
  local pid=$! wid
  wid=$(timeout 30 xdotool search --sync --onlyvisible --pid "$pid" 2>/dev/null | head -n1) || {
    echo "linux.sh: $app opened no window" >&2
    kill "$pid" 2>/dev/null || true
    return 1
  }
  timeout 10 xdotool windowsize "$wid" 1366 768
  timeout 10 xdotool windowmove "$wid" 0 0
  sleep 2
  import -window root "$file"
  test -s "$file"
  kill "$pid" 2>/dev/null || true
  wait "$pid" 2>/dev/null || true
}

capture light AdwaitaDemo "$out/light/AdwaitaDemo.png" "$demo"
capture dark AdwaitaDemo "$out/dark/AdwaitaDemo.png" "$demo"
if command -v gnome-control-center >/dev/null; then
  capture light GnomeSettings "$out/light/GnomeSettings.png" gnome-control-center
  capture dark GnomeSettings "$out/dark/GnomeSettings.png" gnome-control-center
fi
ls -l "$out"/light "$out"/dark
