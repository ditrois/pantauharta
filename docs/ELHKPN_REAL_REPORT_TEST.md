# Uji satu laporan nyata — 19 Desember 2026

Issue induk: [General #363](https://github.com/ditrois/general/issues/363).

## Sumber dan metode

[PDF asli KPK yang dipublikasikan Bawaslu](https://www.bawaslu.go.id/sites/default/files/Pengumuman_Harta_Kekayaan_LHKPN_Sekjen%202019.pdf),
152.660 bytes, 3 halaman, tanpa enkripsi. Gunawan Suswantoro, NHK 458063;
laporan Periodik 2019, disampaikan 12 Maret 2020. Jabatan dalam laporan:
Sekretaris Jenderal, Badan Pengawas Pemilihan Umum; bukan klaim posisi terkini.

1. Unduh anonim sumber publik yang diketahui, tanpa login/cookie/CAPTCHA.
2. Render dan inspeksi halaman 1–2; halaman 3 memuat catatan sumber. Tidak hanya
   mempercayai text extraction, nama file atau angka katalog lama.
3. Jalankan `elhkpn-fetch -pdf` dry-run atas file asli, bukan HTML buatan.
4. Jalankan CLI `-format pdf` terhadap URL sumber, dengan `-save -out` baru.
   **Berhasil exit 0**, satu kandidat; receipt waktu fetch `2026-12-19T08:51:03Z`.
5. Baca ulang kandidat dan cocokkan seluruh identitas, kategori dan angka dengan
   sumber yang dirender, hash file unduhan independen, serta katalog pilot.

## Hasil dibandingkan sumber

| Field | Nilai sumber dan hasil ekstraksi | Lokasi |
| --- | --- | --- |
| Nama / NHK | GUNAWAN SUSWANTORO / 458063 | Halaman1 |
| Lembaga / jabatan | BADAN PENGAWAS PEMILIHAN UMUM / SEKRETARIS JENDERAL | Halaman1 |
| Jenis / tahun / tanggal | Periodik / 2019 / 2020-03-12 | Halaman1 |
| Tanah dan bangunan | Rp5.187.352.900 | Halaman1 |
| Alat transportasi dan mesin | Rp268.750.000 | Halaman2 |
| Harta bergerak lainnya | Rp75.640.000 | Halaman2 |
| Surat berharga | Rp1.000.000.000 | Halaman2 |
| Kas dan setara kas | Rp357.160.200 | Halaman2 |
| Harta lainnya | `----` → `null`, bukan nol | Halaman2 |
| Subtotal | Rp6.888.903.100 | Halaman2 |
| Utang | Rp500.000.000 | Halaman2 |
| Total bersih | Rp6.388.903.100 | Halaman2 |

Semua field cocok. Penjumlahan kategori diketahui sama dengan subtotal;
subtotal−utang=total bersih. Kategori tak dinyatakan tidak diberi nilai nol rekaan.
Nilai rupiah pada JSON tetap integer string, tanpa pembulatan floating point.

## Receipt dan perbaikan

- SHA-256 PDF asli:
  `7db764200fa8162e778ebeb966f9cad7e0c8aa557bc4fdcc8e562e166f00abbf`.
- SHA-256 text layer Poppler `-layout -enc UTF-8`:
  `a8822c2011149dc5eb4f7a9444ffb8c0f3e6b9edd65bed29db14eaca12649adf`.
- Hash fetch langsung sama dengan unduhan terpisah; hash text layer dicatat
  terpisah. Kandidat tersimpan permission 0600 dan readback lulus.
- Poppler `pdftotext` 26.11.0 pada Mac ini. Build terbaru diulang pada PDF lokal:
  semua candidate field dan kedua hash sama dengan fetch langsung; timestamp
  offline tidak diklaim sebagai waktu fetch. Save ulang ke path yang sama ditolak
  exit 1 dan byte file lama tetap identik.
- Tambah format PDF eksplisit, allowlist satu sumber Bawaslu dan URL preview KPK,
  konversi subprocess tanpa shell, timeout/batas output dan metadata provenance.
- Guard buffer diperbaiki agar `io.Copy` tidak melewati batas melalui method
  `bytes.Buffer.ReadFrom` yang terpromosi; regresinya diuji.
- Tidak merekonstruksi HTML atau menamai ulang PDF untuk membuat parser tampak lulus.
- Excerpt ringkasan dalam unit test diberi label transkripsi/regresi, bukan
  dipresentasikan sebagai PDF asli atau live-download fixture.
- **120 test/subtest lulus, 0 gagal**, termasuk 12 regresi PDF tambahan. Race tests,
  vet, dry-run katalog dan CGO-free build melalui `scripts/check.sh` juga lulus.

## Yang tidak dibuktikan atau diubah

Ini **bukan** fetch pencarian e-Announcement, akses CAPTCHA, full-catalogue sync,
dukungan semua versi PDF atau bukti kekayaan telah diaudit. HTML portal KPK yang
sebelumnya timeout belum dinyatakan bekerja. PDF tanpa text layer tetap held.

File sumber, rendering, text dan candidate hanya `.local/` yang diabaikan Git;
raw PDF/detail lokasi aset tidak dimasukkan ke repo publik. Kandidat tetap
`requiresReview=true`, tidak diberi `reviewedAt` palsu atau diimpor otomatis.
`data/catalog.json` tidak berubah (blob `7c274e48c2572370332056f3044b274f5a846445`):
tetap satu laporan historis; tidak menggandakannya. Website tetap lokal/noindex,
tanpa deployment/DNS/perubahan akun. Issue induk tetap terbuka.
