// Every screen of the app in light and dark, each saved as a PNG by
// screenshot("<os>/<scheme>/<screen>") (docs/spec/native-ui.md Proof).
// Headless the screenshot call only checks its path, so the suite stays fast.
import { expect, open, test } from "nsgo/test";
import { cells, seed } from "app/gallerytest";
import { lookFor, looks } from "./ui/look";

const screens = [
  "AccountSettingsTab",
  "AppearanceSettingsTab",
  "Cash",
  "CountersSettingsTab",
  "Customers",
  "Dashboard",
  "DataSettingsTab",
  "DiscountsSettingsTab",
  "Expenses",
  "Inventory",
  "KitchenCore",
  "Kitchen",
  "Login",
  "LoyaltySettingsTab",
  "MobileAccessSettingsTab",
  "OrderFlowSettingsTab",
  "Orders",
  "PaymentMethodsSection",
  "PosCartLine",
  "PosCustomerPicker",
  "PosDiscountFields",
  "PosDiscountSheet",
  "PosPaid",
  "PosTablePicker",
  "Pos",
  "PosWorkflowSettingsTab",
  "PrivacySettingsTab",
  "ProductOptionsSheet",
  "Products",
  "QrMenuSettingsTab",
  "RecipeSection",
  "Role",
  "ServerAppSettingsTab",
  "Settings",
  "Split",
  "Staff",
  "StationsSection",
  "Tables",
  "TaxSection",
  "UpdatesSettingsTab",
  "Waiter",
  "WhatsAppSection",
];

// The OS and look the app itself runs as, posted by zz-gallery.tsx: the test
// file's own platform is the headless host (ios), also under -target.
let appEnv = { platform: "", look: "" };

async function appOS(): Promise<string> {
  if (appEnv.look !== "") return appEnv.look;
  const app = await open("zz-gallery.tsx", {
    width: 1280,
    height: 800,
    host: { params: { screen: "Split" }, handlers: { env: null } },
  });
  await app.waitFor("id:gallery-screen-Split");
  const post = app.host.posts().find((p: any) => p && p.name === "env");
  const data: any = post ? post.data : null;
  appEnv = {
    platform: String((data && data.platform) || ""),
    look: String((data && data.look) || "linux"),
  };
  return appEnv.look;
}

