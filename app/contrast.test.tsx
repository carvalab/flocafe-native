// Contrast gate for every token pair in app/ui/look.ts that draws text on a
// ground or a non-text UI mark (dots, input borders and the focus ring),
// for every OS in light and dark (docs/ux/a11y.md, WCAG 2.2: 4.5:1 body
// text, 3:1 large text and non-text UI). Failures already known are listed
// in KNOWN with the reason; any new one fails this test.
import { expect, test } from "nsgo/test";
import { looks } from "./ui/look";

type RGBA = { r: number; g: number; b: number; a: number };

function parseUtil(util: string): RGBA | null {
  const named = util.match(/^(?:bg|text|border)-(white|black)(?:\/(\d+))?$/);
  if (named) {
    const v = named[1] === "white" ? 255 : 0;
    const a = named[2] ? Number(named[2]) / 100 : 1;
    return { r: v, g: v, b: v, a };
  }
  const hex = util.match(/^(?:bg|text|border)-\[#([0-9a-fA-F]{6})\](?:\/(\d+))?$/);
  if (!hex) return null;
  const n = parseInt(hex[1], 16);
  const a = hex[2] ? Number(hex[2]) / 100 : 1;
  return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255, a };
}

// color returns the last color utility of prefix ("bg-", "text-", "border-")
// in classes for the scheme. focus selects the focus variant instead of the
// resting one. Dark utilities carry a "dark" variant; other state variants
// (active:, checked:) are skipped for the resting color.
function color(classes: string, scheme: "light" | "dark", prefix: string, focus = false): RGBA | null {
  let light: RGBA | null = null;
  let dark: RGBA | null = null;
  for (const raw of classes.split(/\s+/)) {
    if (raw === "") continue;
    const parts = raw.split(":");
    const util = parts[parts.length - 1];
    if (!util.startsWith(prefix)) continue;
    const variants = parts.slice(0, -1);
    let isDark = false;
    let isFocus = false;
    let skip = false;
    for (const v of variants) {
      if (v === "dark") isDark = true;
      else if (v === "focus") isFocus = true;
      else skip = true;
    }
    if (skip || isFocus !== focus) continue;
    const c = parseUtil(util);
    if (!c) continue;
    if (isDark) dark = c;
    else light = c;
  }
  return scheme === "dark" ? dark ?? light : light;
}

function blend(fg: RGBA, bg: RGBA): RGBA {
  const a = fg.a + bg.a * (1 - fg.a);
  if (a === 0) return { r: 0, g: 0, b: 0, a: 0 };
  const mix = (f: number, b: number) => (f * fg.a + b * bg.a * (1 - fg.a)) / a;
  return { r: mix(fg.r, bg.r), g: mix(fg.g, bg.g), b: mix(fg.b, bg.b), a };
}

function solid(hex: string): RGBA {
  const n = parseInt(hex.slice(1), 16);
  return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255, a: 1 };
}

function channel(v: number): number {
  const c = v / 255;
  return c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
}

function luminance(c: RGBA): number {
  return 0.2126 * channel(c.r) + 0.7152 * channel(c.g) + 0.0722 * channel(c.b);
}

function contrast(a: RGBA, b: RGBA): number {
  const la = luminance(a);
  const lb = luminance(b);
  const hi = Math.max(la, lb);
  const lo = Math.min(la, lb);
  return (hi + 0.05) / (lo + 0.05);
}

function need(classes: string, scheme: "light" | "dark", prefix: string, what: string, focus = false): RGBA {
  const c = color(classes, scheme, prefix, focus);
  if (!c) throw new Error("token has no " + prefix + " color for " + scheme + ": " + what + " in " + JSON.stringify(classes));
  return c;
}

function hex(c: RGBA): string {
  const h = (v: number) => Math.round(Math.max(0, Math.min(255, v))).toString(16).padStart(2, "0");
  return "#" + h(c.r) + h(c.g) + h(c.b);
}

type Pair = { key: string; fg: RGBA; bg: RGBA; min: number };

