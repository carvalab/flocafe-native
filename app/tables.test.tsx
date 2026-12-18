// Tables screen: list and floor views, status per table, manual status,
// add, archive, move order, open a table's order in the POS, and the
// tables.manage permission gate.
import { expect, open, test } from "nsgo/test";
import { listTables } from "app/tables";
import { listStaff, setStaffActive } from "app/staff";

const ownerID = "f6b9ae83-0e5e-49aa-acf9-d867be72185f";

async function signIn(app: any) {
  await app.press("id:pin-user-" + ownerID);
  for (const d of "1234") await app.press("id:pin-digit-" + d);
  await app.press("id:sign-in");
}

test("tables screen lists tables, changes manual status and opens the floor view", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  expect(app.shows("id:nav-tables")).toBe(true);
  await app.press("id:nav-tables");
  expect(app.shows("id:tables-screen")).toBe(true);
  expect(app.shows("Table 1")).toBe(true);
  await app.press("id:tables-add");
  await app.type("id:table-form-name", "Clean1");
  await app.press("id:table-form-save");
  const made: any = listTables(ownerID).find((t: any) => t.number === "Clean1");
  expect(Boolean(made)).toBe(true);
  expect(app.shows("id:table-card-" + made.id)).toBe(true);

  await app.press("id:table-status-" + made.id);
  await app.press("role:option Cleaning");
  expect(app.value("id:tables-status")).toBe("Table Clean1 cleaning");
  expect(app.shows("id:table-available-" + made.id)).toBe(true);
  await app.press("id:table-available-" + made.id);
  expect(app.value("id:tables-status")).toBe("Table Clean1 available");

  await app.press("id:tables-view-floor");
  expect(app.shows("id:table-floor-open-" + made.id)).toBe(true);
  await app.press("id:tables-view-list");
  await app.press("id:sign-out");
});

test("adds, edits and archives a table", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-tables");
  await app.press("id:tables-add");
  await app.type("id:table-form-name", "Patio 7");
  await app.clear("id:table-form-capacity");
  await app.type("id:table-form-capacity", "6");
  await app.type("id:table-form-floor", "Patio");
  await app.type("id:table-form-section", "East");
  await app.press("id:table-form-save");
  expect(app.value("id:tables-status")).toBe("Table created");
  expect(app.shows("Table Patio 7")).toBe(true);
  expect(app.shows("Patio (1)")).toBe(true);
  const created: any = listTables(ownerID).find((t: any) => t.number === "Patio 7");
  expect(Boolean(created)).toBe(true);

  // Edit opens with the table's values and saves them.
  await app.press("id:table-edit-" + created.id);
  expect(app.value("id:table-form-name")).toBe("Patio 7");
  await app.clear("id:table-form-name");
  await app.type("id:table-form-name", "Patio 8");
  await app.press("id:table-form-save");
  expect(app.value("id:tables-status")).toBe("Saved");
  expect(app.shows("Table Patio 8")).toBe(true);

  await app.press("id:table-archive-" + created.id);
  expect(app.value("id:tables-status")).toBe("Table archived");
  expect(app.shows("Archived")).toBe(true);
  await app.press("id:table-archive-" + created.id);
  expect(app.value("id:tables-status")).toBe("Table reactivated");
  await app.press("id:sign-out");
});

test("a sale occupies its table, the table opens in POS and its order moves", async () => {
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-tables");
  await app.press("id:tables-add");
  await app.type("id:table-form-name", "Sale1");
  await app.press("id:table-form-save");
  await app.press("id:tables-add");
  await app.type("id:table-form-name", "Mover2");
  await app.press("id:table-form-save");
  const tables = listTables(ownerID);
  const sale: any = tables.find((t: any) => t.number === "Sale1");
  expect(Boolean(sale)).toBe(true);

  await app.press("id:nav-pos");
  await app.press("id:table-Sale1");
  await app.press("id:product-prod-demo-butter-chicken");
  await app.press("id:send-kitchen");
  expect(app.shows("id:kot-status")).toBe(true);

  await app.press("id:nav-tables");
  const occupied: any = listTables(ownerID).find((t: any) => t.id === sale.id);
  expect(occupied.status).toBe("occupied");
  expect(Boolean(occupied.activeOrder)).toBe(true);
  await app.press("id:table-open-" + sale.id);
  expect(app.shows("id:open-order")).toBe(true);
  expect(app.shows("id:pay-open-order")).toBe(true);

  // Move the order to another free table.
  await app.press("id:nav-tables");
  await app.press("id:table-move-" + sale.id);
  await app.press("id:tables-move-target");
  await app.press("role:option Table Mover2");
  await app.press("id:tables-move-confirm");
  expect(app.value("id:tables-status")).toBe("Order moved");
  const moved: any[] = listTables(ownerID);
  expect((moved.find((t: any) => t.id === sale.id) as any).status).toBe("available");
  expect((moved.find((t: any) => t.number === "Mover2") as any).status).toBe("occupied");
  await app.press("id:sign-out");
});

test("cashier sees Tables but cannot manage them", async () => {
  const suffix = String(Math.floor(Math.random() * 1e6));
  const name = "Tables Cashier " + suffix;
  const app = await open("App.tsx", { width: 1366, height: 768 });
  await signIn(app);
  await app.press("id:nav-staff");
  await app.press("id:staff-new");
  await app.type("id:staff-name", name);
  await app.type("id:staff-email", "tables" + suffix + "@example.com");
  await app.type("id:staff-pin", "8642");
  await app.type("id:staff-password", "secret1");
  await app.press("id:staff-advanced");
  await app.press("id:staff-role");
  await app.press("role:option Cashier");
  await app.press("id:staff-save");
  expect(app.value("id:staff-status")).toBe("Saved");
  await app.press("id:sign-out");

  await app.press("text:" + name);
  await app.press("id:pin-digit-8");
  await app.press("id:pin-digit-6");
  await app.press("id:pin-digit-4");
  await app.press("id:pin-digit-2");
  await app.press("id:sign-in");
  expect(app.shows("id:nav-tables")).toBe(true);
  await app.press("id:nav-tables");
  expect(app.shows("id:tables-screen")).toBe(true);
  expect(app.shows("id:tables-add")).toBe(false);
  expect(app.shows("id:table-edit-tbl-1c27b5d3")).toBe(false);
  expect(app.shows("id:table-archive-tbl-1c27b5d3")).toBe(false);
  await app.press("id:sign-out");
  // Deactivate the test cashier so the pin picker list stays short for later tests.
  const made: any = listStaff(ownerID).find((m: any) => m.name === name);
  if (made) setStaffActive(ownerID, made.id, false);
});
