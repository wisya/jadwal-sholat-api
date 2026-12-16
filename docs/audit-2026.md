# Audit jadwal 2026

> Catatan versi. Pada API saat ini, `default` adalah alias `tiered`. Kolom default dan mixed di bawah merekam metode lama sebelum migrasi. Untuk mengulang perbandingan ketiga metode, gunakan commit a5dda45. Skrip audit saat ini menguji tiered.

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

## Verifikasi langsung SIHAT Kemenag

Setelah akses domain dibuka, 108 respons bulanan dari [Jadwal Sholat Bimas Islam](https://bimasislam.kemenag.go.id/jadwal-sholat) berhasil diverifikasi untuk sembilan wilayah pada tabel pertama. Portal memakai rute publik /api/sihat/provinsi, /api/sihat/kabko dan /api/sihat/jadwal dengan parameter prov, kabko, thn dan bln. Tahun 2026, bulan 01 sampai 12. Nama provinsi, wilayah, status sukses dan himpunan tanggal setiap bulan diperiksa. Jakarta Pusat dipasangkan dengan Kota Jakarta dan Kabupaten Puncak ditemukan di bawah Papua. Semua 26.280 jam dan menit SIHAT sama dengan arsip pada sampel ini. Hasil 447 wilayah tetap bersumber dari arsip.

Perbandingan menggunakan koordinat dan elevasi bawaan API pada commit e7ce99d. Kolom berisi rata-rata selisih absolut dalam menit terhadap SIHAT.

| Waktu | Produksi | Simulasi mixed |
|---|---:|---:|
| Imsak | 1,231 | 0,513 |
| Subuh | 1,231 | 0,513 |
| Terbit | 0,571 | 0,571 |
| Dhuha | 1,000 | 0,030 |
| Dzuhur | 2,012 | 0,053 |
| Ashar | 1,007 | 0,121 |
| Maghrib | 1,300 | 0,574 |
| Isya | 1,479 | 0,594 |
| Semua | 1,229 | 0,371 |

Kecocokan hingga menit meningkat dari 9,79% menjadi 79,49%. Jumlah selisih maksimal dua menit naik dari 25.008 menjadi 25.078. Seluruh selisih mixed di atas dua menit berasal dari Kabupaten Puncak. Di sana galat rata-rata Subuh meningkat dari 3,15 menjadi 4,15 menit dan Maghrib dari 1,08 menjadi 2,08 menit. Hasil ini mengonfirmasi isi sampel arsip, tetapi tidak membuktikan bahwa mixed adalah metode resmi. Tidak ada perubahan rumus produksi.

## Pemetaan nasional dan koreksi ufuk

[Pemetaan SIHAT](pemetaan-sihat.csv) memuat ID API sebagai teks. Daftar kabupaten/kota SIHAT dari 34 provinsi berisi 517 lokasi. Papua Tengah, Papua Pegunungan dan Papua Selatan mengembalikan daftar kosong saat pengambilan. Sejumlah wilayah tercatat pada provinsi sebelum pemekaran. Nama dari daftar pilihan digunakan untuk pemetaan. Untuk Kepulauan Seribu respons jadwal menambahkan kata Administrasi.

- Nama unik setelah mengabaikan tanda baca dan spasi menghasilkan 502 pasangan. Tujuh alias ditinjau terpisah, termasuk Toba Samosir, Mamuju Utara dan Maluku Tenggara Barat. Ini pemetaan analitis, bukan penetapan kode oleh SIHAT.
- Lima kota administrasi Jakarta tidak memiliki pasangan satu per satu. Delapan entri SIHAT tersisa mencakup Kota Jakarta, Sofifi, Yapen Waropen dan lima titik Kepulauan Riau. Sel kosong berarti tidak dipasangkan.
- Koordinat derajat, menit, detik dikonversi ke desimal. Detik yang tidak ditampilkan dianggap nol, termasuk bujur Singkawang. Jarak dihitung dengan haversine, radius 6.371 km. Median 1,58 km, dengan 436 dari 509 pasangan dalam radius 5 km. Tujuh pasangan melebihi 30 km. Konawe Kepulauan (111 km), Nias Utara (108,2 km) dan Empat Lawang (92,53 km) perlu pemeriksaan titik acuan. Jarak saja tidak menentukan sumber mana yang tepat.

### Pengujian

Pada Januari 2026 seluruh 509 pasangan memiliki 31 tanggal lengkap dari SIHAT, total 126.232 nilai. Uji lintas bulan memakai sembilan wilayah sebelumnya pada Februari–Desember (24.048 nilai), termasuk Jakarta Pusat sebagai pendekatan Kota Jakarta. Sampel kedua lebih kecil dan tidak mewakili semua daerah. Kolom berisi rerata selisih absolut dalam menit dan persentase sama persis.

| Metode | Januari | Februari–Desember |
|---|---:|---:|
| Produksi | 1,1217 / 12,11% | 1,2240 / 9,89% |
| mixed lokal | 0,2720 / 79,22% | 0,3681 / 79,65% |
| mixed SIHAT | 0,2224 / 82,53% | 0,3618 / 80,37% |
| mixed lokal per kejadian | 0,2467 / 81,91% | 0,3547 / 80,92% |
| mixed SIHAT per kejadian | 0,1848 / 86,46% | 0,3462 / 81,86% |
| Sama dengan baris sebelumnya, koefisien 1,76′ | 0,1728 / 86,93% | 0,3589 / 80,30% |

SIHAT pada nama skenario hanya menunjukkan sumber koordinat. Semua simulasi memakai elevasi lokal kecuali sea yang mengabaikan elevasi. Memindahkan koordinat sambil mempertahankan elevasi lama mengisolasi efek posisi horizontal, tetapi tidak menjamin ketinggian yang sesuai di titik baru.

Posisi awal dihitung pada 00.00 UTC. Untuk setiap kejadian, jam lokal sebelum ihtiyati dikonversi ke UTC untuk menghitung ulang deklinasi dan perata waktu. Imsak tetap mengikuti Subuh. Iterasi kedua menghasilkan rerata Januari yang sama hingga empat desimal. Pada Februari–Desember satu iterasi memperbaiki Dzuhur (0,043 menjadi 0,016 menit) tetapi memperburuk Ashar (0,108 menjadi 0,154 menit) untuk koordinat SIHAT.

Koreksi ufuk memakai 0,8333° ditambah koefisien kali akar elevasi dalam meter. Tanpa iterasi pada Januari, galat total mixed SIHAT sebesar 0,3938 menit tanpa koreksi, 0,2144 dengan 1,76′, 0,2169 dengan 1,93′ dan 0,2224 dengan 2,082′ (0,0347° saat ini). Pada 23 wilayah setinggi minimal 1.000 m, dengan satu iterasi, perubahan dari 2,082′ ke 1,76′ menurunkan galat Terbit dari 0,795 menjadi 0,560 dan Maghrib dari 0,822 menjadi 0,586. Keuntungan tersebut tidak konsisten lintas bulan. Di Puncak koreksi ufuk tidak menjelaskan galat Subuh dan Isya sekitar 4,2 menit selama setahun karena keduanya tidak memakai sudut ufuk dalam model ini.

[Bimas Islam tentang Subuh](https://bimasislam.kemenag.go.id/artikel/kemenag-jelaskan-fakta-ilmiah-dan-fikih-di-balik-penetapan-waktu-subuh-indonesia) mendukung sudut sekitar −20°. [Penjelasan standardisasi](https://bimasislam.kemenag.go.id/artikel/kemenag-pastikan-penentuan-jadwal-salat-sesuai-standardisasi-ilmu-falak) dan respons jadwal yang diperiksa belum mengungkap nilai elevasi, algoritma iterasi, koefisien ufuk atau aturan pembulatan SIHAT. Metode di atas tetap hipotesis. Pertahankan data produksi dan uji mixed lokal per kejadian sebagai kandidat tanpa mengubah perilaku bawaan.

### Reproduksi offline

Ekstrak audit-sihat-2026.zip di luar repositori. Berkas jan, year, holdout, high, near dan puncak masing-masing berisi sampel Januari, sembilan wilayah setahun, Februari–Desember, Januari dataran tinggi, Januari jarak maksimal 5 km dan Puncak setahun. Setiap objek JSON memuat id lokal, lat dan lng SIHAT serta data jadwal per tanggal. Berkas teks berisi hasil tiap skenario dalam urutan Imsak sampai Isya seperti tabel pertama. Jalankan dari direktori proyek dengan jalur absolut.

```sh
SIHAT_SAMPLE=/tmp/audit/jan.json go test -count=1 -tags audit -run '^TestHorizon$' -v ./internal/calculation
```

## Sesudah migrasi data SIHAT

Angka di bagian sebelumnya memakai data lokal sebelum migrasi (commit df7d35e). Setelah migrasi, nama, provinsi dan koordinat seluruh 517 lokasi SIHAT diperiksa terhadap respons Januari 2026. ID 3171 sampai 3175 memakai acuan 3191 dan dikeluarkan dari agregat untuk mencegah penghitungan ganda. Seluruh 522 ID diuji melalui HTTP dengan kedua metode.

| Metode API | Nilai dibandingkan | Rerata absolut (menit) | Sama persis | Maksimum absolut (menit) |
|---|---:|---:|---:|---:|
| default | 128.216 | 1,1102 | 11,33% | 6 |
| mixed | 128.216 | 0,1887 | 86,27% | 5 |

Ini pengukuran Januari saja. Waktu dihitung lokal dengan elevasi lama sebelum migrasi GLO-30. Data Kemenag tidak memuat elevasi. Karena itu, kecocokan koordinat tidak menjamin jadwal identik.

## Elevasi GLO-30 pada koordinat SIHAT

Dari 517 titik unik, median perubahan absolut sebesar 6,79 m dan 28 titik berubah lebih dari 100 m. Perubahan terbesar terjadi di Yahukimo, dari 75 m menjadi 971,15 m. [CSV perbandingan](elevasi-glo30.csv) mencakup semua 522 ID, termasuk lima alias Jakarta. Kolom sebelum_m mengacu pada commit e154e4b.

Nias Utara, Pekajang (Lingga), Konawe Kepulauan dan Yapen Waropen bernilai 0 m pada raster. Periksa apakah titik acuan berada di perairan sebelum menggunakan nilai ini untuk mewakili daratan. Koordinat SIHAT dipertahankan.

Tabel berikut membandingkan selisih absolut rata-rata dalam menit terhadap jadwal SIHAT yang sama. Kolom terakhir mencakup delapan waktu. Sampel Januari 2026 mencakup 517 lokasi dan sampel setahun mencakup sembilan lokasi pada 2026.

| Sampel | Metode | Terbit lama → baru | Maghrib lama → baru | Rata-rata lama → baru |
|---|---|---:|---:|---:|
| Januari | default | 0,580 → 0,539 | 1,065 → 1,137 | 1,1102 → 1,1141 |
| Januari | mixed | 0,583 → 0,533 | 0,580 → 0,528 | 0,1887 → 0,1758 |
| Setahun | default | 0,574 → 0,553 | 1,295 → 1,262 | 1,2195 → 1,2127 |
| Setahun | mixed | 0,573 → 0,553 | 0,553 → 0,537 | 0,3461 → 0,3417 |

Pada Januari, 86,98% waktu mixed dan 11,09% waktu default sama persis dengan SIHAT. Selisih maksimum masing-masing 5 dan 6 menit. Hasil setahun tidak mewakili seluruh wilayah.

Pada metode mixed dengan GLO-30, koefisien kerendahan ufuk 1,76 dan 1,93 menit busur per akar meter menghasilkan rata-rata Januari 0,1719 dan 0,1720 menit. Pada sampel setahun hasilnya 0,3529 dan 0,3459 menit, lebih buruk daripada 0,3417 dengan koefisien saat ini (2,082). Tanpa koreksi elevasi hasilnya 0,3393 dan 0,7316 menit untuk Januari dan setahun. Karena hasil antarperiode tidak konsisten, koefisien produksi dipertahankan.

## Uji sudut bertingkat tahun 2026

Pada Januari, rata-rata Terbit mixed di kelompok 250 hingga kurang dari 500 m lebih awal 2,17 menit dan Maghrib lebih lambat 2,18 menit dari SIHAT. Di kelompok 500 hingga kurang dari 1.000 m, Terbit lebih lambat 0,57 menit dan Maghrib lebih awal 0,54 menit. Pola ini memotivasi percobaan sudut −1° dan −2° dengan batas 500 m. Pembulatan dan iterasi tetap sama dengan mixed.

Perubahan ufuk saja menghasilkan 96,73% waktu cocok pada Januari. Di enam lokasi Papua mulai 1.778 m, Subuh masih terlambat sekitar empat menit dan Isya terlalu awal sekitar empat menit. Pola ini tidak terlihat pada titik 1.711 m. Untuk tiered dipilih ambang sementara 1.750 m untuk menurunkan kedua sudut satu derajat. Elevasi dan koordinat tetap. Dua ambang ini dapat menyebabkan loncatan sekitar empat menit dan perlu diuji lagi di wilayah lain.

| Sampel SIHAT | Jumlah waktu | MAE mixed → tiered (menit) | Cocok mixed → tiered | Maksimum tiered (menit) |
|---|---:|---:|---:|---:|
| Januari, 517 lokasi | 128.216 | 0,1758 → 0,0395 | 86,98% → 97,16% | 5 |
| Februari–Desember, 10 lokasi | 26.720 | 0,3322 → 0,0374 | 81,88% → 96,26% | 1 |
| Juli, 14 lokasi pilihan | 3.472 | 1,1155 → 0,4104 | 60,94% → 89,57% | 5 |

Kecocokan dihitung per waktu hingga menit, termasuk Imsak yang mengikuti Subuh. Januari digunakan untuk memilih model. Sampel Februari–Desember mencakup sembilan lokasi audit tahunan ditambah Kota Yogyakarta. Sebagian data tahunan sudah diperiksa saat analisis. Sampel tambahan Juli sengaja mencakup wilayah pegunungan dan lokasi dengan selisih besar. Hasil ini belum mewakili 517 lokasi sepanjang tahun.

Di Januari, selisih tiered di atas dua menit terjadi di Tapanuli Selatan, Lima Puluh Kota, Payakumbuh, Pekajang (Lingga), Kota Bogor dan Lembata. Pada sampel Juli, rata-rata selisih absolut Terbit dan Maghrib masih 1,574 dan 1,604 menit. Hindari menganggap tiered selalu lebih dekat untuk setiap kota. Gunakan jadwal resmi untuk kepastian waktu ibadah.

Untuk mengulang audit dengan sampel SIHAT lokal yang sama formatnya dengan TestHorizon, jalankan `SIHAT_SAMPLE=/path/sample.json go test -count=1 -tags audit -run '^TestHorizon$' -v ./internal/calculation`. Bandingkan baris local-event (mixed) dan tiered.

## Validasi nasional Januari–Desember 2026

Audit API lokal pada de48f26 memakai 6.204 respons bulanan langsung dari [SIHAT Bimas Islam](https://bimasislam.kemenag.go.id/api/sihat/jadwal), termasuk 641 respons yang sudah tersimpan. Setiap metode dibandingkan untuk 517 koordinat unik × 365 hari × 8 waktu. Lima alias Jakarta tidak dihitung ulang. Semua tanggal, nama lokasi dan koordinat diperiksa. Imsak mengikuti Subuh sehingga keduanya tidak independen. Pembanding adalah jadwal terbitan SIHAT hingga menit, bukan observasi lapangan.

| Metode | Cocok per waktu | MAE (menit) | Selisih > 2 menit | Semua 8 waktu cocok per lokasi-hari |
|---|---:|---:|---:|---:|
| default | 11,84% | 1,0747 | 16.121 | 0,00% |
| mixed | 86,14% | 0,1813 | 14.419 | 35,40% |
| tiered | 96,03% | 0,0494 | 4.732 | 75,24% |

Tiered cocok untuk 1.449.749 dari 1.509.640 waktu. Dibanding mixed, jumlah yang cocok naik di 508 lokasi, sama di enam dan turun di tiga. Tanpa Januari yang dipakai untuk memilih model, tiered cocok 95,93% selama Februari–Desember. Sebagian sampel bulan lain juga pernah ditinjau saat memilih model. Persentase bulanan terendah pada Maret (92,60%) dan tertinggi Desember (98,37%). Ashar paling sering berbeda, dengan 29.137 selisih dari 188.705 waktu Ashar. Sebanyak 58 di antaranya melampaui dua menit.

### Enam lokasi dengan selisih lebih dari dua menit pada tiered

Di lima lokasi berikut, seluruh 730 waktu Terbit dan Maghrib per lokasi berselisih 3–5 menit. Simulasi melalui endpoint koordinat memilih kelompok ufuk lain dengan elevasi uji 0 atau 500 m. Koordinat dan zona waktu tetap. Ini pengujian sensitivitas pada kasus terpilih, tidak masuk hasil utama dan tidak menyatakan elevasi sebenarnya.

| Lokasi | Sudut produksi → uji | Terbit dan Maghrib cocok setelah simulasi |
|---|---|---:|
| Tapanuli Selatan | −2° → −1° | 722/730 |
| Lima Puluh Kota | −2° → −1° | 720/730 |
| Payakumbuh | −2° → −1° | 712/730 |
| Kota Bogor | −1° → −2° | 714/730 |
| Lembata | −1° → −2° | 715/730 |

Semua selisih simulasi tersebut paling besar satu menit. Untuk Bogor dan Lembata, Maghrib tiered saat ini lebih awal 3–5 menit dari SIHAT setiap hari. Ambang elevasi tunggal tidak menjelaskan semua lokasi.

Di Pekajang, SIHAT menampilkan lintang `-01° 12' S`. Interpretasi geografis −1,2° menghasilkan 665/2.920 waktu cocok dan 1.082 selisih di atas dua menit. Simulasi +0,8° (menerapkan tanda selatan pada jumlah −1 + 12/60) menghasilkan 2.816/2.920 waktu cocok. Ini hipotesis pengolahan tanda, bukan verifikasi letak geografis. Pertahankan metode sebagai opsi eksperimen sampai acuan lokasi dan sudut dikonfirmasi.

### Reproduksi

Jalankan API di port 3000 lalu gunakan Python 3 dengan berkas JSON respons bulanan asli bernama ID-MM.json, misalnya 3273-01.json. Parameter SIHAT yang digunakan adalah prov, kabko, thn=2026 dan bln=01 sampai 12.

```bash
python3 tools/audit_sihat.py /path/sihat-2026 /tmp/hasil-sihat-2026
```

CSV nasional, bulan, waktu, kota dan kota_waktu memakai selisih bertanda API dikurangi SIHAT untuk minimum dan maksimum. MAE adalah rerata nilai absolut. CSV harian memakai selisih absolut terbesar di antara delapan waktu setiap lokasi-hari. Persentase cocok harian menghitung hari ketika semuanya sama.

## Optimasi Ashar pada tiered

Validasi ulang memakai 6.204 respons yang sama dengan audit nasional di atas. Untuk menghitung panjang bayangan acuan, sudut jam dan perata waktu, masing-masing diuji tiga posisi Matahari (00.00 UTC, perkiraan transit, perkiraan Ashar). Dari 27 kombinasi, paling banyak jadwal cocok ketika deklinasi 00.00 UTC menentukan panjang bayangan acuan sementara deklinasi dan perata waktu saat perkiraan Ashar menentukan waktu perpotongan. Rumus ini empiris. Data 2026 dipakai untuk pemilihan dan pengukuran, sehingga hasilnya belum mengukur kecocokan di tahun lain.

| Ukuran | Sebelum | Sesudah |
|---|---:|---:|
| Ashar cocok dari 188.705 | 159.568 (84,56%) | 184.721 (97,89%) |
| MAE Ashar (menit) | 0,155364 | 0,022061 |
| Semua waktu cocok per lokasi-hari | 75,24% | 87,08% |
| Kecocokan per waktu | 96,03% | 97,70% |
| Selisih di atas dua menit | 4.732 | 4.731 |

Kecocokan Ashar meningkat di setiap lokasi secara tahunan dan setiap bulan secara nasional. Rekap default, mixed dan tujuh waktu lain pada tiered tetap sama. Hasil tahunan seluruh waktu tiered di Jakarta 97,88%, Bandung 97,71%, dan Yogyakarta 98,01%.

Lima lokasi yang berbeda kelompok ufuk masih menyumbang 3.650 selisih lebih dari dua menit untuk Terbit dan Maghrib. Pekajang menyumbang 1.081 sisanya. Pemeriksaan ulang GLO-30 pada bujur 105,2666667° menghasilkan 0 m di −1,2°. Berkas raster untuk +0,8° dan +1,2° mengembalikan HTTP 404. Ini tidak memverifikasi lintang alternatif. Koordinat, elevasi, ambang dan metode bawaan dipertahankan.

## Profil sudut ufuk untuk jadwal kota

Uji tambahan memakai dua tahun terpisah. Sudut alternatif dipilih dari pola 2026 sebelum pemeriksaan tahun 2025. Pada lima lokasi di tabel simulasi, arah selisih Terbit dan Maghrib konsisten sepanjang kedua tahun. Untuk jadwal kota dengan `method=tiered`, gunakan −1° untuk 1203, 1307 dan 1376 serta −2° untuk 3271 dan 5313. Ini profil jadwal empiris yang mengikuti pola SIHAT. Ketinggian permukaan, koordinat dan aturan Subuh serta Isya tidak berubah. Endpoint koordinat tetap menghitung sudut dari elevasi masukan karena lokasi bebas tidak mempunyai profil wilayah.

| Sampel | Terbit dan Maghrib cocok di lima kota | Semua waktu tiered sebelum → sesudah | Selisih > 2 menit sebelum → sesudah |
|---|---:|---:|---:|
| 2026, 517 lokasi | 0 → 3.583 dari 3.650 | 97,70% → 97,94% | 4.731 → 1.081 |
| 2025, 15 lokasi | 0 → 3.570 dari 3.650 | 85,03% → 93,18% | 4.731 → 1.081 |

Sampel 15 lokasi sengaja mencakup keenam pencilan. Jangan membandingkan persentasenya langsung dengan hasil nasional. Pada 2026, 1.478.485 dari 1.509.640 waktu sama hingga menit dan 165.939 dari 188.705 pasangan lokasi-hari cocok pada kedelapan waktu. Di 516 lokasi selain Pekajang, setiap selisih maksimal satu menit. Kecocokan dengan SIHAT tidak membuktikan akurasi astronomis.

Pekajang tetap masuk penyebut seluruh statistik utama. Selisih maksimal empat menit di sana tidak dijadikan alasan untuk membalik tanda lintang. Perubahan koordinat memerlukan bukti geografis independen. Untuk kompatibilitas, permintaan tanpa metode masih memakai default. Pilih tiered secara eksplisit jika ingin mengikuti profil jadwal kota ini.

Reproduksi dari direktori utama dengan server lokal aktif dan arsip dari masing-masing tahun:

```bash
python3 tools/audit_sihat.py ../sihat-2026 /tmp/nasional-2026
python3 tools/audit_sihat.py ../sihat-2025 /tmp/sampel-2025 --year 2025 --ids 1203 1307 1376 2192 3271 5313 3191 3273 3471 9405 7371 1271 5171 9171 3307
python3 tools/audit_sihat.py ../sihat-2025 /tmp/juni-2025 --year 2025 --month 6
```

Pada pemeriksaan Juni 2025 untuk 517 lokasi, tiered cocok 121.624 dari 124.080 waktu (98,02%), mixed 87,30% dan default 10,35%. Seluruh 180 selisih tiered di atas dua menit berasal dari Pekajang. Juni untuk 15 lokasi sampel tahunan termasuk dalam kedua pengukuran sehingga hasilnya tidak dijumlahkan.
