import { readFile, writeFile, rename, open, unlink } from 'node:fs/promises';
import { resolve, dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { mergeCatalog, validateCatalog } from '../src/catalog.mjs';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const args = process.argv.slice(2);
if (!args[0] || args.slice(1).some(a => a !== '--write') || args.filter(a => a === '--write').length > 1) {
  console.error('Usage: node scripts/import.mjs reviewed-batch.json [--write] (default: dry-run)'); process.exit(1);
}
const target = join(root, 'data/catalog.json'), lock = join(root, 'data/.catalog.lock');
const incoming = validateCatalog(JSON.parse(await readFile(resolve(args[0]), 'utf8')));
let handle, temp;
try {
  if (args.includes('--write')) handle = await open(lock, 'wx', 0o600);
  const original = await readFile(target, 'utf8');
  const current = validateCatalog(JSON.parse(original));
  const merged = mergeCatalog(current, incoming);
  const added = merged.reports.length - current.reports.length;
  if (args.includes('--write') && added + merged.officials.length - current.officials.length > 0) {
    temp = `${target}.${process.pid}.tmp`;
    await writeFile(temp, `${JSON.stringify(merged, null, 2)}\n`, { flag: 'wx', mode: 0o644 });
    if (await readFile(target, 'utf8') !== original) throw new Error('Catalog berubah; impor dibatalkan');
    await rename(temp, target); temp = null;
    validateCatalog(JSON.parse(await readFile(target, 'utf8')));
  }
  console.log(JSON.stringify({ mode: args.includes('--write') ? 'write' : 'dry-run', addedReports: added, reports: merged.reports.length, officials: merged.officials.length }));
} finally {
  if (temp) await unlink(temp).catch(() => {});
  if (handle) { await handle.close(); await unlink(lock); }
}
