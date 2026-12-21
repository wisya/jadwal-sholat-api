// Command parity exports offline cross-platform samples including Jakarta aliases.
package main

import (
	"encoding/csv"
	"log"
	"os"
	"time"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/service"
)

func main() {
	if err := service.InitCities(data.CitiesJSON); err != nil {
		log.Fatal(err)
	}
	w := csv.NewWriter(os.Stdout)
	write := func(fields ...string) {
		if err := w.Write(fields); err != nil {
			log.Fatal(err)
		}
	}
	write("id", "lokasi", "tanggal", "imsak", "subuh", "terbit", "dhuha", "dzuhur", "ashar", "maghrib", "isya")
	for _, day := range []string{"2025-01-01", "2026-06-21", "2026-12-31", "2027-01-01", "2028-02-28", "2028-02-29", "2028-03-01", "2029-01-01", "2029-12-31"} {
		d, err := time.Parse(time.DateOnly, day)
		if err != nil {
			log.Fatal(err)
		}
		for _, c := range service.GetAllCities() {
			j := calculation.Tiered.CalculateCity(service.GetCityByID(c.ID), d)
			write(c.ID, c.Lokasi, day, j.Imsak, j.Subuh, j.Terbit, j.Dhuha, j.Dzuhur, j.Ashar, j.Maghrib, j.Isya)
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		log.Fatal(err)
	}
}
