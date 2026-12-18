// Reads the saved POS sort settings through FloCafe's own API route, then sorts
// the same catalog with FloCafe's own frontend/src/lib/pos-sort.ts functions
// and compares each order with the order the MVP POS returned.
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/flocafe-pos-sort-reader.ts <dir>
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-pos-sort-reader.ts <dir>');
const mvp = JSON.parse(fs.readFileSync(path.join(scratch, 'mvp.json'), 'utf8'));
const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => scratch, getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

async function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const { settingsRoutes } = require(path.join(FLO, 'main/routes/settings'));
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({ '/api/settings': settingsRoutes });
  const { baseUrl, server } = await setup.startServer(app);
  const { sortCategories, sortProducts } = await import(
    path.join(FLO, 'frontend/src/lib/pos-sort.ts')
  );
  const failures: string[] = [];
  try {
    const res = await setup.api(baseUrl, '/api/settings/pos-sort', {
      headers: owner.authHeader,
    });
    if (res.status !== 200) throw new Error(`GET pos-sort -> ${res.status}`);
    const last = mvp.cases[mvp.cases.length - 1];
    if (res.data.category_sort !== last.categorySort || res.data.item_sort !== last.itemSort) {
      failures.push(
        `saved ${last.categorySort}/${last.itemSort}: FloCafe read ${JSON.stringify(res.data)}`,
      );
    }
    for (const c of mvp.cases) {
      const cats = sortCategories(c.rawCategories, c.categorySort).map((x: any) => x.id);
      const prods = sortProducts(
        c.rawProducts.map((p: any) => ({ ...p, price: String(p.price) })),
        c.itemSort,
      ).map((x: any) => x.id);
      const label = `${c.categorySort}/${c.itemSort}`;
      if (JSON.stringify(cats) !== JSON.stringify(c.sortedCategories)) {
        failures.push(`${label} categories: FloCafe ${JSON.stringify(cats)}, MVP ${JSON.stringify(c.sortedCategories)}`);
      } else {
        console.log(`  ok ${label} categories: ${cats.join(',')}`);
      }
      if (JSON.stringify(prods) !== JSON.stringify(c.sortedProducts)) {
        failures.push(`${label} products: FloCafe ${JSON.stringify(prods)}, MVP ${JSON.stringify(c.sortedProducts)}`);
      } else {
        console.log(`  ok ${label} products: ${prods.join(',')}`);
      }
    }
  } finally {
    server.close();
  }
  if (failures.length) {
    console.error(failures.join('\n'));
    process.exit(1);
  }
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
