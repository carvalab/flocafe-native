// QR menu, Mobile Access and Server App settings tabs (usage-25 slice B2).
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
  await app.press("id:nav-settings");
}

test("QR menu tab shows the menu QR and its download and print", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-qr-menu");
  expect(app.shows("id:qr-menu-section")).toBe(true);
  expect(app.shows("id:qr-menu-qr")).toBe(true);
  expect(String(app.value("id:qr-menu-url")).endsWith("/menu")).toBe(true);
  await app.press("id:qr-menu-download");
  expect(String(app.value("id:qr-menu-status")).includes("qr-menu.png")).toBe(true);
  await app.press("id:qr-menu-print");
  expect(String(app.value("id:qr-menu-status")).includes("qr-menu-card.html")).toBe(true);
  await app.press("id:qr-menu-publish");
  expect(String(app.value("id:qr-menu-error")).includes("not configured")).toBe(true);
  await app.press("id:sign-out");
});

test("Mobile access tab shows cloud state and the local hub QR", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-mobile-access");
  expect(app.shows("id:mobile-access-section")).toBe(true);
  expect(app.value("id:mobile-cloud-state")).toBe("Not registered");
  expect(String(app.value("id:mobile-hub-url")).startsWith("https://")).toBe(true);
  expect(app.shows("id:mobile-hub-qr")).toBe(true);
  await app.press("id:mobile-cloud-register");
  expect(String(app.value("id:mobile-access-error")).includes("not configured")).toBe(true);
  await app.press("id:sign-out");
});

test("Server app tab toggles settings and lists paired devices", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-server-app");
  expect(app.shows("id:server-app-section")).toBe(true);
  expect(app.shows("id:server-app-enabled-state >> state:checked")).toBe(true);
  expect(app.shows("id:server-app-bill-printing-state >> state:unchecked")).toBe(true);
  await app.press("id:server-app-bill-printing");
  expect(app.shows("id:server-app-bill-printing-state >> state:checked")).toBe(true);
  expect(app.value("id:server-app-status")).toBe("Saved");
  await app.press("id:server-app-enabled");
  expect(app.shows("id:server-app-enabled-state >> state:unchecked")).toBe(true);
  expect(app.shows("id:server-app-hidden-hint")).toBe(true);
  await app.press("id:server-app-enabled");
  expect(app.shows("id:server-app-enabled-state >> state:checked")).toBe(true);
  expect(app.shows("id:server-app-devices-empty")).toBe(true);
  await app.press("id:server-app-refresh");
  expect(String(app.value("id:server-app-mdns-url")).startsWith("https://")).toBe(true);
  // Put the default back the way the test found it.
  await app.press("id:server-app-bill-printing");
  expect(app.shows("id:server-app-bill-printing-state >> state:unchecked")).toBe(true);
  await app.press("id:sign-out");
});
