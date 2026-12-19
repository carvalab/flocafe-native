// Showcase screenshots for the public site: the full app (shell with sidebar
// plus the screen) at 1440x900 with the dense seed's real data, light and dark,
// saved as <os>/<scheme>/showcase-<name>. The name starts with zz-gallery so
// the CI gallery jobs run it with no workflow change. Every state asserts its
// key content, so a broken capture fails the test instead of publishing an
// empty picture. Headless screenshot only checks its path, so the suite is fast.
import { expect, open, test } from "nsgo/test";
import { seed } from "app/gallerytest";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

// The three product tiles pressed on the POS: the first three tiles of the
// catalog, so the grid stays at its top and the three cart lines all show
// above the totals. They add up to 402.00.
const cartProducts = ["prod-001", "prod-002", "prod-003"];

// The OS and look the app itself runs as, posted by zz-gallery.tsx: the test
// file's own platform is the headless host (ios), also under -target.
let appLook = "";

async function appOS(): Promise<string> {
  if (appLook !== "") return appLook;
  const app = await open("zz-gallery.tsx", {
    width: 1280,
    height: 800,
    host: { params: { screen: "Split" }, handlers: { env: null } },
  });
  await app.waitFor("id:gallery-screen-Split");
  const post = app.host.posts().find((p: any) => p && p.name === "env");
  const data: any = post ? post.data : null;
  appLook = String((data && data.look) || "linux");
  return appLook;
}

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
  await app.waitFor("id:shell");
}

function countTexts(app: any, re: RegExp): number {
  return app.texts().filter((t: string) => re.test(t)).length;
}

for (const scheme of ["light", "dark"] as const) {
  test("captures the showcase screens in " + scheme, async () => {
    const os = await appOS();
    await seed("dense");
    try {
      const app = await open("App.tsx", { width: 1440, height: 900, colorScheme: scheme });
      await signIn(app);

      // 1. POS: table 1, three product lines in the cart, so the cart, the
      // totals and the Pay button show.
      await app.press("id:table-1");
      for (const id of cartProducts) await app.press("id:product-" + id);
      await app.waitFor("id:total");
      for (const id of cartProducts) expect(app.shows("id:qty-" + id)).toBe(true);
      expect(/^₹[1-9]/.test(String(app.value("id:total")))).toBe(true);
      await app.screenshot(os + "/" + scheme + "/showcase-pos");

      // 2. Pay: the same cart, cash method, 500.00 typed on the number pad,
      // so the due amount, the quick tender chips, the pad and the change show.
      await app.press("id:pay");
      await app.waitFor("id:numpad-exact");
      for (const k of ["5", "0", "0"]) await app.press("id:numpad-" + k);
      expect(app.value("id:tendered")).toBe("500");
      const due = String(app.value("id:due"));
      expect(/^₹[1-9]/.test(due)).toBe(true);
      expect(/^₹[1-9]/.test(String(app.value("id:change")))).toBe(true);
      // The first quick tender chip is labelled with the exact due amount.
      expect(app.shows("id:tender-quick-" + due)).toBe(true);
      await app.screenshot(os + "/" + scheme + "/showcase-pay");

      // 3. Kitchen: the board is a device screen (Kds.tsx and the Kitchen role
      // gate), not a shell route, so it opens the gallery entry with the same
      // dense seed's real open tickets as the station's display. The right
      // third of the board stays blank at 1440 px: the ticket cards wrap two
      // per row (KitchenCore.tsx w-full md:w-1/2 lg:w-1/3 in a gap-4 row).
      const kds = await open("zz-gallery.tsx", {
        width: 1440,
        height: 900,
        colorScheme: scheme,
        host: { params: { screen: "KitchenCore", state: "dense" } },
      });
      await kds.waitFor("id:ticket-1");
      await kds.screenshot(os + "/" + scheme + "/showcase-kitchen");
      expect(kds.shows("id:kitchen-title")).toBe(true);
      expect(kds.shows("id:kitchen-station-st-demo-kitchen")).toBe(true);
      // Each ticket header is "<table> · <order number>"; the dense seed has 20
      // open kitchen tickets and the board shows them all.
      expect(countTexts(kds, /ORD-\d{4}/)).toBeGreaterThanOrEqual(5);
      expect(kds.shows("id:kitchen-error")).toBe(false);
      expect(kds.shows("id:kitchen-empty")).toBe(false);

      // 4. Tables: the seeded tables with their mixed statuses. The list view
      // is the one captured: on the floor view the long seeded product names
      // run past the right edge of the w-56 cards at 1440 px.
      await app.press("id:nav-tables");
      await app.waitFor("id:tables-screen");
      await app.waitFor("id:table-card-tbl-30");
      await app.screenshot(os + "/" + scheme + "/showcase-tables");
      expect(app.shows("id:tables-error")).toBe(false);
      expect(app.shows("id:tables-empty")).toBe(false);
      expect(countTexts(app, /^Table \d+$/)).toBeGreaterThanOrEqual(20);
      const statuses = ["Available", "Occupied", "Reserved", "Cleaning"];
      const shown = statuses.filter((s) => countTexts(app, new RegExp("^" + s + "$")) > 0);
      expect(shown.length).toBeGreaterThanOrEqual(3);

      // 5. Dashboard: today, with the sales cards and the sales-by-hour chart.
      await app.press("id:nav-dashboard");
      await app.waitFor("id:dash-sales");
      await app.screenshot(os + "/" + scheme + "/showcase-dashboard");
      expect(/^₹[1-9]/.test(String(app.value("id:dash-sales")))).toBe(true);
      expect(Number(app.value("id:dash-orders"))).toBeGreaterThan(0);
      expect(app.shows("id:dash-hours-chart")).toBe(true);
      expect(app.shows("id:dashboard-error")).toBe(false);
      expect(app.shows("id:dash-no-products")).toBe(false);

      // 6. Orders: the orders list. The 7 days range, not Today: the seed
      // stamps its 500 past orders from the current time backward, so a run
      // just after midnight shows almost nothing under Today.
      await app.press("id:nav-orders");
      await app.waitFor("id:order-latest");
      await app.press("id:orders-range-7d");
      await app.waitUntil(() => app.count("text:/ORD-/") >= 10);
      await app.screenshot(os + "/" + scheme + "/showcase-orders");
      expect(app.shows("id:orders-error")).toBe(false);
      expect(app.shows("id:orders-empty")).toBe(false);
      expect(countTexts(app, /ORD-\d{4}/)).toBeGreaterThanOrEqual(10);
    } finally {
      await seed("shared");
    }
  });
}
