# Jadwal Sholat API

API jadwal sholat dengan metode perhitungan Kemenag RI, ditulis dalam Go.
Sangat ringan, cepat, dan tanpa external dependency.

## Fitur
- Zero external dependency (hanya menggunakan standard library Go)
- Data kabupaten/kota seluruh Indonesia (embedded JSON)
- Algoritma perhitungan Kemenag RI (Subuh -20°, Isya -18°, ihtiyati +2 menit)
- Output format JSON

## Endpoints
- `GET /api/v1/sholat` - Informasi metadata API
- `GET /api/v1/sholat/kota/semua` - Daftar semua kota
- `GET /api/v1/sholat/kota/cari/{keyword}` - Cari kota berdasarkan nama
- `GET /api/v1/sholat/kota/{id}` - Detail kota berdasarkan ID
- `GET /api/v1/sholat/jadwal/{id}/today` - Jadwal hari ini
- `GET /api/v1/sholat/jadwal/{id}/{YYYY-MM-DD}` - Jadwal harian
- `GET /api/v1/sholat/jadwal/{id}/{YYYY-MM}` - Jadwal bulanan
- `GET /api/v1/health` - Cek status server

## Cara Menjalankan

### Menggunakan Go Run
```bash
go run main.go
```

### Menggunakan Docker
```bash
docker build -t jadwal-sholat-api .
docker run -p 3000:3000 jadwal-sholat-api
```

## Referensi Perhitungan
1. Subuh: -20° di bawah ufuk
2. Isya: -18° di bawah ufuk
3. Terbit (Syuruq): -0°50' di bawah ufuk
4. Dhuha: +4.5° di atas ufuk
5. Ashar: Mazhab Syafi'i (faktor bayangan 1)
6. Imsak: Subuh - 10 menit
7. Ihtiyati: Penambahan +2 menit pada semua jadwal untuk kehati-hatian, khusus Terbit dikurangi 2 menit.

## Data wilayah

API memuat 416 kabupaten dan 98 kota di 38 provinsi. ID mengikuti kode wilayah Kemendagri tanpa titik, misalnya `35.78` menjadi `3578` (Kota Surabaya). Gunakan ID dari endpoint daftar kota.

Nama, zona waktu dan titik rujukan daerah berasal dari [wilayah oleh Cahya DSN](https://github.com/cahyadsn/wilayah/blob/609533b3d8cd3c136af7cded23812dcd08132817/db/wilayah_level_1_2.sql) dengan [lisensi MIT](data/LICENSE-wilayah.txt). Sumber ini mengacu pada Kepmendagri No. 300.2.2-2138 Tahun 2025. Delapan wilayah awal mempertahankan koordinat dan elevasi versi sebelumnya agar hasil jadwal tetap konsisten.

Koordinat dan elevasi mewakili satu titik per wilayah. Untuk lokasi lain dalam wilayah yang sama, gunakan endpoint `/api/v1/sholat/jadwal/koordinat` dengan parameter `lat`, `lng`, `elev` (meter), dan `tz`.

Untuk membuat ulang data dari direktori utama dengan Python 3, jalankan perintah berikut. Importir memeriksa SHA-256 sebelum membaca sumber. Python dan koneksi internet hanya diperlukan saat memperbarui data.

```bash
curl -fsSL https://raw.githubusercontent.com/cahyadsn/wilayah/609533b3d8cd3c136af7cded23812dcd08132817/db/wilayah_level_1_2.sql -o /tmp/wilayah.sql &&
python3 tools/import_wilayah.py /tmp/wilayah.sql > data/cities.json.tmp &&
mv data/cities.json.tmp data/cities.json &&
go test ./...
```

## Pilihan metode jadwal

Parameter opsional `method` berlaku untuk jadwal hari ini, harian, bulanan, dan koordinat. Tanpa parameter atau dengan `method=default`, API mempertahankan perhitungan dan format respons lama. Nilai kosong, berulang, atau tidak dikenal menghasilkan HTTP 400.

`method=mixed` memakai koordinat dan elevasi lokal. API menghitung ulang posisi Matahari satu kali pada perkiraan setiap waktu sebelum ihtiyati. Waktu dibulatkan ke atas, kecuali Terbit yang tetap dibulatkan ke bawah. Dzuhur memakai ihtiyati +3 menit, Terbit −2 menit dan waktu lainnya +2 menit. Imsak tetap 10 menit sebelum Subuh. Cache bulanan dipisahkan berdasarkan metode.

Contoh permintaan:

```http
GET /api/v1/sholat/jadwal/3273/today?method=mixed
GET /api/v1/sholat/jadwal/3171/2026-01-15?method=default
GET /api/v1/sholat/jadwal/3171/2026-01?method=mixed
GET /api/v1/sholat/jadwal/koordinat?lat=-6.9218&lng=107.6062&elev=710&tz=Asia/Jakarta&method=mixed
```

Metode ini eksperimental dan dapat berbeda dari jadwal resmi Kemenag. Dalam [audit SIHAT](docs/audit-2026.md) metode ini disebut **local-event**. Seluruh perhitungan berjalan offline.
