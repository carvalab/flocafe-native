#!/usr/bin/env python3
"""Scripted shift for the NSGo MVP: for the given minutes, loop
[open a table, sell 3-5 items, pay cash, order history, dashboard, back to POS].

Drives the app over `go tool nsgo mcp` (the means bench/mvp/flow-dev.py uses;
the release binary has no automation agent). Signs in once with the PIN set on
the DB copy, writes the ready epoch to SOAK_READY_FILE, and writes
{loops, errors, ...} to SOAK_OUT after every loop.
"""
import importlib.util
import json
import os
import sys
import time

sys.dont_write_bytecode = True

HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", ".."))
MINUTES = float(os.environ.get("SOAK_MINUTES", "3"))
OUT = os.environ.get("SOAK_OUT", os.path.join(ROOT, "bench/data/soak-mvp.json"))
READY_FILE = os.environ.get("SOAK_READY_FILE", "")
USER_FILE = os.environ.get("SOAK_MVP_USER_ID_FILE", "")

# flow-dev.py reads BENCH_FLOW_RUN_DIR and BENCH_DISPLAY at import time.
spec = importlib.util.spec_from_file_location("flow_dev", os.path.join(ROOT, "bench/mvp/flow-dev.py"))
flow_dev = importlib.util.module_from_spec(spec)
spec.loader.exec_module(flow_dev)
Mcp = flow_dev.Mcp


def load_uid():
    if USER_FILE:
        with open(USER_FILE) as f:
            return f.read().strip()
    return "f6b9ae83-0e5e-49aa-acf9-d867be72185f"


def save(out):
    tmp = OUT + ".tmp"
    with open(tmp, "w") as f:
        json.dump(out, f, indent=2)
        f.write("\n")
    os.replace(tmp, OUT)


def wait_screen(mc, nav_id, screen_id, timeout_s=6.0):
    """Poll the snapshot until the nav item is selected and the screen (or the
    ComingSoon placeholder) is mounted."""
    deadline = time.time() + timeout_s
    selected = "id=" + nav_id + " selected"
    expected = "id=" + screen_id
    while time.time() < deadline:
        try:
            snap = mc.call("snapshot", {})
        except Exception:
            return False
        if selected in snap and (expected in snap or "id=coming-soon" in snap):
            return True
        time.sleep(0.1)
    return False


def product_ids(mc):
    snap = mc.call("snapshot", {})
    ids = []
    for line in snap.splitlines():
        if "id=product-" in line:
            pid = line.split("id=product-", 1)[1].split()[0]
            if pid not in ids:
                ids.append(pid)
    return ids


def shift(mc, loop):
    # 1. Open table 1 from the Tables screen.
    mc.call("press", {"selector": "id:table-1"})
    mc.call("wait", {"selector": "id:pay", "timeout_ms": 10000})

    # 2. Sell 3 to 5 items: the first product card, one unit per press.
    ids = product_ids(mc)
    if not ids:
        raise RuntimeError("no product ids in POS snapshot")
    want = 3 + (loop % 3)
    for i in range(want):
        mc.call("press", {"selector": f"id:product-{ids[0]}"})
    found = mc.call("find", {"selector": f"id:qty-{ids[0]}"})
    if f'"{want}"' not in found and f" {want}" not in found:
        raise RuntimeError(f"qty did not reach {want}: {found[:200]}")

    # 3. Pay cash.
    mc.call("press", {"selector": "id:pay"})
    mc.call("wait", {"selector": "id:tendered", "timeout_ms": 10000})
    mc.call("type", {"selector": "id:tendered", "text": "100000", "clear": True})
    mc.call("wait", {"selector": "id:change", "timeout_ms": 10000})
    mc.call("press", {"selector": "id:complete-payment"})
    try:
        mc.call("wait", {"selector": "id:paid-total", "timeout_ms": 60000})
    except Exception:
        detail = ""
        try:
            detail = mc.call("find", {"selector": "id:error"})[:200]
        except Exception:
            pass
        raise RuntimeError("payment did not complete" + (f": {detail}" if detail else ""))

    # 4. Order history.
    mc.call("press", {"selector": "id:nav-orders"})
    if not wait_screen(mc, "nav-orders", "orders-screen"):
        raise RuntimeError("orders screen did not open")
    time.sleep(0.3)

    # 5. Dashboard.
    mc.call("press", {"selector": "id:nav-dashboard"})
    if not wait_screen(mc, "nav-dashboard", "dashboard-screen"):
        raise RuntimeError("dashboard screen did not open")
    time.sleep(0.3)

    # 6. Back to POS (the screen mounts at Tables).
    mc.call("press", {"selector": "id:nav-pos"})
    mc.call("wait", {"selector": "id:table-1", "timeout_ms": 15000})


def main():
    out = {
        "app": "mvp",
        "minutes": MINUTES,
        "started_at": time.strftime("%Y-%m-%dT%H:%M:%S%z"),
        "started_epoch": int(time.time() * 1000),
        "loops": 0,
        "errors": 0,
        "error_samples": [],
        "done": False,
    }
    save(out)
    mc = None
    try:
        mc = Mcp()
        uid = load_uid()
        mc.call("wait", {"selector": "id:pin-user-" + uid, "timeout_ms": 300000})
        mc.call("press", {"selector": "id:pin-user-" + uid})
        for d in "1234":
            mc.call("press", {"selector": "id:pin-digit-" + d})
        mc.call("press", {"selector": "id:sign-in"})
        mc.call("wait", {"selector": "id:table-1", "timeout_ms": 60000})
        ready_epoch = int(time.time() * 1000)
        out["ready_epoch"] = ready_epoch
        if READY_FILE:
            with open(READY_FILE, "w") as f:
                f.write(str(ready_epoch))
        save(out)

        end_at = ready_epoch / 1000.0 + MINUTES * 60
        loop = 0
        consecutive = 0
        while time.time() < end_at:
            try:
                shift(mc, loop)
                out["loops"] += 1
                consecutive = 0
            except Exception as e:
                out["errors"] += 1
                if len(out["error_samples"]) < 50:
                    out["error_samples"].append(str(e)[:400])
                consecutive += 1
                try:
                    mc.call("press", {"selector": "id:nav-pos"})
                    mc.call("wait", {"selector": "id:table-1", "timeout_ms": 5000})
                except Exception:
                    pass
                if consecutive >= 3 or mc.p.poll() is not None:
                    break
            loop += 1
            out["elapsed_s"] = round(time.time() - out["started_epoch"] / 1000.0)
            save(out)
        out["ended_at"] = time.strftime("%Y-%m-%dT%H:%M:%S%z")
        out["ended_epoch"] = int(time.time() * 1000)
        out["done"] = True
        save(out)
        print(f"mvp soak: loops={out['loops']} errors={out['errors']}")
        return 0
    except Exception as e:
        out["errors"] += 1
        if len(out["error_samples"]) < 50:
            out["error_samples"].append(str(e)[:400])
        out["ended_at"] = time.strftime("%Y-%m-%dT%H:%M:%S%z")
        out["ended_epoch"] = int(time.time() * 1000)
        out["done"] = False
        save(out)
        print(f"mvp soak failed: {e}")
        return 1
    finally:
        if mc:
            mc.close()


if __name__ == "__main__":
    raise SystemExit(main())
