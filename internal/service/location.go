package service

import (
	"encoding/json"
	"strings"
	"sync"

	"github.com/wisya/jadwal-sholat-api/internal/model"
)

var (
	cities         []model.City
	cityMap        map[string]*model.City // index by ID untuk O(1) lookup
	allCitiesShort []model.CityShort      // cached slice untuk response cepat
	searchNames    []string
	citiesOnce     sync.Once
)

// InitCities menginisialisasi data kota dari JSON bytes.
// Dipanggil sekali saat startup dari main.go.
func InitCities(jsonData []byte) error {
	var err error
	citiesOnce.Do(func() {
		err = json.Unmarshal(jsonData, &cities)
		if err != nil {
			return
		}
		// Buat index map untuk lookup O(1) dan pre-cache CityShort slice
		cityMap = make(map[string]*model.City, len(cities))
		allCitiesShort = make([]model.CityShort, len(cities))
		searchNames = make([]string, len(cities))
		for i := range cities {
			searchNames[i] = strings.ToUpper(cities[i].Lokasi)
			if cities[i].Alias != "" {
				searchNames[i] += "\x00" + strings.ToUpper(cities[i].Alias)
			}
			cityMap[cities[i].ID] = &cities[i]
			allCitiesShort[i] = model.CityShort{ID: cities[i].ID, Lokasi: cities[i].Lokasi}
		}
	})
	return err
}

// GetAllCities mengembalikan daftar semua kota (hanya ID dan nama).
func GetAllCities() []model.CityShort {
	return allCitiesShort
}

// GetCityByID mencari kota berdasarkan ID. Mengembalikan nil jika tidak ketemu.
func GetCityByID(id string) *model.City {
	return cityMap[id]
}

// SearchCities mencari kota berdasarkan keyword (case-insensitive, partial match).
func SearchCities(keyword string) []model.CityShort {
	q := strings.ToUpper(strings.TrimSpace(keyword))
	var result []model.CityShort
	for i, name := range searchNames {
		if strings.Contains(name, q) {
			result = append(result, allCitiesShort[i])
		}
	}
	return result
}
