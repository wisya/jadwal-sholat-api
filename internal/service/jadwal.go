package service

import (
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/config"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

var ErrInvalidPeriod = errors.New("periode tidak valid")

// calculateCityJadwalHarian helper internal untuk menghitung jadwal harian tanpa re-lookup city.
func calculateCityJadwalHarian(city *model.City, date time.Time, method calculation.Method) *model.JadwalResult {
	tz := config.TimezoneOffset[city.Timezone]
	jadwal := method.Calculate(city.Lat, city.Lng, city.Elevation, tz, date)

	return &model.JadwalResult{
		ID:        city.ID,
		Lokasi:    city.Lokasi,
		Provinsi:  city.Provinsi,
		Koordinat: model.Koordinat{Lat: city.Lat, Lng: city.Lng},
		Jadwal:    jadwal,
	}
}

// GetJadwalHarian menghitung jadwal sholat untuk 1 hari.
func GetJadwalHarian(cityID, dateStr string, method calculation.Method) (*model.JadwalResult, error) {
	city := GetCityByID(cityID)
	if city == nil {
		return nil, fmt.Errorf("kota dengan ID %q tidak ditemukan", cityID)
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("%w, gunakan YYYY-MM-DD", ErrInvalidPeriod)
	}

	return calculateCityJadwalHarian(city, date, method), nil
}

// GetJadwalBulanan menghitung jadwal sholat untuk 1 bulan penuh.
func GetJadwalBulanan(cityID, monthStr string, method calculation.Method) (*model.JadwalResult, error) {
	city := GetCityByID(cityID)
	if city == nil {
		return nil, fmt.Errorf("kota dengan ID %q tidak ditemukan", cityID)
	}

	date, err := time.Parse("2006-01", monthStr)
	if err != nil {
		return nil, fmt.Errorf("%w, gunakan YYYY-MM", ErrInvalidPeriod)
	}

	year := date.Year()
	month := date.Month()
	days := monthlySchedules.get(monthKey{city.ID, year, month, method}, func() map[string]model.Jadwal {
		tz := config.TimezoneOffset[city.Timezone]

		daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

		jadwalMap := make(map[string]model.Jadwal, daysInMonth)
		for day := 1; day <= daysInMonth; day++ {
			d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
			dateKey := d.Format("2006-01-02")
			jadwalMap[dateKey] = method.Calculate(city.Lat, city.Lng, city.Elevation, tz, d)
		}

		return jadwalMap
	})
	return &model.JadwalResult{
		ID:        city.ID,
		Lokasi:    city.Lokasi,
		Provinsi:  city.Provinsi,
		Koordinat: model.Koordinat{Lat: city.Lat, Lng: city.Lng},
		Jadwal:    maps.Clone(days), // Pemanggil boleh mengubah hasil tanpa mengubah cache.
	}, nil
}

// GetJadwalHariIni mengembalikan waktu lokal yang dipakai untuk menentukan tanggal dan masa cache.
func GetJadwalHariIni(cityID string, method calculation.Method) (*model.JadwalResult, time.Time, error) {
	city := GetCityByID(cityID)
	if city == nil {
		return nil, time.Time{}, fmt.Errorf("kota dengan ID %q tidak ditemukan", cityID)
	}
	now := LocalTime(time.Now(), config.TimezoneOffset[city.Timezone])
	return calculateCityJadwalHarian(city, now, method), now, nil
}

// LocalTime memakai offset tetap karena zona waktu Indonesia tidak menerapkan DST.
func LocalTime(now time.Time, offset float64) time.Time {
	return now.In(time.FixedZone("", int(offset*3600)))
}

// GetJadwalByKoordinat menghitung jadwal sholat berdasarkan koordinat.
func GetJadwalByKoordinat(lat, lng, elev, tz float64, dateStr string, method calculation.Method) (*model.JadwalResult, error) {
	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, fmt.Errorf("%w, gunakan YYYY-MM-DD", ErrInvalidPeriod)
	}

	jadwal := method.Calculate(lat, lng, elev, tz, date)

	return &model.JadwalResult{
		ID:        "koordinat",
		Lokasi:    fmt.Sprintf("Lat: %.4f, Lng: %.4f", lat, lng),
		Provinsi:  "N/A",
		Koordinat: model.Koordinat{Lat: lat, Lng: lng},
		Jadwal:    jadwal,
	}, nil
}
