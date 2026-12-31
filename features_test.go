package main

import (
	"encoding/json"
	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/service"
	"net/http/httptest"
	"testing"
	"time"
)

func TestFeatures(t *testing.T) {
	if err := service.InitCities(data.CitiesJSON); err != nil {
		t.Fatal(err)
	}
	mux := routes()
	get := func(path string, code int) map[string]any {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/sholat/"+path, nil))
		var res struct{ Data map[string]any }
		if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil || w.Code != code {
			t.Fatalf("%s: %d %v", path, w.Code, err)
		}
		return res.Data
	}
	for path, want := range map[string]int{
		"jadwal/3273/2028":                            366,
		"jadwal/3273/2027?method=static":              365,
		"jadwal/3171/2028?method=static":              366,
		"jadwal/3273/2029?method=static":              365,
		"jadwal/3273/2026?method=static":              365,
		"jadwal/3273?start=2028-02-28&end=2028-03-01": 3,
	} {
		if len(get(path, 200)["jadwal"].(map[string]any)) != want {
			t.Fatal(path)
		}
	}
	res := get("jadwal/1101?start=2025-06-30&end=2025-07-01&method=auto", 200)
	sources := res["meta"].(map[string]any)["sumber_bulanan"].(map[string]any)
	if sources["2025-06"] != "static" || sources["2025-07"] != "tiered" {
		t.Fatal(sources)
	}
	get("jadwal/1101/2025?method=static", 404)
	get("jadwal/1101?start=2026-01-01&end=2027-01-02", 400)
	get("jadwal/1101?start=2026-04-01&end=2026-03-01", 400)
	get("jadwal/1101", 400)
	get("kiblat?lat=NaN&lng=106", 400)
	if v := get("kiblat?lat=-6.2&lng=106.8", 200)["azimut_derajat"].(float64); v < 294 || v > 296 {
		t.Fatal(v)
	}
	if v := get("kota/terdekat?lat=-6.9215833&lng=107.6059972", 200)["id"]; v != "3273" {
		t.Fatal(v)
	}
	if v := get("hijriah/2024-07-08", 200)["hijriah"]; v != "1446-01-02" {
		t.Fatal(v)
	}
	if v := get("hijriah/2019-06-04?koreksi=-1", 200); v["hijriah"] != "1440-09-29" || v["masehi"] != "2019-06-04" {
		t.Fatal(v)
	}
	get("hijriah/2019-06-04?koreksi=3", 400)
	get("next/3273", 200)
	now := time.Date(2026, 12, 31, 16, 0, 0, 0, time.UTC)
	next, err := service.NextPrayer("3273", now, service.Auto)
	wantSource := "tiered"
	if _, staticErr := service.GetJadwalHarian("3273", "2027-01-01", service.Static); staticErr == nil {
		wantSource = "static"
	}
	if err != nil || next.Prayer != "subuh" || next.At.Year() != 2027 || next.Meta.Source != wantSource {
		t.Fatal(next, err)
	}
}
