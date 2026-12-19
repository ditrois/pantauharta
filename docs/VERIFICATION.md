# Verifikasi pilot — 19 Desember 2026

Issue induk: https://github.com/ditrois/general/issues/363

## Update: Laravel Go, SEO dan desain

Keputusan sesudah verifikasi awal: migrasikan ke framework resmi Laravel for Go,
gunakan GumChord sebagai referensi dan buat repository public. Website tetap lokal.
Runtime saat ini `go.laravel.com v0.4.0` (pin + go.sum), Go1.27.5. Runtime Node dan
generator HTML lama sudah diganti, bukan ditumpuk sebagai dua aplikasi.

- `go test -race ./...`: **56 test/subtest pass, 0 gagal**. `go vet ./...`,
  dry-run importer Go dan CGO-free build juga lulus.
- Validasi data/unknown/null/integer/konflik/histori/idempotensi tetap diuji.
- Server-rendered search/filter, query escaping, tahun/instansi dan 404 diuji
  tanpa JavaScript atau server eksternal.
- Metadata unik, canonical configured-origin, JSON-LD valid dan CSP nonce diuji.
- Local noindex + robots Disallow dan sitemap kosong diuji. Public-mode sitemap
  diuji dengan service fixture, **bukan mengaktifkan indexing pada preview**.
- Desktop dan responsive Chrome400px diinspeksi: beranda, menu native, search dan
  kartu tersusun tanpa layout desktop dipaksakan ke mobile.
- 320px breakpoint ada, tetapi pemeriksaan UI320 tidak tuntas karena Chrome
  digunakan bersamaan. Jangan mengklaim audit seluruh perangkat/aksesibilitas.
- Tidak ada runtime frontend/third-party font/tracker; aset difingerprint.
- Referensi GumChord hanya pola arsitektur/SEO, tidak menyalin data privatnya.
- Public share card PNG1200×630 dirender dari desain SVG sendiri (59.880bytes);
  OG/Twitter menunjuk PNG, bukan format SVG yang tidak selalu didukung crawler.
- Regresi tambahan: filter tahun/instansi mencakup histori, laporan beda jenis di
  tahun sama tidak disembunyikan dan sitemap tidak menggandakan canonical URL;
  13-record fixture memverifikasi pagination tanpa duplikasi. Semua fixture terisolasi.
- 301 trailing slash terverifikasi; framework menormalisasi URL sebelum middleware,
  jadi guard memakai original RequestURI. Query dan encoded-path safety dipertahankan.
- Dockerfile sekarang build Go/non-root/scratch; container belum diuji karena
  Docker CLI tidak tersedia. Tidak ada deploy/DNS/paid service/temporary runner.

## Verifikasi historis sebelum migrasi (Node pilot)

Catatan berikut dipertahankan sebagai histori, bukan hasil runtime saat ini.

## Hasil aktual

- Commit aplikasi awal: `39c5ce2627ae9d0bc7c914f609ef5875ac3586f9`.
- Node lokal `v22.23.3`: **41 tes lulus, 0 gagal, 0 skip**.
- Dry-run katalog sendiri: 0 laporan ditambah, 1 pejabat / 1 laporan; tidak menulis.
- Build: 4 halaman HTML dan aset/data pilot; tidak ada publikasi.
- HTTP lokal `/healthz`: 200, `{"status":"ok","mode":"pilot"}`.
- HTTP integration: semua route publik, aset, katalog, HEAD/ETag, 404,
  malformed URL, 405 pada POST, CSP/noindex/security headers diuji.
- Impor pada fixture terisolasi: dry-run tanpa mutasi, write baru + readback,
  ulang idempoten, lock menolak penulisan, data lama tetap dipertahankan.
- Rebuild terisolasi membuang halaman stale hanya pada output yang dihasilkan.
- Chrome Nyoman: beranda tampil; pencarian tidak cocok menghasilkan 0,
  reset mengembalikan 1; profil menampilkan angka/tahun, jabatan historis,
  kategori null, tautan dan halaman sumber sesuai dokumen.
- Uji mobile viewport, aksesibilitas menyeluruh dan Docker **belum dilakukan**.
  Tidak ada Docker CLI pada PATH saat preflight; tidak menginstalnya.

## CI jarak jauh bukan kelulusan

https://github.com/ditrois/pantauharta/actions/runs/50461896642

Job berhenti **sebelum steps dijalankan**. Annotation GitHub:
recent account payments failed or spending limit needs increase.
Ini bukan kegagalan test aplikasi dan bukan CI green. Tidak mengubah billing,
runner route, permission, proteksi atau memakai key aplikasi lain.

## Data dan cakupan

Satu laporan resmi historis dipakai sebagai pilot, bukan database nasional.
Tidak ada data dummy ditampilkan sebagai pejabat nyata. Tidak ada scraping
terlindungi, aktivitas akun/registrasi KPK atau koreksi data resmi yang dibuat.
Riwayat beberapa tahun diuji dengan fixture, belum dengan beberapa sumber nyata.

## Keputusan terakhir pengguna

Lokal saja dahulu. Preview: http://127.0.0.1:4173
Tidak ada DNS/deployment/biaya baru. Issue tetap terbuka untuk pengembangan
katalog dan tahap berikutnya; jangan mengklaim seluruh #363 telah selesai.
