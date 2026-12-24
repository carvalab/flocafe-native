import { platform } from "nsgo";
import { applyTheme } from "app/theme";

// Native look per desktop OS: macOS follows Apple's own apps (vibrancy,
// system blue), Windows 11 follows Fluent and Mica, Linux follows Adwaita.
// Every class string carries its light and dark: form; style holds the blur
// behind translucent chrome. Screens read tokens, never raw colors
// (docs/spec/native-ui-tokens.md).
export type LookOs = "macos" | "windows" | "linux";

export type LookTokens = {
  os: LookOs;
  // Native type ramp (docs/ux/os-tokens.md): body text, page title and
  // shell screen title.
  type: {
    body: string;
    title: string;
    screenTitle: string;
  };
  // Keyboard focus ring drawn by the kit components.
  focusRing: {
    width: number;
    offset: number;
    light: string;
    dark: string;
    // 1 px inner ring in the page colour, Windows only (WinUI focus visual).
    innerLight: string;
    innerDark: string;
  };
  // Shell metrics read by App.tsx and the title bar when wired.
  sidebarWidth: number;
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
  // Selected-row indicator of the navigation pane; empty where the OS
  // marks selection with the row fill alone (Windows draws the WinUI
  // accent pill).
  sidebarSelection: string;
  card: string;
  row: string;
  button: {
    // Button label weight: WinUI Button FontWeight Normal
    // (Button_themeresources.xaml:164), AppKit NSButton system font regular,
    // libadwaita buttons font-weight: bold (_buttons.scss:24).
    label: string;
    primary: string;
    secondary: string;
    destructive: string;
    plain: string;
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
    icon: string;
    on: string;
    soft: string;
    border: string;
  };
  text: {
    // UI code names the theme's classes (text-text-secondary, text-text-muted; primary
    // needs none). These three are what the theme and contrast tests check against.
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
  type: {
    body: "text-[13px] leading-[16px] font-normal",
    title: "text-[22px] font-normal",
    screenTitle: "text-[17px] font-semibold",
  },
  focusRing: { width: 2, offset: 0, light: "#007aff", dark: "#0a84ff", innerLight: "", innerDark: "" }, // AppKit hugs the bezel: no gap (specimen refs-macos)
  sidebarWidth: 210,
  window: "bg-[#f7f7f7] dark:bg-[#252525]",
  page: "bg-[#f7f7f7] dark:bg-[#252525]",
  sidebar: "bg-[#f2f2f2]/92 backdrop-blur-2xl backdrop-saturate-150 dark:bg-[#141414]/92",
  sidebarFallback: "bg-[#f2f2f2] dark:bg-[#141414]",
  titleBar: "bg-[#f7f7f7]/75 backdrop-blur-2xl backdrop-saturate-150 dark:bg-[#242426]/75",
  titleBarFallback: "bg-[#f7f7f7] dark:bg-[#242426]",
  sidebarRow:
    "min-h-11 flex-row items-center gap-3 rounded-[10px] px-3 py-2 text-[#1d1d1f] active:bg-[#000000]/10 dark:text-[#f5f5f7] dark:active:bg-[#ffffff]/10",
  sidebarRowActive:
    "min-h-11 flex-row items-center gap-3 rounded-[10px] bg-[#1d1d1f]/10 px-3 py-2 text-[#1d1d1f] dark:bg-[#f5f5f7]/10 dark:text-[#f5f5f7]",
  sidebarSelection: "",
  card: "rounded-xl border-none bg-[#f7f7f7] dark:bg-[#252525]",
  row: "min-h-11 rounded-lg px-3 py-2 active:bg-[#000000]/8 dark:active:bg-[#ffffff]/10",
  button: {
    label: "font-normal",
    primary: "min-h-11 items-center justify-center rounded-lg bg-[#0064e1] px-4 py-2 text-white " + press + " dark:bg-[#0059d1]",
    secondary:
      "min-h-11 items-center justify-center rounded-lg border border-[#000000]/12 bg-white px-4 py-2 text-[#1d1d1f] active:bg-[#000000]/8 dark:border-[#ffffff]/15 dark:bg-[#3a3a3c] dark:text-[#f5f5f7] dark:active:bg-[#ffffff]/12",
    destructive: "min-h-11 items-center justify-center rounded-lg bg-[#c4160d] px-4 py-2 text-white " + press + " dark:bg-[#ff453a] dark:text-black",
    // AppKit push buttons have no hover change; macOS keeps rest.
    plain: "min-h-11 items-center justify-center rounded-lg px-3 py-2 active:opacity-70",
    disabled: "min-h-11 items-center justify-center rounded-lg bg-[#000000]/8 px-4 py-2 text-[#636366] dark:bg-[#ffffff]/10 dark:text-[#b4b4b9]",
  },
  input:
    "rounded-lg border border-[#86868b] bg-white px-3 py-2 text-[13px] leading-[16px] text-[#1d1d1f] focus:border-[#007aff] dark:border-[#85858b] dark:bg-[#1c1c1e] dark:text-[#f5f5f7] dark:focus:border-[#0a84ff]",
  chip: {
    on: "min-h-11 items-center justify-center rounded-full border border-[#0064e1] bg-[#0064e1] px-4 py-2 text-white dark:border-[#0059d1] dark:bg-[#0059d1]",
    off: "min-h-11 items-center justify-center rounded-full border border-[#000000]/14 bg-white px-4 py-2 text-[#1d1d1f] active:bg-[#000000]/8 dark:border-[#ffffff]/16 dark:bg-[#2c2c2e] dark:text-[#f5f5f7] dark:active:bg-[#ffffff]/10",
  },
  sheet: "rounded-2xl border border-[#000000]/12 bg-[#f9f9fb]/95 shadow-xl shadow-black/15 backdrop-blur-2xl dark:border-[#ffffff]/14 dark:bg-[#2c2c2e]/95 dark:shadow-black/50",
  dialog: "rounded-2xl border border-[#000000]/12 bg-[#f9f9fb] shadow-xl shadow-black/15 dark:border-[#ffffff]/14 dark:bg-[#2c2c2e] dark:shadow-black/50",
  backdrop: "bg-black/25 dark:bg-black/50",
  toast: "rounded-xl border border-[#000000]/10 bg-white px-4 py-3 shadow-lg shadow-black/15 dark:border-[#ffffff]/12 dark:bg-[#2c2c2e] dark:shadow-black/50",
  separator: "h-px bg-black/6 dark:bg-white/5",
  separatorBorder: "border-black/6 dark:border-white/5",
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
    fill: "bg-[#0064e1] dark:bg-[#0059d1]",
    icon: "text-[#0088ff]",
    on: "text-white",
    soft: "bg-[#007aff]/12 dark:bg-[#0a84ff]/20",
    border: "border-[#007aff]/40 dark:border-[#0a84ff]/50",
  },
  text: {
    primary: "text-[#1d1d1f] dark:text-[#f5f5f7]",
    // #636366: #6e6e73 on the flat #f7f7f7 card well is 4.34:1, below AA.
    secondary: "text-[#636366] dark:text-[#aeaeb2]",
    muted: "text-[#636366] dark:text-[#a8a8ad]",
    onAccent: "text-white dark:text-white",
    danger: "text-[#c4160d] dark:text-[#ff857a]",
    success: "text-[#116329] dark:text-[#7be495]",
    warning: "text-[#8a5a00] dark:text-[#f5c211]",
  },
  danger: { soft: "bg-[#ff3b30]/10 dark:bg-[#ff453a]/15", border: "border-[#ff3b30]/30 dark:border-[#ff453a]/40" },
  motion: { fast: 100, duration: 150, slow: 220, easing: "ease-out", transition: "transition-colors duration-150 ease-out motion-reduce:transition-none motion-reduce:duration-0" },
  glassStyle: { backdropFilter: "blur(12px) saturate(1.8)" },
  backdropStyle: { backdropFilter: "blur(2px)" },
};

