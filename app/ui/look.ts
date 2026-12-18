import { platform } from "nsgo";

// Native look per desktop OS: macOS follows Apple's own apps (vibrancy,
// system blue), Windows 11 follows Fluent and Mica, Linux follows Adwaita.
// Every class string carries its light and dark: form; style holds the blur
// behind translucent chrome. Screens read tokens, never raw colors
// (docs/spec/native-ui-tokens.md).
export type LookOs = "macos" | "windows" | "linux";

export type LookTokens = {
  os: LookOs;
  // Window ground and the opaque page under the content.
  window: string;
  page: string;
  // Translucent chrome where the window material shows; fallback is opaque.
  sidebar: string;
  sidebarFallback: string;
  titleBar: string;
  titleBarFallback: string;
  sidebarRow: string;
  sidebarRowActive: string;
  card: string;
  row: string;
  button: {
    primary: string;
    secondary: string;
    destructive: string;
    disabled: string;
  };
  input: string;
  chip: {
    on: string;
    off: string;
  };
  sheet: string;
  dialog: string;
  backdrop: string;
  toast: string;
  separator: string;
  separatorBorder: string;
  well: string;
  warning: {
    box: string;
    text: string;
  };
  pill: {
    neutral: string;
    success: string;
    warning: string;
    info: string;
    danger: string;
  };
  dot: {
    neutral: string;
    success: string;
    warning: string;
    info: string;
    danger: string;
  };
  radius: {
    window: string;
    card: string;
    control: string;
    pill: string;
  };
  shadow: {
    card: string;
    floating: string;
  };
  accent: {
    text: string;
    fill: string;
    on: string;
    soft: string;
    border: string;
  };
  text: {
    primary: string;
    secondary: string;
    muted: string;
    onAccent: string;
    danger: string;
    success: string;
    warning: string;
  };
  danger: {
    soft: string;
    border: string;
  };
  motion: {
    fast: number;
    duration: number;
    slow: number;
    easing: string;
    // For hover and state changes only: a press answers in the same frame.
    transition: string;
  };
  // Blur behind sidebar and title bar where the material shows.
  glassStyle: Record<string, any>;
  backdropStyle: Record<string, any>;
};

const press = "active:opacity-90";

