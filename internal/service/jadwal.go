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

const Auto calculation.Method = "auto"

func archived(city *model.City, date time.Time, method calculation.Method) (map[string]model.Jadwal, error) {
	if method == Static || method == Auto {
		days, err := staticMonth(city.ID, date)
		if method == Auto && errors.Is(err, errStaticMissing) {
			return nil, nil
		}
		return days, err
	}
	return nil, nil
}

var ErrInvalidPeriod = errors.New("periode tidak valid")

func cityDay(city *model.City, date time.Time, method calculation.Method) (*model.JadwalResult, error) {
	if days, err := archived(city, date, method); err != nil {
		return nil, err
	} else if days != nil {
		day, ok := days[date.Format(time.DateOnly)]
		if !ok {
			return nil, ErrStaticArchive
		}
		return cityResult(city, day, method, "static"), nil
	}
	return cityResult(city, calculation.Tiered.CalculateCity(city, date), method, "tiered"), nil
}

func cityResult(city *model.City, jadwal any, method calculation.Method, source string) *model.JadwalResult {
	return &model.JadwalResult{
		Meta:      model.ScheduleMeta{Method: string(method), Source: source, Zone: city.Timezone, Elevation: city.Elevation},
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

	return cityDay(city, date, method)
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

	if days, err := archived(city, date, method); err != nil {
		return nil, err
	} else if days != nil {
		return cityResult(city, maps.Clone(days), method, "static"), nil
	}
	year := date.Year()
	month := date.Month()
	days := monthlySchedules.get(monthKey{city.ID, year, month, calculation.Tiered}, func() map[string]model.Jadwal {
		daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

		jadwalMap := make(map[string]model.Jadwal, daysInMonth)
		for day := 1; day <= daysInMonth; day++ {
			d := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
			dateKey := d.Format("2006-01-02")
			jadwalMap[dateKey] = calculation.Tiered.CalculateCity(city, d)
		}

		return jadwalMap
	})
	return cityResult(city, maps.Clone(days), method, "tiered"), nil
}

// GetJadwalHariIni mengembalikan waktu lokal yang dipakai untuk menentukan tanggal dan masa cache.
func GetJadwalHariIni(cityID string, method calculation.Method) (*model.JadwalResult, time.Time, error) {
	city := GetCityByID(cityID)
	if city == nil {
		return nil, time.Time{}, fmt.Errorf("kota dengan ID %q tidak ditemukan", cityID)
	}
	now := LocalTime(time.Now(), config.TimezoneOffset[city.Timezone])
	result, err := cityDay(city, now, method)
	return result, now, err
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

	if method == Static || method == Auto {
		return nil, errors.New("static dan auto hanya tersedia untuk jadwal berdasarkan ID kota")
	}
	jadwal := method.Calculate(lat, lng, elev, tz, date)

	return &model.JadwalResult{
		Meta:      model.ScheduleMeta{Method: string(method), Source: "tiered", Zone: fmt.Sprintf("UTC%+g", tz), Elevation: elev},
		ID:        "koordinat",
		Lokasi:    fmt.Sprintf("Lat: %.4f, Lng: %.4f", lat, lng),
		Provinsi:  "N/A",
		Koordinat: model.Koordinat{Lat: lat, Lng: lng},
		Jadwal:    jadwal,
	}, nil
}
