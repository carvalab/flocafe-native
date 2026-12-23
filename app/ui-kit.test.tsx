// The component kit (app/ui/) at work through the sample screen that uses
// only the kit: render, label, testID, press, keyboard and AA contrast.
// Min-height and the full tree walk live in app/ui_kit_contract_test.go,
// because nsgo/test v0.2.0 has no bounds query.
import { expect, open, test } from "nsgo/test";
import { looks } from "./ui/look";
import { focusRingFor, kitFocus } from "./ui/Button";
import { accentFor } from "./ui/accent";

async function openSample(platform: "macos" | "windows" | "linux") {
  const app = await open("zz-kit-sample.tsx", { width: 1280, height: 800, platform });
  await app.waitFor("id:kit-sample-screen");
  return app;
}

test("every kit component renders with its label and testID on all three OSes", async () => {
  for (const platform of ["macos", "windows", "linux"] as const) {
    const app = await openSample(platform);
    expect(app.shows("id:kit-sample-screen")).toBe(true);
    expect(app.shows("role:header Kitchen sample")).toBe(true);
    expect(app.shows("id:sample-title")).toBe(true);
    expect(app.shows("role:button All")).toBe(true);
    expect(app.shows("role:button Dosa")).toBe(true);
    expect(app.shows("role:textbox Name")).toBe(true);
    expect(app.shows("id:sample-name")).toBe(true);
    expect(app.shows("role:button Open Item one")).toBe(true);
    expect(app.shows("role:button Item two")).toBe(true);
    expect(app.shows("role:button Save sample")).toBe(true);
    expect(app.shows("role:button Delete sample")).toBe(true);
    expect(app.shows("role:button Cancel sample")).toBe(true);
    expect(app.shows("role:button More options")).toBe(true);
    expect(app.shows("role:button Help")).toBe(true);
    expect(app.shows("role:button Open sample sheet")).toBe(true);
  }
});

test("Button variants press and update the screen", async () => {
  const app = await openSample("linux");
  await app.press("id:sample-primary");
  expect(app.shows("Pressed 1")).toBe(true);
  await app.press("id:sample-plain");
  expect(app.shows("Pressed 2")).toBe(true);
  await app.press("id:sample-link");
  expect(app.shows("Pressed 3")).toBe(true);
  await app.press("id:sample-destructive");
  expect(app.shows("Pressed 0")).toBe(true);
});

test("Section shows its title, detail and, once there is one, its status", async () => {
  const app = await openSample("linux");
  expect(app.shows("id:sample-section >> role:header Count")).toBe(true);
  expect(app.shows("id:sample-section >> text:Every press counts.")).toBe(true);
  expect(app.shows("id:sample-section-status")).toBe(false);
  await app.press("id:sample-row-1");
  expect(app.value("id:sample-section-status")).toBe("Counted");
});

test("Button is reachable with Tab and activates with Return", async () => {
  const app = await openSample("macos");
  // Stops before the primary button: two chips, two nav rows, the field, two rows.
  for (let i = 0; i < 7; i++) await app.keyboard.press("Tab");
  await app.keyboard.press("Return");
  expect(app.shows("Pressed 1")).toBe(true);
});

test("Chip press changes its selected state", async () => {
  const app = await openSample("linux");
  expect(app.shows("Category all")).toBe(true);
  await app.press("id:sample-chip-dosa");
  expect(app.shows("Category dosa")).toBe(true);
});

test("Field keeps its label, value and testID", async () => {
  const app = await openSample("windows");
  await app.type("id:sample-name", "Ada");
  expect(app.value("id:sample-name")).toBe("Ada");
  expect(app.shows("role:textbox Name")).toBe(true);
  expect(app.shows("id:sample-name")).toBe(true);
});

test("ListRow presses", async () => {
  const app = await openSample("linux");
  await app.press("id:sample-row-1");
  expect(app.shows("Pressed 1")).toBe(true);
  await app.press("id:sample-row-2");
  expect(app.shows("Pressed 2")).toBe(true);
});

