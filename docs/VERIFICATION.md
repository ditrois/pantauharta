# Verifikasi pilot — 19 Desember 2026

Issue induk: https://github.com/ditrois/general/issues/363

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
