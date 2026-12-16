package calculation

import (
	"fmt"
	"math"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/config"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

// CalculatePrayerTimes menghitung jadwal sholat untuk satu hari.
func CalculatePrayerTimes(lat, lng, elevation, timezone float64, date time.Time) model.Jadwal {
	year := date.Year()
	month := int(date.Month())
	day := date.Day()

	p := config.Kemenag

	// 1) Hitung Julian Day
	jd := ToJulianDay(year, month, float64(day))

	// 2) Hitung posisi matahari
	sun := CalcSunPosition(jd)
	dec := sun.Declination
	eot := sun.EquationOfTime

	// 3) Hitung Dzuhur (waktu transit matahari / kulminasi atas)
	dzuhur := 12.0 + timezone - (lng / 15.0) - (eot / 60.0)

	// 4) Koreksi ketinggian lokasi untuk Terbit/Maghrib
	elevCorr := 0.0347 * math.Sqrt(math.Max(0, elevation))
	sunriseAngle := -(0.8333 + elevCorr)
	sunHourAngle := hourAngle(lat, dec, sunriseAngle)

	// 5) Hitung masing-masing waktu
	subuh := dzuhur - hourAngle(lat, dec, p.FajrAngle)
	terbit := dzuhur - sunHourAngle
	dhuha := dzuhur - hourAngle(lat, dec, p.DhuhaAngle)
	ashar := dzuhur + asharHourAngle(lat, dec)
	maghrib := dzuhur + sunHourAngle
	isya := dzuhur + hourAngle(lat, dec, p.IshaAngle)

	// 6) Terapkan ihtiyati
	ih := p.Ihtiyati / 60.0

	dayName := config.NamaHari[date.Weekday()]
	tanggal := fmt.Sprintf("%s, %02d/%02d/%04d", dayName, day, month, year)

	return model.Jadwal{
		Tanggal: tanggal,
		Imsak:   formatTime(subuh - p.ImsakBeforeFajr/60.0 + ih),
		Subuh:   formatTime(subuh + ih),
		Terbit:  formatTime(terbit - ih), // Terbit dikurangi ihtiyati
		Dhuha:   formatTime(dhuha + ih),
		Dzuhur:  formatTime(dzuhur + ih),
		Ashar:   formatTime(ashar + ih),
		Maghrib: formatTime(maghrib + ih),
		Isya:    formatTime(isya + ih),
	}
}

// hourAngle menghitung selisih waktu (dalam jam) dari transit matahari
func hourAngle(lat, dec, angle float64) float64 {
	sinLat := sinDeg(lat)
	cosLat := cosDeg(lat)
	sinDec := sinDeg(dec)
	cosDec := cosDeg(dec)
	sinAngle := sinDeg(angle)

	cosH := (sinAngle - sinLat*sinDec) / (cosLat * cosDec)

	// Clamp ke [-1, 1]
	cosH = math.Max(-1, math.Min(1, cosH))

	return arccosDeg(cosH) / 15.0
}

// asharHourAngle menghitung hour angle untuk waktu Ashar (mazhab Syafi'i).
func asharHourAngle(lat, dec float64) float64 {
	zenithAngle := math.Abs(lat - dec)
	shadowLength := 1.0 + tanDeg(zenithAngle)
	asharAngle := radToDeg(math.Atan(1.0 / shadowLength))
	return hourAngle(lat, dec, asharAngle)
}

// formatTime mengkonversi jam desimal ke string "HH:mm".
// Pembulatan ke bawah (floor) untuk mendapatkan menit persis,
// ditambah ihtiyati sudah diterapkan sebelumnya.
func formatTime(decimalHour float64) string {
	decimalHour = math.Mod(decimalHour, 24)
	if math.IsNaN(decimalHour) {
		return "--:--"
	}
	if decimalHour < 0 {
		decimalHour += 24
	}

	hours := int(decimalHour)
	// Gunakan Math.Floor agar tidak melompat ke menit berikutnya lebih awal
	minutes := int(math.Floor((decimalHour - float64(hours)) * 60))

	if minutes >= 60 {
		hours++
		minutes = 0
	}
	if hours >= 24 {
		hours -= 24
	}

	return minuteLabels[hours*60+minutes]
}

var minuteLabels [1440]string

func init() {
	for i := range minuteLabels {
		minuteLabels[i] = fmt.Sprintf("%02d:%02d", i/60, i%60)
	}
}
