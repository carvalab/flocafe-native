#!/usr/bin/env python3
"""Build docs/img/soak.svg and bench/results/soak-summary.json from the soak CSVs.

Usage: python3 bench/soak/chart.py [--db-label flo-1y]
Reads bench/results/soak-<app>-<label>.csv and .json for mvp and electron.
Stdlib only.
"""
import argparse
import csv
import json
import os

HERE = os.path.abspath(os.path.dirname(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", ".."))
RESULTS = os.path.join(ROOT, "bench", "results")
OUT_SVG = os.path.join(ROOT, "docs", "img", "soak.svg")
OUT_JSON = os.path.join(RESULTS, "soak-summary.json")

APPS = [
    ("mvp", "MVP (NSGo)", "#2563eb"),
    ("electron", "FloCafe Electron", "#dc2626"),
]


def pick_label(explicit):
    if explicit:
        return explicit
    labels = []
    for name in os.listdir(RESULTS):
        if name.startswith("soak-mvp-") and name.endswith(".csv"):
            labels.append(name[len("soak-mvp-") : -len(".csv")])
    complete = [
        l
        for l in labels
        if os.path.exists(os.path.join(RESULTS, f"soak-electron-{l}.csv"))
    ]
    if not complete:
        raise SystemExit("no soak CSV pair in bench/results")
    return "flo-1y" if "flo-1y" in complete else complete[0]


def num(v):
    try:
        return float(v)
    except (TypeError, ValueError):
        return None


def load_csv(path):
    rows = []
    with open(path, newline="") as f:
        for r in csv.DictReader(f):
            rows.append(
                {
                    "ts_epoch": num(r["ts_epoch"]),
                    "elapsed_s": num(r["elapsed_s"]),
                    "shift_s": num(r["shift_s"]),
                    "pss_mb": (num(r["pss_kb"]) or 0) / 1024 if num(r["pss_kb"]) is not None else None,
                    "processes": int(num(r["processes"]) or 0),
                    "scope_current_mb": (num(r["scope_mem_current_bytes"]) or 0) / 1048576
                    if num(r["scope_mem_current_bytes"]) is not None
                    else None,
                    "scope_peak_mb": (num(r["scope_mem_peak_bytes"]) or 0) / 1048576
                    if num(r["scope_mem_peak_bytes"]) is not None
                    else None,
                    "scope_procs": int(num(r["scope_procs"]) or 0),
                }
            )
    return rows


def slope_per_10min(points):
    """Least-squares slope of MB against minutes, times 10."""
    n = len(points)
    if n < 2:
        return None
    mx = sum(p[0] for p in points) / n
    my = sum(p[1] for p in points) / n
    den = sum((p[0] - mx) ** 2 for p in points)
    if den == 0:
        return None
    num_ = sum((p[0] - mx) * (p[1] - my) for p in points)
    return round((num_ / den) * 10, 2)


def summarize(app, label):
    csv_path = os.path.join(RESULTS, f"soak-{app}-{label}.csv")
    json_path = os.path.join(RESULTS, f"soak-{app}-{label}.json")
    rows = load_csv(csv_path)
    run = json.load(open(json_path)) if os.path.exists(json_path) else {}
    shift = [r for r in rows if r["shift_s"] is not None and r["shift_s"] >= 0 and r["pss_mb"] is not None]
    points = [(r["shift_s"] / 60.0, r["pss_mb"]) for r in shift]
    summary = {
        "csv": os.path.relpath(csv_path, ROOT),
        "samples": len(shift),
        "processes_start": shift[0]["processes"] if shift else None,
        "processes_end": shift[-1]["processes"] if shift else None,
        "scope_procs_end": shift[-1]["scope_procs"] if shift else None,
        "loops": run.get("loops"),
        "errors": run.get("errors"),
        "capped": run.get("capped"),
        "minutes_planned": run.get("minutes_planned", run.get("minutes")),
        "free_before_mb": run.get("free_before_mb"),
        "free_after_mb": run.get("free_after_mb"),
        "start_mb": None,
        "at_5min_mb": None,
        "end_mb": None,
        "peak_mb": None,
        "peak_at_min": None,
        "slope_mb_per_10min": slope_per_10min(points) if points else None,
        "duration_min": round(max(r["shift_s"] for r in shift) / 60.0, 2) if shift else None,
        "scope_peak_mb": max(
            (r["scope_peak_mb"] for r in rows if r["scope_peak_mb"] is not None), default=None
        ),
    }
    if shift:
        summary["start_mb"] = round(points[0][1], 1)
        summary["end_mb"] = round(points[-1][1], 1)
        peak = max(shift, key=lambda r: r["pss_mb"])
        summary["peak_mb"] = round(peak["pss_mb"], 1)
        summary["peak_at_min"] = round(peak["shift_s"] / 60.0, 2)
        if summary["duration_min"] >= 4.5:
            near = min(shift, key=lambda r: abs(r["shift_s"] - 300))
            summary["at_5min_mb"] = round(near["pss_mb"], 1)
    return summary, points


def nice_max_mb(points):
    peak = max((p[1] for p in points), default=100)
    step = 100 if peak > 600 else 50
    return step * (int(peak * 1.08 / step) + 1), step


def svg_chart(label, series, summaries):
    width, height = 920, 460
    ml, mr, mt, mb = 64, 190, 64, 56
    pw, ph = width - ml - mr, height - mt - mb
    all_points = [p for app, _, _ in series for p in summaries[app]["_points"]]
    if not all_points:
        raise SystemExit("no samples to chart")
    max_min = max(1.0, max(p[0] for p in all_points))
    x_max = max(5, int(max_min + 0.99))
    y_max, y_step = nice_max_mb(all_points)

    def xpx(m):
        return ml + (m / x_max) * pw

    def ypx(mb):
        return mt + ph - (mb / y_max) * ph

    total_min = summaries.get("minutes_planned") or x_max
    out = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{width}" height="{height}" viewBox="0 0 {width} {height}" font-family="system-ui, -apple-system, Segoe UI, sans-serif">',
        f'<rect width="{width}" height="{height}" fill="#ffffff"/>',
        f'<text x="{ml}" y="28" font-size="17" font-weight="600" fill="#0f172a">Total PSS over a scripted shift, {total_min:g} min ({label} DB)</text>',
        f'<text x="{ml}" y="46" font-size="12" fill="#64748b">Sum of PSS of every app process, sampled every 30 s; shift starts when the app is signed in at POS.</text>',
    ]
    # horizontal grid and y labels
    for mb in range(0, y_max + 1, y_step):
        y = ypx(mb)
        out.append(
            f'<line x1="{ml}" y1="{y:.1f}" x2="{ml + pw}" y2="{y:.1f}" stroke="#e2e8f0" stroke-width="1"/>'
        )
        out.append(
            f'<text x="{ml - 8}" y="{y + 4:.1f}" font-size="11" text-anchor="end" fill="#64748b">{mb}</text>'
        )
    # vertical grid
    x_step = 5 if x_max >= 20 else 1
    for m in range(0, x_max + 1, x_step):
        x = xpx(m)
        out.append(
            f'<line x1="{x:.1f}" y1="{mt}" x2="{x:.1f}" y2="{mt + ph}" stroke="#f1f5f9" stroke-width="1"/>'
        )
        out.append(
            f'<text x="{x:.1f}" y="{mt + ph + 18}" font-size="11" text-anchor="middle" fill="#64748b">{m}</text>'
        )
    out.append(
        f'<text x="{ml + pw / 2:.1f}" y="{height - 14}" font-size="12" text-anchor="middle" fill="#334155">minutes since sign-in</text>'
    )
    out.append(
        f'<text x="18" y="{mt + ph / 2:.1f}" font-size="12" text-anchor="middle" fill="#334155" transform="rotate(-90 18 {mt + ph / 2:.1f})">total PSS (MB)</text>'
    )
    # lines
    for app, name, color in series:
        pts = summaries[app]["_points"]
        if not pts:
            continue
        d = " ".join(
            f"{'M' if i == 0 else 'L'}{xpx(min(x, x_max)):.1f},{ypx(y):.1f}"
            for i, (x, y) in enumerate(pts)
        )
        out.append(f'<path d="{d}" fill="none" stroke="{color}" stroke-width="2.2" stroke-linejoin="round"/>')
    # legend
    lx = ml + pw + 22
    for i, (app, name, color) in enumerate(series):
        s = summaries[app]
        y = mt + 8 + i * 78
        out.append(f'<line x1="{lx}" y1="{y}" x2="{lx + 22}" y2="{y}" stroke="{color}" stroke-width="3"/>')
        out.append(f'<text x="{lx + 30}" y="{y + 4}" font-size="13" font-weight="600" fill="#0f172a">{name}</text>')
        lines = [
            f"start {s['start_mb']} MB" if s["start_mb"] is not None else "no samples",
            f"end {s['end_mb']} MB" if s["end_mb"] is not None else "",
            f"peak {s['peak_mb']} MB" if s["peak_mb"] is not None else "",
            f"slope {s['slope_mb_per_10min']} MB / 10 min" if s["slope_mb_per_10min"] is not None else "",
            f"loops {s['loops']}, errors {s['errors']}",
            f"{s['processes_end']} processes",
        ]
        for j, text in enumerate([t for t in lines if t]):
            out.append(
                f'<text x="{lx + 30}" y="{y + 20 + j * 15}" font-size="11" fill="#475569">{text}</text>'
            )
    out.append("</svg>")
    return "\n".join(out) + "\n"


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--db-label", default="")
    args = ap.parse_args()
    label = pick_label(args.db_label)
    summaries = {}
    series = []
    for app, name, color in APPS:
        s, points = summarize(app, label)
        s["_points"] = points
        summaries[app] = s
        series.append((app, name, color))
    minutes = summaries["mvp"].get("minutes_planned")
    out = {
        "db_label": label,
        "minutes": minutes,
        "apps": {
            app: {k: v for k, v in summaries[app].items() if k != "_points"} for app, _, _ in series
        },
    }
    with open(OUT_JSON, "w") as f:
        json.dump(out, f, indent=2)
        f.write("\n")
    os.makedirs(os.path.dirname(OUT_SVG), exist_ok=True)
    with open(OUT_SVG, "w") as f:
        f.write(svg_chart(label, series, summaries))
    print(f"wrote {os.path.relpath(OUT_SVG, ROOT)} and {os.path.relpath(OUT_JSON, ROOT)} (db {label})")
    for app, _, _ in series:
        s = summaries[app]
        print(
            f"  {app}: start={s['start_mb']} 5min={s['at_5min_mb']} end={s['end_mb']} "
            f"peak={s['peak_mb']}@{s['peak_at_min']}m slope={s['slope_mb_per_10min']} loops={s['loops']} errors={s['errors']}"
        )


if __name__ == "__main__":
    main()
