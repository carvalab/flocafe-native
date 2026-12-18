// The component kit (app/ui/) at work through the sample screen that uses
// only the kit: render, label, testID, press, keyboard and AA contrast.
// Min-height and the full tree walk live in app/ui_kit_contract_test.go,
// because nsgo/test v0.2.0 has no bounds query.
import { expect, open, test } from "nsgo/test";
import { looks } from "./ui/look";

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

test("Button is reachable with Tab and activates with Return", async () => {
  const app = await openSample("macos");
  // Stops before the primary button: two chips, the field, two rows.
  for (let i = 0; i < 5; i++) await app.keyboard.press("Tab");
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

// Focus ring colours are in Button.tsx (look.ts has no focus token yet):
// the OS accent, checked against page for 3:1 non-text contrast.
const kitRings: Record<string, { light: string; dark: string }> = {
  macos: { light: "#007aff", dark: "#0a84ff" },
  windows: { light: "#005fb8", dark: "#60cdff" },
  linux: { light: "#3584e4", dark: "#78aeed" },
};

test("kit focus rings clear 3:1 on page and card on every OS", async () => {
  const failures: string[] = [];
  for (const os of ["macos", "windows", "linux"] as const) {
    for (const scheme of ["light", "dark"] as const) {
      const ring = solid(kitRings[os][scheme]);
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
