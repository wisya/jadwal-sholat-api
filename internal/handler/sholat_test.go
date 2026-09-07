package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wisya/jadwal-sholat-api/internal/model"
	"github.com/wisya/jadwal-sholat-api/internal/service"
)

func init() {
	sampleCitiesJSON := []byte(`[
  {
    "id": "3171",
    "lokasi": "KOTA JAKARTA PUSAT",
    "provinsi": "DKI JAKARTA",
    "lat": -6.1862,
    "lng": 106.8340,
    "elevation": 8.0,
    "timezone": "Asia/Jakarta"
  }
]`)
	_ = service.InitCities(sampleCitiesJSON)
}

func TestGetInfoHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/sholat", nil)
	w := httptest.NewRecorder()

	GetInfo(w, req)

	res := w.Result()
	if res.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200 OK, got %d", res.StatusCode)
	}

	var apiResp model.APIResponse
	if err := json.NewDecoder(res.Body).Decode(&apiResp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	if !apiResp.Status {
		t.Errorf("Expected status true, got false")
	}
}

func TestGetJadwalByKoordinatValidation(t *testing.T) {
	tests := []struct {
		url          string
		expectedCode int
	}{
		{"/api/v1/sholat/jadwal/koordinat", http.StatusBadRequest},
		{"/api/v1/sholat/jadwal/koordinat?lat=invalid&lng=106", http.StatusBadRequest},
		{"/api/v1/sholat/jadwal/koordinat?lat=100&lng=106", http.StatusBadRequest},
		{"/api/v1/sholat/jadwal/koordinat?lat=-6.18&lng=200", http.StatusBadRequest},
		{"/api/v1/sholat/jadwal/koordinat?lat=-6.18&lng=106.83&elev=10000", http.StatusBadRequest},
		{"/api/v1/sholat/jadwal/koordinat?lat=-6.18&lng=106.83&elev=8", http.StatusOK},
	}

	for _, tt := range tests {
		req := httptest.NewRequest(http.MethodGet, tt.url, nil)
		w := httptest.NewRecorder()

		GetJadwalByKoordinat(w, req)

		if w.Code != tt.expectedCode {
			t.Errorf("For URL %s, expected code %d, got %d", tt.url, tt.expectedCode, w.Code)
		}
	}
}
