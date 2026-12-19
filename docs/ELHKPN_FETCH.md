# Fetch e-LHKPN: kandidat lokal, bukan impor otomatis

CLI `cmd/elhkpn-fetch` mengambil **satu URL pengumuman HTML/PDF publik yang diketahui**,
atau membaca file yang disimpan melalui proses akses normal. Tidak mencari seluruh
Indonesia, menebak/enumerasi ID, mengirim formulir pencarian, login, memakai cookie
browser, mengisi identitas pengunduh, menyelesaikan CAPTCHA atau mencoba ulang barrier.

## Mengapa halaman login bukan sumber batch otomatis?

[Portal/FAQ resmi KPK](https://elhkpn.kpk.go.id/portal/user/login) menjelaskan alur
e-Announcement: pencarian dengan CAPTCHA, kemudian preview dan formulir unduhan.
GET anonim halaman awal berfungsi, tetapi itu **bukan** hasil pencarian atau daftar
laporan. URL preview juga bisa mengembalikan template kosong; HTTP 200 bukan bukti
data tersedia. Jangan memperlakukan NHK `-`, semua aset `----`, dan total `0` sebagai
laporan nyata.

[Formulir permohonan link e-Announcement](https://elhkpn.kpk.go.id/download/Form_Permohonan_Link_API_e-Announcement.pdf)
adalah proses izin bagi instansi dengan verifikasi KPK, bukan dokumentasi API JSON
bulk publik. Kita belum mempunyai kanal bulk resmi. Jangan mengasumsikan hak akses
instansi tersebut berlaku untuk PantauHarta.

## Penggunaan

Dari root repository:

```sh
# Pemeriksaan akses awal saja; diperkirakan access_required, bukan sukses impor.
sh scripts/go.sh run ./cmd/elhkpn-fetch

# Ganti seluruh placeholder dengan URL preview asli yang didapat dari alur normal.
# Tidak melakukan write, hanya ringkasan validasi.
sh scripts/go.sh run ./cmd/elhkpn-fetch -url 'https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/ID_ASLI'

# Alternatif offline: simpan HTML pengumuman setelah akses normal/human CAPTCHA.
# Simpan file privat di .local/ (diabaikan Git); jangan commit HTML portal mentah.
mkdir -p .local/elhkpn
sh scripts/go.sh run ./cmd/elhkpn-fetch \
  -url 'https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/ID_ASLI' \
  -html .local/elhkpn/report.html

# Jika valid, stage kandidat untuk review manusia. Tidak overwrite file existing.
sh scripts/go.sh run ./cmd/elhkpn-fetch \
  -url 'https://elhkpn.kpk.go.id/portal/user/PreviewAnnoun/ID_ASLI' \
  -html .local/elhkpn/report.html \
  -save -out .local/elhkpn/candidate.json
```

`ID_ASLI` hanya placeholder dokumentasi; script tidak menghasilkan ID atau mencoba
menemukan URL dengan brute force. Jangan mengatribusikan file ke URL yang berbeda.
Mode offline tidak dapat membuktikan file asli berasal dari URL itu: reviewer wajib
mencocokkan sumber. Screenshot, HTML halaman login/search dan ekspor MHTML tidak
diterima sebagai laporan. PDF memakai jalur eksplisit berikut, bukan diganti ekstensi.

## PDF asli: fetch atau offline

PDF memerlukan Poppler `pdftotext` yang terpasang dan dipercaya. Jika belum ada di
PATH, berikan `-pdftotext /absolute/path/to/pdftotext`. Tidak menginstal dependency
otomatis. Konversi text layer saja, maksimal 15 detik/4 MiB output; tidak ada OCR,
password, shell command dari dokumen, atau JavaScript PDF yang dieksekusi.

```sh
# Dry-run satu PDF KPK yang dipublikasikan Bawaslu, sudah diuji dengan dokumen nyata.
sh scripts/go.sh run ./cmd/elhkpn-fetch -format pdf \
  -url 'https://www.bawaslu.go.id/sites/default/files/Pengumuman_Harta_Kekayaan_LHKPN_Sekjen%202019.pdf'

# Offline PDF: gunakan URL sumber yang benar, tanpa klaim waktu fetch baru.
sh scripts/go.sh run ./cmd/elhkpn-fetch \
  -pdf .local/elhkpn/gunawan-2019.source.pdf \
  -url 'https://www.bawaslu.go.id/sites/default/files/Pengumuman_Harta_Kekayaan_LHKPN_Sekjen%202019.pdf'
```

Tambahkan `-save -out .local/elhkpn/NEW-candidate.json` hanya untuk staging eksplisit.
File existing tidak ditimpa. Allowlist PDF hanya URL preview KPK eksplisit dan
**satu URL Bawaslu persis di atas** yang telah ditinjau; bukan semua situs/URL
`.go.id`. Query/signed token, host lain dan redirect di luar allowlist ditolak.
Sumber resmi lain perlu ditinjau dan ditambahkan secara eksplisit, bukan ditebak.
`-format` default tetap HTML; `-pdf` memilih input offline PDF. `-html` dan `-pdf`
tidak boleh dipakai bersama. Scan tanpa text layer/format ambigu tetap held.

Untuk exit code asli, build CLI dahulu:

```sh
sh scripts/go.sh build -o .build/elhkpn-fetch ./cmd/elhkpn-fetch
.build/elhkpn-fetch -url 'https://elhkpn.kpk.go.id/portal/user/login#'
```

- `0`: satu kandidat valid secara struktur; **belum reviewed**. Dry-run tidak menulis.
- `1`: argumen, jaringan, format HTTP/ukuran atau filesystem gagal.
- `2`: `access_required` atau `held`; tidak ada kandidat yang disimpan.
- `go run` membungkus exit code program menjadi exit nonzero dan mencetak `exit status`.

## Validasi dan provenance

- HTML: HTTPS host persis `elhkpn.kpk.go.id`, landing dan jalur preview eksplisit.
  PDF: preview eksplisit atau satu dokumen Bawaslu terverifikasi di atas.
  Tanpa query/auth/encoded path; redirect maksimal dua, target dicek lagi. Tidak
  mengikuti redirect ke host lain atau endpoint login-proses/search.
- Timeout HTTP total 25 detik, respons HTML/PDF maksimal 4 MiB terdekompresi. HTTP 401/403/429
  dihentikan tanpa retry; tidak ada cookie jar, Authorization atau cookie tersimpan.
- Tepat satu header, NHK, nama, jabatan historis dan lembaga. Identitas kandidat
  menggunakan namespace KPK-NHK, bukan menyamakan nama saja dengan record katalog.
- Tanggal valid, tahun pelaporan numerik eksplisit. `Khusus - Awal Menjabat` tanpa
  tahun tidak ditebak dari tanggal penyampaian atau watermark: tetap held.
- Enam ringkasan aset, subtotal, utang, net worth; integer rupiah presisi `math/big`.
  `----` tetap null. Utang kosong bukan nol. Jumlah kategori/subtotal dan
  subtotal−utang=net diperiksa; konflik tidak diperbaiki otomatis.
- Schema `elhkpn-candidates-v1`, SHA-256 konten asli, source URL, processedAt,
  acquisition mode dan requiresReview. `fetchedAt` hanya pada HTTP GET nyata;
  waktu pemrosesan file offline bukan klaim waktu unduhan. PDF juga mencatat
  `extractedTextSha256` terpisah dan metode `pdftotext-layout-utf8`; jangan
  mencampurkan hash PDF asli dengan hash text layer.
- Tidak menyimpan HTML mentah, hidden token, NIK, alamat aset/rumah, keluarga atau
  input pribadi formulir dalam JSON. Layout berubah/ambigu ditahan, bukan diisi nol.
- File kandidat dibuat eksklusif permission `0600`, disinkronkan dan dibaca ulang;
  file/symlink existing tidak ditimpa. Folder tujuan harus sudah ada.

## Setelah kandidat dibuat

1. Manusia cocokkan identitas NHK/nama, dokumen/tahun, semua angka, locator dan URL
   dengan pengumuman asli. Review tidak membuktikan kekayaan sudah diaudit.
2. Tetapkan hubungan identitas ke katalog secara eksplisit. Periksa periode/revisi;
   jangan menggandakan pejabat atau menimpa laporan lama.
3. Buat batch **reviewed** dalam schema katalog, dengan `reviewedAt` aktual, halaman
   dan catatan sumber. Kandidat sengaja **bukan** schema import katalog dan tidak
   berisi `reviewedAt` palsu.
4. Jalankan `cmd/catalog-import` dry-run, lalu `-write` hanya setelah review selesai.
   Fetcher tidak memanggil importer, mengubah katalog, atau menulis ke website.

Website tetap lokal/noindex. Tidak ada scheduler, deploy, credential atau database
baru. Unit tests memakai data sintetis/excerpt ringkasan dan transport HTTP palsu;
keberhasilan fixture bukan klaim semua versi pengumuman KPK kompatibel. **Satu PDF
nyata sudah berhasil di-fetch, diekstrak, disimpan dan dibandingkan dengan rendering
sumber**, lihat [hasil pengujian](ELHKPN_REAL_REPORT_TEST.md). Ini membuktikan satu
jalur PDF resmi, bukan akses pencarian/bulk portal KPK atau kelulusan seluruh layout.
