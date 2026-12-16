package calculation

import (
	"fmt"
	"math"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/config"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

type Method string

const (
	Default Method = "default"
	Mixed   Method = "mixed"
	Tiered  Method = "tiered"
)

// CalculatePrayerTimes menghitung jadwal sholat untuk satu hari.
func CalculatePrayerTimes(lat, lng, elevation, timezone float64, date time.Time) model.Jadwal {
	return Default.Calculate(lat, lng, elevation, timezone, date)
}

// Calculate menggunakan metode pilihan tanpa mengubah konfigurasi global.
func (method Method) Calculate(lat, lng, elevation, timezone float64, date time.Time) model.Jadwal {
	return method.calculate("", lat, lng, elevation, timezone, date)
}

// CalculateCity menerapkan profil wilayah hanya pada jadwal berbasis ID.
func (method Method) CalculateCity(city *model.City, date time.Time) model.Jadwal {
	return method.calculate(city.ID, city.Lat, city.Lng, city.Elevation, config.TimezoneOffset[city.Timezone], date)
}

// tieredHorizon menentukan sudut Terbit dan Maghrib dalam derajat.
// Lima profil jadwal empiris konsisten pada SIHAT 2025 dan 2026.
// Lihat docs/audit-2026.md. Elevasi geografis tetap dipakai untuk sudut lainnya.
func tieredHorizon(cityID string, elevation float64) float64 {
	switch cityID {
	case "1203", "1307", "1376": // Tapanuli Selatan, Lima Puluh Kota, Payakumbuh
		return -1
	case "3271", "5313": // Kota Bogor, Lembata
		return -2
	}
	if elevation >= 500 {
		return -2
	}
	return -1
}

func (method Method) calculate(cityID string, lat, lng, elevation, timezone float64, date time.Time) model.Jadwal {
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
	var sunriseAngle float64
	if method == Tiered {
		sunriseAngle = tieredHorizon(cityID, elevation)
		if elevation >= 1750 {
			p.FajrAngle--
			p.IshaAngle--
		}
	} else {
		sunriseAngle = -(0.8333 + 0.0347*math.Sqrt(math.Max(0, elevation)))
	}
	sunHourAngle := hourAngle(lat, dec, sunriseAngle)

	// 5) Hitung masing-masing waktu
	subuh := dzuhur - hourAngle(lat, dec, p.FajrAngle)
	terbit := dzuhur - sunHourAngle
	dhuha := dzuhur - hourAngle(lat, dec, p.DhuhaAngle)
	asharAngle := asharAltitude(lat, dec)
	ashar := dzuhur + hourAngle(lat, dec, asharAngle)
	maghrib := dzuhur + sunHourAngle
	isya := dzuhur + hourAngle(lat, dec, p.IshaAngle)

	// 6) Terapkan ihtiyati
	ih := p.Ihtiyati / 60.0

	dayName := config.NamaHari[date.Weekday()]
	tanggal := fmt.Sprintf("%s, %02d/%02d/%04d", dayName, day, month, year)

	if method == Mixed || method == Tiered {
		// Konversi perkiraan jam lokal ke UTC sebelum menghitung ulang posisi Matahari.
		at := func(localHour float64) (float64, float64) {
			position := CalcSunPosition(jd + (localHour-timezone)/24)
			transit := 12 + timezone - lng/15 - position.EquationOfTime/60
			return transit, position.Declination
		}
		crossing := func(estimate, angle, sign float64) float64 {
			transit, declination := at(estimate)
			return transit + sign*hourAngle(lat, declination, angle)
		}
		subuh = crossing(subuh, p.FajrAngle, -1)
		terbit = crossing(terbit, sunriseAngle, -1)
		dhuha = crossing(dhuha, p.DhuhaAngle, -1)
		dzuhur, _ = at(dzuhur)
		transit, declination := at(ashar)
		// Tiered memakai deklinasi awal (00 UTC) untuk panjang bayangan
		// acuan, tetapi posisi saat Ashar untuk perpotongan sudut.
		if method == Mixed {
			asharAngle = asharAltitude(lat, declination)
		}
		ashar = transit + hourAngle(lat, declination, asharAngle)
		maghrib = crossing(maghrib, sunriseAngle, 1)
		isya = crossing(isya, p.IshaAngle, 1)

		// Koreksi dalam menit bulat menjaga selisih Imsak dan Subuh tepat 10 menit.
		up := func(h float64) float64 { return math.Ceil(h*60) + p.Ihtiyati }
		return model.Jadwal{
			Tanggal: tanggal,
			Imsak:   minuteLabel(up(subuh) - p.ImsakBeforeFajr),
			Subuh:   minuteLabel(up(subuh)),
			Terbit:  minuteLabel(math.Floor(terbit*60) - p.Ihtiyati),
			Dhuha:   minuteLabel(up(dhuha)),
			Dzuhur:  minuteLabel(up(dzuhur) + 1),
			Ashar:   minuteLabel(up(ashar)),
			Maghrib: minuteLabel(up(maghrib)),
			Isya:    minuteLabel(up(isya)),
		}
	}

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

// asharAltitude menghitung tinggi Matahari saat panjang bayangan
// bertambah satu kali tinggi benda dari bayangan acuan (mazhab Syafi'i).
func asharAltitude(lat, dec float64) float64 {
	zenithAngle := math.Abs(lat - dec)
	shadowLength := 1.0 + tanDeg(zenithAngle)
	return radToDeg(math.Atan(1.0 / shadowLength))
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

	// Bandingkan batas menit dalam satuan jam untuk menghindari galat
	// saat mengurangi bagian jam, misalnya 01:01 menjadi 01:00.
	minute := int(math.Round(decimalHour * 60))
	if float64(minute)/60 > decimalHour {
		minute--
	}
	return minuteLabels[minute%len(minuteLabels)]
}

func minuteLabel(minutes float64) string {
	m := math.Mod(minutes, 1440)
	if math.IsNaN(m) {
		return "--:--"
	}
	if m < 0 {
		m += 1440
	}
	return minuteLabels[int(m)]
}

var minuteLabels [1440]string

func init() {
	for i := range minuteLabels {
		minuteLabels[i] = fmt.Sprintf("%02d:%02d", i/60, i%60)
	}
}
