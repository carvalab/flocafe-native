import { colorScheme } from "nsgo";
import { systemAccent } from "app/chrome";
import { look, type LookTokens } from "./look";

// Colour math for the kit's runtime accent and focus guards (WCAG 2.2).
export type RGB = { r: number; g: number; b: number };

// parseColor reads #rrggbb or #rrggbbaa and returns its opaque channels.
export function parseColor(value: string | undefined): RGB | null {
  const m = /^#([0-9a-fA-F]{6})/.exec(String(value || "").trim());
  if (!m) return null;
  const n = parseInt(m[1], 16);
  return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255 };
}

function channel(v: number): number {
  const c = v / 255;
  return c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
}

export function luminance(c: RGB): number {
  return 0.2126 * channel(c.r) + 0.7152 * channel(c.g) + 0.0722 * channel(c.b);
}

export function contrast(a: RGB, b: RGB): number {
  const la = luminance(a);
  const lb = luminance(b);
  return (Math.max(la, lb) + 0.05) / (Math.min(la, lb) + 0.05);
}

export function hexOf(c: RGB): string {
  const h = (v: number) => Math.round(Math.max(0, Math.min(255, v))).toString(16).padStart(2, "0");
  return "#" + h(c.r) + h(c.g) + h(c.b);
}

function utilColor(util: string, prefix: "bg-" | "text-"): RGB | null {
  if (!util.startsWith(prefix)) return null;
  const v = util.slice(prefix.length);
  if (v === "white") return { r: 255, g: 255, b: 255 };
  if (v === "black") return { r: 0, g: 0, b: 0 };
  const m = /^\[#([0-9a-fA-F]{6})(?:[0-9a-fA-F]{2})?\](?:\/.*)?$/.exec(v);
  if (!m) return null;
  const n = parseInt(m[1], 16);
  return { r: (n >> 16) & 255, g: (n >> 8) & 255, b: n & 255 };
}

// colorClass reads the resting colour of prefix from a look.ts class string
// for the scheme: the last plain utility, or the last dark: one in dark.
export function colorClass(classes: string, scheme: "light" | "dark", prefix: "bg-" | "text-"): RGB | null {
  let light: RGB | null = null;
  let dark: RGB | null = null;
  for (const raw of classes.split(/\s+/)) {
    if (raw === "") continue;
    const parts = raw.split(":");
    const variants = parts.slice(0, -1);
    if (variants.some((v) => v !== "dark")) continue;
    const c = utilColor(parts[parts.length - 1], prefix);
    if (!c) continue;
    if (variants.length > 0) dark = c;
    else light = c;
  }
  if (scheme === "dark") return dark ?? light;
  return light;
}


// AccentTokens are the kit's accent-dependent classes for one OS and scheme.
export type AccentTokens = {
  primary: string; // primary Button classes
  chipOn: string; // selected Chip classes
  on: string; // label class on an accent fill
  text: string; // accent text class (link)
  icon: string; // icon colour (#rrggbb)
};

// COLOR_UTIL matches the Tailwind colour utilities of a look.ts token so the
// accent guard can paint a system accent while the token keeps its geometry.
const COLOR_UTIL = /^(?:(?:dark|hover|active|focus|disabled):)*(?:bg|text|border)-(?:\[#[0-9a-fA-F]{3,8}\]|white|black)(?:\/.*)?$/;

function geometry(classes: string): string {
  return classes
    .split(/\s+/)
    .filter((u) => u !== "" && !COLOR_UTIL.test(u))
    .join(" ");
}

function mix(a: RGB, b: RGB, t: number): RGB {
  return { r: a.r + (b.r - a.r) * t, g: a.g + (b.g - a.g) * t, b: a.b + (b.b - a.b) * t };
}

// accentFor resolves the kit accent from the system accent (token("accent"),
// nsgo core/systemaccent.go). The guard keeps WCAG 2.2 AA:
//   - the accent fills a button or selected chip only when white label text
//     on it clears 4.5:1; else the checked look.ts fill and label stay;
//   - the accent is accent text only when it clears 4.5:1 on page and card;
//     else the checked look.ts accent text (or icon) stays.
// The accent hover follows nsgo core/systemaccent.go applySystemAccent:
// black 12 % over the accent in light, white 12 % in dark.
export function accentFor(accent: string | undefined, scheme: "light" | "dark", t: LookTokens = look): AccentTokens {
  const sys = parseColor(accent);
  const white: RGB = { r: 255, g: 255, b: 255 };
  const page = colorClass(t.page, scheme, "bg-");
  const card = colorClass(t.card, scheme, "bg-");
  const fillOk = sys !== null && contrast(white, sys) >= 4.5;
  const textOk =
    sys !== null && page !== null && card !== null && contrast(sys, page) >= 4.5 && contrast(sys, card) >= 4.5;

  let primary = t.button.primary;
  let chipOn = t.chip.on;
  let on = t.text.onAccent;
  if (fillOk && sys) {
    const fill = hexOf(sys);
    const hover = hexOf(mix(sys, scheme === "dark" ? white : { r: 0, g: 0, b: 0 }, 0.12));
    const primaryHover = t.button.primary.includes("hover:bg-") ? " hover:bg-[" + hover + "]" : "";
    primary = geometry(t.button.primary) + " bg-[" + fill + "] text-white" + primaryHover;
    const chipHover = t.chip.on.includes("hover:bg-") ? " hover:bg-[" + hover + "]" : "";
    chipOn = geometry(t.chip.on) + " border-[" + fill + "] bg-[" + fill + "] text-white" + chipHover;
    on = "text-white";
  }

  let text = t.accent.text;
  let icon = hexOf(colorClass(t.accent.icon, scheme, "text-") ?? { r: 0, g: 122, b: 255 });
  if (textOk && sys) {
    text = "text-[" + hexOf(sys) + "]";
    icon = hexOf(sys);
  }
  return { primary, chipOn, on, text, icon };
}

// currentAccent reads the system accent and the active scheme.
export function currentAccent(): AccentTokens {
  // Only a real OS accent: without one, token("accent") is nsgo's default blue.
  const sys = systemAccent();
  return accentFor(sys !== "" ? sys : undefined, colorScheme(), look);
}
