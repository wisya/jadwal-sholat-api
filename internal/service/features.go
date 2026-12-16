package service

import (
	"fmt"
	"math"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/config"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

func ScheduleRange(id, start, end string, method calculation.Method) (*model.JadwalResult, error) {
	a, e := time.Parse(time.DateOnly, start)
	b, f := time.Parse(time.DateOnly, end)
	if e != nil || f != nil || a.Year() < 1 || b.Before(a) || b.After(a.AddDate(0, 0, 365)) {
		return nil, fmt.Errorf("%w: start dan end YYYY-MM-DD berurutan, maksimal 366 hari", ErrInvalidPeriod)
	}
	days := make(map[string]model.Jadwal)
	months := map[string]string{}
	source := ""
	for d := a; !d.After(b); d = time.Date(d.Year(), d.Month()+1, 1, 0, 0, 0, 0, time.UTC) {
		month := d.Format("2006-01")
		res, err := GetJadwalBulanan(id, month, method)
		if err != nil {
			return nil, err
		}
		months[month] = res.Meta.Source
		if source == "" {
			source = res.Meta.Source
		} else if source != res.Meta.Source {
			source = "gabungan"
		}
		for date, j := range res.Jadwal.(map[string]model.Jadwal) {
			if date >= start && date <= end {
				days[date] = j
			}
		}
	}
	result := cityResult(GetCityByID(id), days, method, source)
	if source == "gabungan" {
		result.Meta.Months = months
	}
	return result, nil
}

type Upcoming struct {
	ID      string             `json:"id"`
	Prayer  string             `json:"sholat"`
	At      time.Time          `json:"waktu"`
	Seconds int64              `json:"detik_lagi"`
	Meta    model.ScheduleMeta `json:"meta"`
}

func NextPrayer(id string, now time.Time, method calculation.Method) (Upcoming, error) {
	c := GetCityByID(id)
	if c == nil {
		return Upcoming{}, fmt.Errorf("kota %q tidak ditemukan", id)
	}
	now = LocalTime(now, config.TimezoneOffset[c.Timezone])
	for offset := 0; offset <= 1; offset++ {
		day := now.AddDate(0, 0, offset)
		res, err := cityDay(c, day, method)
		if err != nil {
			return Upcoming{}, err
		}
		j := res.Jadwal.(model.Jadwal)
		for _, p := range [][2]string{{"subuh", j.Subuh}, {"dzuhur", j.Dzuhur}, {"ashar", j.Ashar}, {"maghrib", j.Maghrib}, {"isya", j.Isya}} {
			clock, err := time.Parse("15:04", p[1])
			if err != nil {
				return Upcoming{}, ErrStaticArchive
			}
			at := time.Date(day.Year(), day.Month(), day.Day(), clock.Hour(), clock.Minute(), 0, 0, day.Location())
			if at.After(now) {
				return Upcoming{id, p[0], at, int64(math.Ceil(at.Sub(now).Seconds())), res.Meta}, nil
			}
		}
	}
	return Upcoming{}, ErrStaticArchive
}

const rad = math.Pi / 180

// Haversine terhadap titik referensi, bukan batas administratif.
func NearestCity(lat, lng float64) (*model.City, float64) {
	var best *model.City
	minA := math.Inf(1)
	for i := range cities {
		c := &cities[i]
		if c.ID >= "3171" && c.ID <= "3175" {
			continue
		}
		x, y := math.Sin((lat-c.Lat)*rad/2), math.Sin((lng-c.Lng)*rad/2)
		a := x*x + math.Cos(lat*rad)*math.Cos(c.Lat*rad)*y*y
		if a < minA {
			minA = a
			best = c
		}
	}
	return best, 12742 * math.Asin(math.Sqrt(min(1, minA)))
}

func QiblaBearing(lat, lng float64) (float64, bool) {
	const kaaba = 21.4225 * rad
	delta := (39.8262 - lng) * rad
	y := math.Sin(delta) * math.Cos(kaaba)
	x := math.Cos(lat*rad)*math.Sin(kaaba) - math.Sin(lat*rad)*math.Cos(kaaba)*math.Cos(delta)
	return math.Mod(math.Atan2(y, x)/rad+360, 360), math.Hypot(x, y) > 1e-12 && math.Abs(lat) < 90
}

// Kalender Islam sipil tabular, epoch 16 Juli 622 Julian, siklus 30 tahun.
func CivilHijri(date time.Time) (string, bool) {
	n := (date.Unix() / 86400) + 2440588 - 1948440
	if n < 0 {
		return "", false
	}
	year := n/10631*30 + 1
	n %= 10631
	for {
		length := int64(354)
		if (11*year+14)%30 < 11 {
			length++
		}
		if n < length {
			break
		}
		n -= length
		year++
	}
	month := 1
	for month < 12 {
		length := int64(29 + month%2)
		if n < length {
			break
		}
		n -= length
		month++
	}
	return fmt.Sprintf("%04d-%02d-%02d", year, month, n+1), true
}
