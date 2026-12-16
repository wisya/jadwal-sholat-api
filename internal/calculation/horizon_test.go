//go:build audit

package calculation

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/config"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

// Hipotesis alternatif memakai posisi Matahari pada perkiraan waktu kejadian.
// Jam lokal diubah ke UTC sebelum menghitung ulang deklinasi dan perata waktu.
func eventMinutes(lat, lng, elevation, zone float64, date time.Time, dip float64, iterations int) [8]int {
	jd := ToJulianDay(date.Year(), int(date.Month()), float64(date.Day()))
	angle := -0.8333 - dip*math.Sqrt(math.Max(0, elevation))
	var hours [8]float64
	for pass := 0; pass <= iterations; pass++ {
		for i := 1; i < len(hours); i++ {
			epoch := jd
			if pass > 0 {
				epoch += (hours[i] - zone) / 24
			}
			sun := CalcSunPosition(epoch)
			noon := 12 + zone - lng/15 - sun.EquationOfTime/60
			dec := sun.Declination
			switch i {
			case 1:
				hours[i] = noon - hourAngle(lat, dec, config.Kemenag.FajrAngle)
			case 2:
				hours[i] = noon - hourAngle(lat, dec, angle)
			case 3:
				hours[i] = noon - hourAngle(lat, dec, config.Kemenag.DhuhaAngle)
			case 4:
				hours[i] = noon
			case 5:
				hours[i] = noon + hourAngle(lat, dec, asharAltitude(lat, dec))
			case 6:
				hours[i] = noon + hourAngle(lat, dec, angle)
			case 7:
				hours[i] = noon + hourAngle(lat, dec, config.Kemenag.IshaAngle)
			}
		}
	}
	hours[0] = hours[1] - config.Kemenag.ImsakBeforeFajr/60
	var out [8]int
	for i, h := range hours {
		out[i] = int(math.Ceil(h*60)) + 2
	}
	out[2] = int(math.Floor(hours[2]*60)) - 2
	out[4]++
	return out
}

func TestHorizon(t *testing.T) {
	var rows []struct {
		ID       string
		Lat, Lng float64
		Data     map[string]model.Jadwal
	}
	raw, err := os.ReadFile(os.Getenv("SIHAT_SAMPLE"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	var cities []model.City
	if err = json.Unmarshal(data.CitiesJSON, &cities); err != nil {
		t.Fatal(err)
	}
	index := map[string]model.City{}
	for _, c := range cities {
		index[c.ID] = c
	}
	minutes := func(j model.Jadwal) [8]int {
		var out [8]int
		for i, s := range []string{j.Imsak, j.Subuh, j.Terbit, j.Dhuha, j.Dzuhur, j.Ashar, j.Maghrib, j.Isya} {
			tm, err := time.Parse("15:04", s)
			if err != nil {
				t.Fatal(err)
			}
			out[i] = tm.Hour()*60 + tm.Minute()
		}
		return out
	}
	if len(rows) == 0 {
		t.Fatal("empty sample")
	}
	for _, v := range []struct {
		name   string
		dip    float64
		passes int
	}{
		{"production", 0, 0},
		{"local-mixed", .0347, 0},
		{"sihat-mixed", .0347, 0},
		{"sea", 0, 0},
		{"dip1.76", 1.76 / 60, 0},
		{"dip1.93", 1.93 / 60, 0},
		{"local-event", .0347, 1},
		{"event", .0347, 1},
		{"event2", .0347, 2},
		{"event1.76", 1.76 / 60, 1},
		{"event1.93", 1.93 / 60, 1},
		{"event-sea", 0, 1},
		{"tiered", 0, 1},
	} {
		var errors [8]int
		var count, total, exact int
		for _, r := range rows {
			c, ok := index[r.ID]
			if !ok || len(r.Data) == 0 || r.Lat < -12 || r.Lat > 7 || r.Lng < 94 || r.Lng > 142 {
				t.Fatal(r.ID)
			}
			zone := config.TimezoneOffset[c.Timezone]
			for day, j := range r.Data {
				d, err := time.Parse(time.DateOnly, day)
				if err != nil {
					t.Fatal(err)
				}
				want := minutes(j)
				got := eventMinutes(r.Lat, r.Lng, c.Elevation, zone, d, v.dip, v.passes)
				switch v.name {
				case "local-event":
					got = eventMinutes(c.Lat, c.Lng, c.Elevation, zone, d, v.dip, v.passes)
					if got != minutes(Mixed.Calculate(c.Lat, c.Lng, c.Elevation, zone, d)) {
						t.Fatalf("mixed implementation mismatch %s %s", r.ID, day)
					}
				case "tiered":
					got = minutes(Tiered.Calculate(c.Lat, c.Lng, c.Elevation, zone, d))
				case "production":
					got = minutes(CalculatePrayerTimes(c.Lat, c.Lng, c.Elevation, zone, d))
				case "local-mixed":
					got = minutes(simulate(c.Lat, c.Lng, c.Elevation, zone, d, "mixed"))
				case "sihat-mixed":
					if got != minutes(simulate(r.Lat, r.Lng, c.Elevation, zone, d, "mixed")) {
						t.Fatalf("mixed mismatch %s %s", r.ID, day)
					}
				}
				count++
				for i, n := range got {
					diff := int(math.Abs(float64(n - want[i])))
					errors[i] += diff
					total += diff
					if diff == 0 {
						exact++
					}
				}
			}
		}
		fmt.Printf("%s %d", v.name, count)
		for _, n := range errors {
			fmt.Printf(" %.3f", float64(n)/float64(count))
		}
		fmt.Printf(" MAE %.4f exact %.2f%%\n", float64(total)/float64(count*8), 100*float64(exact)/float64(count*8))
	}
}
