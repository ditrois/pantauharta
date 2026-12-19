import test from 'node:test';
import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { readFile, mkdtemp, cp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createServer } from '../scripts/serve.mjs';
const root = fileURLToPath(new URL('../', import.meta.url));
execFileSync(process.execPath, ['scripts/build.mjs'], { cwd: root });
test('read-only pilot HTTP contract', async t => {
  const server = await createServer(); await new Promise(resolve => server.listen(0, '127.0.0.1', resolve));
  t.after(() => new Promise(resolve => server.close(resolve)));
  const base = `http://127.0.0.1:${server.address().port}`;
  for (const path of ['/', '/metodologi/', '/pejabat/gunawan-suswantoro-nhk458063/', '/data/catalog.json', '/assets/app.mjs', '/assets/style.css', '/healthz']) {
    const r = await fetch(base + path); assert.equal(r.status, 200, path); assert.equal(r.headers.get('x-content-type-options'), 'nosniff'); assert.ok(r.headers.get('content-security-policy').includes("frame-ancestors 'none'"));
  }
  for (const path of ['/package.json', '/data/.catalog.lock', '/.env', '/src/catalog.mjs', '/pejabat/nonexistent/', '/%2e%2e/.git/config', '/assets/%00']) assert.equal((await fetch(base+path)).status, 404, path);
  assert.equal((await fetch(base+'/%E0%A4%A')).status, 400);
  assert.equal((await fetch(base+'/', { method:'POST', body:'no writes' })).status, 405);
  const html = await fetch(base+'/'); const etag = html.headers.get('etag');
  assert.equal((await fetch(base+'/', { headers:{'if-none-match':etag} })).status, 304);
  assert.equal((await fetch(base+'/', { method:'HEAD' })).status, 200);
  const redirect = await fetch(base+'/metodologi', {redirect:'manual'}); assert.equal(redirect.status,308); assert.equal(redirect.headers.get('location'),'/metodologi/');
});
test('import CLI dry-run, idempotency and lock are verified in isolated fixture', async t => {
  const folder = await mkdtemp(join(tmpdir(), 'pantauharta-test-'));
  t.after(() => rm(folder, { recursive:true, force:true }));
  for (const dir of ['src','data','scripts']) await cp(join(root,dir),join(folder,dir),{recursive:true});
  const { writeFile } = await import('node:fs/promises');
  await writeFile(join(folder,'package.json'),'{"type":"module"}');
  const file = join(folder,'data/catalog.json'); const before = await readFile(file,'utf8');
  const run = args => execFileSync(process.execPath,['scripts/import.mjs','data/catalog.json',...args],{cwd:folder,encoding:'utf8',stdio:['ignore','pipe','pipe']});
  assert.equal(JSON.parse(run([])).mode,'dry-run'); assert.equal(await readFile(file,'utf8'),before);
  assert.equal(JSON.parse(run(['--write'])).addedReports,0); assert.equal(await readFile(file,'utf8'),before);
  const incoming = JSON.parse(before);
  incoming.reports[0].id = 'historical-test-only'; incoming.reports[0].year = 2018;
  await writeFile(join(folder,'incoming.json'),JSON.stringify(incoming));
  const add = flags => JSON.parse(execFileSync(process.execPath,['scripts/import.mjs','incoming.json',...flags],{cwd:folder,encoding:'utf8',stdio:['ignore','pipe','pipe']}));
  assert.equal(add([]).addedReports,1); assert.equal(await readFile(file,'utf8'),before);
  assert.equal(add(['--write']).addedReports,1);
  const saved = await readFile(file,'utf8'); assert.equal(JSON.parse(saved).reports.length,2);
  assert.equal(add(['--write']).addedReports,0); assert.equal(await readFile(file,'utf8'),saved);
  await writeFile(join(folder,'data/.catalog.lock'),'occupied');
  assert.throws(()=>run(['--write'])); assert.equal(await readFile(file,'utf8'),saved);
});
test('new static build removes stale pages only in its generated output', async t => {
  const folder = await mkdtemp(join(tmpdir(), 'pantauharta-build-test-'));
  t.after(() => rm(folder, {recursive:true,force:true}));
  for (const dir of ['src','data','scripts','web']) await cp(join(root,dir),join(folder,dir),{recursive:true});
  const {writeFile,mkdir} = await import('node:fs/promises');
  await writeFile(join(folder,'package.json'),'{"type":"module"}');
  await mkdir(join(folder,'dist'),{recursive:true}); await writeFile(join(folder,'dist/stale.html'),'stale');
  execFileSync(process.execPath,['scripts/build.mjs'],{cwd:folder});
  await assert.rejects(readFile(join(folder,'dist/stale.html')),{code:'ENOENT'});
  assert.ok((await readFile(join(folder,'dist/index.html'),'utf8')).includes('PantauHarta'));
});
