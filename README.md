# PantauHarta

Website pilot untuk menelusuri **laporan** kekayaan pejabat Indonesia, bukan
menyimpulkan kekayaan sebenarnya atau integritas seseorang.

Issue induk dan seluruh progres: [ditrois/general#363](https://github.com/ditrois/general/issues/363).
Repository private; belum diluncurkan publik. Nama kerja tidak meniru merek/aset Kawalharta.
Keputusan pengguna 19 Desember 2026: **lokal saja dahulu**; deployment/domain
ditunda. Jangan mengubah DNS, server bersama, atau mengaktifkan auto-deploy.

## Jalankan

Node.js 22 atau lebih baru. Tidak ada dependency npm pihak ketiga.

```sh
npm run check
npm start
```

Buka `http://127.0.0.1:4173`. Preview hanya loopback secara default. `HOST` dan
`PORT` dapat dikonfigurasi pada lingkungan deployment, bukan dari request.

## Yang sudah ada

- Halaman jelajah dengan pencarian nama, filter instansi/tahun, dan pengurutan.
- Profil dengan laporan historis, rincian enam kategori, subtotal, utang, total
  bersih, identitas pembanding, tanggal/halaman dan tautan dokumen resmi.
- Metodologi, batas cakupan, privasi, akses keyboard, responsif, download data.
- Build HTML statis: konten/laporan tersedia tanpa JavaScript; filter interaktif
  memerlukan JavaScript. Query pencarian dapat dibagikan/dimuat ulang.
- Pipeline impor JSON yang ditinjau operator, default dry-run; duplicate-safe,
  konflik ditolak, lock eksklusif, tulis temporer + rename dan readback.
- HTTP server read-only dengan route allowlist, snapshot release di memori,
  CSP/security headers, ETag, HEAD, health check dan graceful shutdown.
- Dockerfile non-root, CI untuk tes/validasi/build. Tidak ada deploy otomatis,
  credentials, akun admin publik, telemetry, atau akses tulis lewat HTTP.

## Data pilot

Satu pejabat/satu laporan: Gunawan Suswantoro, periodik 2019, disampaikan
12 Maret 2020. Transkripsi kategori/total diperiksa terhadap [dokumen resmi
Bawaslu](https://www.bawaslu.go.id/sites/default/files/Pengumuman_Harta_Kekayaan_LHKPN_Sekjen%202019.pdf),
halaman 1–3, pada 19 Desember 2026. Nama/jabatan hanya menurut laporan itu.
Ini **bukan** dataset nasional maupun konfirmasi kekayaan/jabatan terkini.
Tanda `----` pada kategori harta lain disimpan `null`, bukan angka nol.

Dokumen tidak disalin ke repo. Tidak menyimpan NIK, alamat rumah, kontak,
keluarga atau lokasi rinci aset. Menambah field di luar skema ditolak;
review manual tetap wajib agar teks bebas tidak memuat data pribadi.

## Impor

```sh
node scripts/import.mjs /absolute/path/reviewed-batch.json
node scripts/import.mjs /absolute/path/reviewed-batch.json --write
npm run check
git diff -- data/catalog.json
```

Format batch sama dengan `data/catalog.json`; berisi identitas dan laporan baru
yang telah dicocokkan dengan sumber resmi. Idempotensi berdasarkan ID, bukan
nama; ID sama dengan data berbeda atau periode sama dengan ID lain ditolak.
Perbaikan memerlukan tinjauan perubahan eksplisit di Git, tidak overwrite diam-diam.
Git menyimpan histori rilis; **commit setelah impor sebelum deployment**.
Tidak ada downloader/importer PDF otomatis atau scraper bypass CAPTCHA.

Lihat [operasi dan kriteria rilis](docs/OPERATIONS.md) dan
[ruang lingkup lanjutan](docs/ROADMAP.md).