const mac: LookTokens = {
  os: "macos",
  window: "bg-[#f5f5f7] dark:bg-[#1c1c1e]",
  page: "bg-[#f5f5f7] dark:bg-[#1c1c1e]",
  sidebar: "bg-[#f6f6f8]/70 backdrop-blur-2xl backdrop-saturate-150 dark:bg-[#2c2c2e]/70",
  sidebarFallback: "bg-[#f6f6f8] dark:bg-[#2c2c2e]",
  titleBar: "bg-[#f5f5f7]/75 backdrop-blur-2xl backdrop-saturate-150 dark:bg-[#242426]/75",
  titleBarFallback: "bg-[#f5f5f7] dark:bg-[#242426]",
  sidebarRow:
    "min-h-11 flex-row items-center gap-3 rounded-lg px-3 py-2 text-[#1d1d1f] active:bg-[#000000]/10 dark:text-[#f5f5f7] dark:active:bg-[#ffffff]/10",
  sidebarRowActive: "min-h-11 flex-row items-center gap-3 rounded-lg bg-[#000000]/10 px-3 py-2 text-[#1d1d1f] dark:bg-[#ffffff]/14 dark:text-[#ffffff]",
  card: "rounded-xl border border-[#000000]/10 bg-white dark:border-[#ffffff]/12 dark:bg-[#2c2c2e]",
  row: "rounded-lg px-3 py-2 active:bg-[#000000]/8 dark:active:bg-[#ffffff]/10",
  button: {
    primary: "min-h-11 items-center justify-center rounded-lg bg-[#0066cc] px-4 py-2 text-white " + press + " dark:bg-[#0069d9]",
    secondary:
      "min-h-11 items-center justify-center rounded-lg border border-[#000000]/12 bg-white px-4 py-2 text-[#1d1d1f] active:bg-[#000000]/8 dark:border-[#ffffff]/15 dark:bg-[#3a3a3c] dark:text-[#f5f5f7] dark:active:bg-[#ffffff]/12",
    destructive: "min-h-11 items-center justify-center rounded-lg bg-[#c4160d] px-4 py-2 text-white " + press + " dark:bg-[#ff453a] dark:text-black",
    disabled: "min-h-11 items-center justify-center rounded-lg bg-[#000000]/8 px-4 py-2 text-[#636366] dark:bg-[#ffffff]/10 dark:text-[#b4b4b9]",
  },
  input:
    "rounded-lg border border-[#86868b] bg-white px-3 py-2 text-base text-[#1d1d1f] focus:border-[#007aff] dark:border-[#85858b] dark:bg-[#1c1c1e] dark:text-[#f5f5f7] dark:focus:border-[#0a84ff]",
  chip: {
    on: "min-h-11 items-center justify-center rounded-full border border-[#0066cc] bg-[#0066cc] px-4 py-2 text-white dark:border-[#0069d9] dark:bg-[#0069d9]",
    off: "min-h-11 items-center justify-center rounded-full border border-[#000000]/14 bg-white px-4 py-2 text-[#1d1d1f] active:bg-[#000000]/8 dark:border-[#ffffff]/16 dark:bg-[#2c2c2e] dark:text-[#f5f5f7] dark:active:bg-[#ffffff]/10",
  },
  sheet: "rounded-2xl border border-[#000000]/12 bg-[#f9f9fb]/95 shadow-xl shadow-black/15 backdrop-blur-2xl dark:border-[#ffffff]/14 dark:bg-[#2c2c2e]/95 dark:shadow-black/50",
  dialog: "rounded-2xl border border-[#000000]/12 bg-[#f9f9fb] shadow-xl shadow-black/15 dark:border-[#ffffff]/14 dark:bg-[#2c2c2e] dark:shadow-black/50",
  backdrop: "bg-black/25 dark:bg-black/50",
  toast: "rounded-xl border border-[#000000]/10 bg-white px-4 py-3 shadow-lg shadow-black/15 dark:border-[#ffffff]/12 dark:bg-[#2c2c2e] dark:shadow-black/50",
  separator: "h-px bg-[#000000]/10 dark:bg-[#ffffff]/12",
  separatorBorder: "border-[#000000]/10 dark:border-[#ffffff]/10",
  well: "rounded-lg bg-[#000000]/4 dark:bg-[#ffffff]/6",
  warning: {
    box: "border border-[#f59e0b]/30 bg-[#f59e0b]/12 dark:border-[#f5c211]/30 dark:bg-[#f5c211]/12",
    text: "text-[#8a5a00] dark:text-[#f5c211]",
  },
  pill: {
    neutral: "bg-[#000000]/6 text-[#636366] dark:bg-[#ffffff]/10 dark:text-[#aeaeb2]",
    success: "bg-[#34c759]/18 text-[#116329] dark:bg-[#30d158]/20 dark:text-[#7be495]",
    warning: "bg-[#ff9f0a]/16 text-[#8a5a00] dark:bg-[#ffd60a]/16 dark:text-[#ffd60a]",
    info: "bg-[#007aff]/12 text-[#0a4fa8] dark:bg-[#0a84ff]/20 dark:text-[#7dc4ff]",
    danger: "bg-[#ff3b30]/12 text-[#c4160d] dark:bg-[#ff453a]/18 dark:text-[#ff9a92]",
  },
  dot: {
    neutral: "bg-[#86868b] dark:bg-[#8e8e93]",
    success: "bg-[#248a3d] dark:bg-[#30d158]",
    warning: "bg-[#c93400] dark:bg-[#ffd60a]",
    info: "bg-[#007aff] dark:bg-[#0a84ff]",
    danger: "bg-[#ff3b30] dark:bg-[#ff453a]",
  },
  radius: { window: "rounded-xl", card: "rounded-xl", control: "rounded-lg", pill: "rounded-full" },
  shadow: { card: "shadow-none", floating: "shadow-xl shadow-black/15 dark:shadow-black/50" },
  accent: {
    text: "text-[#0066cc] dark:text-[#64b2ff]",
    fill: "bg-[#0066cc] dark:bg-[#0069d9]",
    on: "text-white",
    soft: "bg-[#007aff]/12 dark:bg-[#0a84ff]/20",
    border: "border-[#007aff]/40 dark:border-[#0a84ff]/50",
  },
  text: {
    primary: "text-[#1d1d1f] dark:text-[#f5f5f7]",
    secondary: "text-[#6e6e73] dark:text-[#aeaeb2]",
    muted: "text-[#6e6e73] dark:text-[#a8a8ad]",
    onAccent: "text-white dark:text-white",
    danger: "text-[#c4160d] dark:text-[#ff857a]",
    success: "text-[#116329] dark:text-[#7be495]",
    warning: "text-[#8a5a00] dark:text-[#f5c211]",
  },
  danger: { soft: "bg-[#ff3b30]/10 dark:bg-[#ff453a]/15", border: "border-[#ff3b30]/30 dark:border-[#ff453a]/40" },
  motion: { fast: 100, duration: 150, slow: 220, easing: "ease-out", transition: "transition-colors duration-150 ease-out motion-reduce:transition-none motion-reduce:duration-0" },
  glassStyle: { backdropFilter: "blur(20px) saturate(1.8)" },
  backdropStyle: { backdropFilter: "blur(2px)" },
};

