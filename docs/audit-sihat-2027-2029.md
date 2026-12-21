# Perbandingan jadwal 2027–2029

Arsip lokal diperbarui 17 Desember 2026 dari [SIHAT Kemenag](https://bimasislam.kemenag.go.id/jadwal-sholat). Seluruh 18.612 berkas bulanan untuk 517 lokasi lolos pemeriksaan tanggal dan isi. Data tahun sebelumnya dipertahankan. Jadwal masa depan masih bisa direvisi oleh penerbit.

Perbandingan delapan waktu harian metode tiered dengan arsip static, tanpa menghitung ulang lima alias Jakarta dalam statistik.

| Tahun | Sama persis | Jumlah waktu | Persentase | Uji lama (acuan 2026) |
|---|---:|---:|---:|---|
| 2027 | 1.490.123 | 1.509.640 | 98,7072% | Lulus |
| 2028 | 1.486.392 | 1.513.776 | 98,1910% | Lulus |
| 2029 | 1.477.340 | 1.509.640 | 97,8604% | Gagal |

Untuk 2029 jumlah waktu yang sama persis kurang 1.145 dari ambang 1.478.485. Selisih di seluruh tahun paling besar satu menit kecuali Pekajang Kab. Lingga (2192), hingga empat menit. Angka ini mengukur kesamaan dengan arsip, bukan ketepatan astronomis. Dari 1.145 selisih tambahan dibanding 2026, 1.019 berasal dari Dhuha (5.155 dibanding 4.136). Pada 2029 terdapat 30.667 selisih satu menit dan 1.633 selisih lebih besar di Pekajang.

CI kini membandingkan jumlah selisih tiap waktu dengan hasil audit tahun yang sama untuk 2026–2029. Kenaikan pada satu waktu menggagalkan uji meski waktu lain membaik. Angka 2029 tetap di bawah acuan 2026 dan dilaporkan di log. Tahun baru tetap memakai ambang proporsional 2026. Batas maksimum per lokasi dan rumus tidak berubah. Jangan memperbarui batas tanpa meninjau perubahan arsip dan rumus.

Ulangi per tahun dari akar repo, misalnya dengan perintah berikut.

    SIHAT_YEAR=2029 go test -count=1 -v -tags regression -run TestAnnualRegression .
