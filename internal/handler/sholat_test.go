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

func TestScheduleMethods(t *testing.T) {
	for _, tc := range []struct {
		name, period, query string
		handler             http.HandlerFunc
	}{
		{"day", "2026-01-15", "", GetJadwal},
		{"month", "2026-01", "", GetJadwal},
		{"today", "", "", GetJadwalToday},
		{"coords", "", "lat=-6.1862&lng=106.834&elev=8&tanggal=2026-01-15&", GetJadwalByKoordinat},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := func(param string, code int) string {
				t.Helper()
				r := httptest.NewRequest("GET", "/?"+tc.query+param, nil)
				r.SetPathValue("id", "3171")
				r.SetPathValue("period", tc.period)
				w := httptest.NewRecorder()
				tc.handler(w, r)
				if w.Code != code {
					t.Fatalf("%s: got %d, want %d", param, w.Code, code)
				}
				return w.Body.String()
			}
			base := request("", 200)
			mixed := request("method=mixed", 200)
			tiered := request("method=tiered", 200)
			if tiered == base || request("method=tiered", 200) != tiered || (tc.name == "month" && tiered == mixed) || base == mixed || request("method=default", 200) != base || request("method=mixed", 200) != mixed {
				t.Fatal("unexpected method selection or cache collision")
			}
			if tc.name != "today" {
				for body, want := range map[string]string{base: "12:03", mixed: "12:05"} {
					var resp struct {
						Data struct{ Jadwal json.RawMessage }
					}
					if err := json.Unmarshal([]byte(body), &resp); err != nil {
						t.Fatal(err)
					}
					raw := resp.Data.Jadwal
					if tc.name == "month" {
						var days map[string]json.RawMessage
						if err := json.Unmarshal(raw, &days); err != nil {
							t.Fatal(err)
						}
						raw = days["2026-01-15"]
					}
					var day model.Jadwal
					if err := json.Unmarshal(raw, &day); err != nil {
						t.Fatal(err)
					}
					if day.Dzuhur != want || day.Terbit != "05:46" {
						t.Errorf("unexpected schedule %+v", day)
					}
				}
			}
			for _, param := range []string{"method=", "method=unknown", "method=default&method=mixed"} {
				request(param, 400)
			}
		})
	}
}

func TestStaticSchedules(t *testing.T) {
	request := func(period, query string, code int) json.RawMessage {
		t.Helper()
		r := httptest.NewRequest("GET", "/?"+query, nil)
		r.SetPathValue("id", "3171")
		r.SetPathValue("period", period)
		w := httptest.NewRecorder()
		if period == "koordinat" {
			GetJadwalByKoordinat(w, r)
		} else {
			GetJadwal(w, r)
		}
		if w.Code != code {
			t.Fatalf("%s: %d %s", period, w.Code, w.Body)
		}
		var resp struct {
			Status bool
			Data   struct {
				ID     string
				Jadwal json.RawMessage
			}
		}
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatal(err)
		}
		if resp.Status != (code == 200) || (resp.Status && resp.Data.ID != "3171") {
			t.Fatal(w.Body)
		}
		return resp.Data.Jadwal
	}
	const method = "method=static"
	var month map[string]model.Jadwal
	if err := json.Unmarshal(request("2026-01", method, 200), &month); err != nil {
		t.Fatal(err)
	}
	var day model.Jadwal
	if err := json.Unmarshal(request("2026-01-01", method, 200), &day); err != nil {
		t.Fatal(err)
	}
	want := model.Jadwal{Tanggal: "Kamis, 01/01/2026", Imsak: "04:09", Subuh: "04:19", Terbit: "05:39", Dhuha: "06:08", Dzuhur: "12:00", Ashar: "15:26", Maghrib: "18:14", Isya: "19:29"}
	if len(month) != 31 || day != want || month["2026-01-01"] != want {
		t.Fatalf("jadwal arsip berbeda: %+v", day)
	}
	request("1900-01-01", method, 404)
	request("1900-01", method, 404)
	request("2026-02-29", method, 400)
	request("2026-01", method+"&method=mixed", 400)
	request("koordinat", method+"&lat=-6.17&lng=106.83", 400)
}
