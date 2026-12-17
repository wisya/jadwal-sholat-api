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

// Gunakan arsip lokal 2026 sebagai pembanding tetap tanpa jaringan di CI.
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
				}
			}
		}
	}
	days := time.Date(year, 12, 31, 0, 0, 0, 0, time.UTC).YearDay()
	t.Logf("%d: %d/%d exact", year, exact, total)
	if total != 517*days*8 || exact*365 < 1478485*days {
		t.Fatalf("%d/%d cocok", exact, total)
	}
}
