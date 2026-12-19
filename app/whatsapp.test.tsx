// Settings WhatsApp section: acknowledgement is required before enable, then
// the section shows the link state and the Advanced group filter persists.
import { expect, open, test } from "nsgo/test";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("settings WhatsApp section enables after acknowledgement and toggles group filter", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-settings");
  await app.press("id:settings-nav-whatsapp");
  expect(app.shows("id:whatsapp-section")).toBe(true);
  await app.press("id:whatsapp-enable");
  expect(app.shows("Confirm the acknowledgement first.")).toBe(true);
  expect(app.shows("id:whatsapp-connect")).toBe(false);
  await app.press("id:whatsapp-ack");
  expect(app.value("id:whatsapp-ack-state")).toBe("[x]");
  await app.press("id:whatsapp-enable");
  expect(app.value("id:whatsapp-state")).toBe("Disconnected");
  expect(app.shows("id:whatsapp-connect")).toBe(true);
  await app.press("id:whatsapp-advanced");
  expect(app.shows("id:whatsapp-filter-groups-state >> state:checked")).toBe(true);
  await app.press("id:whatsapp-filter-groups");
  expect(app.shows("id:whatsapp-filter-groups-state >> state:unchecked")).toBe(true);
  expect(app.value("id:whatsapp-note")).toBe("Saved");
});
