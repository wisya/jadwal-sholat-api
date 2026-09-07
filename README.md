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