const win: LookTokens = {
  os: "windows",
  window: "bg-[#f3f3f3] dark:bg-[#202020]",
  page: "bg-[#f3f3f3] dark:bg-[#202020]",
  sidebar: "bg-[#f3f3f3]/80 backdrop-blur-2xl backdrop-saturate-150 dark:bg-[#202020]/80",
  sidebarFallback: "bg-[#f3f3f3] dark:bg-[#202020]",
  titleBar: "bg-[#f3f3f3]/80 backdrop-blur-2xl backdrop-saturate-150 dark:bg-[#202020]/80",
  titleBarFallback: "bg-[#f3f3f3] dark:bg-[#202020]",
  sidebarRow:
    "min-h-11 flex-row items-center gap-3 rounded-md px-3 py-2 text-[#1a1a1a] active:bg-[#000000]/8 dark:text-[#ffffff] dark:active:bg-[#ffffff]/8",
  sidebarRowActive: "min-h-11 flex-row items-center gap-3 rounded-md bg-[#000000]/8 px-3 py-2 text-[#1a1a1a] dark:bg-[#ffffff]/10 dark:text-[#ffffff]",
  card: "rounded-lg border border-[#e5e5e5] bg-white dark:border-[#3a3a3a] dark:bg-[#2b2b2b]",
  row: "rounded-md px-3 py-2 active:bg-[#000000]/6 dark:active:bg-[#ffffff]/8",
  button: {
    primary: "min-h-11 items-center justify-center rounded-md bg-[#005fb8] px-4 py-2 text-white " + press + " dark:bg-[#0a6ad6]",
    secondary:
      "min-h-11 items-center justify-center rounded-md border border-[#d1d1d1] bg-[#fbfbfb] px-4 py-2 text-[#1a1a1a] active:bg-[#f5f5f5] dark:border-[#4a4a4a] dark:bg-[#2d2d2d] dark:text-[#ffffff] dark:active:bg-[#383838]",
    destructive: "min-h-11 items-center justify-center rounded-md bg-[#c42b1c] px-4 py-2 text-white " + press + " dark:bg-[#ff99a4] dark:text-black",
    disabled: "min-h-11 items-center justify-center rounded-md bg-[#000000]/6 px-4 py-2 text-[#616161] dark:bg-[#ffffff]/8 dark:text-[#b0b0b0]",
  },
  input:
    "rounded-md border border-[#858585] bg-white px-3 py-2 text-base text-[#1a1a1a] focus:border-[#005fb8] dark:border-[#7a7a7a] dark:bg-[#2b2b2b] dark:text-[#ffffff] dark:focus:border-[#60cdff]",
  chip: {
    on: "min-h-11 items-center justify-center rounded-md border border-[#005fb8] bg-[#005fb8] px-4 py-2 text-white dark:border-[#0a6ad6] dark:bg-[#0a6ad6]",
    off: "min-h-11 items-center justify-center rounded-md border border-[#d1d1d1] bg-[#fbfbfb] px-4 py-2 text-[#1a1a1a] active:bg-[#f5f5f5] dark:border-[#4a4a4a] dark:bg-[#2d2d2d] dark:text-[#ffffff] dark:active:bg-[#383838]",
  },
  sheet: "rounded-lg border border-[#e5e5e5] bg-[#f9f9f9] shadow-xl shadow-black/15 dark:border-[#3a3a3a] dark:bg-[#2b2b2b] dark:shadow-black/50",
  dialog: "rounded-lg border border-[#e5e5e5] bg-[#f9f9f9] shadow-xl shadow-black/15 dark:border-[#3a3a3a] dark:bg-[#2b2b2b] dark:shadow-black/50",
  backdrop: "bg-black/30 dark:bg-black/55",
  toast: "rounded-lg border border-[#e5e5e5] bg-white px-4 py-3 shadow-lg shadow-black/15 dark:border-[#3a3a3a] dark:bg-[#2b2b2b] dark:shadow-black/50",
  separator: "h-px bg-[#000000]/10 dark:bg-[#ffffff]/10",
  separatorBorder: "border-[#000000]/10 dark:border-[#ffffff]/10",
  well: "rounded-lg bg-[#000000]/4 dark:bg-[#ffffff]/6",
  warning: {
    box: "border border-[#f59e0b]/30 bg-[#f59e0b]/12 dark:border-[#f5c211]/30 dark:bg-[#f5c211]/12",
    text: "text-[#8a5a00] dark:text-[#f5c211]",
  },
  pill: {
    neutral: "bg-[#000000]/6 text-[#5d5d5d] dark:bg-[#ffffff]/10 dark:text-[#c9c9c9]",
    success: "bg-[#0f7b0f]/12 text-[#0b5a0b] dark:bg-[#6ccb5f]/18 dark:text-[#8fd983]",
    warning: "bg-[#f59e0b]/16 text-[#8a5a00] dark:bg-[#f5c211]/16 dark:text-[#f5c211]",
    info: "bg-[#005fb8]/10 text-[#005fb8] dark:bg-[#60cdff]/16 dark:text-[#60cdff]",
    danger: "bg-[#c42b1c]/10 text-[#b3261a] dark:bg-[#ff99a4]/16 dark:text-[#ff99a4]",
  },
  dot: {
    neutral: "bg-[#757575] dark:bg-[#a0a0a0]",
    success: "bg-[#0f7b0f] dark:bg-[#6ccb5f]",
    warning: "bg-[#b45309] dark:bg-[#f5c211]",
    info: "bg-[#005fb8] dark:bg-[#60cdff]",
    danger: "bg-[#c42b1c] dark:bg-[#ff99a4]",
  },
  radius: { window: "rounded-lg", card: "rounded-lg", control: "rounded-md", pill: "rounded-full" },
  shadow: { card: "shadow-none", floating: "shadow-xl shadow-black/15 dark:shadow-black/50" },
  accent: {
    text: "text-[#005fb8] dark:text-[#60cdff]",
    fill: "bg-[#005fb8] dark:bg-[#60cdff]",
    on: "text-white dark:text-black",
    soft: "bg-[#005fb8]/10 dark:bg-[#60cdff]/16",
    border: "border-[#005fb8]/40 dark:border-[#60cdff]/50",
  },
  text: {
    primary: "text-[#1a1a1a] dark:text-[#ffffff]",
    secondary: "text-[#5d5d5d] dark:text-[#c9c9c9]",
    muted: "text-[#616161] dark:text-[#a0a0a0]",
    onAccent: "text-white dark:text-white",
    danger: "text-[#b3261a] dark:text-[#ff99a4]",
    success: "text-[#0b5a0b] dark:text-[#8fd983]",
    warning: "text-[#8a5a00] dark:text-[#f5c211]",
  },
  danger: { soft: "bg-[#c42b1c]/10 dark:bg-[#ff99a4]/15", border: "border-[#c42b1c]/30 dark:border-[#ff99a4]/40" },
  motion: { fast: 100, duration: 150, slow: 200, easing: "ease-out", transition: "transition-colors duration-150 ease-out motion-reduce:transition-none motion-reduce:duration-0" },
  glassStyle: { backdropFilter: "blur(30px) saturate(1.5)" },
  backdropStyle: { backdropFilter: "blur(2px)" },
};

