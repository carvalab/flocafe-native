// G4 (docs/ux/audit.md): a cleaning table in the POS picker must look
// different from an available one, show a human status word and answer a tap
// with a visible message. The Go table state machine stays the source of truth.
import { afterEach, expect, open, test } from "nsgo/test";
import { createTable, deactivateTable, listTables, setTableStatus } from "app/tables";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

let createdIDs: string[] = [];

afterEach(() => {
  const active: any[] = listTables(ownerID);
  for (const id of createdIDs) {
    if (!active.some((t) => t.id === id)) continue;
    try {
      setTableStatus(ownerID, id, "available", "");
    } catch {}
    try {
      deactivateTable(ownerID, id);
    } catch {}
  }
  createdIDs = [];
});

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("cleaning table looks different, says Cleaning and answers a tap with a message", async () => {
  const free: any = createTable(ownerID, { number: "W13Free", capacity: 5 });
  const clean: any = createTable(ownerID, { number: "W13Clean", capacity: 2 });
  createdIDs = [free.id, clean.id];
  setTableStatus(ownerID, clean.id, "cleaning", "");

  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.waitFor("id:table-W13Free");

  // Human words, never the raw status value from Go.
  expect(app.shows("text:5 seats · Available")).toBe(true);
  expect(app.shows("text:2 seats · Cleaning")).toBe(true);
  expect(app.shows("text:2 seats · cleaning")).toBe(false);

  // The cleaning table looks different from the available one, not only by opacity.
  const freeTitle = app.spanStyle("text:Table W13Free");
  const cleanTitle = app.spanStyle("text:Table W13Clean");
  const freeCaption = app.spanStyle("text:5 seats · Available");
  const cleanCaption = app.spanStyle("text:2 seats · Cleaning");
  expect(cleanTitle.color === freeTitle.color && cleanCaption.color === freeCaption.color).toBe(false);

  // A tap on a cleaning table stays on the picker and shows a visible message.
  await app.press("id:table-W13Clean");
  expect(app.value("id:pos-hold-note")).toBe("Table W13Clean is being cleaned.");
  expect(app.shows("id:table-W13Clean")).toBe(true);
  expect(app.shows("id:pay")).toBe(false);

  // An available table still opens in one tap.
  await app.press("id:table-W13Free");
  expect(app.shows("id:pay")).toBe(true);
  await app.press("id:sign-out");
});
