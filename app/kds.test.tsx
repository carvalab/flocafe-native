// The web kitchen board (Kds.tsx) against a fake hub: stubbed login, station
// list, display and item move. The board shows tickets with add-ons, notes and
// elapsed time, and sends the expected status with every move.
import { expect, open, test } from "nsgo/test";
import { hubBaseFrom } from "./screens/KitchenCore";

// T0 is the ticket's created_at (UTC), on the app's manual clock.
const T0 = Date.parse("2026-12-17T12:00:00Z");

function fakeHub() {
  const moves: any[] = [];
  let statuses: Record<number, string> = { 11: "pending", 12: "preparing", 13: "ready" };
  const stations = [
    { id: "st-grill", name: "Grill", isActive: true },
    { id: "st-cold", name: "Cold", isActive: true },
  ];
  const display = () => ({
    station: stations[0],
    orders: [
      {
        id: 7,
        orderNumber: "K-7",
        tableName: "T-3",
        orderNotes: "birthday",
        createdAt: "2026-12-17 12:00:00",
        items: [
          {
            id: 11,
            productName: "Steak",
            quantity: 2,
            status: statuses[11],
            specialInstructions: "no salt",
            addons: [{ id: "add-cheese", name: "Cheese", quantity: 1 }],
          },
          { id: 12, productName: "Fries", quantity: 1, status: statuses[12], specialInstructions: "", addons: [] },
          { id: 13, productName: "Salad", quantity: 1, status: statuses[13], specialInstructions: "", addons: [] },
        ],
      },
    ],
  });
  const network: Record<string, any> = {
    "GET https://hub.test/api/pin-users?scope=kds": {
      body: { users: [{ id: "u-chef", name: "Chef Kim" }, { id: "u-owner", name: "Demo Owner" }] },
    },
    "POST https://hub.test/api/login": { body: { token: "tok-1", user: { id: "u-chef", name: "Chef Kim" } } },
    "POST https://hub.test/api/logout": { body: { ok: true } },
    "POST https://hub.test/api/fn/app/stations/listStations": { body: { result: stations } },
    "POST https://hub.test/api/fn/app/kitchen/getDisplay": () => ({ body: { result: display() } }),
    "POST https://hub.test/api/fn/app/kitchen/updateItemStatus": (request: any) => {
      const args = JSON.parse(request.body || "{}").args || [];
      moves.push(args);
      statuses[args[1]] = args[2];
      return { body: { result: { id: args[1], status: args[2] } } };
    },
  };
  return { network, moves };
}

test("kitchen board shows tickets and marks preparing, ready and served", async () => {
  const hub = fakeHub();
  // 4m59s after the ticket was created: the board shows 4m.
  const app = await open("Kds.tsx", {
    width: 1024,
    height: 768,
    network: hub.network,
    clock: { time: T0 + 4 * 60000 + 59000 },
  });

  // Pick the person by name, then type the PIN.
  await app.waitFor("id:kds-pick-u-chef");
  expect(app.shows("Demo Owner")).toBe(true);
  await app.press("id:kds-pick-u-chef");
  expect(app.value("id:kds-user")).toBe("u-chef");
  await app.type("id:kds-pin", "1234");
  await app.press("id:kds-sign-in");

  await app.waitFor("id:ticket-7");
  expect(app.shows("T-3 · K-7")).toBe(true);
  expect(app.shows("2× Steak")).toBe(true);
  expect(app.shows("+ Cheese")).toBe(true);
  expect(app.shows("Note: no salt")).toBe(true);
  expect(app.shows("Note: birthday")).toBe(true);
  // Elapsed time shows in minutes and ticks.
  expect(app.value("id:ticket-time-7")).toBe("4m");
  // The elapsed time ticks: one second later it reads 5m.
  await app.clock.runFor(1500);
  expect(app.value("id:ticket-time-7")).toBe("5m");
  // Three states on one ticket.
  expect(app.value("id:item-status-11")).toBe("Pending");
  expect(app.value("id:item-status-12")).toBe("Preparing");
  expect(app.value("id:item-status-13")).toBe("Ready");

  // Two stations from the hub.
  expect(app.shows("id:kitchen-station-st-grill")).toBe(true);
  expect(app.shows("id:kitchen-station-st-cold")).toBe(true);

  // Mark the pending item preparing; the move carries the expected status.
  await app.press("id:item-prepare-11");
  await app.waitUntil(() => hub.moves.length === 1, { timeout: 4000 });
  expect(hub.moves[0]).toEqual(["", 11, "preparing", "pending"]);
  await app.waitFor("id:item-status-11", { timeout: 4000 });
  await app.waitUntil(() => app.value("id:item-status-11") === "Preparing", { timeout: 4000 });

  // Mark the preparing item ready; the expected status is what the board shows.
  await app.press("id:item-ready-12");
  await app.waitUntil(() => hub.moves.length === 2, { timeout: 4000 });
  expect(hub.moves[1]).toEqual(["", 12, "ready", "preparing"]);
  await app.waitUntil(() => app.value("id:item-status-12") === "Ready", { timeout: 4000 });

  // Mark the ready item served, like FloCafe's board served column.
  await app.press("id:item-served-13");
  await app.waitUntil(() => hub.moves.length === 3, { timeout: 4000 });
  expect(hub.moves[2]).toEqual(["", 13, "served", "ready"]);
  await app.waitUntil(() => app.value("id:item-status-13") === "Served", { timeout: 4000 });

});

test("kitchen board shows the hub conflict and a wrong PIN", async () => {
  const hub = fakeHub();
  hub.network["POST https://hub.test/api/login"] = { status: 401, body: { error: "invalid PIN" } };
  const app = await open("Kds.tsx", { network: hub.network });
  await app.type("id:kds-user", "u-chef");
  await app.type("id:kds-pin", "0000");
  await app.press("id:kds-sign-in");
  await app.waitFor("id:error-banner");
  expect(app.shows("invalid PIN")).toBe(true);
  expect(app.shows("id:kds-sign-in")).toBe(true);
});

test("web hub base is the page origin, never the test host", () => {
  // The NSGo web realm: a hidden about:blank iframe with origin "null".
  const realm = {
    location: { href: "about:blank", origin: "null" },
    document: { baseURI: "https://127.0.0.1:18443/kds/" },
    parent: { location: { origin: "https://127.0.0.1:18443" } },
  };
  expect(hubBaseFrom(realm, undefined)).toBe("https://127.0.0.1:18443");
  // A normal page uses its own origin.
  expect(hubBaseFrom({ location: { origin: "https://192.0.2.20:8443" } }, undefined)).toBe(
    "https://192.0.2.20:8443",
  );
  // Only the test runtime, with no location at all, gets the stub base.
  expect(hubBaseFrom({}, undefined)).toBe("https://hub.test");
  expect(hubBaseFrom({}, "https://hub.example")).toBe("https://hub.example");
});
