import { createServer as httpServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { resolve, dirname, join } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { createHash } from 'node:crypto';
import { validateCatalog } from '../src/catalog.mjs';
const project = resolve(dirname(fileURLToPath(import.meta.url)), '..');
export async function createServer(root = join(project, 'dist')) {
  const catalog = validateCatalog(JSON.parse(await readFile(join(root, 'data/catalog.json'), 'utf8')));
  const routes = new Map([
    ['/', ['index.html', 'text/html; charset=utf-8']],
    ['/metodologi/', ['metodologi/index.html', 'text/html; charset=utf-8']],
    ['/assets/style.css', ['assets/style.css', 'text/css; charset=utf-8']],
    ['/assets/app.mjs', ['assets/app.mjs', 'text/javascript; charset=utf-8']],
    ['/data/catalog.json', ['data/catalog.json', 'application/json; charset=utf-8']],
    ['/robots.txt', ['robots.txt', 'text/plain; charset=utf-8']],
  ]);
  for (const o of catalog.officials) routes.set(`/pejabat/${o.id}/`, [`pejabat/${o.id}/index.html`, 'text/html; charset=utf-8']);
  // Load a complete read-only release into memory. No request-driven filesystem access.
  const responses = new Map();
  for (const [url, [file, type]] of routes) {
    const body = await readFile(join(root, file));
    responses.set(url, { body, type, etag: `"${createHash('sha256').update(body).digest('hex')}"` });
  }
  const notFound = await readFile(join(root, '404.html'));
  const headers = {
    'Content-Security-Policy': "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'",
    'X-Content-Type-Options': 'nosniff', 'Referrer-Policy': 'strict-origin-when-cross-origin',
    'X-Frame-Options': 'DENY', 'X-Robots-Tag': 'noindex, nofollow',
    'Permissions-Policy': 'camera=(), microphone=(), geolocation=()',
    'Cache-Control': 'no-cache',
  };
  return httpServer((req, res) => {
    for (const [name, value] of Object.entries(headers)) res.setHeader(name, value);
    if (!['GET', 'HEAD'].includes(req.method)) { res.writeHead(405, { Allow: 'GET, HEAD' }); return res.end(); }
    let pathname;
    try { pathname = decodeURIComponent(new URL(req.url, 'http://localhost').pathname); } catch { res.writeHead(400); return res.end(); }
    if (pathname === '/healthz') { res.writeHead(200, { 'Content-Type': 'application/json' }); return res.end(req.method === 'HEAD' ? undefined : '{"status":"ok","mode":"pilot"}'); }
    if (!responses.has(pathname) && responses.has(`${pathname}/`)) { res.writeHead(308, { Location: `${pathname}/` }); return res.end(); }
    const page = responses.get(pathname);
    if (!page) { res.writeHead(404, { 'Content-Type': 'text/html; charset=utf-8' }); return res.end(req.method === 'HEAD' ? undefined : notFound); }
    if (req.headers['if-none-match'] === page.etag) { res.writeHead(304, { ETag: page.etag }); return res.end(); }
    res.writeHead(200, { 'Content-Type': page.type, 'Content-Length': page.body.length, ETag: page.etag });
    res.end(req.method === 'HEAD' ? undefined : page.body);
  });
}
if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  const port = Number(process.env.PORT ?? 4173), host = process.env.HOST ?? '127.0.0.1';
  if (!Number.isInteger(port) || port < 1 || port > 65535) throw new Error('PORT tidak valid');
  const server = await createServer();
  server.requestTimeout = 10000; server.headersTimeout = 10000; server.maxHeadersCount = 50;
  server.listen(port, host, () => console.log(`PantauHarta pilot: http://${host}:${port}`));
  for (const signal of ['SIGTERM', 'SIGINT']) process.on(signal, () => server.close(() => process.exit(0)));
}
