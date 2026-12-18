#!/usr/bin/env python3
"""Add one CI gallery iteration to the GitHub Pages site and mark what changed.

Usage: gallery-site.py <artifacts-dir> <site-dir> <id> <sha> <run-url> <title> [refs-dir]

<artifacts-dir> holds the gallery-<os> artifacts (any depth); every PNG sits in
.../<os>/<light|dark>/<Screen>.png. <Screen> is a plain stem or an A2 stem
<Screen>@<WxH>-<scale>-<state>. <refs-dir>, when given, holds the refs-<os>
artifacts in the same .../<os>/<light|dark>/<App>.png layout (screenshots of
each OS's own apps). The site keeps the newest KEEP iterations, each in
<site>/<id>/: index.html, compare.html (our Settings, Pos and Orders next to
the reference app in the same scheme), pair/<os>-<stem>.jpg (light and dark),
compare/<os>-<scheme>-<Screen>.jpg (ours and reference), plus iterations.json
and a root index.html.
"""
import datetime, json, pathlib, shutil, sys
from PIL import Image

KEEP = 10  # about 30 MB per iteration with the A2 matrix; GitHub Pages caps a site at 1 GB
OSES = ("macos", "windows", "linux")
SIG = (48, 30)  # small grayscale print of each screenshot, to compare iterations
COMPARE_SCREENS = ("Settings", "Pos", "Orders")
# The reference app shown next to our screens for each OS; any other ref app on
# that OS is listed below it.
PRIMARY_REF = {"macos": "SystemSettings", "windows": "Settings", "linux": "AdwaitaDemo"}

COMPARE_HTML = """<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>FloCafe native: next to each OS's own apps</title>
<style>
:root{color-scheme:light dark}
body{margin:0;font:15px -apple-system,system-ui,"Segoe UI",sans-serif;background:#f4f4f5;color:#111}
@media(prefers-color-scheme:dark){body{background:#18181b;color:#eee}figure{background:#27272a!important}}
header{position:sticky;top:0;background:inherit;padding:10px 12px;border-bottom:1px solid #8884;z-index:1}
h1{font-size:16px;margin:0 8px 0 0;display:inline}
h2{font-size:15px;margin:16px 12px 0}
h3{font-size:13px;margin:12px 12px 0;opacity:.8}
a{color:#0a6ad6}
main{padding:0 12px 12px}
.row{display:grid;grid-template-columns:repeat(auto-fill,minmax(min(100%,620px),1fr));gap:12px;margin-top:8px}
figure{margin:0;background:#fff;border-radius:10px;padding:8px}
figcaption{font-size:13px;opacity:.8;margin-bottom:6px}
img{width:100%;height:auto;display:block;border-radius:6px}
.note{padding:0 12px;font-size:13px;opacity:.8}
</style></head><body>
<header><h1><a href="../">All iterations</a></h1> · <a href="index.html">Screens of this iteration</a></header>
<p class="note" id="info">Loading…</p>
<main id="g"></main>
<script>
const $=id=>document.getElementById(id);
window.onerror=m=>{$("info").textContent="Error: "+m};
fetch("compare.json").then(r=>r.json()).then(c=>{
 const esc=s=>String(s).replace(/[&<>"]/g,x=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[x]));
 $("info").textContent="Each image is ours on the left and the OS's own app on the right, in the same scheme ("+c.targets.join(", ")+"). Reference apps of each OS at 1366x768.";
 let h="";
 for(const o of c.oses){
  h+=`<h2>${esc(o)}</h2>`;
  for(const sc of ["light","dark"]){
   const es=c.entries.filter(e=>e.os===o&&e.scheme===sc);
   if(es.length){h+=`<h3>${esc(o)} · ${esc(sc)}</h3><div class="row">`;
    for(const e of es)h+=`<figure><figcaption>ours ${esc(e.stem)} · ${esc(e.ref)} reference</figcaption>`+
      `<a href="${esc(e.src)}"><img loading="lazy" src="${esc(e.src)}" alt="${esc(e.screen)} on ${esc(o)}, ${esc(sc)}: ours left, ${esc(e.ref)} right"></a></figure>`;
    h+="</div>"}
   const xs=c.extra.filter(e=>e.os===o&&e.scheme===sc);
   if(xs.length){h+=`<h3>Other reference apps · ${esc(o)} · ${esc(sc)}</h3><div class="row">`;
    for(const e of xs)h+=`<figure><figcaption>${esc(e.app)}</figcaption><img loading="lazy" src="${esc(e.src)}" alt="${esc(e.app)} on ${esc(o)}, ${esc(sc)}"></figure>`;
    h+="</div>"}
  }
 }
 if(c.missing.length)h+=`<h3>Missing in this iteration</h3><p class="note">`+
  c.missing.map(m=>esc(m.os+" "+m.scheme+" "+m.screen+": "+m.reason)).join("<br>")+"</p>";
 $("g").innerHTML=h;
}).catch(e=>{$("info").textContent="Could not load: "+e});
</script></body></html>
"""


