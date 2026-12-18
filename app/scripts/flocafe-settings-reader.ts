// Reads settings through FloCafe's own API routes on a migrated DB copy
// and compares them with the values the MVP wrote.
// Run from the FloCafe checkout (FLOCAFE_DIR): npx tsx <repo>/app/scripts/flocafe-settings-reader.ts <dir>
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-settings-reader.ts <dir>');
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
  const { printerRoutes } = require(path.join(FLO, 'main/routes/printers'));
  const { taxPackRoutes } = require(path.join(FLO, 'main/routes/tax-packs'));
  const { counterRoutes } = require(path.join(FLO, 'main/routes/counters'));

  const db = setup.initTestDb();
  const owner = setup.seedOwnerUser(db);
  const app = setup.createApp({
    '/api/settings': settingsRoutes,
    '/api/printers': printerRoutes,
    '/api/tax-packs': taxPackRoutes,
    '/api/counters': counterRoutes,
  });
  const { baseUrl, server } = await setup.startServer(app);
  const get = async (url: string) => {
    const res = await setup.api(baseUrl, url, { headers: owner.authHeader });
    if (res.status !== 200) throw new Error(`GET ${url} -> ${res.status} ${JSON.stringify(res.data)}`);
    return res.data;
  };

  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (actual !== expected) failures.push(`${label}: FloCafe read ${JSON.stringify(actual)}, MVP saved ${JSON.stringify(expected)}`);
    else console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
  };

  try {
    const business = await get('/api/settings/business');
    check('business name', business.business_name, mvp.business.name);
    check('business address', business.business_address, mvp.business.address);
    check('business phone', business.business_phone, mvp.business.phone);
    check('currency', business.currency, mvp.business.currency);

    const all = await get('/api/settings');
    const taxesEnabled = all.settings.taxes_enabled === 'true';
    check('taxes_enabled', taxesEnabled, mvp.tax.mode !== 'off');

    const packList = await get('/api/tax-packs/');
    const active = packList.packs.find((p: any) => p.active_for_store) || packList.packs[0];
    const packDetail = await get(`/api/tax-packs/${active.id}`);
    const definition = packDetail.active_version.definition;
    const mode = !taxesEnabled ? 'off' : definition.inclusivePricingDefault ? 'inclusive' : 'exclusive';
    check('tax mode', mode, mvp.tax.mode);
    const catId = definition.defaultCategories?.product || 'standard';
    const category = definition.categories.find((c: any) => c.id === catId);
    const rate = (definition.rules || [])
      .filter((r: any) => r.type === 'percent' && (category?.ruleIds || []).includes(r.id))
      .map((r: any) => String(r.rate))[0] || '0';
    check('tax rate', rate, mvp.tax.rate);

    const printers = await get('/api/printers');
    const printer = (printers.printers || [])[0];
    if (!printer) throw new Error('FloCafe read no printers');
    const target =
      printer.connection_type === 'network'
        ? `tcp://${printer.ip_address}:${printer.port}`
        : printer.connection_type === 'usb'
          ? `queue://${printer.name}`
          : '';
    check('printer target', target, mvp.printer.target);
    check('paper width', printer.paper_width, mvp.printer.paperWidth);
    check('profile id', printer.configured_profile_id || printer.profile_id, mvp.printer.profileId);
    check('code page', printer.capabilities?.encoding?.preferredCodePage, mvp.printer.codePage);

    const printing = await get('/api/settings/printing');
    check('kds enabled', printing.kds_enabled, mvp.kitchen.kdsEnabled);
    check('kot printing enabled', printing.kot_printing_enabled, mvp.kitchen.kotPrintingEnabled);
    check('auto print kot', printing.auto_print_kot, mvp.kitchen.autoPrintKot);

    if (mvp.appearance) {
      const theme = await get('/api/settings/theme_mode');
      check('theme mode', theme.setting.value, mvp.appearance.themeMode);
      const layout = await get('/api/settings/orders_layout');
      check('orders layout', layout.setting.value, mvp.appearance.ordersLayout);
      const sort = await get('/api/settings/pos-sort');
      check('pos category sort', sort.category_sort, mvp.appearance.posCategorySort);
      check('pos item sort', sort.item_sort, mvp.appearance.posItemSort);
    }

    if (mvp.orderFlow) {
      const numbering = await get('/api/settings/order-numbering');
      check('order number prefix', numbering.order_number_prefix, mvp.orderFlow.orderNumberPrefix);
      check('order number include date', numbering.order_number_include_date, mvp.orderFlow.orderNumberIncludeDate);
      check('order number reset daily', numbering.order_number_reset_daily, mvp.orderFlow.orderNumberResetDaily);
      check('invoice number prefix', numbering.invoice_number_prefix, mvp.orderFlow.invoiceNumberPrefix);
      check('invoice number include period', numbering.invoice_number_include_period, mvp.orderFlow.invoiceNumberIncludePeriod);
      check('invoice number reset period', numbering.invoice_number_reset_period, mvp.orderFlow.invoiceNumberResetPeriod);
      check('invoice FY start month', numbering.invoice_financial_year_start_month, mvp.orderFlow.invoiceFinancialYearStartMonth);
      check('invoice FY start day', numbering.invoice_financial_year_start_day, mvp.orderFlow.invoiceFinancialYearStartDay);
      check('business day start', business.business_day_start_time, mvp.orderFlow.businessDayStartTime);
    }

    if (mvp.posWorkflow) {
      const autoLock = await get('/api/settings/auto_lock_minutes');
      check('auto lock minutes', autoLock.setting.value, mvp.posWorkflow.autoLockMinutes);
      const scheduled = await get('/api/settings/scheduled_orders_enabled');
      check('scheduled orders', scheduled.setting.value, String(mvp.posWorkflow.scheduledOrdersEnabled));
      const refundManager = await get('/api/settings/refund_manager_enabled');
      check('refund manager enabled', refundManager.setting.value, String(mvp.posWorkflow.refundManagerEnabled));
      const refundWindow = await get('/api/settings/refund_manager_window');
      check('refund manager window', refundWindow.setting.value, mvp.posWorkflow.refundManagerWindow);
    }

    if (mvp.discounts) {
      const discount = await get('/api/settings/discount');
      check('discount max percentage', discount.discount_max_percentage, mvp.discounts.maxPercentage);
      check('discount max amount', discount.discount_max_amount, mvp.discounts.maxAmount);
      check('discount mode', discount.discount_mode, mvp.discounts.mode);
      check('discount requires approval', discount.discount_requires_approval, mvp.discounts.requiresApproval);
    }

    if (mvp.privacy) {
      const analytics = await get('/api/settings/product-analytics');
      check('analytics level', analytics.level, mvp.privacy.analyticsLevel);
      const diagnostics = await get('/api/settings/diagnostics_consent');
      check('diagnostics consent', diagnostics.setting.value, String(mvp.privacy.diagnosticsConsent));
    }

    if (mvp.loyalty) {
      const loyalty = await get('/api/settings/loyalty');
      check('loyalty enabled', loyalty.loyalty_enabled, mvp.loyalty.loyaltyEnabled);
      check('global cashback percent', loyalty.global_cashback_percent, mvp.loyalty.globalCashbackPercent);
    }

    if (mvp.counters) {
      const multi = await get('/api/settings/multi_counter_enabled');
      check('multi counter enabled', multi.setting.value, String(mvp.counters.enabled));
      if (mvp.counters.supported) {
        const list = await get('/api/counters?include_inactive=true');
        const got = (list.counters || []).map((c: any) => `${c.name}/${c.role}/${c.is_active ? 1 : 0}`).sort();
        const want = (mvp.counters.counters || []).map((c: any) => `${c.name}/${c.role}/${c.isActive ? 1 : 0}`).sort();
        check('counters', JSON.stringify(got), JSON.stringify(want));
      } else {
        console.log('  skip counters: this store schema has no counters table');
      }
    }
  } finally {
    server.close();
  }
  if (failures.length > 0) {
    console.error('FloCafe settings round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe settings round-trip passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