const linux: LookTokens = {
  os: "linux",
  window: "bg-[#fafafa] dark:bg-[#242424]",
  page: "bg-[#fafafa] dark:bg-[#242424]",
  sidebar: "bg-[#ebebeb]/85 dark:bg-[#2e2e2e]/85",
  sidebarFallback: "bg-[#ebebeb] dark:bg-[#2e2e2e]",
  titleBar: "bg-[#ebebeb]/85 dark:bg-[#272727]/85",
  titleBarFallback: "bg-[#ebebeb] dark:bg-[#272727]",
  sidebarRow:
    "min-h-11 flex-row items-center gap-3 rounded-md px-3 py-2 text-[#1d1d1d] active:bg-[#000000]/8 dark:text-[#ffffff] dark:active:bg-[#ffffff]/8",
  sidebarRowActive: "min-h-11 flex-row items-center gap-3 rounded-md bg-[#000000]/8 px-3 py-2 text-[#1d1d1d] dark:bg-[#ffffff]/10 dark:text-[#ffffff]",
  card: "rounded-xl border border-[#000000]/10 bg-white dark:border-[#ffffff]/10 dark:bg-[#303030]",
  row: "rounded-md px-3 py-2 active:bg-[#000000]/6 dark:active:bg-[#ffffff]/8",
  button: {
    primary: "min-h-11 items-center justify-center rounded-lg bg-[#1a66c4] px-4 py-2 text-white " + press + " dark:bg-[#1c71d8]",
    secondary:
      "min-h-11 items-center justify-center rounded-lg border border-[#000000]/12 bg-white px-4 py-2 text-[#1d1d1d] active:bg-[#000000]/6 dark:border-[#ffffff]/12 dark:bg-[#3a3a3a] dark:text-[#ffffff] dark:active:bg-[#ffffff]/8",
    destructive: "min-h-11 items-center justify-center rounded-lg bg-[#e01b24] px-4 py-2 text-white " + press + " dark:bg-[#ff7b63] dark:text-black",
    disabled: "min-h-11 items-center justify-center rounded-lg bg-[#000000]/6 px-4 py-2 text-[#5e5c64] dark:bg-[#ffffff]/8 dark:text-[#b0afac]",
  },
  input:
    "rounded-md border border-[#888888] bg-white px-3 py-2 text-base text-[#1d1d1d] focus:border-[#3584e4] dark:border-[#7e7e7e] dark:bg-[#1e1e1e] dark:text-[#ffffff] dark:focus:border-[#78aeed]",
  chip: {
    on: "min-h-11 items-center justify-center rounded-full border border-[#1a66c4] bg-[#1a66c4] px-4 py-2 text-white dark:border-[#1c71d8] dark:bg-[#1c71d8]",
    off: "min-h-11 items-center justify-center rounded-full border border-[#000000]/12 bg-white px-4 py-2 text-[#1d1d1d] active:bg-[#000000]/6 dark:border-[#ffffff]/12 dark:bg-[#303030] dark:text-[#ffffff] dark:active:bg-[#ffffff]/8",
  },
  sheet: "rounded-2xl border border-[#000000]/12 bg-[#fafafa] shadow-xl shadow-black/15 dark:border-[#ffffff]/12 dark:bg-[#303030] dark:shadow-black/50",
  dialog: "rounded-2xl border border-[#000000]/12 bg-[#fafafa] shadow-xl shadow-black/15 dark:border-[#ffffff]/12 dark:bg-[#303030] dark:shadow-black/50",
  backdrop: "bg-black/30 dark:bg-black/55",
  toast: "rounded-xl border border-[#000000]/10 bg-white px-4 py-3 shadow-lg shadow-black/15 dark:border-[#ffffff]/12 dark:bg-[#303030] dark:shadow-black/50",
  separator: "h-px bg-[#000000]/10 dark:bg-[#ffffff]/10",
  separatorBorder: "border-[#000000]/10 dark:border-[#ffffff]/10",
  well: "rounded-lg bg-[#000000]/4 dark:bg-[#ffffff]/6",
  warning: {
    box: "border border-[#f59e0b]/30 bg-[#f59e0b]/12 dark:border-[#f5c211]/30 dark:bg-[#f5c211]/12",
    text: "text-[#8a5a00] dark:text-[#f5c211]",
  },
  pill: {
    neutral: "bg-[#000000]/6 text-[#5e5c64] dark:bg-[#ffffff]/10 dark:text-[#c0bfbc]",
    success: "bg-[#2ec27e]/16 text-[#14704a] dark:bg-[#57e389]/18 dark:text-[#6fe39a]",
    warning: "bg-[#f59e0b]/16 text-[#8a5a00] dark:bg-[#f5c211]/16 dark:text-[#f5c211]",
    info: "bg-[#3584e4]/12 text-[#1a5fa8] dark:bg-[#78aeed]/20 dark:text-[#96c6ff]",
    danger: "bg-[#e01b24]/10 text-[#b3171f] dark:bg-[#ff7b63]/18 dark:text-[#ff9580]",
  },
  dot: {
    neutral: "bg-[#77767b] dark:bg-[#9a9996]",
    success: "bg-[#14704a] dark:bg-[#57e389]",
    warning: "bg-[#8a5a00] dark:bg-[#f8e45c]",
    info: "bg-[#3584e4] dark:bg-[#78aeed]",
    danger: "bg-[#e01b24] dark:bg-[#ff7b63]",
  },
  radius: { window: "rounded-xl", card: "rounded-xl", control: "rounded-md", pill: "rounded-full" },
  shadow: { card: "shadow-none", floating: "shadow-xl shadow-black/15 dark:shadow-black/50" },
  accent: {
    text: "text-[#1a66c4] dark:text-[#78aeed]",
    fill: "bg-[#1a66c4] dark:bg-[#1c71d8]",
    on: "text-white dark:text-white",
    soft: "bg-[#3584e4]/12 dark:bg-[#78aeed]/20",
    border: "border-[#3584e4]/40 dark:border-[#78aeed]/50",
  },
  text: {
    primary: "text-[#1d1d1d] dark:text-[#ffffff]",
    secondary: "text-[#5e5c64] dark:text-[#c0bfbc]",
    muted: "text-[#5e5c64] dark:text-[#b0afac]",
    onAccent: "text-white dark:text-white",
    danger: "text-[#b3171f] dark:text-[#ff9580]",
    success: "text-[#14704a] dark:text-[#6fe39a]",
    warning: "text-[#8a5a00] dark:text-[#f5c211]",
  },
  danger: { soft: "bg-[#e01b24]/10 dark:bg-[#ff7b63]/15", border: "border-[#e01b24]/30 dark:border-[#ff7b63]/40" },
  motion: { fast: 100, duration: 150, slow: 220, easing: "ease-out", transition: "transition-colors duration-150 ease-out motion-reduce:transition-none motion-reduce:duration-0" },
  // Linux gets its blur from NSGo's window material on composited GTK 4.22+;
  // a per-node CSS filter here costs frames on software displays.
  glassStyle: {},
  backdropStyle: { backdropFilter: "blur(2px)" },
};

export const looks: Record<LookOs, LookTokens> = { macos: mac, windows: win, linux };

export function lookFor(os: string): LookTokens {
  return os === "macos" ? mac : os === "windows" ? win : linux;
}

// The look of the OS this build runs on (platform.select keys: os, native,
// desktop, default; core.OS strings are macos, windows, linux, web).
export const look: LookTokens = platform.select({
  macos: mac,
  windows: win,
  linux,
  default: linux,
}) ?? linux;

// Motion durations in milliseconds; reduce motion turns motions into 0 ms
// (core.Motion.Play lands a motion at once when ReduceMotion is set).
export const motion = {
  fast: look.motion.fast,
  duration: look.motion.duration,
  slow: look.motion.slow,
  easing: look.motion.easing,
};
