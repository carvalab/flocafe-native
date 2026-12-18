// Runs FloCafe's own advertise call (main/index.ts startMdns, commit c71c7e10)
// alone with FloCafe's installed bonjour-service. Read-only interop probe.
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
const flocafe = process.env.FLOCAFE_DIR || path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../../FloCafe');
const require = createRequire(path.join(flocafe, 'package.json'));
const { Bonjour } = require('bonjour-service');
const bonjour = new Bonjour();
const port = Number(process.env.FLO_PORT || 34567);
bonjour.publish({
  name: 'Flo',
  type: 'http',
  port,
  host: 'flo.local',
  txt: {
    version: '9.9.9-probe',
    kds: '/kds',
    kds_port: '3002',
    server_app: '/server-standalone',
    server_app_port: '3003',
  },
});
console.log('ADVERTISING Flo _http._tcp port=' + port + ' host=flo.local');
const stop = () => {
  bonjour.unpublishAll(() => { bonjour.destroy(); process.exit(0); });
};
process.on('SIGTERM', stop);
process.on('SIGINT', stop);
setTimeout(stop, 25000);
setInterval(() => {}, 1000);
