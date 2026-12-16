//go:build audit

package calculation

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/config"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

func TestVariants(t *testing.T) {
	var cities []model.City
	var archive []struct {
		Provinsi, Kota string
		Data           map[string]model.Jadwal
	}
	read := func(path string, dst any) {
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if path == os.Getenv("AUDIT_ARCHIVE") && fmt.Sprintf("%x", sha256.Sum256(b)) != "ce6501d2aa3d6ba566df9c224a9726fef259a5b4a88cc9212fbd31d5df133e16" {
			t.Fatal("checksum arsip berbeda")
		}
		if err = json.Unmarshal(b, dst); err != nil {
			t.Fatal(err)
		}
	}
	read("../../data/cities.json", &cities)
	read(os.Getenv("AUDIT_ARCHIVE"), &archive)
	refs := map[string]map[string]model.Jadwal{}
	for _, r := range archive {
		refs[r.Provinsi+"/"+r.Kota] = r.Data
	}
	fields := func(j model.Jadwal) [8]string {
		return [8]string{j.Imsak, j.Subuh, j.Terbit, j.Dhuha, j.Dzuhur, j.Ashar, j.Maghrib, j.Isya}
	}
	minute := func(s string) int {
		if len(s) != 5 || s[2] != ':' {
			t.Fatal(s)
		}
		parsed, err := time.Parse("15:04", s)
		if err != nil {
			t.Fatal(err)
		}
		return parsed.Hour()*60 + parsed.Minute()
	}
	type stats struct {
		count  int
		errors [8]int
		early  [8]int
	}
	modes := []string{"base", "ceil", "nearest", "extra", "both", "sea", "mixed", "twilight"}
	groups := map[string]*stats{}
	for _, city := range cities {
		ref := refs[city.Provinsi+"/"+city.Lokasi]
		group := "low"
		if city.Elevation >= 1000 {
			group = "high"
		} else if city.Elevation >= 500 {
			group = "mid"
		}
		if city.ID == "9405" {
			ref = refs["PAPUA/KAB. PUNCAK"]
			group = "puncak"
		}
		if ref == nil {
			continue
		}
		offset := config.TimezoneOffset[city.Timezone]
		for day := 1; day <= 365; day++ {
			d := time.Date(2026, 1, day, 0, 0, 0, 0, time.UTC)
			want := fields(ref[d.Format(time.DateOnly)])
			for _, mode := range modes {
				got := simulate(city.Lat, city.Lng, city.Elevation, offset, d, mode)
				if mode == "base" && got != CalculatePrayerTimes(city.Lat, city.Lng, city.Elevation, offset, d) {
					t.Fatal("baseline mismatch")
				}
				labels := []string{group}
				if group != "puncak" {
					labels = append(labels, "all")
				}
				for _, label := range labels {
					key := label + "/" + mode
					if groups[key] == nil {
						groups[key] = new(stats)
					}
					s := groups[key]
					s.count++
					for i, v := range fields(got) {
						delta := minute(v) - minute(want[i])
						if delta < 0 {
							s.early[i]++
							delta = -delta
						}
						s.errors[i] += delta
					}
				}
			}
		}
	}
	for _, label := range []string{"all", "low", "mid", "high", "puncak"} {
		for _, mode := range modes {
			s := groups[label+"/"+mode]
			fmt.Print(label, " ", mode, " ", s.count/365)
			for _, v := range s.errors {
				fmt.Printf(" %.2f", float64(v)/float64(s.count))
			}
			fmt.Printf(" earlyDzuhur %.2f%%\n", 100*float64(s.early[4])/float64(s.count))
		}
	}
}

// Salinan untuk simulasi. Uji kesetaraan mode base menjaga konsistensi dengan API.
func simulate(lat, lng, elevation, timezone float64, date time.Time, mode string) model.Jadwal {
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
	if mode == "sea" {
		elevation = 0
	}
	elevCorr := 0.0347 * math.Sqrt(math.Max(0, elevation))
	sunriseAngle := -(0.8333 + elevCorr)
	sunHourAngle := hourAngle(lat, dec, sunriseAngle)

	// 5) Hitung masing-masing waktu
	subuh := dzuhur - hourAngle(lat, dec, p.FajrAngle)
	terbit := dzuhur - sunHourAngle
	dhuha := dzuhur - hourAngle(lat, dec, p.DhuhaAngle)
	ashar := dzuhur + hourAngle(lat, dec, asharAltitude(lat, dec))
	maghrib := dzuhur + sunHourAngle
	isya := dzuhur + hourAngle(lat, dec, p.IshaAngle)

	// 6) Terapkan ihtiyati
	ih := p.Ihtiyati / 60.0

	dayName := config.NamaHari[date.Weekday()]
	tanggal := fmt.Sprintf("%s, %02d/%02d/%04d", dayName, day, month, year)

	preserveSunrise := mode == "mixed" || mode == "twilight"
	if preserveSunrise {
		if mode == "twilight" {
			subuh = dzuhur - hourAngle(lat, dec, p.FajrAngle-elevCorr)
			isya = dzuhur + hourAngle(lat, dec, p.IshaAngle-elevCorr)
		}
		mode = "both"
	}
	if mode == "extra" || mode == "both" {
		dzuhur += 1.0 / 60
	}
	roundTime := func(h float64) string {
		if preserveSunrise && h == terbit-ih {
			return formatTime(h)
		}
		if mode == "ceil" || mode == "both" {
			return minuteLabels[int(math.Ceil(h*60))%1440]
		}
		if mode == "nearest" {
			return minuteLabels[int(math.Round(h*60))%1440]
		}
		return formatTime(h)
	}
	return model.Jadwal{
		Tanggal: tanggal,
		Imsak:   roundTime(subuh - p.ImsakBeforeFajr/60.0 + ih),
		Subuh:   roundTime(subuh + ih),
		Terbit:  roundTime(terbit - ih), // Terbit dikurangi ihtiyati
		Dhuha:   roundTime(dhuha + ih),
		Dzuhur:  roundTime(dzuhur + ih),
		Ashar:   roundTime(ashar + ih),
		Maghrib: roundTime(maghrib + ih),
		Isya:    roundTime(isya + ih),
	}
}
