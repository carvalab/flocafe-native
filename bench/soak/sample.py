#!/usr/bin/env python3
"""Memory sampler for the soak: every 30 s, sum PSS/RSS/swap over the app's
processes and read the systemd scope's memory.current and memory.peak.

Electron: every process in the scope is the app.
MVP: the app is the dev binary under <worktree>/app/.nsgo/; the mcp/dev tooling
in the same scope is not counted in PSS, only in the scope totals.

Stops on SIGTERM and writes one last sample.
"""
import argparse
import csv
import os
import signal
import sys
import time

FIELDS = [
    "ts_iso",
    "ts_epoch",
    "elapsed_s",
    "shift_s",
    "pss_kb",
    "rss_kb",
    "swap_kb",
    "processes",
    "scope_mem_current_bytes",
    "scope_mem_peak_bytes",
    "scope_procs",
]


def scope_dir(unit):
    uid = os.getuid()
    return (
        f"/sys/fs/cgroup/user.slice/user-{uid}.slice/user@{uid}.service/"
        f"app.slice/{unit}.scope"
    )


def read_int(path):
    try:
        with open(path) as f:
            return int(f.read().strip())
    except (OSError, ValueError):
        return None


def scope_procs(sdir):
    try:
        with open(os.path.join(sdir, "cgroup.procs")) as f:
            return [int(x) for x in f.read().split() if x.strip().isdigit()]
    except OSError:
        return []


def read_children(pid):
    try:
        with open(f"/proc/{pid}/task/{pid}/children") as f:
            return [int(x) for x in f.read().split() if x.isdigit()]
    except OSError:
        return []


def descendants(root, seen):
    out = []
    for c in read_children(root):
        if c in seen or not os.path.exists(f"/proc/{c}"):
            continue
        seen.add(c)
        out.append(c)
        out.extend(descendants(c, seen))
    return out


def proc_mem(pid):
    """(pss_kb, rss_kb, swap_kb) from /proc/<pid>/smaps_rollup."""
    try:
        with open(f"/proc/{pid}/smaps_rollup") as f:
            text = f.read()
    except OSError:
        return None
    vals = {}
    for line in text.splitlines():
        k, _, rest = line.partition(":")
        if k in ("Pss", "Rss", "Swap"):
            parts = rest.split()
            if parts and parts[0].isdigit():
                vals[k] = int(parts[0])
    return vals.get("Pss", 0), vals.get("Rss", 0), vals.get("Swap", 0)


def app_pids(args, procs):
    if args.app == "electron":
        return procs
    selected = []
    for pid in procs:
        try:
            exe = os.readlink(f"/proc/{pid}/exe")
        except OSError:
            continue
        if exe.startswith(args.app_exe):
            selected.append(pid)
    seen = set(selected)
    for pid in list(selected):
        selected.extend(descendants(pid, seen))
    return sorted(set(selected))


def current_unit(args):
    if args.unit_file:
        try:
            with open(args.unit_file) as f:
                unit = f.read().strip()
            if unit:
                return unit
        except OSError:
            pass
    return args.unit


def sample(args, t0, writer, stop):
    now = time.time()
    sd = scope_dir(current_unit(args))
    procs = scope_procs(sd)
    pids = app_pids(args, procs)
    pss = rss = swap = 0
    seen = 0
    for pid in pids:
        mem = proc_mem(pid)
        if mem is None:
            continue
        seen += 1
        pss += mem[0]
        rss += mem[1]
        swap += mem[2]
    ready = None
    if args.ready_file:
        try:
            with open(args.ready_file) as f:
                ready = float(f.read().strip()) / 1000.0
        except (OSError, ValueError):
            ready = None
    row = {
        "ts_iso": time.strftime("%Y-%m-%dT%H:%M:%S%z", time.localtime(now)),
        "ts_epoch": f"{now:.3f}",
        "elapsed_s": f"{now - t0:.1f}",
        "shift_s": f"{now - ready:.1f}" if ready else "",
        "pss_kb": pss if seen else "",
        "rss_kb": rss if seen else "",
        "swap_kb": swap if seen else "",
        "processes": seen,
        "scope_mem_current_bytes": read_int(os.path.join(sd, "memory.current")) or "",
        "scope_mem_peak_bytes": read_int(os.path.join(sd, "memory.peak")) or "",
        "scope_procs": len(procs),
    }
    writer.writerow([row[f] for f in FIELDS])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--unit", default="")
    ap.add_argument("--unit-file", default="")
    ap.add_argument("--app", required=True, choices=["electron", "mvp"])
    ap.add_argument("--app-exe", default="")
    ap.add_argument("--out", required=True)
    ap.add_argument("--ready-file", default="")
    ap.add_argument("--interval", type=float, default=30)
    ap.add_argument("--start-epoch", type=float, default=0)
    args = ap.parse_args()
    t0 = args.start_epoch or time.time()

    stop = {"flag": False}

    def on_signal(signum, frame):
        stop["flag"] = True

    signal.signal(signal.SIGTERM, on_signal)
    signal.signal(signal.SIGINT, on_signal)

    os.makedirs(os.path.dirname(os.path.abspath(args.out)), exist_ok=True)
    with open(args.out, "w", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(FIELDS)
        # Boot sample at app start, then every interval from the ready instant.
        sample(args, t0, writer, stop)
        f.flush()
        next_at = time.time() + args.interval
        ready_seen = False
        while not stop["flag"]:
            now = time.time()
            if not ready_seen and args.ready_file and os.path.exists(args.ready_file):
                try:
                    ready = float(open(args.ready_file).read().strip()) / 1000.0
                except (OSError, ValueError):
                    ready = None
                if ready:
                    ready_seen = True
                    sample(args, t0, writer, stop)
                    f.flush()
                    next_at = ready + args.interval
                    continue
            if now >= next_at:
                sample(args, t0, writer, stop)
                f.flush()
                while next_at <= now:
                    next_at += args.interval
                continue
            time.sleep(min(0.25, max(0.01, next_at - now)))
        # Final sample when the scope is still up (drops out after an OOM kill).
        if os.path.isdir(scope_dir(current_unit(args))):
            sample(args, t0, writer, stop)
            f.flush()
    return 0


if __name__ == "__main__":
    sys.exit(main())
