package calculation

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/config"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

func TestTieredCityHorizons(t *testing.T) {
	var cities []model.City
	if err := json.Unmarshal(data.CitiesJSON, &cities); err != nil {
		t.Fatal(err)
	}
	// Nilai pembanding memilih kelompok sudut lain pada endpoint koordinat.
	profiles := map[string]float64{"1203": 0, "1307": 0, "1376": 0, "3271": 500, "5313": 500}
	date := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, city := range cities {
		zone := config.TimezoneOffset[city.Timezone]
		for _, method := range []Method{Default, Mixed, Tiered} {
			got := method.CalculateCity(&city, date)
			want := method.Calculate(city.Lat, city.Lng, city.Elevation, zone, date)
			if e, ok := profiles[city.ID]; ok && method == Tiered {
				ref := Tiered.Calculate(city.Lat, city.Lng, e, zone, date)
				if ref.Terbit == want.Terbit || ref.Maghrib == want.Maghrib {
					t.Fatalf("profil tidak berbeda: %s", city.ID)
				}
				want.Terbit, want.Maghrib = ref.Terbit, ref.Maghrib
				delete(profiles, city.ID)
			}
			if got != want {
				t.Errorf("%s %s: got %+v, want %+v", city.ID, method, got, want)
			}
		}
	}
	if len(profiles) != 0 {
		t.Fatalf("ID tidak diuji: %v", profiles)
	}
}
