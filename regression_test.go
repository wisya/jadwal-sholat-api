//go:build regression

package main

import (
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/model"
	"github.com/wisya/jadwal-sholat-api/internal/service"
)

func labels(j model.Jadwal) [8]string {
	return [8]string{j.Imsak, j.Subuh, j.Terbit, j.Dhuha, j.Dzuhur, j.Ashar, j.Maghrib, j.Isya}
}

// Batas jumlah selisih berdasarkan audit arsip yang disertakan, urutan sesuai labels.
var mismatchLimits = map[int][8]int{
	2026: {3876, 3876, 3926, 4136, 3538, 3984, 3950, 3869},
	2027: {2382, 2382, 2263, 3261, 2072, 2253, 2475, 2429},
	2028: {3254, 3254, 3180, 4528, 3085, 3327, 3389, 3367},
	2029: {3827, 3827, 3858, 5155, 3724, 4059, 3956, 3894},
}

func TestAnnualRegression(t *testing.T) {
	if err := service.InitCities(data.CitiesJSON); err != nil {
		t.Fatal(err)
	}
	year := 2026
	if raw := os.Getenv("SIHAT_YEAR"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1900 || n > 9999 {
			t.Fatal("Invalid SIHAT_YEAR")
		}
		year = n
	}
	total, exact := 0, 0
	var byEvent [8]int
	var byDelta [5]int
	for _, c := range service.GetAllCities() {
		if c.ID >= "3171" && c.ID <= "3175" {
			continue
		}
		for m := 1; m <= 12; m++ {
			first := time.Date(year, time.Month(m), 1, 0, 0, 0, 0, time.UTC)
			res, err := service.GetJadwalBulanan(c.ID, first.Format("2006-01"), service.Static)
			if err != nil {
				t.Fatal(c.ID, err)
			}
			ref := res.Jadwal.(map[string]model.Jadwal)
			for d := first; d.Month() == first.Month(); d = d.AddDate(0, 0, 1) {
				j, ok := ref[d.Format(time.DateOnly)]
				if !ok {
					t.Fatal(c.ID, d)
				}
				expected := labels(j)
				for k, actual := range labels(calculation.Default.CalculateCity(service.GetCityByID(c.ID), d)) {
					total++
					if actual == expected[k] {
						exact++
						continue
					}
					a, e := time.Parse("15:04", actual)
					b, f := time.Parse("15:04", expected[k])
					limit := time.Minute
					if c.ID == "2192" {
						limit = 4 * time.Minute
					}
					if e != nil || f != nil || a.Sub(b).Abs() > limit {
						t.Fatalf("%s %s #%d %s vs %s", c.ID, d, k, actual, expected[k])
					}
					byEvent[k]++
					byDelta[a.Sub(b).Abs()/time.Minute]++
				}
			}
		}
	}
	days := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC).YearDay()
	t.Logf("mismatches by event %v, by minutes %v", byEvent, byDelta)
	t.Logf("%d: %d/%d exact", year, exact, total)
	if total != 517*days*8 {
		t.Fatalf("jumlah waktu %d", total)
	}
	if limits, ok := mismatchLimits[year]; ok {
		for i, maxCount := range limits {
			if byEvent[i] > maxCount {
				t.Errorf("%d event %d: %d mismatches, limit %d", year, i, byEvent[i], maxCount)
			}
		}
		if exact*365 < 1478485*days {
			t.Logf("Di bawah acuan 2026: %.4f%% sama persis", 100*float64(exact)/float64(total))
		}
	} else if exact*365 < 1478485*days {
		t.Fatalf("%d/%d cocok", exact, total)
	}
}
