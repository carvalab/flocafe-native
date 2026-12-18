#!/usr/bin/env python3
"""Drive the NSGo TSX MVP flow over `nsgo mcp` on a dev build.

The release binary has no automation agent (`nsgo dev -automation` is
dev-only), so this flow is measured on the dev build the lead asked to use
for the automation probe. Steps: open table, add 10 items, pay (cash).
Writes JSON {steps, total_ms, ok} to BENCH_FLOW_OUT.
"""
import json
import os
import queue
import subprocess
import sys
import threading
import time

ROOT = os.environ.get("BENCH_MVP_ROOT") or os.path.abspath(os.path.join(os.path.dirname(__file__), "..", ".."))
APP_DIR = os.path.join(ROOT, "app")
RUN_DIR = os.environ.get("BENCH_FLOW_RUN_DIR") or os.path.join(ROOT, "bench/data/flow-run")
OUT = os.environ.get("BENCH_FLOW_OUT") or os.path.join(ROOT, "bench/results/mvp-dev-flow-run.json")
DISPLAY = os.environ.get("BENCH_DISPLAY", ":82")


class Mcp:
    def __init__(self):
        env = dict(os.environ)
        env.update(
            DISPLAY=DISPLAY,
            GDK_BACKEND="x11",
            FLO_DB=os.path.join(RUN_DIR, "flo.db"),
            FLO_TICKET_DIR=os.path.join(RUN_DIR, "tickets"),
            NO_AT_BRIDGE="1",
        )
        os.makedirs(os.path.join(RUN_DIR, "tickets"), exist_ok=True)
        self.err = open(os.path.join(RUN_DIR, "mcp.err"), "w")
        self.p = subprocess.Popen(
            ["go", "tool", "nsgo", "mcp"],
            cwd=APP_DIR,
            env=env,
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=self.err,
            text=True,
            bufsize=1,
        )
        self.q = queue.Queue()
        threading.Thread(target=self._read, daemon=True).start()
        self.next_id = 0
        self.rpc(
            "initialize",
            {
                "protocolVersion": "2025-06-18",
                "capabilities": {},
                "clientInfo": {"name": "bench-mvp-flow", "version": "1"},
            },
            timeout=180,
        )
        self.send({"jsonrpc": "2.0", "method": "notifications/initialized", "params": {}})

    def _read(self):
        for line in self.p.stdout:
            try:
                self.q.put(json.loads(line))
            except Exception:
                pass
        self.q.put(None)

    def send(self, obj):
        self.p.stdin.write(json.dumps(obj) + "\n")
        self.p.stdin.flush()

    def rpc(self, method, params, timeout=120):
        self.next_id += 1
        mid = self.next_id
        self.send({"jsonrpc": "2.0", "id": mid, "method": method, "params": params})
        deadline = time.time() + timeout
        while True:
            left = deadline - time.time()
            if left <= 0:
                raise TimeoutError(f"{method} timed out")
            msg = self.q.get(timeout=left)
            if msg is None:
                raise RuntimeError(f"nsgo mcp exited during {method}")
            if msg.get("id") == mid:
                if "error" in msg:
                    raise RuntimeError(f"{method}: {msg['error']}")
                return msg["result"]

    def call(self, name, args=None, timeout=120):
        res = self.rpc("tools/call", {"name": name, "arguments": args or {}}, timeout=timeout)
        text = "\n".join(c.get("text", "") for c in res.get("content", []) if c.get("type") == "text")
        if res.get("isError"):
            raise RuntimeError(f"{name}: {text}")
        return text

    def close(self):
        try:
            self.p.terminate()
            self.p.wait(timeout=10)
        except Exception:
            try:
                self.p.kill()
            except Exception:
                pass
        self.err.close()


def main():
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    src_db = os.environ.get("FLO_SRC_DB")
    if src_db:
        import shutil

        shutil.copyfile(src_db, os.path.join(RUN_DIR, "flo.db"))
        for suffix in ("-wal", "-shm"):
            try:
                os.remove(os.path.join(RUN_DIR, "flo.db" + suffix))
            except FileNotFoundError:
                pass
    steps = {}
    ok = False
    error = None
    total = None
    mc = None
    flow_start = None
    try:
        mc = Mcp()
        # Wait for the Tables screen before timing the flow.
        mc.call("wait", {"selector": "id:table-1", "timeout_ms": 60000})
        flow_start = time.time()

        # 1. Open the table.
        t = time.time()
        mc.call("press", {"selector": "id:table-1"})
        mc.call("wait", {"selector": "id:pay", "timeout_ms": 10000})
        steps["open_table_ms"] = (time.time() - t) * 1000

        # 2. Add 10 units of the first product; confirm each by its qty text.
        snap = mc.call("snapshot", {})
        pid = None
        for line in snap.splitlines():
            if "id=product-" in line:
                pid = line.split("id=product-", 1)[1].split()[0]
                break
        if not pid:
            raise RuntimeError("no product id in POS snapshot:\n" + snap[:1000])
        t = time.time()
        for i in range(1, 11):
            mc.call("press", {"selector": f"id:product-{pid}"})
            # Verify the quantity text shows i.
            found = mc.call("find", {"selector": f"id:qty-{pid}"})
            if f'"{i}"' not in found and f" {i}" not in found:
                raise RuntimeError(f"qty did not reach {i}: {found[:300]}")
        steps["add_10_items_ms"] = (time.time() - t) * 1000

        # 3. Pay: open cash screen, type tendered, confirm, wait for Paid screen.
        t = time.time()
        mc.call("press", {"selector": "id:pay"})
        mc.call("wait", {"selector": "id:tendered", "timeout_ms": 10000})
        steps["pay_open_ms"] = (time.time() - t) * 1000
        t2 = time.time()
        mc.call("type", {"selector": "id:tendered", "text": "100000", "clear": True})
        mc.call("wait", {"selector": "id:change", "timeout_ms": 10000})
        mc.call("wait", {"selector": "id:complete-payment", "timeout_ms": 10000})
        steps["pay_fill_ms"] = (time.time() - t2) * 1000
        t3 = time.time()
        mc.call("press", {"selector": "id:complete-payment"})
        mc.call("wait", {"selector": "id:paid-total", "timeout_ms": 60000})
        steps["pay_confirm_ms"] = (time.time() - t3) * 1000
        steps["pay_ms"] = (time.time() - t) * 1000
        total = (time.time() - flow_start) * 1000
        steps["total_ms"] = total
        ok = True
    except Exception as e:
        error = str(e)
        if flow_start is not None:
            total = (time.time() - flow_start) * 1000
    finally:
        if mc:
            mc.close()

    out = {
        "ok": ok,
        "steps": {k: round(v, 2) for k, v in steps.items()},
        "total_ms": round(total, 2) if total is not None else None,
        "error": error,
        "display": DISPLAY,
    }
    with open(OUT, "w") as f:
        json.dump(out, f, indent=2)
    print(json.dumps(out))
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
