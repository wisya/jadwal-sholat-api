# Jadwal Sholat API 1.0

Rilis stabil pertama dengan tag `v1.0`, versi API `1.0.0` dan jalur `/api/v1`.

## Jadwal dan lokasi

- Pilih dari 522 ID wilayah Indonesia atau masukkan koordinat sendiri. Lima ID Jakarta berbagi titik acuan dan jadwal 3191.
- Gunakan metode bawaan `tiered`, arsip asli Kemenag `static`, atau `auto` yang memilih sumber per bulan. Semua permintaan diproses secara lokal.
- Arsip SIHAT mencakup seluruh 2026–2029 dan sebagian 2025. Jadwal masa depan bisa direvisi oleh Kemenag.
- Ambil jadwal harian, bulanan, tahunan, rentang hingga 366 hari, waktu sholat berikutnya, lokasi terdekat, arah kiblat, dan estimasi kalender Hijriah.

## Integrasi dan operasi

- Klien lama yang mengirim `mixed` perlu menghapus parameter tersebut atau memilih `tiered`. Alias `default` tetap tersedia.
- Dokumentasi HTML dan OpenAPI mencakup contoh respons. Log JSON mendukung pemantauan durasi, kesalahan, dan dua lapis cache.
- CI memeriksa delapan waktu per hari untuk 517 lokasi selama empat tahun. Kecocokan 2029 sebesar 97,86% masih di bawah acuan 2026. Pengujian mendeteksi penurunan setiap waktu terhadap hasil audit tahun yang sama. Rumus tidak berubah dalam tahap stabilisasi.
- Pembaruan arsip menghasilkan kandidat untuk ditinjau. Bangun ulang program setelah mengganti arsip.

Riwayat Git diseragamkan saat rilis ini. Simpan pekerjaan lokal sebelum menyelaraskan salinan lama dengan riwayat baru.
