# PantauHarta

## Jalankan lokal

```sh
sh scripts/check.sh
sh scripts/go.sh run .
```

Buka http://127.0.0.1:4173. Tidak ada database, akun atau secret yang perlu disiapkan
untuk katalog read-only. Defaults: loopback, debug off, indexing off. Go runtime
dapat dipilih dengan `PANTAUHARTA_GO=/path/to/go`; launcher memakai cache Go yang
telah tersedia di Mac ini bila Go belum ada di PATH. Tidak menginstal runtime global.
`npm run check`, `npm start`, `npm run build` adalah shortcut opsional, bukan runtime Node.

## UI dan SEO

- Desain editorial khusus PantauHarta: tipografi besar, warna hijau/ivory, kartu
  laporan nyata, proporsi aset, provenance, navigasi seluler native dan print styles.
- Responsif 320/400/768/desktop; desktop dan 400px sudah diinspeksi di Chrome.
  Breakpoint tersedia bukan klaim seluruh perangkat sudah diuji.
- `/pejabat` mempunyai pencarian, filter instansi/tahun, sort dan pagination yang
  **berfungsi tanpa JavaScript**. JS opsional hanya menutup menu dengan Escape.
- URL profil, laporan per tahun, halaman instansi dan breadcrumb crawlable.
- Title/description unik, canonical terkontrol origin (bukan Host request),
  Open Graph, Twitter, WebSite/WebPage/BreadcrumbList/ProfilePage/Dataset JSON-LD.
- Sitemap XML hanya berisi record yang benar-benar ada; `lastmod` memakai review
  sumber yang sebenarnya. Search/filter query, ekspor dan error tidak diindeks.
- Indexing default **off** pada meta, HTTP header, robots dan sitemap. Baru dapat
  diaktifkan dengan `SEO_INDEXABLE=true` di environment production + HTTPS origin
  setelah peluncuran disetujui. Repo public tidak berarti website siap diindeks.
- Aset same-origin, fingerprint dan immutable cache yang sesuai; tanpa library UI,
  third-party fonts, tracker, API eksternal, atau SSR Node process.

## Data pilot dan batasan

Katalog hanya **satu pejabat/satu laporan historis**: Gunawan Suswantoro,
periodik 2019, disampaikan 12 Maret 2020. Angka ditinjau dari [pengumuman resmi
Bawaslu](https://www.bawaslu.go.id/sites/default/files/Pengumuman_Harta_Kekayaan_LHKPN_Sekjen%202019.pdf),
halaman 1–3, tanggal 19 Desember 2026. Kategori bertanda `----` tetap null, bukan nol.
Tidak mengklaim katalog nasional, jabatan/kekayaan terkini, atau hasil audit.
Tidak menyalin NIK, alamat rumah, keluarga, kontak atau lokasi rinci aset.

## Impor reviewed data

```sh
sh scripts/go.sh run ./cmd/catalog-import reviewed-batch.json
sh scripts/go.sh run ./cmd/catalog-import -write reviewed-batch.json
sh scripts/check.sh
git diff -- data/catalog.json
```

Format sama dengan `data/catalog.json`. Dry-run default; write eksplisit memakai
lock, validasi, atomic rename dan readback. ID identik idempoten; konflik identitas/
periode/isi ditolak tanpa overwrite histori. Rebuild/restart setelah commit data
reviewed karena snapshot tertanam di binary. Tidak ada importer PDF otomatis,
scraping tersembunyi atau bypass CAPTCHA. `math/big` menjaga integer rupiah presisi.

## Fetch e-LHKPN untuk review

```sh
sh scripts/go.sh run ./cmd/elhkpn-fetch
```

Default hanya memeriksa akses halaman awal. Search portal memerlukan CAPTCHA;
script tidak bypass login/CAPTCHA atau mengklaim bisa mengambil seluruh katalog.
Satu PDF KPK resmi di Bawaslu telah berhasil di-fetch dan dibandingkan dengan sumber;
lihat [hasil uji nyata](docs/ELHKPN_REAL_REPORT_TEST.md). PDF memerlukan Poppler
`pdftotext` tepercaya, dengan `-format pdf` atau input offline `-pdf` eksplisit.
Untuk URL pengumuman publik yang diketahui atau file tersimpan dari alur normal,
gunakan [panduan fetch](docs/ELHKPN_FETCH.md). Dry-run default; `-save -out` hanya
menulis kandidat lokal yang masih memerlukan review, bukan menambah data website.

## Verifikasi dan langkah lanjut

```sh
sh scripts/go.sh test -race ./...
sh scripts/go.sh vet ./...
CGO_ENABLED=0 sh scripts/go.sh build -o .build/pantauharta .
```

[Operasi](docs/OPERATIONS.md), [hasil verifikasi](docs/VERIFICATION.md),
[roadmap](docs/ROADMAP.md). CI hanya check/build, tanpa deploy atau secrets.
SEO teknis tidak menjamin ranking; perlu katalog resmi yang lebih luas dan proses
koreksi publik sebelum peluncuran. Tidak ada DNS/server/biaya baru yang diubah.
