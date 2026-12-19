import { mkdir, readFile, writeFile, copyFile, mkdtemp, rename, rm, lstat } from 'node:fs/promises';
import { resolve, dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { validateCatalog } from '../src/catalog.mjs';
import { home, profile, methodology, shell } from '../src/render.mjs';
const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
// Validate before any output; never quietly publish a partially valid dataset.
const catalog = validateCatalog(JSON.parse(await readFile(join(root, 'data/catalog.json'), 'utf8')));
// A fresh release prevents stale removed profiles surviving a later build.
const out = await mkdtemp(join(root, '.build-'));
await mkdir(join(out, 'assets'), { recursive: true }); await mkdir(join(out, 'data'), { recursive: true });
const pages = [['index.html', home(catalog)], ['metodologi/index.html', methodology()], ['404.html', shell('Halaman tidak ditemukan', '<section class="wrap content"><h1>Halaman tidak ditemukan.</h1><p>Tautan mungkin tidak tepat. <a href="/">Kembali ke beranda</a>.</p></section>')]];
for (const o of catalog.officials) pages.push([`pejabat/${o.id}/index.html`, profile(catalog, o)]);
for (const [path, html] of pages) { await mkdir(dirname(join(out, path)), { recursive: true }); await writeFile(join(out, path), html); }
for (const file of ['style.css', 'app.mjs']) await copyFile(join(root, 'web', file), join(out, 'assets', file));
await writeFile(join(out, 'data/catalog.json'), `${JSON.stringify(catalog, null, 2)}\n`);
await writeFile(join(out, 'robots.txt'), 'User-agent: *\nDisallow: /\n');
const destination = join(root, 'dist'), previous = `${out}-previous`;
let moved = false;
try {
  const existing = await lstat(destination).catch(error => { if (error.code !== 'ENOENT') throw error; return null; });
  if (existing) {
    if (!existing.isDirectory() || existing.isSymbolicLink()) throw new Error('dist must be a generated directory, not a symlink');
    await rename(destination, previous); moved = true;
  }
  await rename(out, destination);
} catch (error) {
  if (moved) await rename(previous, destination);
  await rm(out, { recursive: true, force: true });
  throw error;
}
if (moved) await rm(previous, { recursive: true });
console.log(`Built ${pages.length} pages; ${catalog.officials.length} officials / ${catalog.reports.length} reports. Pilot, no publication.`);
