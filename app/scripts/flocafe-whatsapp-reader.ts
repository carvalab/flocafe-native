// Reads WhatsApp settings, automation config, blocklist and the message row
// through FloCafe's own modules on a migrated DB copy and compares them with
// the values the MVP wrote.
import fs from 'node:fs';
import path from 'node:path';

const scratch = process.argv[2];
if (!scratch) throw new Error('usage: flocafe-whatsapp-reader.ts <dir>');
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
  setup.initTestDb();
  const db = require(path.join(FLO, 'main/db'));
  const whatsapp = require(path.join(FLO, 'main/services/whatsapp'));
  const failures: string[] = [];
  const check = (label: string, actual: unknown, expected: unknown) => {
    if (JSON.stringify(actual) !== JSON.stringify(expected)) {
      failures.push(`${label}: FloCafe read ${JSON.stringify(actual)}, MVP saved ${JSON.stringify(expected)}`);
    } else console.log(`  ok ${label}: ${JSON.stringify(actual)}`);
  };
  const setting = (key: string) => db.getSettingValue(key);
  check('whatsapp_enabled', setting('whatsapp_enabled'), 'true');
  check('whatsapp_filter_groups', setting('whatsapp_filter_groups'), String(mvp.filterGroups));
  check('activated_by', setting('whatsapp_activated_by_user_id'), 'f6b9ae83-0e5e-49aa-acf9-d867be72185f');
  check('disclosure ack', setting('whatsapp_disclosure_version_acknowledged'), '1');
  const cfg = whatsapp.getAutomationConfig();
  check('automation quiet start', cfg.safety.quietHoursStart, '23:00');
  check('automation quiet end', cfg.safety.quietHoursEnd, '08:00');
  check('automation weekly cap', cfg.safety.maxPerCustomerPerWeek, 7);
  check('automation feedback link', cfg.safety.feedbackLink, 'https://example.com/fb');
  check('automation rule count', cfg.rules.length, 7);
  const blocks = whatsapp.listBlocklist();
  check('blocklist phone', blocks[0]?.phone_e164, mvp.blockPhone);
  check('blocklist reason', blocks[0]?.reason, mvp.blockReason);
  const messages = whatsapp.listMessages({ limit: 10, offset: 0, direction: 'outbound', canViewReports: true });
  const row = messages.find((m: any) => m.id === mvp.messageId);
  if (!row) throw new Error('MVP message row not found through FloCafe listMessages');
  check('message direction', row.direction, 'outbound');
  check('message kind', row.kind, mvp.message.kind);
  check('message status', row.status, 'sent');
  check('message body', row.body, mvp.message.body);
  check('message phone', row.phone_e164, mvp.message.phone);
  const ext = db.getDatabase().prepare('SELECT external_message_id FROM whatsapp_messages WHERE id = ?').get(mvp.messageId);
  check('message external id', ext?.external_message_id, 'ROUNDTRIP-EXT-1');
  check('message user', row.created_by_user_id, 'user-roundtrip');
  if (failures.length > 0) {
    console.error('FloCafe WhatsApp round-trip FAILED:');
    for (const f of failures) console.error('  - ' + f);
    process.exit(1);
  }
  console.log('FloCafe WhatsApp round-trip passed');
}

main().catch((err) => {
  console.error(err);
  process.exit(1);
});