test("Switch row toggles with one tap and reports its checked state", async () => {
  const app = await openSample("linux");
  expect(app.shows("role:switch Kitchen display")).toBe(true);
  expect(app.shows("id:sample-switch-state >> state:unchecked")).toBe(true);
  await app.press("text:Kitchen display");
  expect(app.shows("id:sample-switch-state >> state:checked")).toBe(true);
  await app.press("id:sample-switch");
  expect(app.shows("id:sample-switch-state >> state:unchecked")).toBe(true);
});

test("Sheet opens, labels its dialog, closes on the close button and on Escape", async () => {
  const app = await openSample("linux");
  expect(app.shows("id:sample-sheet")).toBe(false);
  await app.press("id:sample-sheet-open");
  await app.waitFor("id:sample-sheet");
  expect(app.shows("role:dialog Sample sheet")).toBe(true);
  expect(app.shows("role:button Close Sample sheet")).toBe(true);
  expect(app.shows("role:textbox Note")).toBe(true);
  expect(app.shows("role:button Done")).toBe(true);
  await app.press("id:sample-sheet-close");
  await app.waitFor("id:sample-sheet", { state: "gone" });
  await app.press("id:sample-sheet-open");
  await app.waitFor("id:sample-sheet");
  await app.keyboard.press("escape");
  await app.waitFor("id:sample-sheet", { state: "gone" });
});

test("disabled Button, Chip and ListRow keep their name and state and never run their action", async () => {
  const app = await openSample("macos");
  expect(app.shows("role:button Disabled delete")).toBe(true);
  expect(app.shows("role:button Disabled filter")).toBe(true);
  expect(app.shows("role:button Disabled row")).toBe(true);
  expect(app.count("state:disabled")).toBe(3);
  for (const id of ["sample-disabled-button", "sample-disabled-chip", "sample-disabled-row"]) {
    try {
      await app.press("id:" + id);
    } catch {
      // A disabled target refuses input; the action must not run either way.
    }
    expect(app.shows("Blocked 0")).toBe(true);
  }
  for (let i = 0; i < 16; i++) {
    await app.keyboard.press("Tab");
    await app.keyboard.press("Return");
    expect(app.shows("Blocked 0")).toBe(true);
  }
});

// Contrast of the token pairs the kit draws, on page or card, for every OS
// in light and dark (WCAG 2.2: 4.5:1 text, 3:1 non-text UI such as the
// field border and the focus ring). The kit copies are checked beside the
// look.ts tokens they come from.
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

