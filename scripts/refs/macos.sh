#!/usr/bin/env bash
# Reference screenshots of macOS's own apps (System Settings, Finder) at
# 1366x768, light and dark, on a hosted macOS runner.
# Hosted runners pre-approve /bin/bash and /usr/bin/osascript for screen
# capture, Accessibility and Apple Events to System Events in the TCC database,
# and pre-approve the runner agent in replayd's ScreenCaptureApprovals.plist so
# the macOS 15+ legacy-capture alert does not fire:
# https://github.com/actions/runner-images/blob/main/images/macos/scripts/build/configure-tccdb-macos.sh
# https://github.com/actions/runner-images/blob/main/images/macos/scripts/tests/System.Tests.ps1
set -euo pipefail
out="${REF_OUT:-scripts/refs/out}/macos"
mkdir -p "$out/light" "$out/dark"
W=1366; H=768; Y=40 # below the menu bar (24-38pt) on the hosted runner

osa() { osascript -e "$1"; }

wait_window() { # process name
  local i
  for i in $(seq 1 30); do
    if [ "$(osa "tell application \"System Events\" to count windows of process \"$1\"" 2>/dev/null || echo 0)" -gt 0 ] 2>/dev/null; then
      return 0
    fi
    sleep 1
  done
  echo "macos.sh: no window for $1" >&2
  return 1
}

place() { # process name
  osa "tell application \"System Events\" to tell process \"$1\" to set frontmost to true"
  osa "tell application \"System Events\" to tell process \"$1\" to tell window 1 to set position to {0, $Y}"
  osa "tell application \"System Events\" to tell process \"$1\" to tell window 1 to set size to {$W, $H}"
}

shot() { # process name scheme App
  place "$1"
  sleep 2
  screencapture -x -R0,$Y,$W,$H "$out/$2/$3.png"
  test -s "$out/$2/$3.png"
}

appearance() { # true = dark, false = light
  osa "tell application \"System Events\" to tell appearance preferences to set dark mode to $1"
  sleep 2
}

open "$HOME"
open -a "System Settings"
wait_window Finder
wait_window "System Settings"

appearance false
shot Finder light Finder
shot "System Settings" light SystemSettings
appearance true
shot Finder dark Finder
shot "System Settings" dark SystemSettings

# Native control crops for the D5 specimen sheet (scripts/refs/macos-controls.swift):
# AppKit's own controls in the same states and crop sizes as app/specimen.ts,
# saved as $out/<scheme>/native-<part>-<state>.png. Built with swiftc on the runner.
swiftc -O scripts/refs/macos-controls.swift -o /tmp/macos-controls
/tmp/macos-controls 0 "$out/light"
/tmp/macos-controls 1 "$out/dark"
ls -l "$out"/light "$out"/dark