function pairsFor(os: "macos" | "windows" | "linux", scheme: "light" | "dark"): Pair[] {
  const t = looks[os];
  const page = blend(need(t.page, scheme, "bg-", "page"), { r: 0, g: 0, b: 0, a: 1 });
  const windowBg = blend(need(t.window, scheme, "bg-", "window"), page);
  const sidebar = blend(need(t.sidebar, scheme, "bg-", "sidebar"), windowBg);
  const card = blend(need(t.card, scheme, "bg-", "card"), page);
  const well = blend(need(t.well, scheme, "bg-", "well"), card);
  const surfaces: [string, RGBA][] = [
    ["page", page],
    ["card", card],
    ["well", well],
    ["sidebar", sidebar],
  ];
  const out: Pair[] = [];
  const add = (name: string, fg: RGBA, bg: RGBA, min: number) => {
    out.push({ key: os + " " + scheme + " " + name, fg, bg, min });
  };

  // Body text tokens on every surface.
  for (const [sname, sbg] of surfaces) {
    const tokens: [string, string][] = [
      ["text.primary", t.text.primary],
      ["text.secondary", t.text.secondary],
      ["text.muted", t.text.muted],
      ["text.danger", t.text.danger],
      ["text.success", t.text.success],
      ["text.warning", t.text.warning],
      ["accent.text", t.accent.text],
    ];
    for (const [tname, tc] of tokens) {
      add(tname + " on " + sname, blend(need(tc, scheme, "text-", tname), sbg), sbg, 4.5);
    }
    if (sname !== "well" && sname !== "sidebar") {
      // Warning and danger banners, and pills, sit on page and card grounds.
      const warnFg = need(t.warning.text, scheme, "text-", "warning.text");
      add("warning.text on warning.box over " + sname, blend(warnFg, blend(need(t.warning.box, scheme, "bg-", "warning.box"), sbg)), blend(need(t.warning.box, scheme, "bg-", "warning.box"), sbg), 4.5);
      const dangerFg = need(t.text.danger, scheme, "text-", "text.danger");
      add("text.danger on danger.soft over " + sname, blend(dangerFg, blend(need(t.danger.soft, scheme, "bg-", "danger.soft"), sbg)), blend(need(t.danger.soft, scheme, "bg-", "danger.soft"), sbg), 4.5);
      for (const p of ["neutral", "success", "warning", "info", "danger"] as const) {
        const pfg = need(t.pill[p], scheme, "text-", "pill." + p);
        const pbg = blend(need(t.pill[p], scheme, "bg-", "pill." + p), sbg);
        add("pill." + p + " text over " + sname, pfg, pbg, 4.5);
      }
    }
  }

  // Filled controls: each carries its own text color on its own ground.
  for (const [cname, tc] of [["button.primary", t.button.primary], ["button.destructive", t.button.destructive], ["chip.on", t.chip.on]] as [string, string][]) {
    const fg = need(tc, scheme, "text-", cname);
    const bg = blend(need(tc, scheme, "bg-", cname), page);
    add(cname + " text on its ground", fg, bg, 4.5);
  }
  add("accent.on on accent.fill", need(t.accent.on, scheme, "text-", "accent.on"), blend(need(t.accent.fill, scheme, "bg-", "accent.fill"), page), 4.5);

  // Disabled button text on its ground over page and card.
  for (const [sname, sbg] of [["page", page], ["card", card]] as [string, RGBA][]) {
    const fg = need(t.button.disabled, scheme, "text-", "button.disabled");
    const bg = blend(need(t.button.disabled, scheme, "bg-", "button.disabled"), sbg);
    add("button.disabled text on its ground over " + sname, fg, bg, 4.5);
  }

  // Input text on its own ground, resting border and focus ring (non-text 3:1).
  for (const [sname, sbg] of [["page", page], ["card", card]] as [string, RGBA][]) {
    const ibg = blend(need(t.input, scheme, "bg-", "input"), sbg);
    const ifg = need(t.input, scheme, "text-", "input");
    add("input text on input ground over " + sname, ifg, ibg, 4.5);
    add("input border on " + sname, blend(need(t.input, scheme, "border-", "input"), sbg), sbg, 3);
    add("input focus ring on " + sname, blend(need(t.input, scheme, "border-", "input", true), sbg), sbg, 3);
  }

  // Non-text UI: status dots 3:1 on every surface.
  for (const [sname, sbg] of surfaces) {
    for (const d of ["neutral", "success", "warning", "info", "danger"] as const) {
      add("dot." + d + " on " + sname, blend(need(t.dot[d], scheme, "bg-", "dot." + d), sbg), sbg, 3);
    }
  }

  // Sidebar row text on the sidebar and on the selected row's ground.
  const rowFg = need(t.sidebarRow, scheme, "text-", "sidebarRow");
  add("sidebarRow text on sidebar", blend(rowFg, sidebar), sidebar, 4.5);
  const activeBg = blend(need(t.sidebarRowActive, scheme, "bg-", "sidebarRowActive"), sidebar);
  add("sidebarRowActive text on selected row", blend(need(t.sidebarRowActive, scheme, "text-", "sidebarRowActive"), activeBg), activeBg, 4.5);

  return out;
}

