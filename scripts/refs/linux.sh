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

# Native control crops for the D5 specimen sheet: libadwaita's own widgets in
# the same states and crop sizes as app/specimen.ts, saved as
# $out/<scheme>/native-<part>-<state>.png (scripts/refs/gtk-controls.c). The
# demo app has no page that shows one control per state, so its toolkit is
# rendered directly by the same libadwaita stylesheet. Skipped, with a note,
# where cc or the libadwaita headers are missing.
cc_bin=$(command -v cc || command -v gcc || true)
if [ -n "$cc_bin" ] && pkg-config --exists libadwaita-1; then
  "$cc_bin" -O1 $(pkg-config --cflags libadwaita-1) scripts/refs/gtk-controls.c $(pkg-config --libs libadwaita-1) -o /tmp/gtk-controls
  GTK_THEME=Adwaita ADW_DEBUG_COLOR_SCHEME=prefer-light GDK_BACKEND=x11 GSK_RENDERER=cairo /tmp/gtk-controls "$out/light"
  GTK_THEME=Adwaita:dark ADW_DEBUG_COLOR_SCHEME=prefer-dark GDK_BACKEND=x11 GSK_RENDERER=cairo /tmp/gtk-controls "$out/dark"
else
  echo "linux.sh: no cc or libadwaita-1 headers; skipped native-<part>-<state> crops" >&2
fi
ls -l "$out"/light "$out"/dark
