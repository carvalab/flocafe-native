#!/usr/bin/env python3
"""NSGo MVP readiness probe: exits 0 when the Tables screen is painted.

The release binary has no automation agent (`nsgo dev -automation` is dev
only), so readiness is read from the Xvfb framebuffer the app draws into:
the "Tables" heading (header band) and the table rows (list band) must both
carry ink. Writes the ready epoch ms to BENCH_READY_FILE.

Pillow's bbox grab returns black on this Xvfb, so take the whole 1280x1024
screenshot and crop in Python.
"""
import os
import sys
import time

from PIL import Image, ImageGrab

DISPLAY = os.environ.get("BENCH_DISPLAY", ":87")
READY_FILE = os.environ.get("BENCH_READY_FILE")
DEADLINE_MS = int(os.environ.get("BENCH_DEADLINE_MS", str(int(time.time() * 1000) + 90000)))

# Fixed Xvfb screen (1280x1024), app window at the top-left with no window
# manager. Bands hold the heading and the first table row.
HEADER = (0, 30, 1280, 150)
LIST = (0, 250, 1280, 450)
HEADER_INK = 1000
LIST_INK = 500


def counts(gray, box):
    hist = gray.crop(box).histogram()
    return sum(hist[:128]), sum(hist[200:])


def drawn(gray, box, min_ink):
    ink, light = counts(gray, box)
    area = (box[2] - box[0]) * (box[3] - box[1])
    return ink >= min_ink and light >= area // 2, ink


deadline = DEADLINE_MS / 1000.0
last_err = None
while True:
    if time.time() > deadline:
        print(f"probe timed out waiting for the Tables screen (last error: {last_err})", file=sys.stderr)
        sys.exit(1)
    time.sleep(0.005)
    try:
        gray = ImageGrab.grab(xdisplay=DISPLAY).convert("L")
    except Exception as e:
        if str(e) != last_err:
            print(f"grab failed: {e}", file=sys.stderr)
            last_err = str(e)
        continue
    hdr_ok, h = drawn(gray, HEADER, HEADER_INK)
    if not hdr_ok:
        continue
    lst_ok, l = drawn(gray, LIST, LIST_INK)
    if lst_ok:
        now = int(time.time() * 1000)
        if READY_FILE:
            with open(READY_FILE, "w") as f:
                f.write(str(now))
        print(f"ready at {now} header_ink={h} list_ink={l}")
        sys.exit(0)
