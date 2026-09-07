package service

import (
	"fmt"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/config"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

// calculateCityJadwalHarian helper internal untuk menghitung jadwal harian tanpa re-lookup city.
func calculateCityJadwalHarian(city *model.City, date time.Time) *model.JadwalResult {
	tz := config.TimezoneOffset[city.Timezone]
	jadwal := calculation.CalculatePrayerTimes(city.Lat, city.Lng, city.Elevation, tz, date)

	return &model.JadwalResult{
		ID:        city.ID,
		Lokasi:    city.Lokasi,
		Provinsi:  city.Provinsi,
		Koordinat: model.Koordinat{Lat: city.Lat, Lng: city.Lng},
		Jadwal:    jadwal,
	}
}

// GetJadwalHarian menghitung jadwal sholat untuk 1 hari.
func GetJadwalHarian(cityID, dateStr string) (*model.JadwalResult, error) {
	city := GetCityByID(cityID)
	if city == nil {
		return nil, fmt.Errorf("kota dengan ID %q tidak ditemukan", cityID)
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("format tanggal tidak valid, gunakan YYYY-MM-DD")
	}

	return calculateCityJadwalHarian(city, date), nil
}

// GetJadwalBulanan menghitung jadwal sholat untuk 1 bulan penuh.
func GetJadwalBulanan(cityID, monthStr string) (*model.JadwalResult, error) {
	city := GetCityByID(cityID)
	if city == nil {
		return nil, fmt.Errorf("kota dengan ID %q tidak ditemukan", cityID)
	}

	date, err := time.Parse("2006-01", monthStr)
	if err != nil {
		return nil, fmt.Errorf("format bulan tidak valid, gunakan YYYY-MM")
	}

	year := date.Year()
	month := date.Month()
	tz := config.TimezoneOffset[city.Timezone]

	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

	jadwalMap := make(map[string]model.Jadwal, daysInMonth)
	for day := 1; day <= daysInMonth; day++ {
		d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
		dateKey := d.Format("2006-01-02")
		jadwalMap[dateKey] = calculation.CalculatePrayerTimes(city.Lat, city.Lng, city.Elevation, tz, d)
	}

	return &model.JadwalResult{
		ID:        city.ID,
		Lokasi:    city.Lokasi,
		Provinsi:  city.Provinsi,
		Koordinat: model.Koordinat{Lat: city.Lat, Lng: city.Lng},
		Jadwal:    jadwalMap,
	}, nil
}

// GetJadwalHariIni menghitung jadwal untuk hari ini sesuai timezone kota tanpa double lookup.
func GetJadwalHariIni(cityID string) (*model.JadwalResult, error) {
	city := GetCityByID(cityID)
	if city == nil {
		return nil, fmt.Errorf("kota dengan ID %q tidak ditemukan", cityID)
	}

	offset := config.TimezoneOffset[city.Timezone]
	loc := time.FixedZone(city.Timezone, int(offset*3600))
	now := time.Now().In(loc)

	return calculateCityJadwalHarian(city, now), nil
}

// GetJadwalByKoordinat menghitung jadwal sholat berdasarkan koordinat.
func GetJadwalByKoordinat(lat, lng, elev float64, tzStr, dateStr string) (*model.JadwalResult, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("format tanggal tidak valid, gunakan YYYY-MM-DD")
	}

	tz, ok := config.TimezoneOffset[tzStr]
	if !ok {
		// fallback ke WIB jika tidak ada atau tidak valid
		tz = 7
	}

	jadwal := calculation.CalculatePrayerTimes(lat, lng, elev, tz, date)

	return &model.JadwalResult{
		ID:        "koordinat",
		Lokasi:    fmt.Sprintf("Lat: %.4f, Lng: %.4f", lat, lng),
		Provinsi:  "N/A",
		Koordinat: model.Koordinat{Lat: lat, Lng: lng},
		Jadwal:    jadwal,
	}, nil
}
