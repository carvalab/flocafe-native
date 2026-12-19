// Specimen sheet for the D5 depth and material gate (docs/spec/ux-polish.md):
// every kit part of app/ui/ in every state the nsgo/test API can drive, light
// and dark, saved as <os>/<scheme>/specimen-<part>-<state>.png. The window is
// the crop plus SPECIMEN_MARGIN on each side (app/specimen.ts), so its rounded
// corner and edge stay outside the crop; scripts/gallery-site.py crops the
// centre back to the part size before it compares.
// scripts/gallery-site.py puts each crop next to the OS's own control
// (refs/<os>/<scheme>/native-<part>-<state>.png) with one distance number.
// Headless the screenshot call only checks its path, so the suite stays fast.
import { expect, open, test } from "nsgo/test";
import { SPECIMEN_MARGIN, specimenParts } from "./specimen";

// The OS and look the app itself runs as, posted by zz-specimen.tsx: the test
// file's own platform is the headless host (ios), also under -target.
let appLook = "";
let appPlatform = "";

async function appOS(): Promise<string> {
  if (appLook !== "") return appLook;
  const app = await open("zz-specimen.tsx", {
    width: specimenParts[0].width + 2 * SPECIMEN_MARGIN,
    height: specimenParts[0].height + 2 * SPECIMEN_MARGIN,
    host: { params: { part: specimenParts[0].part, state: "rest" }, handlers: { env: null } },
  });
  await app.waitFor("id:specimen-root");
  const post = app.host.posts().find((p: any) => p && p.name === "env");
  const data: any = post ? post.data : null;
  appLook = String((data && data.look) || "linux");
  appPlatform = String((data && data.platform) || "");
  return appLook;
}

function shown(app: any, part: string): boolean {
  if (part === "sheet") return app.shows("id:spec-sheet");
  if (part === "numpad-key") return app.shows("id:numpad-7");
  return app.shows("id:spec-control");
}

// The control the hover and focus states act on: the NumPad's first key ("7"
// is the first Tab stop of the pad) is not id:spec-control.
function target(part: string): string {
  return part === "numpad-key" ? "id:numpad-7" : "id:spec-control";
}

for (const scheme of ["light", "dark"] as const) {
  test("captures the specimen sheet in " + scheme, async () => {
    const os = await appOS();
    const first = specimenParts[0];
    const app = await open("zz-specimen.tsx", {
      width: first.width + 2 * SPECIMEN_MARGIN,
      height: first.height + 2 * SPECIMEN_MARGIN,
      colorScheme: scheme,
      host: { params: { part: first.part, state: "rest" }, handlers: { env: null, focus: null } },
    });
    let w = first.width + 2 * SPECIMEN_MARGIN;
    let h = first.height + 2 * SPECIMEN_MARGIN;
    let rev = 0;
    for (const p of specimenParts) {
      const vw = p.width + 2 * SPECIMEN_MARGIN;
      const vh = p.height + 2 * SPECIMEN_MARGIN;
      if (vw !== w || vh !== h) {
        await app.setViewport(vw, vh);
        w = vw;
        h = vh;
      }
      for (const state of p.states) {
        if (state === "focus") {
          // Drop the focus the previous specimen left on the shared window.
          // On macOS Tab from a control that left the tree moves the focus to
          // the surface rather than the next control, so a single Tab reached
          // control after control had the focus; every other focus shot was
          // captured unfocused. An empty specimen and one Tab first clear it.
          rev++;
          await app.host.send("spec", { part: "", state: "blank", rev });
          await app.keyboard.press("Tab");
        }
        rev++;
        await app.host.send("spec", { part: p.part, state, rev });
        await app.waitFor("id:specimen-root");
        expect(shown(app, p.part)).toBe(true);
        if (state === "disabled") expect(app.count("state:disabled")).toBeGreaterThan(0);
        if (state === "hover") await app.hover(target(p.part));
        if (state === "focus") {
          await app.keyboard.press("Tab");
          // A desktop target must really have the keyboard focus on the part
          // before the shot: the headless host has no desktop focus traversal.
          if (appPlatform === os && p.part !== "numpad-key") {
            const got = app.host.posts().some((q: any) => q && q.name === "focus" && q.data && q.data.rev === rev && q.data.on === true);
            expect(got).toBe(true);
          }
        }
        await app.screenshot(os + "/" + scheme + "/specimen-" + p.part + "-" + state);
        if (state === "hover") await app.hover("id:spec-pad");
      }
    }
  });
}
