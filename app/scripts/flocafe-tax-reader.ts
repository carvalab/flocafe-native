// Reads the tax pack, overrides and a test calculation through FloCafe's own
// routes and tax services on a DB copy the MVP wrote, and compares them.
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/flocafe-tax-reader.ts <dir>
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-tax-reader.ts <dir>');
const mvp = JSON.parse(fs.readFileSync(path.join(scratch, 'mvp.json'), 'utf8'));
const cfg = mvp.config;
const FLO = process.env.FLOCAFE_DIR || path.resolve(__dirname, '../../../FloCafe');
const Module = require('node:module');
const originalLoad = Module._load;
Module._load = function (request: string) {
  if (request === 'electron') {
    return { app: { isPackaged: true, getPath: () => scratch, getVersion: () => 'test' } };
  }
  return originalLoad.apply(this, arguments as any);
};

const sameJSON = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

async function main() {
  const setup = require(path.join(FLO, 'tests/helpers/test-setup'));
  const { settingsRoutes } = require(path.join(FLO, 'main/routes/settings'));
  const { taxPackRoutes } = require(path.join(FLO, 'main/routes/tax-packs'));
  const tax = require(path.join(FLO, 'main/services/tax'));
  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({ '/api/settings': settingsRoutes, '/api/tax-packs': taxPackRoutes });
  const { baseUrl, server } = await setup.startServer(app);
  const get = async (url: string) => {
    const res = await setup.api(baseUrl, url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };
  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (!sameJSON(actual, expected)) failures.push(`${label}: FloCafe read ${JSON.stringify(actual)}, MVP saved ${JSON.stringify(expected)}`);
    else console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
  };
  try {
    const all = await get('/api/settings');
    check('taxes_enabled', all.settings.taxes_enabled === 'true', cfg.enabled);
    if (cfg.mode === 'off') {
      if (failures.length) throw new Error('failed');
      server.close();
      console.log('FloCafe tax round-trip passed');
      return;
    }
    const detail = await get(`/api/tax-packs/${encodeURIComponent(cfg.packId)}`);
    const def = detail.active_version.definition;
    check('pack id', def.id, cfg.packId);
    check('pack version', def.version, cfg.packVersion);
    check('pack publisher', def.publisher, 'local');
    check('inclusive default', def.inclusivePricingDefault, cfg.inclusive);
    check('defaults product', def.defaultCategories.product, cfg.defaults.product);
    check('defaults packaging', def.defaultCategories.packaging, cfg.defaults.packaging);
    check('defaults delivery', def.defaultCategories.delivery, cfg.defaults.delivery);
    check('defaults service_charge', def.defaultCategories.service_charge, cfg.defaults.serviceCharge);
    check('defaults addon', def.defaultCategories.addon, cfg.defaults.product);
    check('unclassified', def.unclassifiedCategoryId, cfg.unclassifiedCategoryId);
    check('tax rounding', def.taxRounding, cfg.taxRounding);
    check('payable rounding', def.payableRounding, cfg.payableRounding);

    // FloCafe's tax_categories/tax_rules rows expose the saved groups.
    const floGroups = cfg.groups.map((g: any) => {
      const cat = (detail.categories || []).find((c: any) => c.category_id === g.id);
      const rules = (g.components || []).map((comp: any) => {
        const rule = (detail.rules || []).find((r: any) => r.rule_id && cat && (cat.definition?.ruleIds || []).includes(r.rule_id) && r.label === (comp.label || g.label));
        return rule
          ? { type: rule.calculation_type, value: rule.rate !== null && rule.rate !== undefined ? String(rule.rate) : String(rule.amount ?? ''), appliesPer: rule.applies_per || '' }
          : null;
      });
      return { id: g.id, label: cat?.label || '', components: rules };
    });
    const wantGroups = cfg.groups.map((g: any) => ({
      id: g.id,
      label: g.label,
      components: g.components.map((c: any) => ({
        type: c.type, value: c.value, appliesPer: c.type === 'fixed' ? 'line' : '',
      })),
    }));
    check('categories and rules', floGroups, wantGroups);

    const floOverrides = (detail.overrides || [])
      .map((o: any) => `${o.entity_type}|${o.entity_id || ''}|${o.value?.categoryId || ''}`)
      .sort();
    const wantOverrides = (cfg.overrides || [])
      .map((o: any) => `${o.entityType}|${o.entityId || ''}|${o.categoryId}`)
      .sort();
    check('overrides rows', floOverrides, wantOverrides);

    // FloCafe's own override readers.
    const productOverride = (cfg.overrides || []).find((o: any) => o.entityType === 'product');
    if (productOverride) {
      const active = tax.getActiveTaxOverride('product', productOverride.entityId, cfg.packId);
      check('active product override', active?.categoryId || null, productOverride.categoryId);
    }
    const charge = (cfg.overrides || []).find((o: any) => o.entityType === 'packaging');
    if (charge) {
      const configured = tax.getConfiguredChargeTaxCategories(cfg.country);
      check('configured charge category', configured.packaging?.categoryId || null, charge.categoryId);
    }

    // FloCafe test-calculation route runs its own TaxEngine on the saved pack.
    if (mvp.calculation) {
      const test = await setup.api(baseUrl, '/api/tax-packs/test-calculation', {
        method: 'POST',
        headers: owner.authHeader,
        body: { category_id: mvp.testCategoryId, amount: Number(mvp.testAmount), tax_behavior: mvp.testBehavior || 'country_default' },
      });
      if (test.status !== 200) throw new Error(`test-calculation ${test.status} ${JSON.stringify(test.data)}`);
      const calc = test.data.calculation;
      check('test calculation tax', String(calc.taxAmount), String(mvp.calculation.taxAmount));
      check('test calculation taxable base', String(calc.taxableBase), String(mvp.calculation.taxableBase));
      check('test calculation payable total', String(calc.payableTotal), String(mvp.calculation.payableTotal));
    }
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe tax round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe tax round-trip passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
