# Jadwal Sholat API 1.0

**[Coba API langsung di Fly.io](https://jadwal-sholat-api.fly.dev/api/v1/docs)** — Pilih endpoint di halaman dokumentasi, lalu klik **Coba permintaan** untuk melihat respons JSON di browser.

[Jadwal Jakarta hari ini](https://jadwal-sholat-api.fly.dev/api/v1/sholat/jadwal/3191/today) · [Arsip Bandung Januari 2027](https://jadwal-sholat-api.fly.dev/api/v1/sholat/jadwal/3273/2027-01?method=static) · [Status server](https://jadwal-sholat-api.fly.dev/api/v1/health)

URL dasar API di Fly.io adalah `https://jadwal-sholat-api.fly.dev/api/v1`. Permintaan pertama setelah server lama tidak aktif bisa memerlukan beberapa detik.

[Catatan rilis](CHANGELOG.md) · [OpenAPI](docs/openapi.json) · [Audit 2026](docs/audit-2026.md) · [Audit 2027–2029](docs/audit-sihat-2027-2029.md)

API Go untuk menghitung jadwal sholat secara lokal dengan acuan SIHAT Kemenag. Hasil dapat berbeda dari jadwal resmi.
Versi 1.0.0 memakai jalur /api/v1. Data kota dan arsip dibundel dalam program sehingga permintaan jadwal tidak membutuhkan koneksi ke Kemenag.

## Fitur
- Zero external dependency (hanya menggunakan standard library Go)
- Data kabupaten/kota seluruh Indonesia (embedded JSON)
- Arsip SIHAT Kemenag offline (`method=static`)
- Perhitungan lokal `tiered` sebagai metode bawaan
- Output format JSON

## Menjalankan API secara lokal

Gunakan Go 1.26.5 atau Docker. Setelah server berjalan, buka [dokumentasi lokal](http://localhost:3000/api/v1/docs) atau jalankan contoh berikut di terminal lain.

```sh
base=http://localhost:3000/api/v1
curl -fsS "$base/health"
curl -fsS "$base/sholat/kota/cari/bandung"
curl -fsS "$base/sholat/jadwal/3273/2028-02-29?method=static"
curl -fsS "$base/sholat/jadwal/3191/2029-01?method=auto"
curl -fsS "$base/sholat/jadwal/koordinat?lat=-7.7956&lng=110.3695&tz=Asia/Jakarta&elev=0&tanggal=2026-07-16"
```

## Endpoints
- `GET /api/v1/sholat` - Informasi metadata API
- `GET /api/v1/sholat/kota/semua` - Daftar semua kota
- `GET /api/v1/sholat/kota/cari/{keyword}` - Cari kota berdasarkan nama
- `GET /api/v1/sholat/kota/{id}` - Detail kota berdasarkan ID
- `GET /api/v1/sholat/jadwal/{id}/today` - Jadwal hari ini
- `GET /api/v1/sholat/jadwal/{id}/{YYYY-MM-DD}` - Jadwal harian
- `GET /api/v1/sholat/jadwal/{id}/{YYYY-MM}` - Jadwal bulanan
- `GET /api/v1/health` - Cek status server

- `GET /api/v1/sholat/jadwal/{id}/{YYYY}` - Jadwal tahunan
- `GET /api/v1/sholat/jadwal/{id}?start=YYYY-MM-DD&end=YYYY-MM-DD` - Rentang 1–366 hari
- `GET /api/v1/sholat/jadwal/koordinat` - Jadwal di titik bebas
- `GET /api/v1/sholat/kota/terdekat` - Kota terdekat dari lat dan lng
- `GET /api/v1/sholat/next/{id}` - Sholat wajib berikutnya
- `GET /api/v1/sholat/kiblat` - Arah kiblat dari lat dan lng
- `GET /api/v1/sholat/hijriah/{tanggal}` - Estimasi tanggal Hijriah
- `GET /api/v1/docs` - Dokumentasi HTML tanpa JavaScript
- `GET /api/v1/openapi.json` - Spesifikasi OpenAPI 3.0.3

### Membaca respons

Respons JSON berisi `status` (boolean), `message` dan, jika tersedia, `data`. Untuk jadwal satu hari baca `data.jadwal.subuh`. Untuk bulan, tahun atau rentang, gunakan kunci tanggal seperti `data.jadwal["2028-02-29"].subuh`. Waktu menggunakan format HH:MM lokal. Periksa `data.meta.zona_waktu` dan `data.meta.sumber` sebelum menampilkan hasil.

Untuk koordinat, isi `lat` (−90 hingga 90) dan `lng` (−180 hingga 180). Jika diketahui, kirim `elev` dalam meter (−500 hingga 9000, bawaan 0). Pilih `tz` dari Asia/Jakarta (bawaan), Asia/Makassar atau Asia/Jayapura. Gunakan `tanggal=YYYY-MM-DD` untuk tanggal tertentu.

| HTTP | Tindakan klien |
|---|---|
| 200 | Baca data sesuai jenis permintaan. |
| 304 | Gunakan respons yang tersimpan untuk ETag yang dikirim melalui If-None-Match. |
| 400 | Periksa parameter, tanggal, koordinat, dan metode. |
| 404 | Periksa ID dan cakupan arsip. Gunakan auto bila perhitungan lokal diperbolehkan. |
| 429 | Tunggu sesuai Retry-After sebelum mencoba lagi. |
| 500 | Periksa log dan integritas arsip di server. |

## Cara Menjalankan

### Menggunakan Go Run
```bash
go run .
```

### Menggunakan Docker
```bash
docker build -t jadwal-sholat-api .
docker run --read-only -p 3000:8080 jadwal-sholat-api
```

## Referensi Perhitungan
1. Subuh: -20° di bawah ufuk
2. Isya: -18° di bawah ufuk
3. Terbit dan Maghrib memakai sudut −1° atau −2° sesuai profil tiered
4. Dhuha: +4.5° di atas ufuk
5. Ashar: Mazhab Syafi'i (faktor bayangan 1)
6. Imsak: Subuh - 10 menit
7. Ihtiyati: Penambahan +2 menit pada semua jadwal untuk kehati-hatian, khusus Terbit dikurangi 2 menit dan Dzuhur ditambah total 3 menit.

## Data wilayah

API memuat **517 lokasi [SIHAT Kemenag](https://bimasislam.kemenag.go.id/jadwal-sholat) dan 5 ID kompatibilitas Jakarta**. Daftar lokasi diperiksa pada 16 Desember 2026. Nama, provinsi dan koordinat berasal dari [pemetaan SIHAT](docs/pemetaan-sihat.csv). Kolom nama_api, provinsi_api dan jarak_km menggambarkan data sebelum migrasi. SIHAT memakai 34 kelompok provinsi, termasuk pengelompokan lama di Papua. Beberapa nama lama API seperti Pasangkayu tetap dapat dicari.

Semua 514 ID lama dipertahankan. ID 3171–3175 memakai titik dan elevasi yang sama dengan 3191 karena SIHAT hanya menyediakan satu jadwal Kota Jakarta. Kepulauan Seribu (3101) memiliki titik tersendiri. Delapan ID tambahan berikut adalah kode internal API. Gunakan ID dari `/api/v1/sholat/kota/semua`.

| ID | Lokasi SIHAT |
|---|---|
| 2191 | Pulau Tambelan Kab. Bintan |
| 2192 | Pekajang Kab. Lingga |
| 2193 | Pulau Serasan Kab. Natuna |
| 2194 | Pulau Midai Kab. Natuna |
| 2195 | Pulau Laut Kab. Natuna |
| 3191 | Kota Jakarta |
| 8291 | Kota Sofifi |
| 9191 | Kab. Yapen Waropen |

SIHAT tidak memberikan elevasi dalam respons jadwal. Zona waktu mengikuti data lokal dari [Cahya DSN](https://github.com/cahyadsn/wilayah/blob/609533b3d8cd3c136af7cded23812dcd08132817/db/wilayah_level_1_2.sql) berlisensi [MIT](data/LICENSE-wilayah.txt) dan delapan data awal.

[Elevasi tiap lokasi](docs/elevasi-glo30.csv) diambil dari piksel terdekat [Copernicus DEM GLO-30](https://copernicus-dem-30m.s3.eu-central-1.amazonaws.com/readme.html) pada koordinat SIHAT. Model permukaan ini mencakup bangunan dan vegetasi, dengan acuan tinggi EGM2008 dan jarak antartitik sekitar 30 m. Pembulatan ke 0,01 m hanya untuk penyimpanan. Nilai 0 m yang valid dipertahankan. Lihat [audit](docs/audit-2026.md) untuk titik yang perlu diperiksa. Gunakan endpoint koordinat dengan parameter `elev` bila ketinggian diketahui.

> Produced using Copernicus WorldDEM-30 © DLR e.V. 2010-2014 and © Airbus Defence and Space GmbH 2014-2018 provided under COPERNICUS by the European Union and ESA; all rights reserved.

Untuk memperbarui sampel dari koordinat dalam `data/cities.json`, jalankan `python3 tools/sample_glo30.py > /tmp/elevasi-glo30.csv` dengan modul Python GDAL. Periksa perubahan sebelum mengganti `docs/elevasi-glo30.csv` dan menjalankan importir di bawah. API hanya membaca data lokal yang sudah disiapkan.



Pergantian titik dapat mengubah jadwal hasil perhitungan. API menghitung sendiri jadwal secara offline. Hasil dapat berbeda dari jadwal resmi.

Untuk membuat ulang data dari direktori utama dengan Python 3, jalankan perintah berikut. Importir memeriksa SHA-256 sebelum membaca sumber. Python dan koneksi internet hanya diperlukan saat memperbarui data.

```bash
curl -fsSL https://raw.githubusercontent.com/cahyadsn/wilayah/609533b3d8cd3c136af7cded23812dcd08132817/db/wilayah_level_1_2.sql -o /tmp/wilayah.sql &&
python3 tools/import_wilayah.py /tmp/wilayah.sql > data/cities.json.tmp &&
mv data/cities.json.tmp data/cities.json &&
go test ./...
```

## Pilihan metode jadwal

### Jadwal asli Kemenag

Gunakan `method=static` pada endpoint berbasis ID kota. Nilai `data.jadwal` berisi teks tanggal dan delapan waktu persis dari arsip [SIHAT Bimas Islam](https://bimasislam.kemenag.go.id/api/sihat/jadwal). Format respons dan metadata kota tetap mengikuti API lokal. Tidak ada pembulatan, koreksi elevasi, penghitungan ulang atau permintaan jaringan. Perubahan di SIHAT setelah pengarsipan tidak otomatis masuk.

```http
GET /api/v1/sholat/jadwal/3273/2026-01-01?method=static
GET /api/v1/sholat/jadwal/3273/2026-01?method=static
GET /api/v1/sholat/jadwal/3273/today?method=static
```

- Tahun 2026–2029 lengkap untuk seluruh 517 lokasi. ID 3171–3175 menggunakan jadwal Jakarta 3191.
- Juni 2025 lengkap untuk seluruh lokasi. Bulan lain tahun 2025 tersedia untuk ID 1203, 1271, 1307, 1376, 2192, 3191, 3271, 3273, 3307, 3471, 5171, 5313, 7371, 9171 dan 9405.
- `today` mengikuti tanggal lokal kota. Periode yang tidak diarsipkan menghasilkan HTTP 404 tanpa beralih ke metode hitung. Koordinat bebas dengan `method=static` menghasilkan HTTP 400.

### Pemeliharaan arsip

Gunakan Python 3.10+ di komputer pemeliharaan. Hanya skrip pengunduh yang menghubungi SIHAT. Dari direktori proyek, ambil dan validasi seluruh data tahun tujuan, lalu gabungkan cache yang sudah lengkap.

```bash
python3 -B tools/update_sihat.py 2027
python3 -B tools/update_sihat.py 2027 --offline --apply
go test ./...
SIHAT_YEAR=2027 go test -count=1 -tags regression -run TestAnnualRegression .
go build .
```

- Cache mentah berada di `../sihat-YYYY/ID-MM.json`. Gunakan `--cache DIR` untuk memilih direktori induk. Jalankan kembali untuk melanjutkan unduhan. Gunakan `--refresh` untuk mengambil ulang data dari SIHAT.
- Untuk satu bulan dan wilayah gunakan misalnya `2026 --month 1 --ids 3273`. Jakarta memakai 3191. Tanpa `--apply`, ZIP tetap utuh. Kombinasi `--offline --apply` menolak cache yang tidak lengkap untuk cakupan yang diminta.
- `python3 -B tools/pack_sihat.py ../sihat-2026` menggabungkan hanya berkas JSON yang disediakan. Bulan lain tidak dihapus. ZIP diganti secara atomik setelah validasi. Periksa perubahan dan jalankan ulang binary hasil build untuk memakai arsip baru.
- Workflow **Annual SIHAT archive** dijalankan setiap 20 Desember untuk tahun berikutnya dan 2 Januari untuk tahun berjalan pukul 03.17 UTC setelah masuk cabang utama, atau secara manual melalui GitHub Actions. Januari dan Desember Jakarta diperiksa sebelum batch penuh. Jika belum tersedia, ulangi manual setelah data terbit. Uji lokal dengan `SIHAT_YEAR=2026 go test -count=1 -tags regression -run TestAnnualRegression .` sesuai tahun target. Hasilnya berupa artefak ZIP kandidat untuk ditinjau. Workflow tidak menulis ke cabang atau melakukan deploy. Unduh artefak dan gunakan berkas `sihat.zip` di dalamnya sebagai `data/sihat.zip` setelah ditinjau.

### Metode perhitungan

Tanpa parameter `method`, API menggunakan `tiered` untuk jadwal hari ini, harian, bulanan dan koordinat. `method=default` adalah alias `method=tiered`. Untuk migrasi dari `mixed`, hapus parameter tersebut. Nilai lama `mixed`, nilai kosong, berulang atau tidak dikenal menghasilkan HTTP 400.

`tiered` memakai koordinat dan elevasi lokal. API menghitung ulang posisi Matahari satu kali pada perkiraan setiap waktu sebelum ihtiyati. Waktu dibulatkan ke atas, kecuali Terbit yang tetap dibulatkan ke bawah. Dzuhur memakai ihtiyati +3 menit, Terbit −2 menit dan waktu lainnya +2 menit. Imsak tetap 10 menit sebelum Subuh. Cache bulanan dipisahkan berdasarkan metode.

Untuk Ashar, panjang bayangan acuan memakai deklinasi pukul 00.00 UTC. Sudut jam dan perata waktu memakai posisi Matahari pada perkiraan Ashar. Sudut Terbit dan Maghrib diganti menjadi −1° untuk elevasi di bawah 500 m dan −2° mulai 500 m. Mulai 1.750 m, sudut Subuh dan Isya menjadi −21° dan −19°. Imsak mengikuti Subuh. Perubahan kecil elevasi di sekitar ambang dapat menggeser hasil beberapa menit. Ambang ini perkiraan empiris dari [audit SIHAT](docs/audit-2026.md), belum dikonfirmasi Kemenag.

Untuk jadwal berbasis ID, `tiered` memakai sudut Terbit dan Maghrib −1° di Tapanuli Selatan (1203), Lima Puluh Kota (1307) dan Payakumbuh (1376), serta −2° di Kota Bogor (3271) dan Lembata (5313). Profil ini berdasarkan perbandingan jadwal 2025 dan 2026. Endpoint koordinat selalu memakai kelompok elevasi. Untuk Pekajang (2192), selisih hingga empat menit masih ditemukan pada 2026.

Contoh permintaan:

```http
GET /api/v1/sholat/jadwal/3273/today
GET /api/v1/sholat/jadwal/3273/2026-01?method=tiered
GET /api/v1/sholat/jadwal/3171/2026-01-15?method=default
GET /api/v1/sholat/jadwal/3171/2026-01
GET /api/v1/sholat/jadwal/koordinat?lat=-6.9218&lng=107.6062&elev=710&tz=Asia/Jakarta&method=tiered
```

Seluruh perhitungan berjalan offline.

## Pemilihan sumber dan fitur tambahan

Parameter `method=auto` untuk ID kota memilih arsip setiap bulan yang tersedia dan menghitung bulan lainnya dengan tiered. Arsip rusak menghasilkan 500. `static` tetap mengembalikan 404 jika satu bulan yang diminta tidak tersedia. Pada koordinat bebas gunakan tiered. Setiap hasil jadwal menyertakan `data.meta` dengan metode, sumber aktual, zona waktu dan elevasi titik lokal. Elevasi ini tidak diterapkan ke data static. Sumber gabungan menyertakan rincian `sumber_bulanan`.

| Contoh GET relatif terhadap `/api/v1/sholat` | Hasil |
|---|---|
| `/jadwal/3273/2028?method=auto` | Jadwal setahun, termasuk 29 Februari pada tahun kabisat |
| `/jadwal/3273?start=2026-01-01&end=2026-01-07` | Rentang inklusif, maksimal 366 hari |
| `/kota/terdekat?lat=-6.92&lng=107.61` | Titik acuan terdekat dan jarak garis besar dalam km, tanpa penentuan batas wilayah |
| `/next/3273?method=auto` | Sholat wajib berikutnya dan detik tersisa, termasuk Subuh besok setelah Isya |
| `/kiblat?lat=-6.92&lng=107.61` | Azimut lingkaran besar dari utara sejati searah jarum jam menuju Ka'bah |
| `/hijriah/2026-01-15` | Umm al-Qura 1400–1500 H dengan penyesuaian Indonesia bila tersedia, estimasi tabular di luar rentang, berganti tengah malam dan dapat berbeda dari rukyat |

Untuk informasi ETag dan pengukuran handler, lihat [laporan performa](docs/performa.md).

## Operasi server

Server lokal memakai `PORT=3000` secara bawaan. Image Docker berbasis scratch berjalan sebagai UID 65532 pada port 8080. Fly.io memakai pemeriksaan `/api/v1/health` dan waktu penghentian 15 detik. SIGTERM atau SIGINT menghentikan penerimaan koneksi baru dan memberi permintaan aktif hingga 10 detik untuk selesai. Batas baca header 5 detik, baca dan tulis 10 detik, idle 60 detik.

`RATE_LIMIT_RPS` menentukan laju dan kapasitas awal per IP per proses, bawaan 30 dan 0 untuk menonaktifkan. Permintaan berlebih mendapat 429 dan Retry-After. Health check dan preflight CORS dikecualikan. Gunakan `TRUST_FLY_PROXY=1` hanya di belakang Fly Proxy yang mengatur Fly-Client-IP. Log akses JSON mencatat pola rute, status, ukuran dan durasi tanpa parameter GPS. Untuk audit massal lokal, jalankan instance terpisah dengan `RATE_LIMIT_RPS=0`.

### Verifikasi empat platform

Letakkan keempat checkout dengan nama repo aslinya dalam satu direktori. Dari repo API jalankan `bash tools/check_platforms.sh` dengan Go, Python 3, Node.js 20+, Java dan kotlinc. Jika memakai distribusi Kotlin berbasis JAR, set KOTLIN_LIB ke direktori lib Kotlin. Tidak ada unduhan jadwal.

Skrip membuat ulang aset di direktori sementara, membandingkan byte dengan checkout aplikasi, dan menguji 522 ID pada sembilan tanggal termasuk pergantian tahun dan 29 Februari. Web dan Kotlin membandingkan delapan waktu. Garmin membandingkan enam waktu melalui simulasi rumus Monkey C di Node.js. Uji perangkat tetap diperlukan. Setelah memperbarui data API, jalankan tools/sync.py di web dan Kotlin serta tools/cities.py di Garmin sebelum verifikasi. Sertakan sw.js saat mendistribusikan arsip web.

## Pemantauan dan performa

Gunakan satu objek JSON per baris dari stdout API untuk rentang waktu terbatas.

```sh
python3 tools/log_summary.py < api.jsonl
go test -run '^$' -bench BenchmarkAPI -benchmem -cpu 1 .
```

Ringkasan meliputi waktu proses server p50/p95/p99 dalam mikrodetik, proporsi HTTP 5xx, jumlah 429, serta rasio hit cache respons dan jadwal bulanan secara terpisah. Nilai rasio 0–1, null jika tidak ada sampel. Setiap proses mencatat hit dan miss per menit saat ada akses serta saat shutdown normal. Ambil interval lengkap karena satu baris cache mewakili waktu sejak sampel sebelumnya. Hit respons dapat melewati cache bulanan.

Uji singkat lokal dengan GOMAXPROCS=1, delapan klien HTTP keep-alive, pembatasan laju dimatikan hanya untuk uji, 4.000 permintaan per skenario. Empat URL harian dan bulanan berulang mencapai sekitar 4.600 permintaan/detik (p95 server 55 µs). Tanggal harian bervariasi tahun 2029 pada empat kota dengan tiered, static dan auto mencapai sekitar 6.170 permintaan/detik (p95 server 40 µs). Semua respons valid dan berstatus 200. Persentil mencakup permintaan pemanasan. Angka ini bergantung pada klien, perangkat, ukuran respons dan cache.

Lima kali memulai proses hingga respons jadwal harian pertama di loopback membutuhkan 7–10 ms. Fly.io juga perlu menyalakan mesin bila idle. Pertahankan min_machines_running = 0 sampai ada pengukuran eksternal setelah idle. Bandingkan latensi permintaan pertama dengan permintaan berikutnya sebelum memilih satu mesin selalu aktif dengan biaya tambahan.

## Verifikasi rilis 1.0

Tag `v1.0` memakai versi `1.0.0` di VERSION, OpenAPI dan metadata. Jalankan dari akar repo dengan Go 1.26.5 dan Python 3.10+.

```sh
set -e
go vet ./...
go vet -tags audit ./...
go test -race -count=1 ./...
for year in 2026 2027 2028 2029; do
  SIHAT_YEAR=$year go test -count=1 -v -tags regression -run TestAnnualRegression .
done
python3 -B -m unittest discover -s tools -p 'test_*.py'
CGO_ENABLED=0 go build -trimpath -o /tmp/jadwal-api .
```

Perubahan arsip harus diuji dengan tahun sasaran. Tanpa SIHAT_YEAR, tes memakai 2026. Untuk 2026–2029, jumlah selisih masing-masing dari delapan waktu tidak boleh naik dibanding audit tahun yang sama. Tahun lain memakai ambang kecocokan proporsional 2026. Selisih maksimal satu menit, kecuali Pekajang (2192) hingga empat menit. Lihat [rincian acuan](docs/audit-sihat-2027-2029.md).

## Metadata pencarian

Ubah domain, nama situs dan keterangan halaman di `seo.json`. Jalankan
`python3 tools/seo.py --write` untuk memperbarui HTML, robots.txt dan sitemap.xml.
Periksa dengan `python3 tools/seo.py` sebelum mengemas situs. Gambar berbagi
`preview.jpg` berada di direktori yang ditentukan oleh `assets` dalam konfigurasi.
Setelah deploy, periksa URL publik dengan Inspeksi URL Google Search Console
dan kirim `/sitemap.xml` pada properti domain yang sesuai.

Panduan [pembaruan kalender setelah sidang isbat](calendar/README.md). Parameter `koreksi` di endpoint Hijriah menerima −2 sampai 2 hari.
