package data_test

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/config"
	"github.com/wisya/jadwal-sholat-api/internal/model"
)

func TestCityCoverage(t *testing.T) {
	var cities []model.City
	if err := json.Unmarshal(data.CitiesJSON, &cities); err != nil {
		t.Fatal(err)
	}
	if len(cities) != 514 {
		t.Fatalf("got %d regions, want 514", len(cities))
	}
	ids := map[string]bool{}
	provinces := map[string]bool{}
	validID := regexp.MustCompile("^[0-9]{4}$")
	towns := 0
	for _, c := range cities {
		if !validID.MatchString(c.ID) || ids[c.ID] {
			t.Fatalf("invalid or duplicate ID %q", c.ID)
		}
		ids[c.ID] = true
		provinces[c.Provinsi] = true
		if strings.HasPrefix(c.Lokasi, "KOTA ") {
			towns++
		} else if !strings.HasPrefix(c.Lokasi, "KAB. ") {
			t.Errorf("invalid name %q", c.Lokasi)
		}
		if c.Provinsi == "" || c.Lat < -11.5 || c.Lat > 6.5 || c.Lng < 94 || c.Lng > 141.1 || c.Elevation < -100 || c.Elevation > 4900 {
			t.Errorf("invalid location %+v", c)
		}
		var offset float64 = 7
		switch c.ID[:2] {
		case "51", "52", "53", "63", "64", "65", "71", "72", "73", "74", "75", "76":
			offset = 8
		case "81", "82", "91", "92", "93", "94", "95", "96":
			offset = 9
		}
		if config.TimezoneOffset[c.Timezone] != offset {
			t.Errorf("%s: unexpected zone %s", c.ID, c.Timezone)
		}
	}
	if towns != 98 || len(provinces) != 38 {
		t.Errorf("got %d cities and %d provinces", towns, len(provinces))
	}
}
