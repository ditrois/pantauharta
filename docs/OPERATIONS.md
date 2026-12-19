# Operasi / review data

## Runtime saat ini

Laravel Go resmi v0.4.0, mengikuti pola server-rendered/session-free GumChord.
`sh scripts/check.sh` menjalankan race tests, vet, importer dry-run dan static Go
binary build. `sh scripts/go.sh run .` mendengarkan loopback4173 secara default.
Data/view/aset tertanam di binary. Rebuild/restart setelah perubahan reviewed.

Impor Go mengganti CLI Node lama:

```sh
sh scripts/go.sh run ./cmd/catalog-import reviewed-batch.json
sh scripts/go.sh run ./cmd/catalog-import -write reviewed-batch.json
```

Default dry-run, lock eksklusif `data/catalog.json.lock`, atomic rename/readback.
Nilai uang memakai `math/big`, bukan float. Tidak ada public write API.

SEO lokal tetap `SEO_INDEXABLE=false`; indexing hanya mungkin dengan flag eksplisit,
production environment dan origin HTTPS non-loopback. Search/filter query, errors,
ekspor selalu noindex. Sitemap lokal kosong, robots Disallow. Repository public
tidak mengaktifkan website/indexing. Jangan percaya Host request sebagai canonical.

`GA4_MEASUREMENT_ID` mengaktifkan pilihan analytics pada origin HTTPS produksi.
Tag Google dimuat setelah pengunjung memilih **Izinkan analytics** pada halaman
Metodologi bagian Privasi. Halaman dengan parameter URL tidak mengirim pengukuran.
Gunakan stream PantauHarta Web dengan Enhanced measurement dimatikan, lalu cek
kunjungan di Realtime setelah rilis. Pengaturan analytics terpisah dari indexing.

## Kontrak identitas dan angka

1. Ambil pengumuman publik KPK atau salinan instansi resmi melalui cara akses
   yang diizinkan. Jangan bypass CAPTCHA/authentication/restriksi atau memakai
   endpoint privat. Sumber pihak ketiga hanya lead untuk mencari dokumen resmi.
2. Cocokkan nama + identitas stabil dari dokumen dan konteks jabatan. Jangan
   gabungkan nama sama tanpa bukti. Simpan `identityBasis` tanpa identitas sensitif.
3. Catat tahun, jenis laporan, tanggal disampaikan, jabatan/instansi historis,
   semua kategori, utang, subtotal dan bersih. Jangan gunakan jabatan sekarang
   untuk laporan lama. Jangan mengasumsikan tahun terbit = tahun laporan.
4. Nilai berupa string integer rupiah tanpa pemisah, desimal, atau pembulatan.
   Gunakan null hanya untuk kategori yang tidak dinyatakan; belum mendukung
   subtotal/utang/bersih yang tidak tersedia. Jangan mengisi angka agar lolos.
5. Catat URL HTTPS `.go.id`, penerbit, halaman, tanggal ditinjau sesungguhnya
   dan keterbatasan. Host resmi adalah screening teknis, bukan bukti isi benar.
   Jangan memasukkan URL privat/bertoken. Tidak ada network fetch saat impor.
6. Review subtotal dan net secara independen. Bila semua kategori diketahui,
   jumlah wajib sama; kategori null tidak dianggap nol walau subtotal diketahui.
   Sumber yang salah hitung tetap ditahan, bukan diperbaiki dengan tebakan.
7. Dry-run dahulu, kemudian `-write`, review diff, jalankan tes dan build,
   commit reviewed data. Impor identik tidak menambah baris atau menulis ulang.
   Impor konflik berhenti. Lock yang tertinggal harus diselidiki sebelum dilepas;
   jangan hapus lock bila operator lain masih mengimpor.

## Review UI

- Desktop dan layar sempit: tidak ada overflow horizontal, angka tidak terpotong.
- Cari parsial nama, filter tahun/instansi, urutkan, no-result dan reset.
- Profil: sumber/halaman, tanggal penyampaian, subtotal/utang/bersih cocok.
- Null tampil tidak dinyatakan; satu laporan tidak menampilkan tren palsu.
- Jabatan historis jelas, perbandingan beda tahun tidak diklaim setara nasional.
- Keyboard/focus/label tabel dan form dapat digunakan.
- Referensi harus dibuka dan ditinjau; tanggal review bukan bukti otomatis.

## Deployment yang belum dijalankan

Keputusan pengguna 19 Desember 2026: **lewati deployment dahulu; lokal saja**.
Contoh berikut persiapan dokumentasi, bukan langkah yang sedang dieksekusi.

Belum ada domain/host tujuan untuk aplikasi ini yang ditetapkan pengguna.
Jangan membeli domain, menambah biaya, menggunakan key aplikasi lain, memodifikasi
server bersama atau menerobos deployment hold. Pilih rute deploy yang sah dulu.

Binary Go berisi snapshot data, views dan assets. Template Docker Go/scratch
sudah disiapkan (bukan image yang sudah dijalankan). Contoh untuk operator nanti:

```sh
docker build -t pantauharta:reviewed-commit .
docker run --name pantauharta-pilot --read-only --cap-drop ALL \
  --security-opt no-new-privileges --pids-limit 100 \
  --memory 256m --cpus 0.5 \
  --log-opt max-size=10m --log-opt max-file=3 \
  -p 127.0.0.1:4173:4173 pantauharta:reviewed-commit
```

Perintah di atas contoh operator, **bukan bukti container telah diuji/dijalankan**.
Untuk rilis nyata, pin digest base image yang telah direview dan rekam versi.
Reverse proxy/HTTPS sesuai host yang ditunjuk, hanya ke port loopback; jangan
menimpa listener 80/443 milik aplikasi lain. Tidak perlu membuka write API.

Verifikasi eksternal setelah deploy: `/healthz`, beranda, semua profil, sumber,
filter browser, status404/405, CSP dan noindex. Rekam SHA commit/image, host,
timestamp dan hasil aktual di issue363. CI green bukan bukti deployed.
Pilot noindex bukan kontrol akses: preview internet perlu autentikasi di proxy
bila harus privat. Jangan menghilangkan noindex sebelum kriteria rilis terpenuhi.

Rollback: gunakan image/commit reviewed sebelumnya; simpan katalog versi lama.
Snapshot tertanam saat build, jadi impor tidak mengubah proses yang sedang
berjalan. Build dan restart/redeploy release reviewed untuk memperbarui hasil.
Tidak ada database eksternal atau secret pada MVP; backup Git/catalog cukup
untuk mereproduksi rilis. Log tidak boleh mencatat ekspor privat atau query pengguna.
