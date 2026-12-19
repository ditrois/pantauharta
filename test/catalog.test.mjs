import test from 'node:test';
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { validateCatalog, mergeCatalog, latestReports, rupiah, delta } from '../src/catalog.mjs';
import { home, profile, escape } from '../src/render.mjs';
const pilot = JSON.parse(await readFile(new URL('../data/catalog.json', import.meta.url), 'utf8'));
const fixture = () => structuredClone(pilot);
test('pilot values pass and reconcile exactly', () => assert.equal(validateCatalog(fixture()).reports[0].netWorth, '6388903100'));
for (const [name, mutate] of [
  ['extra sensitive official fields', c => c.officials[0].nik = 'private'],
  ['extra report fields', c => c.reports[0].homeAddress = 'private'],
  ['duplicate official IDs', c => c.officials.push(c.officials[0])],
  ['duplicate report IDs', c => c.reports.push(c.reports[0])],
  ['unknown identity', c => c.reports[0].officialId = 'not-matched'],
  ['unsafe profile path', c => c.officials[0].id = '../secret'],
  ['unsafe money floats', c => c.reports[0].debt = 500000000.1],
  ['comma money', c => c.reports[0].debt = '500,000,000'],
  ['negative debt', c => c.reports[0].debt = '-1'],
  ['wrong net', c => c.reports[0].netWorth = '1'],
  ['wrong known asset subtotal', c => c.reports[0].assets.land = '9000000000'],
  ['missing asset category', c => delete c.reports[0].assets.other],
  ['future report year', c => c.reports[0].year = 2999],
  ['invalid calendar day', c => c.reports[0].submittedAt = '2020-02-30'],
  ['future review date', c => c.reports[0].source.reviewedAt = '2999-01-01'],
  ['review before submission', c => c.reports[0].source.reviewedAt = '2019-01-01'],
  ['insecure source', c => c.reports[0].source.url = 'http://bawaslu.go.id/report.pdf'],
  ['unsafe javascript URL', c => c.reports[0].source.url = 'javascript:alert(1)'],
  ['unofficial source', c => c.reports[0].source.url = 'https://bawaslu.go.id.evil.test/report.pdf'],
  ['source credentials', c => c.reports[0].source.url = 'https://secret@bawaslu.go.id/report.pdf'],
  ['missing pages', c => c.reports[0].source.pages = []],
  ['duplicate pages', c => c.reports[0].source.pages = [1,1]],
  ['same-period different IDs', c => c.reports.push({ ...c.reports[0], id: 'conflict' })],
]) test(`reject ${name}`, () => { const c = fixture(); mutate(c); assert.throws(() => validateCatalog(c)); });
test('unknown category stays unknown, not zero', () => { const c = validateCatalog(fixture()); assert.equal(c.reports[0].assets.other, null); assert.equal(rupiah(null), 'Tidak dinyatakan'); });
test('empty pilot has no fabricated people', () => assert.equal(validateCatalog({ schemaVersion:1, officials:[], reports:[] }).reports.length, 0));
test('complete category totals must match', () => { const c = fixture(); c.reports[0].assets.other = '1'; assert.throws(() => validateCatalog(c)); c.reports[0].assets.other = '0'; validateCatalog(c); });
test('negative net is valid when debt exceeds assets', () => { const c = fixture(); c.reports[0].debt = '7000000000'; c.reports[0].netWorth = '-111096900'; validateCatalog(c); });
test('idempotent identical imports', () => assert.deepEqual(mergeCatalog(fixture(), fixture()), pilot));
test('object key order does not cause a false conflict', () => { const c = fixture(); c.officials[0] = Object.fromEntries(Object.entries(c.officials[0]).reverse()); assert.deepEqual(mergeCatalog(fixture(), c), pilot); });
test('conflicting history never overwritten', () => { const c = fixture(); c.officials[0].name = 'Someone Else'; assert.throws(() => mergeCatalog(fixture(), c), /Konflik/); });
test('name alone is not merged', () => { const c = fixture(); c.officials[0].id = 'different-person'; c.reports[0].id = 'different-report'; c.reports[0].officialId = 'different-person'; assert.equal(mergeCatalog(fixture(), c).officials.length, 2); });
test('latest report uses report year rather than import order', () => { const c = fixture(); const older = structuredClone(c.reports[0]); older.id = 'older'; older.year = 2018; c.reports.push(older); assert.equal(latestReports(c)[0].year, 2019); });
test('exact large integer formatting', () => assert.equal(rupiah('9007199254740993'), 'Rp9.007.199.254.740.993'));
test('zero/negative baseline never yields misleading growth percentage', () => { assert.equal(delta('10','0').percentage, null); assert.equal(delta('10','-10').percentage, null); assert.equal(delta('150','100').percentage, 50); });
test('HTML escapes imported text and does not inject source data into scripts', () => { const c = fixture(); c.officials[0].name = '<img src=x onerror=alert(1)>'; const page = home(c); assert.ok(page.includes('&lt;img')); assert.ok(!page.includes('<img src=x')); assert.equal(escape('"\'&<>'), '&quot;&#39;&amp;&lt;&gt;'); });
test('pilot home discloses limited historical coverage', () => { const page = home(pilot); assert.ok(page.includes('Cakupan terbatas dan historis')); assert.ok(page.includes('1 pejabat · 1 laporan')); assert.ok(page.includes('noindex,nofollow')); });
test('profile does not invent trend or current office', () => { const page = profile(pilot, pilot.officials[0]); assert.ok(page.includes('Belum ada dua laporan')); assert.ok(page.includes('bukan verifikasi jabatan saat ini')); assert.ok(page.includes('Tidak dinyatakan')); assert.ok(page.includes(pilot.reports[0].source.url)); });