function colorClass(util: string): string {
  if (util === "text-white" || util === "bg-white") return "#ffffff";
  if (util === "text-black" || util === "bg-black") return "#000000";
  const m = util.match(/^(?:bg|text)-\[(#[0-9a-fA-F]{6})\]$/);
  return m ? m[1] : "";
}

function tokenColor(classes: string, scheme: "light" | "dark", prop: "bg" | "text"): string {
  let found = "";
  for (const raw of classes.split(/\s+/)) {
    const parts = raw.split(":");
    if (parts.length > 2) continue;
    if (parts.length === 2 && parts[0] !== "dark") continue;
    const dark = parts.length === 2;
    if ((scheme === "dark") !== dark) continue;
    const util = parts[parts.length - 1];
    if (!util.startsWith(prop + "-")) continue;
    const c = colorClass(util);
    if (c !== "") found = c;
  }
  return found;
}

function channel(v: number): number {
  const c = v / 255;
  return c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
}

function luminance(hex: string): number {
  const r = parseInt(hex.slice(1, 3), 16);
  const g = parseInt(hex.slice(3, 5), 16);
  const b = parseInt(hex.slice(5, 7), 16);
  return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b);
}

function contrast(a: string, b: string): number {
  const la = luminance(a);
  const lb = luminance(b);
  const hi = Math.max(la, lb);
  const lo = Math.min(la, lb);
  return (hi + 0.05) / (lo + 0.05);
}

// WCAG 2.1 AA: body text 4.5:1 min; large text (18 px up, or 14 px bold up) 3:1.
// Every pair below is body-size text in the app, so it needs 4.5:1.
test("contrast meets WCAG AA for text on accent and secondary text, every OS light and dark", () => {
  const failures: string[] = [];
  for (const key of ["macos", "windows", "linux"] as const) {
    const t = looks[key];
    for (const scheme of ["light", "dark"] as const) {
      const pairs: [string, string, string][] = [
        ["primary button text on accent", tokenColor(t.text.onAccent, scheme, "text"), tokenColor(t.button.primary, scheme, "bg")],
        ["selected chip text on accent", tokenColor(t.text.onAccent, scheme, "text"), tokenColor(t.chip.on, scheme, "bg")],
        ["secondary text on page", tokenColor(t.text.secondary, scheme, "text"), tokenColor(t.page, scheme, "bg")],
        ["secondary text on card", tokenColor(t.text.secondary, scheme, "text"), tokenColor(t.card, scheme, "bg")],
      ];
      for (const [name, fg, bg] of pairs) {
        if (fg === "" || bg === "") {
          failures.push(key + " " + scheme + " " + name + ": missing color (fg=" + fg + ", bg=" + bg + ")");
          continue;
        }
        const ratio = contrast(fg, bg);
        if (ratio < 4.5) {
          failures.push(key + " " + scheme + " " + name + " " + fg + " on " + bg + " = " + ratio.toFixed(2) + " < 4.5");
        }
      }
    }
  }
  expect(failures).toEqual([]);
});

test("look tokens exist for macOS, Windows and Linux with light and dark forms", async () => {
  for (const key of ["macos", "windows", "linux"] as const) {
    const t = looks[key];
    expect(t.os).toBe(key);
    for (const value of [
      t.page,
      t.sidebar,
      t.titleBar,
      t.card,
      t.button.primary,
      t.input,
      t.chip.off,
      t.sheet,
      t.backdrop,
      t.toast,
      t.separator,
      t.separatorBorder,
      t.well,
      t.warning.box,
      t.warning.text,
      t.pill.neutral,
      t.pill.success,
      t.pill.warning,
      t.pill.info,
      t.pill.danger,
      t.dot.neutral,
      t.dot.success,
      t.dot.warning,
      t.dot.info,
      t.dot.danger,
      t.text.primary,
      t.text.success,
      t.text.warning,
    ]) {
      expect(value).toContain("dark:");
    }
    if (key === "linux") {
      expect(typeof t.glassStyle).toBe("object");
    } else {
      expect(t.glassStyle.backdropFilter).toContain("blur");
    }
    expect(t.motion.duration).toBe(150);
  }
  expect(lookFor("macos").os).toBe("macos");
  expect(lookFor("windows").os).toBe("windows");
  expect(lookFor("linux").os).toBe("linux");
  await appOS();
  expect(appEnv.look).toBe(lookFor(appEnv.platform).os);
});

for (const scheme of ["light", "dark"] as const) {
  test("renders every screen in " + scheme, async () => {
    const os = await appOS();
    const app = await open("zz-gallery.tsx", {
      width: 1280,
      height: 800,
      colorScheme: scheme,
      host: { params: { screen: screens[0] } },
    });
    for (const name of screens) {
      await app.host.send("screen", name);
      await app.waitFor("id:gallery-screen-" + name);
      await app.screenshot(os + "/" + scheme + "/" + name);
    }
  });

  test("renders App, Device and Kds in " + scheme, async () => {
    const os = await appOS();
    const app = await open("App.tsx", { width: 1280, height: 800, colorScheme: scheme });
    await app.press("id:pin-user-f6b9ae83-0e5e-49aa-acf9-d867be72185f");
    for (const d of "1234") await app.press("id:pin-digit-" + d);
    await app.press("id:sign-in");
    await app.waitFor("id:shell");
    await app.screenshot(os + "/" + scheme + "/App");

    const device = await open("Device.tsx", { width: 1280, height: 800, colorScheme: scheme });
    await device.waitFor("text:FloCafe");
    await device.screenshot(os + "/" + scheme + "/Device");

    const kds = await open("Kds.tsx", { width: 1280, height: 800, colorScheme: scheme });
    await kds.waitFor("id:kds-pin");
    await kds.screenshot(os + "/" + scheme + "/Kds");
  });
}

// A2 gallery matrix (docs/spec/ux-polish.md): every cell of app/gallery_seed.go
// renders and saves <os>/<scheme>/<Screen>@<WxH>-<scale>-<state>.png. The old
// stems above stay at the default size for the Pages site comparison.
test("renders the gallery matrix", async () => {
  const os = await appOS();
  const list: any[] = cells();
  expect(list.length).toBeGreaterThan(0);
  await seed("dense");
  let current = "dense";
  let rev = 0;
  let prevKey = "";
  let prevScheme = "";
  let viewW = 0;
  let viewH = 0;
  const first = list[0];
  const app = await open("zz-gallery.tsx", {
    width: first.width,
    height: first.height,
    colorScheme: first.scheme,
    host: { params: { screen: first.screen, state: first.state, scale: first.scale } },
  });
  try {
    for (const cell of list) {
      if (cell.state !== current) {
        await seed(cell.state);
        current = cell.state;
      }
      if (viewW !== cell.width || viewH !== cell.height) {
        await app.setViewport(cell.width, cell.height);
        viewW = cell.width;
        viewH = cell.height;
      }
      const key = cell.screen + "|" + cell.state + "|" + cell.scale + "|" + cell.width + "|" + cell.height;
      const keep = prevKey === key && prevScheme === "light" && cell.scheme === "dark";
      if (!keep) rev++;
      await app.host.send("screen", {
        name: cell.screen,
        state: cell.state,
        scale: cell.scale,
        scheme: cell.scheme,
        rev,
        keep,
      });
      expect(app.shows("id:gallery-screen-" + cell.screen)).toBe(true);
      if (!keep) {
        for (const action of cell.actions || []) {
          await app.press(action);
        }
      }
      const stem = cell.screen + "@" + cell.width + "x" + cell.height + "-" + cell.scale + "-" + cell.state;
      await app.screenshot(os + "/" + cell.scheme + "/" + stem);
      prevKey = key;
      prevScheme = cell.scheme;
    }
  } finally {
    await seed("shared");
  }
});
