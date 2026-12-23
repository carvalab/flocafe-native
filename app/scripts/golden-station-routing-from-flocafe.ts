// Run from the FloCafe checkout (FLOCAFE_DIR):
//   APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-station-routing-from-flocafe.ts
// Asks FloCafe's own router (main/services/station-routing.ts and
// kds-station-scope.ts at 6e71bbc3) where each item goes, for random stations,
// and writes testdata/golden-station-routing.json.
import fs from 'node:fs';
import path from 'node:path';
import { DatabaseSync } from 'node:sqlite';

const main = path.join(process.cwd(), 'main/services');

let seed = 167;
const random = () => {
  seed = (seed * 1103515245 + 12345) % 2147483648;
  return seed / 2147483648;
};
const pick = <T>(list: T[]): T => list[Math.floor(random() * list.length)];
const some = (list: string[], chance: number) => list.filter(() => random() < chance);

// drinks > beer, wine; food > grill; two top-level categories; one deleted child.
const CATEGORIES = [
  ['drinks', null, 0], ['beer', 'drinks', 0], ['wine', 'drinks', 0], ['oldwine', 'drinks', 1],
  ['food', null, 0], ['grill', 'food', 0], ['desserts', null, 0],
] as [string, string | null, number][];
const PRODUCTS = [
  ...CATEGORIES.map(([id]) => ['p-' + id, id]), ['p-beer2', 'beer'], ['p-loose', null],
] as [string, string | null][];
const categoryIds = CATEGORIES.map(([id]) => id);
const productIds = PRODUCTS.map(([id]) => id);

async function run() {
  const { routeItemsToStations } = await import(path.join(main, 'station-routing.ts'));
  const { getKdsStationRoutingScope, isKdsStationItemAllowed, kdsScopeArgs, expandCategoryIdsWithSubcategories } =
    await import(path.join(main, 'kds-station-scope.ts'));
  const db = new DatabaseSync(':memory:') as any;
  db.exec(`CREATE TABLE categories (id TEXT, parent_id TEXT, deleted_at TEXT);
    CREATE TABLE products (id TEXT, category_id TEXT);
    CREATE TABLE printers (id TEXT, name TEXT, connection_type TEXT);
    CREATE TABLE kitchen_stations (id TEXT, name TEXT, category_ids TEXT, product_ids TEXT, routing_mode TEXT, printer_id TEXT, is_active INTEGER);
    INSERT INTO printers VALUES ('net', 'net', 'network'), ('web', 'web', 'webusb');`);
  for (const [id, parent, deleted] of CATEGORIES)
    db.prepare('INSERT INTO categories VALUES (?, ?, ?)').run(id, parent, deleted ? '2026-01-01' : null);
  for (const [id, category] of PRODUCTS) db.prepare('INSERT INTO products VALUES (?, ?)').run(id, category);

  const cases: unknown[] = [];
  for (let n = 0; n < 150; n++) {
    db.exec('DELETE FROM kitchen_stations');
    const stations = Array.from({ length: Math.floor(random() * 5) }, (_, i) => {
      const categories = random() < 0.05 ? '{oops' : JSON.stringify(some(categoryIds, 0.25));
      return {
        id: 's' + i,
        categories: random() < 0.2 ? null : categories,
        products: random() < 0.5 ? null : JSON.stringify(some(productIds, 0.2)),
        mode: pick([null, null, 'all', 'selected', 'selected', 'selected', 'rest']),
        printer: pick([null, 'net', 'net', 'net', 'web']),
        active: random() < 0.9 ? 1 : 0,
      };
    });
    for (const s of stations)
      db.prepare('INSERT INTO kitchen_stations VALUES (?, ?, ?, ?, ?, ?, ?)').run(
        s.id, s.id, s.categories, s.products, s.mode, s.printer, s.active);
    const tickets = routeItemsToStations(db, productIds.map((id) => ({ product_id: id }))).map((g: any) => ({
      station: g.stationName, printer: g.printer?.id ?? null, items: g.items.map((i: any) => i.product_id),
    }));
    const active = stations.filter((s) => s.active).map((s) => s.id);
    const mine = some(active, 0.5);
    const chef = random() < 0.5 ? [] : expandCategoryIdsWithSubcategories(db, some(categoryIds, 0.4));
    const scope = getKdsStationRoutingScope(db, mine, chef);
    // null: FloCafe refuses the board. Otherwise per table station ('' is no table).
    const board = scope && Object.fromEntries(['', ...active].map((table) => [table,
      PRODUCTS.filter(([id, category]) =>
        (chef.length === 0 || (category && chef.includes(category))) &&
        isKdsStationItemAllowed(mine, scope.tablelessCategoryIds, table || null, category, ...kdsScopeArgs(scope, id, table || null)),
      ).map(([id]) => id)]));
    cases.push({ stations, tickets, mine, chef, board });
  }
  const out = path.join(process.env.APP_DIR!, 'testdata/golden-station-routing.json');
  fs.writeFileSync(out, '{"categories":' + JSON.stringify(CATEGORIES) + ',"products":' + JSON.stringify(PRODUCTS) +
    ',"cases":[\n' + cases.map((c) => JSON.stringify(c)).join(',\n') + '\n]}\n');
}
run();