const win: LookTokens = {
  os: "windows",
  type: {
    body: "text-sm leading-5 font-normal",
    title: "text-[28px] leading-9 font-semibold",
    screenTitle: "text-[28px] leading-9 font-semibold",
  },
  focusRing: { width: 2, offset: 1, light: "#000000", dark: "#ffffff", innerLight: "#f3f3f3", innerDark: "#202020" },
  sidebarWidth: 320,
  window: "bg-[#f3f3f3] dark:bg-[#202020]",
  page: "bg-[#f3f3f3] dark:bg-[#202020]",
  sidebar: "bg-[#f3f3f3]/80 backdrop-blur-2xl backdrop-saturate-150 dark:bg-[#202020]/80",
  sidebarFallback: "bg-[#f3f3f3] dark:bg-[#202020]",
  titleBar: "bg-[#f3f3f3]/80 backdrop-blur-2xl backdrop-saturate-150 dark:bg-[#202020]/80",
  titleBarFallback: "bg-[#f3f3f3] dark:bg-[#202020]",
  sidebarRow:
    "relative min-h-11 flex-row items-center gap-3 rounded px-3 py-2 text-[#1a1a1a] hover:bg-black/[0.035] active:bg-[#000000]/6 dark:text-[#ffffff] dark:hover:bg-white/[0.06] dark:active:bg-[#ffffff]/8",
  sidebarRowActive:
    "relative min-h-11 flex-row items-center gap-3 rounded bg-black/[0.035] px-3 py-2 text-[#1a1a1a] dark:bg-white/[0.06] dark:text-[#ffffff]",
  // WinUI NavigationView selection indicator: short accent pill at the left.
  sidebarSelection: "absolute left-0 h-4 w-[3px] rounded-full bg-[#0067c0] dark:bg-[#4cc2ff]",
  card: "rounded-lg border border-[#e5e5e5] bg-[#fbfbfb] dark:border-[#1d1d1d] dark:bg-[#2b2b2b]",
  row: "rounded px-3 py-2 hover:bg-black/[0.035] active:bg-[#000000]/6 dark:hover:bg-white/[0.06] dark:active:bg-[#ffffff]/8",
  button: {
    label: "font-normal",
    primary:
      "min-h-11 items-center justify-center rounded bg-[#0067c0] px-[11px] py-[5px] text-white hover:bg-[#0067c0]/90 " + press + " dark:bg-[#4cc2ff] dark:text-black dark:hover:bg-[#4cc2ff]/90",
    secondary:
      "min-h-11 items-center justify-center rounded border border-[#d1d1d1] bg-[#fbfbfb] px-[11px] py-[5px] text-[#1a1a1a] hover:bg-[#f9f9f9]/50 active:bg-[#f5f5f5] dark:border-[#4a4a4a] dark:bg-[#2d2d2d] dark:text-[#ffffff] dark:hover:bg-[#ffffff]/8 dark:active:bg-[#383838]",
    destructive:
      "min-h-11 items-center justify-center rounded bg-[#c42b1c] px-[11px] py-[5px] text-white hover:bg-[#c42b1c]/90 " + press + " dark:bg-[#ff99a4] dark:text-black dark:hover:bg-[#ff99a4]/90",
    plain:
      "min-h-11 items-center justify-center rounded px-3 py-2 hover:bg-black/[0.035] active:opacity-70 dark:hover:bg-white/[0.06]",
    disabled:
      "min-h-11 items-center justify-center rounded bg-[#000000]/6 px-[11px] py-[5px] text-[#616161] dark:bg-[#ffffff]/8 dark:text-[#b0b0b0]",
  },
  // WinUI TextBox Focused: border 1,1,1,2 (TextControlBorderThemeThicknessFocused,
  // Common_themeresources.xaml:10) with the accent on the bottom 2 px
  // (TextControlElevationBorderFocusedBrush, TextBox_themeresources.xaml:57,164)
  // and the fill ControlFillColorInputActive (#FFFFFF light, #B31E1E1E dark over
  // page #202020 -> #1f1f1f; Common_themeresources_any.xaml:231,21).
  input:
    "rounded border border-[#858585] bg-white px-[10px] py-[5px] text-sm leading-5 text-[#1a1a1a] focus:border-t focus:border-r focus:border-l focus:border-b-2 focus:border-b-[#0067c0] dark:border-[#7a7a7a] dark:bg-[#2b2b2b] dark:text-[#ffffff] dark:focus:bg-[#1f1f1f] dark:focus:border-b-[#4cc2ff]",
  chip: {
    on: "min-h-11 items-center justify-center rounded border border-[#0067c0] bg-[#0067c0] px-4 py-2 text-white hover:bg-[#0067c0]/90 dark:border-[#4cc2ff] dark:bg-[#4cc2ff] dark:text-black dark:hover:bg-[#4cc2ff]/90",
    off: "min-h-11 items-center justify-center rounded border border-[#d1d1d1] bg-[#fbfbfb] px-4 py-2 text-[#1a1a1a] hover:bg-[#f9f9f9]/50 active:bg-[#f5f5f5] dark:border-[#4a4a4a] dark:bg-[#2d2d2d] dark:text-[#ffffff] dark:hover:bg-[#ffffff]/8 dark:active:bg-[#383838]",
  },
  sheet: "rounded-lg border border-[#e5e5e5] bg-[#f9f9f9] shadow-xl shadow-black/15 dark:border-[#3a3a3a] dark:bg-[#2b2b2b] dark:shadow-black/50",
  dialog: "rounded-lg border border-[#e5e5e5] bg-[#f9f9f9] shadow-xl shadow-black/15 dark:border-[#3a3a3a] dark:bg-[#2b2b2b] dark:shadow-black/50",
  backdrop: "bg-black/30 dark:bg-black/55",
  toast: "rounded-lg border border-[#e5e5e5] bg-white px-4 py-3 shadow-lg shadow-black/15 dark:border-[#3a3a3a] dark:bg-[#2b2b2b] dark:shadow-black/50",
  separator: "h-px bg-black/6 dark:bg-white/8",
  separatorBorder: "border-black/6 dark:border-white/8",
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
  radius: { window: "rounded-lg", card: "rounded-lg", control: "rounded", pill: "rounded-full" },
  shadow: { card: "shadow-none", floating: "shadow-xl shadow-black/15 dark:shadow-black/50" },
  accent: {
    text: "text-[#005fb8] dark:text-[#60cdff]",
    fill: "bg-[#0067c0] dark:bg-[#4cc2ff]",
    icon: "text-[#0067c0] dark:text-[#4cc2ff]",
    on: "text-white dark:text-black",
    soft: "bg-[#005fb8]/10 dark:bg-[#60cdff]/16",
    border: "border-[#005fb8]/40 dark:border-[#60cdff]/50",
  },
  text: {
    primary: "text-[#1a1a1a] dark:text-[#ffffff]",
    secondary: "text-[#5d5d5d] dark:text-[#c9c9c9]",
    muted: "text-[#616161] dark:text-[#a0a0a0]",
    onAccent: "text-white dark:text-black",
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
  type: {
    body: "text-[11pt] leading-[140%] font-normal",
    title: "text-[24px] font-extrabold",
    screenTitle: "text-[24px] font-extrabold",
  },
  focusRing: { width: 2, offset: -2, light: "#3584e4", dark: "#78aeed", innerLight: "", innerDark: "" },
  sidebarWidth: 280,
  window: "bg-[#fafafb] dark:bg-[#222226]",
  page: "bg-[#fafafb] dark:bg-[#222226]",
  sidebar: "bg-[#ebebed] dark:bg-[#2e2e32]",
  sidebarFallback: "bg-[#ebebed] dark:bg-[#2e2e32]",
  titleBar: "bg-[#ebebeb]/85 dark:bg-[#272727]/85",
  titleBarFallback: "bg-[#ebebeb] dark:bg-[#272727]",
  sidebarRow:
    "min-h-11 flex-row items-center gap-3 rounded-[9px] px-3 py-2 text-[#1d1d1d] hover:bg-[#1d1d1d]/7 active:bg-[#000000]/8 dark:text-[#ffffff] dark:hover:bg-[#ffffff]/7 dark:active:bg-[#ffffff]/8",
  sidebarRowActive:
    "min-h-11 flex-row items-center gap-3 rounded-[9px] bg-[#1d1d1d]/10 px-3 py-2 text-[#1d1d1d] dark:bg-[#ffffff]/10 dark:text-[#ffffff]",
  sidebarSelection: "",
  card: "rounded-xl border border-[#000000]/10 bg-white dark:border-[#ffffff]/10 dark:bg-[#303030]",
  row: "rounded-[9px] px-3 py-2 hover:bg-[#1d1d1d]/7 active:bg-[#000000]/6 dark:hover:bg-[#ffffff]/7 dark:active:bg-[#ffffff]/8",
  button: {
    label: "font-bold",
    // Adwaita #3584e4 with white text is 3.77:1, below AA; keep #1c71d8 (4.77:1).
    // Hover: libadwaita lightens the accent 10 % (white overlay); white text then is 4.05:1,
    // below AA, so hover darkens the fill 10 % instead (#1966c2, 5.66:1).
    primary: "min-h-11 items-center justify-center rounded-[9px] bg-[#1c71d8] px-[10px] py-[5px] text-white hover:bg-[#1966c2] " + press + " dark:bg-[#1c71d8] dark:hover:bg-[#1966c2]",
    // Flat libadwaita fill: color-mix(in srgb, currentColor 10%, transparent)
    // (_buttons.scss L1), no border; hover 15 % and pressed 30 % are the
    // toolkit's $button_hover_color and $button_active_color.
    secondary:
      "min-h-11 items-center justify-center rounded-[9px] bg-[#1d1d1d]/10 px-[10px] py-[5px] text-[#1d1d1d] hover:bg-[#1d1d1d]/15 active:bg-[#1d1d1d]/30 dark:bg-[#ffffff]/10 dark:text-[#ffffff] dark:hover:bg-[#ffffff]/15 dark:active:bg-[#ffffff]/30",
    destructive:
      "min-h-11 items-center justify-center rounded-[9px] bg-[#e01b24] px-[10px] py-[5px] text-white hover:bg-[#ca1820] " + press + " dark:bg-[#ff7b63] dark:text-black dark:hover:bg-[#e66f59]",
    plain:
      "min-h-11 items-center justify-center rounded-[9px] px-3 py-2 hover:bg-[#1d1d1d]/7 active:opacity-70 dark:hover:bg-[#ffffff]/7",
    disabled:
      "min-h-11 items-center justify-center rounded-[9px] bg-[#000000]/6 px-[10px] py-[5px] text-[#5e5c64] dark:bg-[#ffffff]/8 dark:text-[#b0afac]",
  },
  input:
    "rounded-[9px] border border-[#888888] bg-white px-[9px] py-2 text-[11pt] leading-[140%] text-[#1d1d1d] focus:border-[#3584e4] dark:border-[#7e7e7e] dark:bg-[#1e1e1e] dark:text-[#ffffff] dark:focus:border-[#78aeed]",
  chip: {
    on: "min-h-11 items-center justify-center rounded-[9px] border border-[#1c71d8] bg-[#1c71d8] px-4 py-2 text-white hover:bg-[#1966c2] dark:border-[#1c71d8] dark:bg-[#1c71d8] dark:hover:bg-[#1966c2]",
    off: "min-h-11 items-center justify-center rounded-[9px] bg-[#1d1d1d]/10 px-4 py-2 text-[#1d1d1d] hover:bg-[#1d1d1d]/15 active:bg-[#1d1d1d]/30 dark:bg-[#ffffff]/10 dark:text-[#ffffff] dark:hover:bg-[#ffffff]/15 dark:active:bg-[#ffffff]/30",
  },
  sheet: "rounded-2xl border border-[#000000]/12 bg-[#fafafa] shadow-xl shadow-black/15 dark:border-[#ffffff]/12 dark:bg-[#303030] dark:shadow-black/50",
  dialog: "rounded-2xl border border-[#000000]/12 bg-[#fafafa] shadow-xl shadow-black/15 dark:border-[#ffffff]/12 dark:bg-[#303030] dark:shadow-black/50",
  backdrop: "bg-black/30 dark:bg-black/55",
  toast: "rounded-xl border border-[#000000]/10 bg-white px-4 py-3 shadow-lg shadow-black/15 dark:border-[#ffffff]/12 dark:bg-[#303030] dark:shadow-black/50",
  separator: "h-px bg-black/12 dark:bg-black/36",
  separatorBorder: "border-black/15 dark:border-white/15",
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
  radius: { window: "rounded-[15px]", card: "rounded-xl", control: "rounded-[9px]", pill: "rounded-full" },
  shadow: { card: "shadow-none", floating: "shadow-xl shadow-black/15 dark:shadow-black/50" },
  accent: {
    text: "text-[#1a66c4] dark:text-[#78aeed]",
    // Adwaita #3584e4 with white text is 3.77:1, below AA; keep #1c71d8 (4.77:1).
    fill: "bg-[#1c71d8] dark:bg-[#1c71d8]",
    icon: "text-[#3584e4] dark:text-[#78aeed]",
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

export type ChromeLook = { sidebar: string; titleBar: string; style: Record<string, any> };

// chromeLook paints no fill and no CSS blur while the window shows its
// material (nsgo ui/shell.go Chrome returns 0 then), and keeps each OS's
// fallback fill and blur where no material shows (test captures, Linux
// without a compositor).
export function chromeLook(showsMaterial: boolean): ChromeLook {
  if (showsMaterial) return { sidebar: "bg-transparent", titleBar: "bg-transparent", style: {} };
  return {
    sidebar: look.sidebar,
    titleBar: look.os === "linux" ? look.titleBarFallback : look.titleBar,
    style: look.os === "linux" ? {} : look.glassStyle,
  };
}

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

// The nsgo theme with the same values (app/nsgo_theme.go). It makes them class
// names: text with no colour is primary, then text-text-secondary, bg-surface.
applyTheme(look.os);

// Motion durations in milliseconds; reduce motion turns motions into 0 ms
// (core.Motion.Play lands a motion at once when ReduceMotion is set).
export const motion = {
  fast: look.motion.fast,
  duration: look.motion.duration,
  slow: look.motion.slow,
  easing: look.motion.easing,
};
