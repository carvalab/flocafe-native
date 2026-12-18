#!/usr/bin/env python3
"""Add one CI gallery iteration to the GitHub Pages site and mark what changed.

Usage: gallery-site.py <artifacts-dir> <site-dir> <id> <sha> <run-url> <title>

<artifacts-dir> holds the gallery-<os> artifacts (any depth); every PNG sits in
.../<os>/<light|dark>/<Screen>.png. The site keeps the newest KEEP iterations,
each in <site>/<id>/, plus iterations.json and a root index.html.
"""
import datetime, json, pathlib, shutil, sys
from PIL import Image, ImageChops

KEEP = 30
OSES = ("macos", "windows", "linux")
SIG = (48, 30)  # small grayscale print of each screenshot, to compare iterations


def collect(art):
    shots = {}
    for p in pathlib.Path(art).rglob("*.png"):
        scheme, os_ = p.parent.name, p.parent.parent.name
        if scheme in ("light", "dark") and os_ in OSES:
            shots[(os_, scheme, p.stem)] = p
    return shots


def sig(img):
    return list(img.convert("L").resize(SIG).tobytes())


def changed(a, b):
    # a screen new in this iteration (no print before) is not a change; mean absolute difference over the print; > 2 of 255 is a real change, not JPEG or AA noise
    return a is not None and sum(abs(x - y) for x, y in zip(a, b)) / len(a) > 2


def main(art, site, it, sha, run_url, title):
    site = pathlib.Path(site)
    shots = collect(art)
    if not shots:
        sys.exit("gallery-site: no screenshots under " + art)
    out = site / it
    shutil.rmtree(out, ignore_errors=True)
    (out / "pair").mkdir(parents=True)
    index_path = site / "iterations.json"
    iters = json.loads(index_path.read_text()) if index_path.exists() else []
    iters = [i for i in iters if i["id"] != it]
    prev = {}
    if iters and (site / iters[0]["id"] / "sigs.json").exists():
        prev = json.loads((site / iters[0]["id"] / "sigs.json").read_text())
    oses = [o for o in OSES if any(k[0] == o for k in shots)]
    names = sorted({k[2] for k in shots})
    sigs, diff = {}, {}
    for n in names:
        for o in oses:
            ims = []
            for c in ("light", "dark"):
                p = shots.get((o, c, n))
                im = Image.open(p).convert("RGB") if p else Image.new("RGB", (640, 400), (200, 0, 0))
                key = f"{o}/{c}/{n}"
                sigs[key] = sig(im)
                if prev and changed(prev.get(key), sigs[key]):
                    diff.setdefault(n, []).append(f"{o} {c}")
                im.thumbnail((900, 900))
                ims.append(im)
            a, b = ims
            pair = Image.new("RGB", (a.width + b.width + 8, max(a.height, b.height)), (128, 128, 128))
            pair.paste(a, (0, 0))
            pair.paste(b, (a.width + 8, 0))
            pair.save(out / "pair" / f"{o}-{n}.jpg", quality=72)
    meta = {"id": it, "sha": sha, "run": run_url, "title": title,
            "date": datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%d %H:%M UTC"),
            "oses": oses, "names": names, "changed": diff if prev else None,
            "previous": iters[0]["id"] if iters else None}
    (out / "sigs.json").write_text(json.dumps(sigs))
    (out / "meta.json").write_text(json.dumps(meta))
    shutil.copy(pathlib.Path(__file__).with_name("gallery-site.html"), out / "index.html")
    iters.insert(0, {k: meta[k] for k in ("id", "sha", "run", "title", "date")} |
                 {"changed": len(diff) if prev else None, "screens": len(names)})
    for old in iters[KEEP:]:
        shutil.rmtree(site / old["id"], ignore_errors=True)
    iters = iters[:KEEP]
    index_path.write_text(json.dumps(iters, indent=1))
    shutil.copy(pathlib.Path(__file__).with_name("gallery-index.html"), site / "index.html")
    (site / ".nojekyll").write_text("")
    print(f"gallery-site: {it}: {len(names)} screens x {len(oses)} OS, "
          f"{len(diff) if prev else 'n/a'} changed since {meta['previous']}")


if __name__ == "__main__":
    if len(sys.argv) != 7:
        sys.exit(__doc__)
    main(*sys.argv[1:])
