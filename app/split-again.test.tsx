// Re-split from the Split screen: an unpaid part with two or more units splits
// again into new checks, and a single-unit part offers no Split again button.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
  await app.press("id:table-1");
}

// Split checks ship off (main/routes/settings.ts:192); tests set the state they need.
async function setSplitChecks(app: any, on: boolean) {
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-payment");
  expect(app.shows("id:split-checks-toggle")).toBe(true);
  if ((app.value("id:split-checks-state") === "Enabled") !== on) {
    await app.press("id:split-checks-toggle");
  }
  expect(app.value("id:split-checks-state")).toBe(on ? "Enabled" : "Hidden");
  await app.press("id:nav-pos");
  await app.press("id:table-1");
  await app.press("id:category-cat-demo-main");
}

async function splitAgainFlow(platform: string) {
  const app = await open("App.tsx", platform === ""
    ? { width: 1366, height: 768 }
    : { width: 1366, height: 768, platform: platform as any });
  await signIn(app);
  await setSplitChecks(app, true);
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:pay");
  await app.press("id:split");
  await app.press("id:split-more");
  await app.press("id:split-mode-items");
  await app.press("id:split-create");
  expect(app.shows("Guest 1")).toBe(true);
  expect(app.shows("id:split-part-again-0")).toBe(true);
  expect(app.shows("id:split-part-again-1")).toBe(false);
  await app.press("id:split-part-again-0");
  expect(app.shows("id:split-again-title")).toBe(true);
  await app.press("id:split-create");
  expect(app.shows("Guest 1 (1)")).toBe(true);
  expect(app.shows("Guest 1 (2)")).toBe(true);
  expect(app.shows("Guest 2")).toBe(true);
  expect(app.shows("id:split-part-again-0")).toBe(false);
  await app.press("id:split-part-pay-0");
  expect(app.shows("Paid")).toBe(true);
  // With the receipt card shown the screen is taller than 1366x768: the
  // content scrolls so every control stays reachable.
  expect(app.shows("id:split-done")).toBe(true);
  // Pay the remaining parts so the table 1 order closes for the other tests.
  await app.press("id:split-part-pay-1");
  await app.press("id:split-part-pay-2");
}

test("splits an unpaid part again from the Split screen", async () => {
  await splitAgainFlow("");
});

test("splits an unpaid part again under the macOS look", async () => {
  await splitAgainFlow("macos");
});

test("splits an unpaid part again under the Windows look", async () => {
  await splitAgainFlow("windows");
});
