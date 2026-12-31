# Pembaruan kalender Indonesia setelah sidang isbat

Data tetap berfungsi offline. File `ummalqura.txt` memuat 101 tahun dari tabel Java HijrahDate yang dihasilkan GenerateHijri.java di repo Watch Face. Tiap baris menyimpan hari awal tahun sejak 1970 dikali 4096 dan 12 bit panjang bulan. Pertahankan tabel dasar saat menambah keputusan.

## Masukkan hasil resmi

1. Periksa pengumuman Kementerian Agama RI dan cocokkan tahun, bulan serta tanggal Masehi hari pertama. Gunakan tanggal hari puasa atau hari raya, bukan malam pengumuman.
2. Tambahkan objek ke daftar `decisions.json`. Kolom `month` menggunakan YYYY-MM Hijriah, misalnya 1448-09 untuk Ramadan, 1448-10 untuk Syawal, dan 1448-12 untuk Zulhijah. Isi `start` dengan YYYY-MM-DD Masehi dan `source` dengan URL publikasi resmi di kemenag.go.id. Simpan keputusan terdahulu. Pemeriksaan URL hanya memeriksa format. Isi pengumuman perlu dicocokkan secara manual.
3. Tempatkan repo API, Web, Masjid, Kotlin dan Watch Face berdampingan. Dari repo API jalankan perintah berikut.

```sh
python3 tools/test_calendar_release.py
python3 tools/calendar_release.py
```

Pemeriksaan menampilkan selisih hari dari tabel dasar dan keluar dengan status gagal jika masih ada file yang perlu disinkronkan. Tinjau juga bulan sebelum dan sesudahnya. Estimasi tetangga bisa bergeser untuk menjaga 29 atau 30 hari. Keputusan yang tersimpan tidak boleh bergeser. Jika bertentangan, hentikan dan cek sumber.

```sh
python3 tools/calendar_release.py --write
python3 tools/calendar_release.py
go test ./...
cd ../jadwal-sholat-web
python3 tools/seo.py --write
python3 tools/test_calendar.py
python3 tools/seo.py
cd ../jadwal-sholat-masjid
node tests/hijri.cjs
python3 tests/browser.py
```

## Rilis

- Bila tabel tidak berubah, cukup simpan referensi di repo API. Tidak perlu mengirim build baru untuk tanggal yang sama.
- Bila berubah, periksa selisih Git, regenerasi halaman statis, uji hari terakhir bulan lama, tanggal 1 dan setelah Maghrib. Periksa juga jadwal imsak dan PDF. Tinjau ekspektasi uji bertanggal tetap, terutama di source/Tests.mc pada Garmin.
- Skrip memperbarui versi cache Web dan Masjid. Koreksi manual perangkat kembali ke otomatis ketika tabel berubah. API menerima parameter opsional `koreksi` dari −2 sampai 2 hari per permintaan. Hapus koreksi yang tidak diperlukan pada klien API.
- Naikkan versi patch sesuai versi terakhir tiap aplikasi serta versionCode Android. Jalankan pengujian Gradle, build desktop dan APK Masjid, serta simulator Garmin termasuk Instinct 2S. Jangan menjalankan GenerateHijri.java untuk menimpa tabel hasil sinkronisasi.
- Catat tanggal efektif dan tautan pengumuman di catatan rilis. Publikasikan API dan web, distribusikan paket Masjid, lalu ajukan build Android dan Watch Face ke toko. Skrip tidak membuat commit, tag, atau mengunggah paket.
- Jika pembaruan toko belum tersedia, pengguna dapat memakai koreksi sementara. Untuk tanggal awal yang mundur satu hari gunakan −1. Aplikasi Garmin widget saat ini tidak memiliki tampilan tanggal Hijriah.

## Sinkronisasi melalui GitHub Actions

Aktifkan setelah kode kalender awal sudah ada di branch main kelima repo. Workflow berada di `.github/workflows/calendar.yml` pada repo API.

1. Di GitHub, buat [fine-grained personal access token](https://github.com/settings/personal-access-tokens/new) dengan masa berlaku terbatas. Pilih pemilik wisya dan batasi akses ke jadwal-sholat-api, jadwal-sholat-web, jadwal-sholat-masjid, jadwal-sholat-kotlin dan jadwal-sholat-watchface-garmin. Beri izin Read and write pada Contents dan Pull requests saja. Metadata tersedia otomatis.
2. Simpan sebagai [repository secret di repo API](https://github.com/wisya/jadwal-sholat-api/settings/secrets/actions/new) dengan nama `CALENDAR_SYNC_TOKEN`. Jangan masukkan nilainya ke source, log, atau chat. Perbarui sebelum token kedaluwarsa.
3. Jalankan Actions → Sync Indonesian Hijri calendar → Run workflow di main tanpa mencentang publikasi. Periksa ringkasan perubahan tiap repo. Mode ini tidak membuka PR.
4. Sesudah pengumuman diverifikasi, perbarui `calendar/decisions.json` di repo API melalui PR. CI memeriksa data tanpa token lintas repo. Setelah merge ke main, workflow membuat PR kalender di repo yang berubah, termasuk API jika tabel Go berubah. Perubahan pada tabel dasar juga memicu workflow.
5. Tinjau PR dari revisi API terbaru. Tutup PR kalender yang sudah digantikan. Jangan gabungkan PR data lama. Pastikan CI berhasil dan koordinasikan rilis. Merge ke main Web dapat langsung memicu deployment Cloudflare. API tetap mengikuti prosedur rilis Fly.io.

Apabila proses terhenti, jalankan ulang dari main dan centang publikasi. PR yang masih terbuka untuk SHA yang sama digunakan kembali. Jika branch lama berisi hasil berbeda, periksa perbedaannya secara manual. Workflow tidak melakukan force push, merge, pembuatan tag atau publikasi ke toko aplikasi.

Gunakan alur manual di atas untuk pengembangan lokal atau bila akses lintas repo tidak tersedia. Pilih satu alur per pembaruan supaya tidak membuat perubahan ganda.
