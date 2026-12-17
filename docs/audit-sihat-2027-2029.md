# Perbandingan jadwal 2027–2029

Arsip lokal diperbarui 17 Desember 2026 dari [SIHAT Kemenag](https://bimasislam.kemenag.go.id/jadwal-sholat). Seluruh 18.612 berkas bulanan untuk 517 lokasi lolos pemeriksaan tanggal dan isi. Data tahun sebelumnya dipertahankan. Jadwal masa depan masih bisa direvisi oleh penerbit.

Perbandingan delapan waktu harian metode tiered dengan arsip static, tanpa menghitung ulang lima alias Jakarta dalam statistik.

| Tahun | Sama persis | Jumlah waktu | Persentase | Uji regresi |
|---|---:|---:|---:|---|
| 2027 | 1.490.123 | 1.509.640 | 98,7072% | Lulus |
| 2028 | 1.486.392 | 1.513.776 | 98,1910% | Lulus |
| 2029 | 1.477.340 | 1.509.640 | 97,8604% | Gagal |

Untuk 2029 jumlah waktu yang sama persis kurang 1.145 dari ambang 1.478.485. Selisih di seluruh tahun paling besar satu menit kecuali Pekajang Kab. Lingga (2192), hingga empat menit. Angka ini mengukur kesamaan dengan arsip, bukan ketepatan astronomis. Rumus dan ambang regresi tetap. Workflow pembaruan yang mensyaratkan regresi lulus akan berhenti sebelum mengunggah artefak untuk 2029 selama hasilnya sama.

Ulangi per tahun dari akar repo, misalnya dengan perintah berikut.

    SIHAT_YEAR=2029 go test -count=1 -v -tags regression -run TestAnnualRegression .
