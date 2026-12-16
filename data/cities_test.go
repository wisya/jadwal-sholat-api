package data_test

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"regexp"
	"strconv"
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
	if len(cities) != 522 {
		t.Fatalf("got %d regions, want 522", len(cities))
	}
	ids := map[string]bool{}
	provinces := map[string]bool{}
	validID := regexp.MustCompile("^[0-9]{4}$")
	extra := map[string]string{
		"2191": "PULAU TAMBELAN KAB. BINTAN", "2192": "PEKAJANG KAB. LINGGA",
		"2193": "PULAU SERASAN KAB. NATUNA", "2194": "PULAU MIDAI KAB. NATUNA",
		"2195": "PULAU LAUT KAB. NATUNA", "3191": "KOTA JAKARTA",
		"8291": "KOTA SOFIFI", "9191": "KAB. YAPEN WAROPEN",
	}
	towns := 0
	for _, c := range cities {
		if !validID.MatchString(c.ID) || ids[c.ID] {
			t.Fatalf("invalid or duplicate ID %q", c.ID)
		}
		ids[c.ID] = true
		provinces[c.Provinsi] = true
		name, added := extra[c.ID]
		if added {
			if c.Lokasi != name {
				t.Errorf("wrong SIHAT location for %s", c.ID)
			}
			delete(extra, c.ID)
		} else if strings.HasPrefix(c.Lokasi, "KOTA ") {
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
	if len(extra) != 0 || towns != 98 || len(provinces) != 34 {
		t.Errorf("got %d cities and %d provinces", towns, len(provinces))
	}
}

func TestSIHATMapping(t *testing.T) {
	f, err := os.Open("../docs/pemetaan-sihat.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var cities []model.City
	if err = json.Unmarshal(data.CitiesJSON, &cities); err != nil {
		t.Fatal(err)
	}
	byName := map[string]model.City{}
	for _, c := range cities {
		byName[c.Lokasi] = c
	}
	jakarta := byName["KOTA JAKARTA"]
	matched := 0
	for _, r := range rows[1:] {
		name := r[3]
		if name == "" {
			c := byName[r[1]]
			if c.ID != r[0] || c.Lat != jakarta.Lat || c.Lng != jakarta.Lng || c.Elevation != jakarta.Elevation {
				t.Errorf("Jakarta mismatch %s", r[0])
			}
			continue
		}
		c := byName[name]
		lat, err := strconv.ParseFloat(r[5], 64)
		if err != nil {
			t.Fatal(err)
		}
		lng, err := strconv.ParseFloat(r[6], 64)
		if err != nil {
			t.Fatal(err)
		}
		if c.Lat != lat || c.Lng != lng || c.Provinsi != r[4] || (r[0] != "" && c.ID != r[0]) {
			t.Errorf("mismatch %s", name)
		}
		if r[1] != "" && r[1] != name && c.Alias != r[1] {
			t.Errorf("missing alias %s", r[1])
		}
		matched++
	}
	if matched != 517 || len(byName) != 522 {
		t.Fatalf("locations %d, SIHAT %d", len(byName), matched)
	}
}

func TestElevationSamples(t *testing.T) {
	f, err := os.Open("../docs/elevasi-glo30.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	var cities []struct {
		ID        string
		Lat, Lng  float64
		Elevation *float64
	}
	if err = json.Unmarshal(data.CitiesJSON, &cities); err != nil {
		t.Fatal(err)
	}
	if len(rows) != len(cities)+1 {
		t.Fatal("incomplete elevation data")
	}
	for i, c := range cities {
		row := rows[i+1]
		if row[0] != c.ID || c.Elevation == nil {
			t.Fatalf("missing sample for %s", c.ID)
		}
		for col, want := range map[int]float64{2: c.Lat, 3: c.Lng, 5: *c.Elevation} {
			value, err := strconv.ParseFloat(row[col], 64)
			if err != nil || value != want {
				t.Errorf("%s: mismatch in column %s", c.ID, rows[0][col])
			}
		}
	}
}
