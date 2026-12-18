import { setColorScheme } from "nsgo";

// Applies the store theme with NSGo's appearance switch (nsgo/types index.d.ts
// setColorScheme); dark: classes follow it.
export function applyTheme(mode: string) {
  setColorScheme(mode === "light" || mode === "dark" ? mode : "system");
}