function color(classes: string, scheme: "light" | "dark", prefix: string): RGBA | null {
  let light: RGBA | null = null;
  let dark: RGBA | null = null;
  for (const raw of classes.split(/\s+/)) {
    if (raw === "") continue;
    const parts = raw.split(":");
    const util = parts[parts.length - 1];
    if (!util.startsWith(prefix)) continue;
    const variants = parts.slice(0, -1);
    let isDark = false;
    let skip = false;
    for (const v of variants) {
      if (v === "dark") isDark = true;
      else skip = true;
    }
    if (skip) continue;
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

function solid(hex: string): RGBA {
  const n = parseInt(hex.slice(1), 16);
  return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255, a: 1 };
}

function need(classes: string, scheme: "light" | "dark", prefix: string, what: string): RGBA {
  const c = color(classes, scheme, prefix);
  if (!c) throw new Error("no " + prefix + " color for " + scheme + ": " + what + " in " + JSON.stringify(classes));
  return c;
}

test("kit token pairs meet WCAG 2.2 AA on every OS in light and dark", async () => {
  const failures: string[] = [];
  const check = (name: string, fg: RGBA, bg: RGBA, min: number, extra: string) => {
    const r = contrast(fg, bg);
    if (r < min) failures.push(name + " = " + r.toFixed(2) + " < " + min + " " + extra);
  };
  for (const os of ["macos", "windows", "linux"] as const) {
    for (const scheme of ["light", "dark"] as const) {
      const t = looks[os];
      const tag = os + " " + scheme;
      const page = blend(need(t.page, scheme, "bg-", "page"), solid("#ffffff"));
      const sheet = blend(need(t.sheet, scheme, "bg-", "sheet"), page);
      const inputBg = blend(need(t.input, scheme, "bg-", "input"), page);
      const primary = t.button.primary;
      check(tag + " button.primary", need(primary, scheme, "text-", "primary"), blend(need(primary, scheme, "bg-", "primary"), page), 4.5, "primary text on its fill");
      const secondary = t.button.secondary;
      check(tag + " button.secondary", need(t.text.primary, scheme, "text-", "text.primary"), blend(need(secondary, scheme, "bg-", "secondary"), page), 4.5, "secondary text on its fill");
      const destructive = t.button.destructive;
      check(tag + " button.destructive", need(destructive, scheme, "text-", "destructive"), blend(need(destructive, scheme, "bg-", "destructive"), page), 4.5, "destructive text on its fill");
      const chipOn = t.chip.on;
      check(tag + " chip.on", need(t.text.onAccent, scheme, "text-", "text.onAccent"), blend(need(chipOn, scheme, "bg-", "chip.on"), page), 4.5, "selected chip text");
      const chipOff = t.chip.off;
      check(tag + " chip.off", need(t.text.primary, scheme, "text-", "text.primary"), blend(need(chipOff, scheme, "bg-", "chip.off"), page), 4.5, "chip text");
      check(tag + " field text", need(t.text.primary, scheme, "text-", "text.primary"), inputBg, 4.5, "input text on its fill");
      // Field draws its border from look.input and its placeholder from text.secondary.
      const inputBorder = need(t.input, scheme, "border-", "input");
      check(tag + " field border", inputBorder, page, 3, "non-text border on page");
      const secondaryText = need(t.text.secondary, scheme, "text-", "text.secondary");
      check(tag + " field placeholder", secondaryText, inputBg, 4.5, "placeholder text on input fill");
      check(tag + " page header", need(t.text.primary, scheme, "text-", "text.primary"), page, 4.5, "header text on page");
      check(tag + " link", need(t.accent.text, scheme, "text-", "accent.text"), page, 4.5, "link text on page");
      check(tag + " sheet text", need(t.text.primary, scheme, "text-", "text.primary"), sheet, 4.5, "sheet text on sheet fill");
    }
  }
  expect(failures).toEqual([]);
});

// D5 item 3: NavRow is the sidebar navigation row: full row with icon and
// label, or the compact icon rail row; it keeps its testID, label and tap,
// and the selected row shows the Windows accent pill (WinUI NavigationView)
// on Windows only.
test("NavRow presses, keeps its label and shows the Windows selected pill", async () => {
  for (const platform of ["macos", "windows", "linux"] as const) {
    const app = await openSample(platform);
    expect(app.shows("role:button Nav selected")).toBe(true);
    expect(app.shows("role:button Nav compact")).toBe(true);
    expect(app.shows("id:sample-nav-selected")).toBe(true);
    expect(app.shows("id:sample-nav-compact")).toBe(true);
    // The pill is a Windows-only child of a selected row.
    expect(app.shows("id:sample-nav-selected-pill")).toBe(platform === "windows");
    expect(app.shows("id:sample-nav-compact-pill")).toBe(false);
    await app.press("id:sample-nav-selected");
    expect(app.shows("Pressed 1000")).toBe(true);
    await app.press("id:sample-nav-compact");
    expect(app.shows("Pressed 1100")).toBe(true);
  }
});

// D5 hover (docs/ux/os-tokens.md "D5 hover values"): every interactive kit
// part has a per-OS hover fill in light and dark; macOS AppKit parts keep
// their rest look (push buttons and sidebar rows have no hover change).
test("kit hover fills follow the OS: Windows and Linux hover, macOS keeps rest", async () => {
  const parts = (t: any): [string, string][] => [
    ["button.primary", t.button.primary],
    ["button.secondary", t.button.secondary],
    ["button.destructive", t.button.destructive],
    ["button.plain", t.button.plain],
    ["chip.on", t.chip.on],
    ["chip.off", t.chip.off],
    ["row", t.row],
    ["sidebarRow", t.sidebarRow],
  ];
  const failures: string[] = [];
  for (const [name, classes] of parts(looks.macos)) {
    if (classes.split(/\s+/).some((u) => u.includes("hover:"))) failures.push("macos " + name + " has a hover class");
  }
  for (const os of ["windows", "linux"] as const) {
    for (const [name, classes] of parts(looks[os])) {
      const utils = classes.split(/\s+/);
      const light = utils.some((u) => u.startsWith("hover:bg-"));
      const dark = utils.some((u) => u.startsWith("dark:hover:bg-"));
      if (!light || !dark) failures.push(os + " " + name + " hover light=" + light + " dark=" + dark + " in " + classes);
    }
  }
  expect(failures).toEqual([]);
});

// D5 item 2: on Linux the secondary button and the unselected chip are the
// flat libadwaita fill, color-mix(in srgb, currentColor 10%, transparent)
// (_buttons.scss L1), with no hairline border, light and dark.
test("Linux secondary button and chip carry the flat libadwaita fill and no border", async () => {
  const t = looks.linux;
  for (const [name, classes] of [["button.secondary", t.button.secondary], ["chip.off", t.chip.off]] as [string, string][]) {
    const utils = classes.split(/\s+/);
    if (utils.some((u) => u.split(":").pop()!.startsWith("border"))) {
      throw new Error("linux " + name + " still has a border class: " + classes);
    }
    for (const want of ["bg-[#1d1d1d]/10", "dark:bg-[#ffffff]/10"]) {
      if (!utils.includes(want)) throw new Error("linux " + name + " lacks " + want + ": " + classes);
    }
  }
});

// D5 item 4: Windows draws the WinUI focus visual: a 2 px outer ring in the
// text primary colour and a 1 px inner ring in the page colour
// (FocusVisualPrimaryThickness 2, FocusVisualSecondaryThickness 1).
test("Windows focus visual has the 2 px outer ring and the 1 px page-colour inner ring", async () => {
  for (const dark of [false, true]) {
    // No theme focus colour: the per-OS WinUI ring (text primary outer).
    const f: any = focusRingFor("windows", dark, undefined);
    expect(f.outlineWidth).toBe(2);
    expect(f.outlineColor).toBe(dark ? "#ffffff" : "#000000");
    expect(f.outlineOffset).toBe(1);
    expect(f.boxShadow.length).toBe(1);
    expect(f.boxShadow[0].spread).toBe(1);
    expect(f.boxShadow[0].color).toBe(dark ? "#202020" : "#f3f3f3");
  }
  // macOS and Linux keep the single outline ring. On macOS it hugs the control,
  // with no gap, as the AppKit ring in the refs-macos specimen does.
  for (const os of ["macos", "linux"]) {
    for (const dark of [false, true]) {
      const f: any = focusRingFor(os, dark, undefined);
      expect(f.boxShadow).toBe(undefined);
      expect(f.outlineWidth).toBe(2);
      if (os === "macos") expect(f.outlineOffset).toBe(0);
    }
  }
});

// D6 item 5: kitFocus uses token("focus") when set and its opaque hue clears
// 3:1 on page and card (WCAG 2.2 non-text), else the per-OS ring. Windows
// keeps its 2-ring style.
test("focus ring uses the palette focus token when it is set and AA-safe, else the per-OS ring", async () => {
  // The default palette focus is the accent faded to 55 % light / 80 % dark;
  // the opaque hue clears 3:1 on page and card.
  expect((focusRingFor("linux", false, "#007aff8c") as any).outlineColor).toBe("#007aff");
  expect((focusRingFor("linux", true, "#0a84ffcc") as any).outlineColor).toBe("#0a84ff");
  // A light accent focus fails 3:1 on the light page: keep the look.ts ring.
  expect((focusRingFor("linux", false, "#ffd60acc") as any).outlineColor).toBe(looks.linux.focusRing.light);
  // No token at all: the per-OS value.
  expect((focusRingFor("macos", false, undefined) as any).outlineColor).toBe(looks.macos.focusRing.light);
  // Windows keeps the inner page-colour ring with the palette focus hue.
  const w: any = focusRingFor("windows", false, "#007aff8c");
  expect(w.outlineColor).toBe("#007aff");
  expect(w.outlineOffset).toBe(1);
  expect(w.boxShadow.length).toBe(1);
  expect(w.boxShadow[0].spread).toBe(1);
  expect(w.boxShadow[0].color).toBe("#f3f3f3");
});

// Focus ring colours come from look.focusRing, checked against page for 3:1
// non-text contrast.
test("kit focus rings clear 3:1 on page and card on every OS", async () => {
  const failures: string[] = [];
  for (const os of ["macos", "windows", "linux"] as const) {
    for (const scheme of ["light", "dark"] as const) {
      const ring = solid(looks[os].focusRing[scheme]);
      const t = looks[os];
      for (const [name, classes] of [["page", t.page], ["card", t.card]] as const) {
        const bg = blend(need(classes, scheme, "bg-", name), solid(scheme === "dark" ? "#000000" : "#ffffff"));
        const r = contrast(ring, bg);
        if (r < 3) failures.push(os + " " + scheme + " ring on " + name + " = " + r.toFixed(2) + " < 3");
      }
    }
  }
  expect(failures).toEqual([]);
});

// D6 item 3: the selected sidebar row on macOS and Linux is a quiet tint of
// the text colour at 10 %, with the label in the normal text colour and the
// accent on the icon only (nsgo ui/sidebar.go:313-323). Windows keeps its
// subtle fill and the 3 x 16 accent pill.
test("selected sidebar row is a quiet text tint on macOS and Linux; Windows keeps its fill", async () => {
  const failures: string[] = [];
  for (const os of ["macos", "linux"] as const) {
    for (const scheme of ["light", "dark"] as const) {
      const t = looks[os];
      const bg = need(t.sidebarRowActive, scheme, "bg-", "sidebarRowActive");
      const fg = need(t.sidebarRowActive, scheme, "text-", "sidebarRowActive");
      const primary = need(t.text.primary, scheme, "text-", "text.primary");
      const sameRgb = bg.r === primary.r && bg.g === primary.g && bg.b === primary.b;
      if (!sameRgb || Math.abs(bg.a - 0.1) > 0.005) {
        failures.push(os + " " + scheme + " selected fill is not the text colour at 10 %");
      }
      if (fg.r !== primary.r || fg.g !== primary.g || fg.b !== primary.b) {
        failures.push(os + " " + scheme + " selected label is not the normal text colour");
      }
    }
  }
  const win = looks.windows;
  for (const want of ["bg-black/[0.035]", "dark:bg-white/[0.06]"]) {
    if (!win.sidebarRowActive.includes(want)) failures.push("windows selected fill lacks " + want);
  }
  if (!win.sidebarSelection.includes("w-[3px]") || !win.sidebarSelection.includes("h-4")) {
    failures.push("windows selected pill is not 3 x 16 px: " + win.sidebarSelection);
  }
  expect(failures).toEqual([]);
});

// D6 item 2: the kit accent follows the OS accent via token("accent")
// (nsgo core/systemaccent.go). The guard keeps AA: a fill is used only when
// white label text on it clears 4.5:1, and the accent as text only when it
// clears 4.5:1 on page and card; else the checked look.ts colour stays.
test("kit accent follows a normal system accent and falls back to look.ts for a light accent", async () => {
  for (const os of ["macos", "windows", "linux"] as const) {
    const t = looks[os];
    const normal = accentFor("#0064e1ff", "light", t);
    if (!normal.primary.includes("bg-[#0064e1]")) throw new Error(os + " normal primary: " + normal.primary);
    if (!normal.chipOn.includes("bg-[#0064e1]")) throw new Error(os + " normal chip: " + normal.chipOn);
    if (!normal.text.includes("text-[#0064e1]")) throw new Error(os + " normal text: " + normal.text);
    if (!normal.on.includes("text-white")) throw new Error(os + " normal on: " + normal.on);
    // #ffd60a with white text is 1.5:1 and on the light page 1.5:1: both fail.
    const light = accentFor("#ffd60aff", "light", t);
    expect(light.primary).toBe(t.button.primary);
    expect(light.chipOn).toBe(t.chip.on);
    expect(light.text).toBe(t.accent.text);
    expect(light.on).toBe(t.text.onAccent);
    // In dark mode the light accent still fails white text (1.5:1), but as
    // text on the dark page and card it clears 4.5:1.
    const dark = accentFor("#ffd60aff", "dark", t);
    expect(dark.primary).toBe(t.button.primary);
    expect(dark.text).toBe("text-[#ffd60a]");
  }
});
