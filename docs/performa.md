# Pengukuran handler HTTP

> Pengukuran historis sebelum perluasan arsip. Rilis 1.0 memuat 25.498 berkas bulanan dalam ZIP sebesar 12.883.257 byte. Lihat [hasil uji lokal dan pemantauan](../README.md#pemantauan-dan-performa) untuk rilis ini.

Go 1.26.5, Linux amd64, AMD EPYC 9V74, GOMAXPROCS 4. Benchmark mengulang input tetap menggunakan httptest tanpa jaringan, limiter dan logger. Nilai pada mesin ini tidak menjamin throughput produksi.

| Handler | Awal ns/op | Baru ns/op | Awal B/op | Baru B/op |
|---|---:|---:|---:|---:|
| Bulanan tiered | 36509 | 4377 | 20452 | 7632 |
| Harian tiered | 7382 | 2297 | 2131 | 1840 |
| Bulanan static | 32753 | 3853 | 21126 | 7588 |
| Koordinat | 7349 | 8705 | 2178 | 2707 |

Profil awal menunjukkan alokasi besar pada penyalinan map dan pembuatan JSON. Cache FIFO menyimpan hingga 256 representasi jadwal kota berperiode tetap. Koordinat bebas tidak disimpan dalam cache server. Biaya pembuatan ETag menambah waktu pada endpoint koordinat. Kirim kembali ETag melalui If-None-Match untuk menerima 304 tanpa isi jika hasil identik. Arsip ZIP menyimpan kolom berurutan dan menyusut dari 4.874.765 menjadi 3.468.868 byte. Semua 209.240 jadwal harian dibandingkan terhadap JSON sumber.

```sh
go test -run '^$' -bench BenchmarkAPI -benchmem -benchtime=400ms -cpuprofile=/tmp/api.cpu -memprofile=/tmp/api.mem -o /tmp/api.test .
go tool pprof -top /tmp/api.test /tmp/api.cpu
go tool pprof -top -alloc_space /tmp/api.test /tmp/api.mem
```
