package service

import (
	"testing"
)

var sampleCitiesJSON = []byte(`[
  {
    "id": "3171",
    "lokasi": "KOTA JAKARTA PUSAT",
    "provinsi": "DKI JAKARTA",
    "lat": -6.1862,
    "lng": 106.8340,
    "elevation": 8.0,
    "timezone": "Asia/Jakarta"
  },
  {
    "id": "3273",
    "lokasi": "KOTA BANDUNG",
    "provinsi": "JAWA BARAT",
    "lat": -6.9218,
    "lng": 107.6062,
    "elevation": 710.0,
    "timezone": "Asia/Jakarta"
  }
]`)

func TestInitAndGetCities(t *testing.T) {
	err := InitCities(sampleCitiesJSON)
	if err != nil {
		t.Fatalf("InitCities failed: %v", err)
	}

	cities := GetAllCities()
	if len(cities) < 2 {
		t.Errorf("Expected at least 2 cities, got %d", len(cities))
	}

	city := GetCityByID("3171")
	if city == nil || city.Lokasi != "KOTA JAKARTA PUSAT" {
		t.Errorf("GetCityByID 3171 failed, got %+v", city)
	}

	searchResults := SearchCities("bandung")
	if len(searchResults) != 1 || searchResults[0].ID != "3273" {
		t.Errorf("SearchCities 'bandung' failed, got %+v", searchResults)
	}
}
