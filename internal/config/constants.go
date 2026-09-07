package config

// KemenagParams berisi parameter resmi perhitungan waktu sholat Kemenag RI.
// Sumber: Sistem Informasi Hisab Rukyat (SIHAT) Kementerian Agama RI
type KemenagParams struct {
	FajrAngle       float64 // Sudut matahari untuk Subuh
	IshaAngle       float64 // Sudut matahari untuk Isya
	DhuhaAngle      float64 // Sudut matahari untuk Dhuha
	ImsakBeforeFajr float64 // Imsak = Subuh - X menit
	Ihtiyati        float64 // Toleransi kehati-hatian (menit)
}

// Kemenag adalah instance parameter resmi Kemenag RI.
var Kemenag = KemenagParams{
	FajrAngle:       -20,   // Subuh: matahari -20° di bawah ufuk
	IshaAngle:       -18,   // Isya: matahari -18° di bawah ufuk
	DhuhaAngle:      4.5,   // Dhuha: matahari +4.5° di atas ufuk
	ImsakBeforeFajr: 10,    // Imsak = Subuh - 10 menit
	Ihtiyati:        2,     // +2 menit untuk semua waktu (kecuali Terbit: -2 menit)
}

// TimezoneOffset memetakan nama timezone ke offset UTC (dalam jam).
var TimezoneOffset = map[string]float64{
	"Asia/Jakarta":  7, // WIB (Sumatera, Jawa, Kalbar, Kalteng)
	"Asia/Makassar": 8, // WITA (Bali, Nusa Tenggara, Kalimantan S/T/U, Sulawesi)
	"Asia/Jayapura": 9, // WIT (Maluku, Papua)
}

// NamaHari dalam Bahasa Indonesia (index 0 = Minggu).
var NamaHari = [7]string{
	"Minggu", "Senin", "Selasa", "Rabu",
	"Kamis", "Jumat", "Sabtu",
}
