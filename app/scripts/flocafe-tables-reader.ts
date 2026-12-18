// Reads the tables and held orders the MVP wrote through FloCafe's own API
// routes on the same migrated DB copy and compares them.
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/flocafe-tables-reader.ts <dir>
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-tables-reader.ts <dir>');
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
  const { tableRoutes } = require(path.join(FLO, 'main/routes/tables'));
  const { heldOrderRoutes } = require(path.join(FLO, 'main/routes/held-orders'));
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({
    '/api/tables': tableRoutes,
    '/api/held-orders': heldOrderRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);
  const get = async (url: string) => {
    const res = await setup.api(baseUrl, url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };
  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (actual !== expected) {
      failures.push(`${label}: FloCafe read ${JSON.stringify(actual)}, MVP saved ${JSON.stringify(expected)}`);
    } else {
      console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
    }
  };

  try {
    const data = await get('/api/tables');
    const floTables: any[] = data.tables || [];
    for (const mine of mvp.tables) {
      const row = floTables.find((t: any) => t.id === mine.id);
      check(`table ${mine.number} exists`, Boolean(row), true);
      if (!row) continue;
      check(`table ${mine.number} number`, row.number, mine.number);
      check(`table ${mine.number} capacity`, Number(row.capacity), mine.capacity);
      check(`table ${mine.number} status`, row.status, mine.status);
      check(`table ${mine.number} floor`, row.floor || '', mine.floor);
      check(`table ${mine.number} section`, row.section || '', mine.section);
      check(`table ${mine.number} active`, Number(row.is_active) !== 0, mine.active);
      const order = row.activeOrder || row.current_order || null;
      check(`table ${mine.number} active order`, order ? Number(order.id) : null, mine.activeOrder ? mine.activeOrder.id : null);
      if (order && mine.activeOrder) {
        check(`table ${mine.number} order number`, order.order_number, mine.activeOrder.orderNumber);
        check(`table ${mine.number} order status`, order.status, mine.activeOrder.status);
        check(`table ${mine.number} order total`, Number(order.total), mine.activeOrder.total);
      }
    }
    check('moved order table', floTables.find((t: any) => t.id === mvp.moveTo)?.status, 'occupied');
    check('move source available', floTables.find((t: any) => t.id === mvp.moveFrom)?.status, 'available');
    check('archived table status', floTables.find((t: any) => t.id === mvp.tables.find((x: any) => x.number === 'RT-2')?.id)?.status, 'available');
    check('archived table inactive', Number(floTables.find((t: any) => t.id === mvp.tables.find((x: any) => x.number === 'RT-2')?.id)?.is_active), 0);

    const held = await get('/api/held-orders/');
    const heldRow = (held.orders || []).find((o: any) => o.id === mvp.heldID);
    check('held order listed', Boolean(heldRow), true);
    if (heldRow) {
      check('held order table', heldRow.tableId, mvp.heldTableID);
      check('held order item count', (heldRow.items || []).length, 1);
    }
    check('held table status', floTables.find((t: any) => t.id === mvp.heldTableID)?.status, 'held');
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe tables round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe tables round-trip passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
