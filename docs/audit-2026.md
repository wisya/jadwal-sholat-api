# Audit jadwal 2026

Perbandingan mencakup 9 wilayah × 365 tanggal × 8 waktu = 26.280 nilai. Ini pengukuran terhadap [arsip pihak ketiga](https://github.com/iqbal-rahmatullah/scrapping-kemenag/blob/af54d3f8eb11d88a85348ca890c319cc146d2656/data/jadwal-sholat/2026.json). [Kode pengambil data](https://github.com/iqbal-rahmatullah/scrapping-kemenag/blob/af54d3f8eb11d88a85348ca890c319cc146d2656/services/getJadwalSholat.js) merujuk ke Bimas Islam Kemenag. Akses langsung ke situs Kemenag menghasilkan HTTP 403 sehingga keaslian dan versi jadwal belum dikonfirmasi langsung.

Jakarta Pusat dibandingkan dengan Kota Jakarta. Kabupaten Puncak tercatat di Papua dalam arsip dan Papua Tengah dalam API. Koordinat dan elevasi acuan arsip belum diketahui. Hasil tidak mewakili semua 514 wilayah.

## Selisih dalam menit

Tabel pertama menunjukkan rata-rata API dikurangi arsip. Angka negatif berarti API lebih awal. Tabel kedua merangkum 3.285 pasangan per waktu. Batas dua menit hanya untuk deskripsi statistik.

| ID | Referensi | imsak | subuh | terbit | dhuha | dzuhur | ashar | maghrib | isya |
|---|---|---|---|---|---|---|---|---|---|
| 3171 | KOTA JAKARTA | -0.99 | -0.99 | +0.26 | -1.01 | -2.01 | -0.96 | -1.28 | -1.00 |
| 3273 | KOTA BANDUNG | -0.98 | -0.98 | +1.04 | -0.98 | -1.99 | -1.02 | -1.98 | -1.01 |
| 1271 | KOTA MEDAN | -0.91 | -0.91 | +0.04 | -0.93 | -1.93 | -0.95 | -0.92 | -0.92 |
| 7371 | KOTA MAKASSAR | -1.00 | -1.00 | +0.30 | -1.01 | -2.00 | -0.96 | -1.27 | -1.01 |
| 5171 | KOTA DENPASAR | -0.98 | -0.98 | -0.09 | -0.99 | -2.02 | -1.04 | -0.89 | -1.03 |
| 9171 | KOTA JAYAPURA | -1.06 | -1.06 | +0.20 | -1.06 | -2.09 | -1.07 | -1.30 | -1.05 |
| 8171 | KOTA AMBON | -1.00 | -1.00 | +0.25 | -1.00 | -2.00 | -1.01 | -1.20 | -1.01 |
| 3307 | KAB. WONOSOBO | -1.01 | -1.01 | +0.77 | -0.99 | -2.02 | -1.01 | -1.77 | -1.02 |
| 9405 | KAB. PUNCAK | +3.15 | +3.15 | -2.19 | -1.04 | -2.06 | -1.05 | +1.08 | -5.26 |

| Waktu | Rerata absolut (menit) | Minimum | Maksimum | Selisih ≤ 2 menit |
|---|---:|---:|---:|---:|
| imsak | 1.23 | -2 | 4 | 89.3% |
| subuh | 1.23 | -2 | 4 | 89.3% |
| terbit | 0.57 | -3 | 2 | 97.8% |
| dhuha | 1.00 | -2 | 0 | 100.0% |
| dzuhur | 2.01 | -3 | -1 | 96.7% |
| ashar | 1.01 | -2 | 0 | 100.0% |
| maghrib | 1.30 | -3 | 2 | 99.3% |
| isya | 1.48 | -6 | 0 | 88.9% |

## Temuan teknis

- Posisi matahari dihitung sekali per tanggal pada 00.00 UTC. Deklinasi dan perata waktu dipakai bersama sepanjang hari. Subuh memakai sudut −20°, Isya −18°, Dhuha +4,5° dan Ashar faktor bayangan 1. Koreksi elevasi hanya berlaku pada Terbit dan Maghrib.
- Ihtiyati dua menit ditambahkan kecuali pada Terbit yang dikurangi dua menit. Hasil dibulatkan ke bawah. Eksperimen terpisah dengan pembulatan ke atas menurunkan rerata galat absolut Subuh dari 1,23 menjadi 0,51 menit, tetapi menaikkan galat Terbit dari 0,57 menjadi 1,33 menit. Aturan asli dipertahankan.
- Pada 21 dan 22 Maret 2026, selisih sudut sebelumnya menghasilkan perata waktu sekitar +1.433 menit. Normalisasi siklus mengembalikannya ke sekitar −7 menit. Format waktu sebelumnya sudah menerapkan modulo 24 jam.
- Untuk 623 dari 1.440 masukan sintetis berupa menit tepat dibagi 60, pengurangan jam menghasilkan menit sebelumnya akibat presisi pecahan. Perbandingan terhadap batas menit dalam satuan jam memperbaikinya. Kedua perbaikan numerik menghasilkan respons bulanan identik dengan versi sebelumnya untuk 108 pasangan wilayah dan bulan yang diuji.
- Selisih Isya Kabupaten Puncak mencapai −6 menit. Perlu memeriksa titik acuan, metode koreksi elevasi dan kebijakan pembulatan dengan sumber primer sebelum mengubah parameter. Selisih observasi tidak membuktikan penyebabnya.

## Mengulang audit

Jalankan aplikasi pada port 3000. Dari direktori utama jalankan perintah berikut dengan Python 3. Skrip memeriksa SHA-256 arsip dan kelengkapan tanggal. Arsip hanya dipakai saat audit.

```sh
curl -fsSL https://raw.githubusercontent.com/iqbal-rahmatullah/scrapping-kemenag/af54d3f8eb11d88a85348ca890c319cc146d2656/data/jadwal-sholat/2026.json -o /tmp/jadwal-2026.json
python3 tools/audit_jadwal.py /tmp/jadwal-2026.json 3000
```

## Uji lanjutan pada 447 wilayah

Nama wilayah dan provinsi cocok persis di 447 dari 514 entri API. Untuk tiap skenario ada 163.155 hari-wilayah atau 1.305.240 nilai. Nama yang cocok belum menjamin titik acuan identik. Jakarta Pusat tidak ikut agregat. Puncak diuji terpisah karena label provinsi berbeda. Data tetap memakai arsip sekunder yang sama. Angka di bawah mengukur kesesuaian terhadap arsip dan belum membuktikan metode resmi Kemenag.

Rerata selisih absolut dalam menit, dengan bobot sama untuk setiap hari dan wilayah.

| Simulasi | Imsak | Subuh | Terbit | Dhuha | Dzuhur | Ashar | Maghrib | Isya |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| Saat ini (base) | 1.01 | 1.01 | 0.54 | 1.00 | 1.99 | 1.01 | 0.98 | 1.02 |
| Menit terdekat (nearest) | 0.52 | 0.52 | 0.68 | 0.51 | 1.50 | 0.52 | 0.66 | 0.53 |
| Ke atas (ceil) | 0.11 | 0.11 | 1.00 | 0.09 | 1.00 | 0.15 | 0.55 | 0.18 |
| Tambah 1 menit hanya Dzuhur (extra) | 1.01 | 1.01 | 0.54 | 1.00 | 1.00 | 1.01 | 0.98 | 1.02 |
| Ke atas dan tambahan Dzuhur (both) | 0.11 | 0.11 | 1.00 | 0.09 | 0.11 | 0.15 | 0.55 | 0.18 |
| Seperti both, Terbit tetap ke bawah (mixed) | 0.11 | 0.11 | 0.54 | 0.09 | 0.11 | 0.15 | 0.55 | 0.18 |

Pada skenario mixed, ihtiyati Dzuhur menjadi tiga menit. Persentase Dzuhur lebih awal dari arsip turun dari 99,33% menjadi 3,75%. Skenario ini kandidat untuk diverifikasi dengan sumber primer sebelum diterapkan. Pengujian menggunakan tahun yang sama dengan audit awal sehingga tidak mengukur generalisasi lintas tahun.

### Elevasi

Kelompok berdasarkan titik rujukan mencakup 408 wilayah di bawah 500 m, 28 pada 500 hingga kurang dari 1.000 m dan 11 pada 1.000 m ke atas.

- Di 11 wilayah tertinggi, menghapus koreksi elevasi (sea) menaikkan galat Terbit dari 0,42 menjadi 4,88 menit dan Maghrib dari 0,83 menjadi 5,90 menit.
- Memperluas koreksi sudut sebesar 0,0347° × √elevasi ke Subuh dan Isya (twilight) pada skenario mixed menaikkan galat kelompok tinggi dari 0,42 menjadi 4,81 menit untuk Subuh dan 0,52 menjadi 4,78 menit untuk Isya.
- Di Kabupaten Puncak saja, mixed memperburuk Subuh dari 3,15 menjadi 4,15 menit dan Maghrib dari 1,08 menjadi 2,08 menit. Isya membaik dari 5,26 menjadi 4,26 menit. Verifikasi koordinat, ketinggian, dan kebijakan wilayah ini sebelum menarik kesimpulan.

Tidak ada perubahan aturan produksi. Untuk mengulang delapan simulasi gunakan arsip dari langkah sebelumnya. Pengujian memverifikasi checksum, membandingkan mode base dengan fungsi produksi untuk setiap tanggal, dan menampilkan kolom sesuai urutan tabel diikuti persentase Dzuhur lebih awal.

```sh
AUDIT_ARCHIVE=/tmp/jadwal-2026.json go test -tags audit -count=1 -run '^TestVariants$' -v ./internal/calculation
```
