export const categories = Object.freeze({
  land: 'Tanah dan bangunan', transport: 'Transportasi dan mesin',
  movable: 'Harta bergerak lainnya', securities: 'Surat berharga',
  cash: 'Kas dan setara kas', other: 'Harta lainnya',
});

function assert(ok, message) { if (!ok) throw new Error(message); }
function keys(value, allowed, label) {
  assert(value && typeof value === 'object' && !Array.isArray(value), `${label}: objek wajib`);
  assert(Object.keys(value).every(k => allowed.includes(k)), `${label}: field tidak diizinkan`);
}
function text(value, label, max = 250) {
  assert(typeof value === 'string' && value.trim().length > 0 && value.length <= max && !/[\u0000-\u001f\u007f]/u.test(value), `${label}: teks tidak valid`);
}
function date(value, label, now) {
  assert(typeof value === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(value), `${label}: tanggal ISO wajib`);
  const stamp = new Date(`${value}T00:00:00Z`);
  assert(!Number.isNaN(stamp.valueOf()) && stamp.toISOString().slice(0, 10) === value && stamp <= now, `${label}: tanggal tidak valid/masa depan`);
}
function amount(value, label, signed = false) {
  assert(typeof value === 'string' && (signed ? /^(0|-?[1-9]\d{0,23})$/ : /^(0|[1-9]\d{0,23})$/).test(value), `${label}: rupiah integer dalam string wajib`);
  return BigInt(value);
}
export function validateCatalog(catalog, now = new Date()) {
  keys(catalog, ['schemaVersion', 'officials', 'reports'], 'catalog');
  assert(catalog.schemaVersion === 1, 'schemaVersion tidak didukung');
  assert(Array.isArray(catalog.officials) && Array.isArray(catalog.reports), 'officials/reports: array wajib');
  const ids = new Set();
  for (const o of catalog.officials) {
    keys(o, ['id', 'name', 'identityBasis'], 'official');
    assert(typeof o.id === 'string' && /^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(o.id) && o.id.length <= 100 && !ids.has(o.id), 'official.id: tidak valid/duplikat');
    text(o.name, 'official.name'); text(o.identityBasis, 'official.identityBasis', 500); ids.add(o.id);
  }
  const reportIds = new Set(), periods = new Set();
  for (const r of catalog.reports) {
    keys(r, ['id', 'officialId', 'year', 'submittedAt', 'kind', 'institution', 'position', 'assets', 'assetTotal', 'debt', 'netWorth', 'source'], 'report');
    text(r.id, 'report.id', 150);
    assert(!reportIds.has(r.id), 'report.id duplikat'); reportIds.add(r.id);
    assert(ids.has(r.officialId), 'officialId tidak dikenal');
    assert(Number.isInteger(r.year) && r.year >= 1999 && r.year <= now.getUTCFullYear(), 'tahun tidak valid');
    date(r.submittedAt, 'submittedAt', now);
    assert(Number(r.submittedAt.slice(0, 4)) >= r.year, 'tanggal penyampaian mendahului tahun laporan');
    assert(['Periodik', 'Khusus'].includes(r.kind), 'jenis laporan tidak didukung');
    text(r.institution, 'institution'); text(r.position, 'position');
    // Same-person same-period conflicts require explicit editorial reconciliation.
    const period = `${r.officialId}/${r.year}/${r.kind}`;
    assert(!periods.has(period), 'laporan periode sama perlu rekonsiliasi'); periods.add(period);
    keys(r.assets, Object.keys(categories), 'assets');
    assert(Object.keys(r.assets).length === Object.keys(categories).length, 'semua kategori aset wajib, null jika tidak dinyatakan');
    let known = 0n, complete = true;
    for (const [k, v] of Object.entries(r.assets)) {
      if (v === null) complete = false; else known += amount(v, `assets.${k}`);
    }
    const total = amount(r.assetTotal, 'assetTotal'), debt = amount(r.debt, 'debt');
    assert(complete ? known === total : known <= total, 'jumlah kategori aset tidak sesuai subtotal');
    assert(total - debt === amount(r.netWorth, 'netWorth', true), 'aset dikurangi utang tidak sesuai total bersih');
    keys(r.source, ['url', 'publisher', 'pages', 'reviewedAt', 'note'], 'source');
    const u = new URL(r.source.url);
    assert(u.protocol === 'https:' && !u.username && !u.password && !u.port && (u.hostname.endsWith('.go.id')), 'sumber wajib HTTPS instansi resmi .go.id');
    text(r.source.publisher, 'source.publisher'); date(r.source.reviewedAt, 'source.reviewedAt', now);
    assert(r.source.reviewedAt >= r.submittedAt, 'review sumber mendahului penyampaian');
    assert(Array.isArray(r.source.pages) && r.source.pages.length && new Set(r.source.pages).size === r.source.pages.length && r.source.pages.every(p => Number.isInteger(p) && p > 0), 'halaman sumber wajib');
    text(r.source.note, 'source.note', 1000);
  }
  return catalog;
}
export function mergeCatalog(current, incoming) {
  validateCatalog(current); validateCatalog(incoming);
  const merge = (a, b) => {
    const result = new Map(a.map(v => [v.id, v]));
    for (const row of b) {
      if (result.has(row.id) && stable(result.get(row.id)) !== stable(row)) throw new Error(`Konflik ${row.id}; tidak menimpa histori`);
      result.set(row.id, row);
    }
    return [...result.values()];
  };
  return validateCatalog({ schemaVersion: 1, officials: merge(current.officials, incoming.officials), reports: merge(current.reports, incoming.reports) });
}
function stable(value) {
  if (Array.isArray(value)) return JSON.stringify(value.map(v => JSON.parse(stable(v))));
  if (value && typeof value === 'object') return JSON.stringify(Object.fromEntries(Object.keys(value).sort().map(k => [k, JSON.parse(stable(value[k]))])));
  return JSON.stringify(value);
}
export function latestReports(catalog) {
  const latest = new Map();
  for (const r of catalog.reports) {
    const old = latest.get(r.officialId);
    if (!old || r.year > old.year || (r.year === old.year && r.submittedAt > old.submittedAt)) latest.set(r.officialId, r);
  }
  return [...latest.values()];
}
export function rupiah(value) {
  return value === null ? 'Tidak dinyatakan' : `Rp${BigInt(value).toLocaleString('id-ID')}`;
}
export function delta(current, previous) {
  const diff = BigInt(current) - BigInt(previous);
  return { amount: diff.toString(), percentage: BigInt(previous) > 0n ? Number(diff * 10000n / BigInt(previous)) / 100 : null };
}
