// Data and Updates settings tabs (usage-25 slice B1).
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
  await app.press("id:nav-settings");
}

test("data tab toggles local backup, sets Master PIN, makes and restores a backup", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-data");
  expect(app.shows("id:data-section")).toBe(true);
  expect(app.shows("id:data-local-toggle-state >> state:checked")).toBe(true);
  await app.press("id:data-local-toggle");
  expect(app.shows("id:data-local-toggle-state >> state:unchecked")).toBe(true);
  expect(app.value("id:data-status")).toBe("Saved");
  await app.press("id:data-local-toggle");

  await app.press("id:data-pin-open");
  await app.type("id:data-pin-new", "1234");
  await app.type("id:data-pin-confirm-input", "1234");
  await app.press("id:data-pin-save");
  expect(app.value("id:data-status")).toBe("Master PIN saved");
  expect(app.value("id:data-pin-status")).toBe("Master PIN is set");

  await app.press("id:data-create-backup");
  await app.type("id:data-prompt-pin", "1234");
  await app.press("id:data-prompt-confirm");
  expect(String(app.value("id:data-status")).includes("Backup created")).toBe(true);
  expect(app.shows("id:data-backup-row-0")).toBe(true);

  await app.press("id:data-restore-0");
  await app.type("id:data-prompt-pin", "1234");
  await app.press("id:data-prompt-confirm");
  // Shows the restore error itself when it fails (Windows CI run 50394980932).
  expect(app.value("id:data-error")).toBe(null);
  expect(app.value("id:data-status")).toBe("Backup restored");

  await app.press("id:data-export");
  expect(app.value("id:data-status")).toBe("Database exported");
  expect(String(app.value("id:data-export-path")).includes("flo-export-")).toBe(true);
  await app.press("id:sign-out");
});

test("data tab advanced shows tables, health check and import controls", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-data");
  await app.press("id:data-advanced");
  await app.press("id:data-tables");
  expect(String(app.value("id:data-table-0")).includes("rows")).toBe(true);
  await app.press("id:data-health");
  expect(app.shows("id:data-health-summary")).toBe(true);
  expect(app.shows("id:data-restore-file")).toBe(true);
  expect(app.shows("id:data-import")).toBe(true);
  expect(app.value("id:data-cloud-drive-state")).toBe("Not configured");
  expect(app.value("id:data-cloud-dropbox-state")).toBe("Not configured");
  await app.press("id:sign-out");
});

test("updates tab saves auto-check and beta channel and triggers a check", async () => {
  const app = await open("App.tsx", { width: 1366, height: 900 });
  await signIn(app);
  await app.press("id:settings-nav-updates");
  expect(app.shows("id:updates-section")).toBe(true);
  expect(app.shows("id:updates-auto-check-state >> state:checked")).toBe(true);
  await app.press("id:updates-auto-check");
  expect(app.shows("id:updates-auto-check-state >> state:unchecked")).toBe(true);
  expect(app.value("id:updates-note")).toBe("Saved");
  expect(app.shows("id:updates-beta-state >> state:unchecked")).toBe(true);
  await app.press("id:updates-beta");
  expect(app.shows("id:updates-beta-state >> state:checked")).toBe(true);
  await app.press("id:updates-check");
  expect(app.value("id:updates-note")).toBe("Checking for updates");
  await app.press("id:updates-auto-check");
  expect(app.shows("id:updates-auto-check-state >> state:checked")).toBe(true);
  await app.press("id:sign-out");
});
