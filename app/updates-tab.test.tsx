// Updates settings tab wiring: the tab shows the running version, and its
// "Check for updates" button reaches NSGo's updater.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
  await app.press("id:nav-settings");
}

test("updates tab shows the running version and checks through NSGo", async () => {
  const app = await open("App.tsx", {
    width: 1366,
    height: 900,
    updater: { managed: "self", automaticChecks: true },
  });
  app.onUpdateCheck(() => ({
    app: "app",
    current: "0.1.0",
    version: "0.2.0",
    url: "https://example.com/app-0.2.0",
  }));
  await signIn(app);
  await app.press("id:settings-nav-updates");
  // Headless tests carry no build stamp, so the tab falls back to "development".
  expect(app.value("id:updates-version")).toBe("development");
  await app.press("id:updates-check");
  expect(app.updateChecks().some((c: any) => !c.background)).toBe(true);
  expect(String(app.value("id:updates-status-line")).includes("0.2.0")).toBe(true);
  await app.press("id:sign-out");
});
