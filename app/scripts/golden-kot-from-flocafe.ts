// Run from the FloCafe checkout (FLOCAFE_DIR):
//   APP_DIR=<repo>/app npx tsx <repo>/app/scripts/golden-kot-from-flocafe.ts
// Renders KOT fixtures with FloCafe's own renderer (main/printers/document-kot.ts
// at 6e71bbc3) and writes testdata/kot-fixture.json and testdata/golden-kot.json.
import fs from 'node:fs';
import path from 'node:path';

const PAGES = ['cp437', 'cp850', 'cp858', 'windows1252'];

const TABLE = { name: '5' };
const ORDER_BASE = {
  order_number: 'ORD-20261216-0007',
  created_at: '2026-12-16 18:04:05',
  type: 'dine_in',
  table: TABLE,
  show_large_order_number: true,
};

const CASES = [
  {
    id: 'new-order',
    order: { ...ORDER_BASE },
    items: [
      { id: 1, product_name: 'Butter Chicken', quantity: 2, status: 'pending', requires_kitchen: 1 },
      { id: 2, product_name: 'Garlic Naan', quantity: 1, status: 'pending', requires_kitchen: 1 },
    ],
    stationName: 'Kitchen',
    options: { columns: 48, codePage: 'ascii', cutMode: 'full', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'added-items',
    order: { ...ORDER_BASE, order_number: 'ORD-20261216-0011', table: { name: '12' } },
    // Earlier items are served; only new pending items go on the second ticket.
    items: [
      { id: 1, product_name: 'Butter Chicken', quantity: 2, status: 'served', requires_kitchen: 1 },
      { id: 2, product_name: 'Mango Lassi', quantity: 1, status: 'pending', requires_kitchen: 1 },
      { id: 3, product_name: 'Cola', quantity: 1, status: 'pending', requires_kitchen: 0 },
    ],
    stationName: 'Kitchen',
    options: { columns: 48, codePage: 'cp437', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'item-notes',
    order: {
      ...ORDER_BASE,
      order_number: 'ORD-20261216-0012',
      type: 'takeaway',
      special_instructions: 'No peanuts anywhere, one guest has a severe allergy',
    },
    items: [
      {
        id: 1,
        product_name: 'Pad Thai',
        quantity: 1,
        status: 'pending',
        requires_kitchen: 1,
        special_instructions: 'No peanuts, extra lime on the side please',
      },
      { id: 2, product_name: 'Spring Rolls', quantity: 3, status: 'pending', requires_kitchen: 1 },
    ],
    stationName: 'Kitchen',
    options: { columns: 42, codePage: 'cp437', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'accented-cp858',
    order: {
      ...ORDER_BASE,
      order_number: 'ORD-20261216-0013',
      type: 'delivery',
      table: { name: 'Terraza 1' },
      customer: { name: 'José Núñez' },
    },
    items: [
      { id: 1, product_name: 'Café con leche', quantity: 1, status: 'pending', requires_kitchen: 1 },
      { id: 2, product_name: 'Crème brûlée', quantity: 2, status: 'pending', requires_kitchen: 1 },
    ],
    stationName: 'Cocina',
    options: { columns: 48, codePage: 'cp858', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'variant-and-addons',
    order: { ...ORDER_BASE, order_number: 'ORD-20261216-0015', table: { name: '7' } },
    items: [
      {
        id: 1,
        product_name: 'Coffee',
        quantity: 1,
        status: 'pending',
        requires_kitchen: 1,
        variant_selection: { id: 'var-coffee-large', name: 'Large', price: 200, sku: 'COF-L' },
        addons: [
          { id: 'ad-oat', name: 'Oat milk', price: 30, quantity: 1 },
          { id: 'ad-shot', name: 'Extra shot', price: 40, quantity: 2 },
        ],
      },
      {
        id: 2,
        product_name: 'Fries',
        quantity: 2,
        status: 'pending',
        requires_kitchen: 1,
        addons: [{ id: 'ad-cheese', name: 'Cheese', price: 25, quantity: 1 }],
      },
    ],
    stationName: 'Kitchen',
    options: { columns: 48, codePage: 'ascii', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'variant-addons-narrow',
    order: { ...ORDER_BASE, order_number: 'ORD-20261216-0016', type: 'takeaway', table: { name: '9' }, show_large_order_number: false },
    items: [
      {
        id: 1,
        product_name: 'Paneer Tikka',
        quantity: 1,
        status: 'pending',
        requires_kitchen: 1,
        variant_selection: { id: 'var-pt-half', name: 'Half', price: 180, sku: null },
        addons: [{ id: 'ad-sauce', name: 'Extra roasted garlic butter sauce', price: 25, quantity: 1 }],
      },
    ],
    stationName: 'Kitchen',
    options: { columns: 32, codePage: 'ascii', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'UTC' },
  },
  {
    id: 'narrow-no-large-number',
    order: {
      ...ORDER_BASE,
      order_number: 'ORD-20261216-0014',
      type: 'dine_in',
      show_large_order_number: false,
    },
    items: [
      { id: 1, product_name: 'Slow Roasted Lamb Shoulder With Mint', quantity: 1, status: 'pending', requires_kitchen: 1 },
      { id: 2, product_name: 'Green Salad', quantity: 2, status: 'pending', requires_kitchen: 1 },
    ],
    stationName: 'Kitchen',
    options: { columns: 32, codePage: 'ascii', cutMode: 'full', language: 'en', locale: 'en-US', timezone: 'UTC' },
  },
  // The ticket time: the first item added now, not the order's opening (kot-time.ts).
  {
    id: 'added-later-time',
    order: { ...ORDER_BASE, special_instructions: 'Lane 2\nBlue car, plate AB 123' },
    items: [
      { id: 1, product_name: 'Soup', quantity: 1, status: 'served', requires_kitchen: 1, created_at: '2026-12-16 18:04:05' },
      { id: 2, product_name: 'Flan', quantity: 1, status: 'pending', requires_kitchen: 1, created_at: '2026-12-16T19:31:00Z' },
      { id: 3, product_name: 'Tea', quantity: 2, status: 'pending', requires_kitchen: 1, created_at: '2026-12-16 19:30:10' },
    ],
    stationName: 'Kitchen',
    options: { columns: 48, codePage: 'cp437', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'scheduled-release-time',
    order: { ...ORDER_BASE, released_at: '2026-12-16 21:15:00' },
    items: [
      { id: 1, product_name: 'Soup', quantity: 1, status: 'pending', requires_kitchen: 1, created_at: '2026-12-16 18:04:05' },
      { id: 2, product_name: 'Bread', quantity: 1, status: 'pending', requires_kitchen: 1, created_at: 'not a date' },
    ],
    stationName: 'Kitchen',
    options: { columns: 48, codePage: 'cp437', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
];

// Station split scenarios: routeItemsToStations (main/routes/printers.ts) picks
// the station, printer and item group; renderKotViaDocument prints each group.
const ROUTING = [
  {
    id: 'two-stations',
    order: { ...ORDER_BASE, order_number: 'ORD-20261216-0021' },
    categories: [
      { id: 'cat-food', name: 'Food', parent_id: null },
      { id: 'cat-bev', name: 'Beverages', parent_id: null },
    ],
    products: [
      { id: 'prod-burger', category_id: 'cat-food', name: 'Burger' },
      { id: 'prod-cola', category_id: 'cat-bev', name: 'Cola' },
    ],
    printers: [
      { id: 'pr-grill', name: 'Grill Printer', connection_type: 'network', ip_address: '192.0.2.71', port: 9100 },
      { id: 'pr-bar', name: 'Bar Printer', connection_type: 'network', ip_address: '192.0.2.60', port: 9100 },
    ],
    stations: [
      { id: 'stn-grill', name: 'Grill', category_ids: ['cat-food'], printer_id: 'pr-grill', is_active: 1, sort_order: 1 },
      { id: 'stn-bar', name: 'Bar', category_ids: ['cat-bev'], printer_id: 'pr-bar', is_active: 1, sort_order: 2 },
    ],
    items: [
      { product_id: 'prod-burger', id: 1, product_name: 'Burger', quantity: 2, status: 'pending', requires_kitchen: 1 },
      { product_id: 'prod-cola', id: 2, product_name: 'Cola', quantity: 1, status: 'pending', requires_kitchen: 1 },
    ],
    options: { columns: 48, codePage: 'cp437', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'fallback-item',
    order: { ...ORDER_BASE, order_number: 'ORD-20261216-0022', table: { name: '9' } },
    categories: [
      { id: 'cat-food', name: 'Food', parent_id: null },
      { id: 'cat-bev', name: 'Beverages', parent_id: null },
    ],
    products: [
      { id: 'prod-burger', category_id: 'cat-food', name: 'Burger' },
      { id: 'prod-cola', category_id: 'cat-bev', name: 'Cola' },
    ],
    printers: [
      { id: 'pr-bar', name: 'Bar Printer', connection_type: 'network', ip_address: '192.0.2.60', port: 9100 },
    ],
    stations: [
      { id: 'stn-bar', name: 'Bar', category_ids: ['cat-bev'], printer_id: 'pr-bar', is_active: 1, sort_order: 1 },
    ],
    items: [
      { product_id: 'prod-cola', id: 1, product_name: 'Cola', quantity: 1, status: 'pending', requires_kitchen: 1 },
      { product_id: 'prod-burger', id: 2, product_name: 'Burger', quantity: 2, status: 'pending', requires_kitchen: 1 },
    ],
    options: { columns: 48, codePage: 'cp437', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'station-addons',
    order: { ...ORDER_BASE, order_number: 'ORD-20261216-0023', table: { name: '7' } },
    categories: [{ id: 'cat-food', name: 'Food', parent_id: null }],
    products: [{ id: 'prod-burger', category_id: 'cat-food', name: 'Burger' }],
    printers: [
      { id: 'pr-grill', name: 'Grill Printer', connection_type: 'network', ip_address: '192.0.2.71', port: 9100 },
    ],
    stations: [
      { id: 'stn-grill', name: 'Grill', category_ids: ['cat-food'], printer_id: 'pr-grill', is_active: 1, sort_order: 1 },
    ],
    items: [
      {
        product_id: 'prod-burger', id: 1, product_name: 'Burger', quantity: 1, status: 'pending', requires_kitchen: 1,
        special_instructions: 'No onion',
        addons: [
          { id: 'ad-cheese', name: 'Cheddar cheese', price: 25, quantity: 1 },
          { id: 'ad-patty', name: 'Extra patty', price: 90, quantity: 2 },
        ],
      },
    ],
    options: { columns: 48, codePage: 'cp437', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'non-english-es',
    order: { ...ORDER_BASE, order_number: 'ORD-20261216-0024', type: 'takeaway', table: { name: '5' }, customer: { name: 'José Núñez' } },
    categories: [
      { id: 'cat-food', name: 'Food', parent_id: null },
      { id: 'cat-bev', name: 'Beverages', parent_id: null },
    ],
    products: [
      { id: 'prod-burger', category_id: 'cat-food', name: 'Hamburguesa' },
      { id: 'prod-cola', category_id: 'cat-bev', name: 'Cola' },
    ],
    printers: [
      { id: 'pr-grill', name: 'Grill Printer', connection_type: 'network', ip_address: '192.0.2.71', port: 9100 },
      { id: 'pr-bar', name: 'Bar Printer', connection_type: 'network', ip_address: '192.0.2.60', port: 9100 },
    ],
    stations: [
      { id: 'stn-cocina', name: 'Cocina', category_ids: ['cat-food'], printer_id: 'pr-grill', is_active: 1, sort_order: 1 },
      { id: 'stn-barra', name: 'Barra', category_ids: ['cat-bev'], printer_id: 'pr-bar', is_active: 1, sort_order: 2 },
    ],
    items: [
      { product_id: 'prod-burger', id: 1, product_name: 'Hamburguesa', quantity: 1, status: 'pending', requires_kitchen: 1 },
      { product_id: 'prod-cola', id: 2, product_name: 'Cola', quantity: 2, status: 'pending', requires_kitchen: 1 },
    ],
    options: { columns: 48, codePage: 'cp437', cutMode: 'partial', language: 'es', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
  {
    id: 'unrestricted-station',
    order: { ...ORDER_BASE, order_number: 'ORD-20261216-0025', table: { name: '3' } },
    categories: [
      { id: 'cat-food', name: 'Food', parent_id: null },
      { id: 'cat-bev', name: 'Beverages', parent_id: null },
    ],
    products: [
      { id: 'prod-burger', category_id: 'cat-food', name: 'Burger' },
      { id: 'prod-cola', category_id: 'cat-bev', name: 'Cola' },
    ],
    printers: [
      { id: 'pr-expo', name: 'Expo Printer', connection_type: 'network', ip_address: '192.0.2.80', port: 9100 },
    ],
    stations: [
      { id: 'stn-expo', name: 'Expo', category_ids: [], printer_id: 'pr-expo', is_active: 1, sort_order: 1 },
    ],
    items: [
      { product_id: 'prod-cola', id: 1, product_name: 'Cola', quantity: 1, status: 'pending', requires_kitchen: 1 },
      { product_id: 'prod-burger', id: 2, product_name: 'Burger', quantity: 2, status: 'pending', requires_kitchen: 1 },
    ],
    options: { columns: 48, codePage: 'cp437', cutMode: 'partial', language: 'en', locale: 'en-US', timezone: 'America/Argentina/Buenos_Aires' },
  },
];

function makeRouteDb(scenario: any) {
  const stations = scenario.stations.map((s: any) => ({
    ...s,
    category_ids: s.category_ids == null ? null : JSON.stringify(s.category_ids),
  }));
  return {
    prepare(sql: string) {
      const text = sql.replace(/\s+/g, ' ').trim();
      if (text.startsWith('SELECT * FROM kitchen_stations')) {
        return { all: () => stations.filter((s: any) => s.is_active === 1 && s.printer_id != null) };
      }
      if (text.startsWith('SELECT * FROM printers')) {
        return {
          get: (id: string) =>
            scenario.printers.find((p: any) => p.id === id && p.connection_type !== 'webusb') ?? undefined,
        };
      }
      if (text.startsWith('SELECT p.category_id, c.parent_id')) {
        return {
          get: (id: string) => {
            const product = scenario.products.find((p: any) => p.id === id);
            if (!product) return undefined;
            const category = scenario.categories.find((c: any) => c.id === product.category_id);
            return { category_id: product.category_id ?? null, parent_id: category?.parent_id ?? null };
          },
        };
      }
      throw new Error('unexpected SQL in routeItemsToStations: ' + text);
    },
  };
}

async function main() {
  const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
  const APP = path.resolve(process.env.APP_DIR || path.join(process.cwd(), 'app'));
  const kot = await import(`${FLO}/main/printers/document-kot.ts`);
  const { routeItemsToStations } = await import(`${FLO}/main/routes/printers.ts`);
  const caps = await import(`${FLO}/shared/print/thermal-capabilities.ts`);

  const fixture = {
    source: 'FloCafe 6e71bbc3 kot fixture via app/scripts/golden-kot-from-flocafe.ts',
    cases: CASES,
    routing: ROUTING,
  };
  fs.writeFileSync(path.join(APP, 'testdata/kot-fixture.json'), JSON.stringify(fixture, null, 2) + '\n');

  const capabilitiesFor = (codePage: string) =>
    codePage === 'ascii'
      ? caps.GENERIC_THERMAL_CAPABILITIES
      : {
          ...caps.LATIN_THERMAL_CAPABILITIES,
          encoding: {
            codePages: [codePage, ...PAGES.filter((p) => p !== codePage), 'ascii'],
            preferredCodePage: codePage,
          },
        };

  const out: Record<string, unknown> = {};
  for (const c of CASES) {
    const capabilities = capabilitiesFor(c.options.codePage);
    const result = kot.renderKotViaDocument(c.order, c.items, c.stationName, {
      columns: c.options.columns,
      language: c.options.language,
      locale: c.options.locale,
      timezone: c.options.timezone,
      useUnicode: false,
      arabicShaping: false,
      cutMode: c.options.cutMode,
      capabilities,
    });
    out[c.id] = {
      lines: result.lines,
      bytesBase64: Buffer.from(result.data).toString('base64'),
    };
    console.log(c.id, 'lines:', result.lines.length, 'bytes:', result.data.length, 'warnings:', result.warnings.length);
    if (result.warnings.length > 0) console.log(' warnings:', result.warnings);
  }
  const routingOut: Record<string, unknown> = {};
  for (const scenario of ROUTING) {
    const db = makeRouteDb(scenario);
    const groups = routeItemsToStations(db, scenario.items);
    const printerTarget = (printer: any) => {
      if (!printer) return null;
      if (printer.connection_type === 'network' && printer.ip_address) {
        return `tcp://${printer.ip_address}:${printer.port ?? 9100}`;
      }
      if (printer.connection_type === 'usb' && printer.name) return `queue://${printer.name}`;
      return null;
    };
    const capabilities = capabilitiesFor(scenario.options.codePage);
    const tickets = groups.map((group: any) => {
      const result = kot.renderKotViaDocument(scenario.order, group.items, group.stationName, {
        columns: scenario.options.columns,
        language: scenario.options.language,
        locale: scenario.options.locale,
        timezone: scenario.options.timezone,
        useUnicode: false,
        arabicShaping: false,
        cutMode: scenario.options.cutMode,
        capabilities,
      });
      return {
        lines: result.lines,
        bytesBase64: Buffer.from(result.data).toString('base64'),
      };
    });
    routingOut[scenario.id] = {
      groups: groups.map((group: any) => ({
        stationName: group.stationName,
        printerId: group.printer?.id ?? null,
        printerTarget: printerTarget(group.printer),
        productIds: group.items.map((item: any) => item.product_id),
      })),
      tickets,
    };
    console.log(
      'routing',
      scenario.id,
      'groups:',
      groups.map((g: any) => g.stationName).join(','),
      'bytes:',
      tickets.map((t: any) => Buffer.from(t.bytesBase64, 'base64').length).join(','),
    );
  }
  fs.writeFileSync(
    path.join(APP, 'testdata/golden-kot.json'),
    JSON.stringify(
      {
        source: 'FloCafe 6e71bbc3 renderKotViaDocument via app/scripts/golden-kot-from-flocafe.ts',
        cases: out,
        routing: routingOut,
      },
      null,
      2,
    ) + '\n',
  );
}
main().catch((e) => {
  console.error(e);
  process.exit(1);
});