// Known failures: the pair keys below fail WCAG 2.2 now. Each one is
// recorded with its ratio and rule in docs/ux/a11y.md. Any pair not in this
// list that fails makes the test red.
const KNOWN: string[] = [
  "macos light text.muted on page",
  "macos light text.danger on page",
  "macos light text.danger on danger.soft over page",
  "macos light pill.neutral text over page",
  "macos light text.muted on card",
  "macos light text.danger on card",
  "macos light text.danger on danger.soft over card",
  "macos light pill.neutral text over card",
  "macos light text.muted on well",
  "macos light text.danger on well",
  "macos light text.muted on sidebar",
  "macos light text.danger on sidebar",
  "macos light button.destructive text on its ground",
  "macos light button.disabled text on its ground over page",
  "macos light button.disabled text on its ground over card",
  "macos light input border on page",
  "macos light input border on card",
  "macos light dot.success on page",
  "macos light dot.warning on page",
  "macos light dot.success on card",
  "macos light dot.warning on card",
  "macos light dot.success on well",
  "macos light dot.warning on well",
  "macos light dot.success on sidebar",
  "macos light dot.warning on sidebar",
  "macos dark text.danger on danger.soft over page",
  "macos dark text.muted on card",
  "macos dark text.danger on card",
  "macos dark accent.text on card",
  "macos dark text.danger on danger.soft over card",
  "macos dark text.muted on well",
  "macos dark text.danger on well",
  "macos dark accent.text on well",
  "macos dark text.danger on sidebar",
  "macos dark accent.text on sidebar",
  "macos dark button.destructive text on its ground",
  "macos dark button.disabled text on its ground over page",
  "macos dark button.disabled text on its ground over card",
  "macos dark input border on page",
  "macos dark input border on card",
  "windows light text.muted on page",
  "windows light text.danger on danger.soft over page",
  "windows light pill.danger text over page",
  "windows light text.muted on well",
  "windows light text.muted on sidebar",
  "windows light button.disabled text on its ground over page",
  "windows light button.disabled text on its ground over card",
  "windows light input border on page",
  "windows light input border on card",
  "windows light dot.warning on page",
  "windows light dot.warning on card",
  "windows light dot.warning on well",
  "windows light dot.warning on sidebar",
  "windows dark accent.on on accent.fill",
  "windows dark button.disabled text on its ground over card",
  "windows dark input border on page",
  "windows dark input border on card",
  "linux light text.muted on page",
  "linux light text.danger on danger.soft over page",
  "linux light text.danger on danger.soft over card",
  "linux light text.muted on well",
  "linux light text.danger on well",
  "linux light text.muted on sidebar",
  "linux light text.danger on sidebar",
  "linux light button.disabled text on its ground over page",
  "linux light button.disabled text on its ground over card",
  "linux light input border on page",
  "linux light input border on card",
  "linux light dot.success on page",
  "linux light dot.warning on page",
  "linux light dot.success on card",
  "linux light dot.warning on card",
  "linux light dot.success on well",
  "linux light dot.warning on well",
  "linux light dot.success on sidebar",
  "linux light dot.warning on sidebar",
  "linux dark text.danger on danger.soft over card",
  "linux dark text.muted on well",
  "linux dark text.danger on well",
  "linux dark button.disabled text on its ground over page",
  "linux dark button.disabled text on its ground over card",
  "linux dark input border on page",
  "linux dark input border on card",
];

test("token contrast meets WCAG 2.2: 4.5:1 text, 3:1 non-text UI", () => {
  const failures: string[] = [];
  for (const os of ["macos", "windows", "linux"] as const) {
    for (const scheme of ["light", "dark"] as const) {
      for (const p of pairsFor(os, scheme)) {
        const ratio = contrast(p.fg, p.bg);
        if (ratio < p.min) {
          const line = p.key + " = " + ratio.toFixed(2) + " < " + p.min + " (" + hex(p.fg) + " on " + hex(p.bg) + ")";
          if (!KNOWN.includes(p.key)) failures.push(line);
        }
      }
    }
  }
  expect(failures).toEqual([]);
});
