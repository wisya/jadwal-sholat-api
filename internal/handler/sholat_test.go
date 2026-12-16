package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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
		{"/?lat=NaN&lng=106", 400}, {"/?lat=0&lng=NaN", 400}, {"/?lat=0&lng=106&elev=NaN", 400}, {"/?lat=0&lng=106&tz=unknown", 400},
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

func TestLocalDateAndCache(t *testing.T) {
	now := time.Date(2026, 12, 31, 16, 55, 0, 0, time.UTC)
	for _, tc := range []struct {
		offset      float64
		date, cache string
	}{
		{7, "2026-12-31", "public, max-age=300"},
		{8, "2027-01-01", "public, max-age=3600"},
		{9, "2027-01-01", "public, max-age=3600"},
	} {
		local := service.LocalTime(now, tc.offset)
		if local.Format(time.DateOnly) != tc.date || todayCacheControl(local) != tc.cache {
			t.Errorf("local=%v cache=%s", local, todayCacheControl(local))
		}
	}
}

func TestJadwalPeriod(t *testing.T) {
	for _, tc := range []struct {
		id, period string
		status     int
	}{
		{"3171", "2026-02-29", 400}, {"3171", "2026-13", 400}, {"3171", "2028-02-29", 200}, {"unknown", "2026-02", 404},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.SetPathValue("id", tc.id)
		r.SetPathValue("period", tc.period)
		w := httptest.NewRecorder()
		GetJadwal(w, r)
		if w.Code != tc.status {
			t.Errorf("%s/%s: got %d, want %d", tc.id, tc.period, w.Code, tc.status)
		}
	}
}
