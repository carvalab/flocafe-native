// Mirrors FloCafe's browseMdns (main/printers/lan-discovery.ts lines 267-330):
// bonjour.find({ type }, service) and the same address selection.
import { createRequire } from 'node:module';
import { fileURLToPath } from 'node:url';
import path from 'node:path';
const flocafe = process.env.FLOCAFE_DIR || path.resolve(path.dirname(fileURLToPath(import.meta.url)), '../../../FloCafe');
const require = createRequire(path.join(flocafe, 'package.json'));
const { Bonjour } = require('bonjour-service');
const type = process.env.FLO_TYPE || 'flocafe';
const isIpv4 = (v) => typeof v === 'string' && /^\d{1,3}(\.\d{1,3}){3}$/.test(v);
const found = new Map();
const bonjour = new Bonjour();
const browser = bonjour.find({ type }, (service) => {
  const address = [...(service.addresses || []), service.referer && service.referer.address, service.host].find(isIpv4);
  if (!address) return;
  const port = service.port && service.port > 0 ? service.port : 0;
  found.set(`${type}:${address}:${port}`, {
    name: service.name || `Network printer (${address})`,
    host: service.host || address,
    address, port, type, ...(service.txt ? { txt: service.txt } : {}),
  });
});
setTimeout(() => {
  if (browser.stop) browser.stop();
  if (browser.destroy) browser.destroy();
  bonjour.destroy();
  console.log(JSON.stringify([...found.values()]));
  process.exit(0);
}, Number(process.env.FLO_BROWSE_MS || 3000));