def collect(root):
    shots = {}
    for p in pathlib.Path(root).rglob("*.png"):
        scheme, os_ = p.parent.name, p.parent.parent.name
        if scheme in ("light", "dark") and os_ in OSES:
            shots[(os_, scheme, p.stem)] = p
    return shots


def sig(img):
    return list(img.convert("L").resize(SIG).tobytes())


def changed(a, b):
    # a screen new in this iteration (no print before) is not a change; mean absolute difference over the print; > 2 of 255 is a real change, not JPEG or AA noise
    return a is not None and sum(abs(x - y) for x, y in zip(a, b)) / len(a) > 2


def screen_of(stem):
    # A2 stems look like <Screen>@<WxH>-<scale>-<state>; plain stems are the screen name
    return stem.partition("@")[0]


def pick_stem(stems, screen):
    cands = [s for s in stems if screen_of(s) == screen]
    if not cands:
        return None
    # prefer the reference size 1366x768 at scale 1, then the first stem (dense before empty/long)
    return min(cands, key=lambda s: (not s.startswith(screen + "@1366x768-1-"), s))


def side_by_side(a, b, height=720):
    a, b = a.copy(), b.copy()
    a.thumbnail((2000, height))
    b.thumbnail((2000, height))
    pair = Image.new("RGB", (a.width + b.width + 8, max(a.height, b.height)), (128, 128, 128))
    pair.paste(a, (0, 0))
    pair.paste(b, (a.width + 8, 0))
    return pair


def write_compare(out, shots, names, refs_dir):
    refshots = collect(refs_dir) if refs_dir and pathlib.Path(refs_dir).exists() else {}
    refs = {}
    for (o, c, stem), p in refshots.items():
        refs.setdefault((o, c), {})[stem] = p
    compare = {"targets": list(COMPARE_SCREENS), "oses": [], "entries": [], "extra": [], "missing": []}
    for o in OSES:
        if not any(k[0] == o for k in shots):
            continue
        compare["oses"].append(o)
        for c in ("light", "dark"):
            refmap = refs.get((o, c), {})
            primary = PRIMARY_REF.get(o)
            ref_stem = primary if primary in refmap else (sorted(refmap)[0] if refmap else None)
            for s in COMPARE_SCREENS:
                stem = pick_stem(names, s)
                ours = shots.get((o, c, stem)) if stem else None
                ref = refmap.get(ref_stem) if ref_stem else None
                if not ours or not ref:
                    why = "no reference screenshot" if not ref else f"no {s} screenshot"
                    compare["missing"].append({"os": o, "scheme": c, "screen": s, "reason": why})
                    continue
                img = side_by_side(Image.open(ours).convert("RGB"), Image.open(ref).convert("RGB"))
                fname = f"{o}-{c}-{s}.jpg"
                img.save(out / "compare" / fname, quality=72)
                compare["entries"].append({"os": o, "scheme": c, "screen": s, "stem": stem,
                                           "ref": ref_stem, "src": "compare/" + fname})
            for rs in sorted(refmap):
                if rs == ref_stem:
                    continue
                img = Image.open(refmap[rs]).convert("RGB")
                img.thumbnail((900, 900))
                fname = f"{o}-{c}-{rs}.jpg"
                img.save(out / "compare" / fname, quality=72)
                compare["extra"].append({"os": o, "scheme": c, "app": rs, "src": "compare/" + fname})
    (out / "compare.json").write_text(json.dumps(compare))
    (out / "compare.html").write_text(COMPARE_HTML)
    return compare


def main(art, site, it, sha, run_url, title, refs_dir=None):
    site = pathlib.Path(site)
    shots = collect(art)
    if not shots:
        sys.exit("gallery-site: no screenshots under " + art)
    out = site / it
    shutil.rmtree(out, ignore_errors=True)
    (out / "pair").mkdir(parents=True)
    (out / "compare").mkdir()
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
    compare = write_compare(out, shots, names, refs_dir)
    iters.insert(0, {k: meta[k] for k in ("id", "sha", "run", "title", "date")} |
                 {"changed": len(diff) if prev else None, "screens": len(names)})
    for old in iters[KEEP:]:
        shutil.rmtree(site / old["id"], ignore_errors=True)
    iters = iters[:KEEP]
    index_path.write_text(json.dumps(iters, indent=1))
    shutil.copy(pathlib.Path(__file__).with_name("gallery-index.html"), site / "index.html")
    (site / ".nojekyll").write_text("")
    print(f"gallery-site: {it}: {len(names)} screens x {len(oses)} OS, "
          f"{len(diff) if prev else 'n/a'} changed since {meta['previous']}, "
          f"compare {len(compare['entries'])} pairs, {len(compare['missing'])} missing")


if __name__ == "__main__":
    if len(sys.argv) not in (7, 8):
        sys.exit(__doc__)
    main(*sys.argv[1:])
