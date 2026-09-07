package handler

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/model"
	"github.com/wisya/jadwal-sholat-api/internal/service"
)

var (
	dailyPattern   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	monthlyPattern = regexp.MustCompile(`^\d{4}-\d{2}$`)
)

func writeJSON(w http.ResponseWriter, statusCode int, resp model.APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(resp)
}

func GetInfo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=86400")
	writeJSON(w, http.StatusOK, model.APIResponse{
		Status:  true,
		Message: "success",
		Data: map[string]any{
			"name":    "Jadwal Sholat API",
			"desc":    "API jadwal sholat dengan perhitungan metode Kemenag RI",
			"lang":    "Indonesia",
			"version": "1.0.0",
			"method":  "Kemenag RI (SIHAT)",
			"parameters": map[string]string{
				"subuh":    "-20°",
				"isya":     "-18°",
				"dhuha":    "+4.5°",
				"ashar":    "Syafi'i (shadow factor 1)",
				"ihtiyati": "+2 menit",
			},
		},
	})
}

func GetAllCities(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=86400")
	data := service.GetAllCities()
	writeJSON(w, http.StatusOK, model.APIResponse{
		Status:  true,
		Message: "success",
		Data:    data,
	})
}

func GetCityByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	city := service.GetCityByID(id)

	if city == nil {
		writeJSON(w, http.StatusNotFound, model.APIResponse{
			Status:  false,
			Message: "Kota dengan ID \"" + id + "\" tidak ditemukan.",
		})
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=86400")
	writeJSON(w, http.StatusOK, model.APIResponse{
		Status:  true,
		Message: "success",
		Data: model.CityShort{
			ID:     city.ID,
			Lokasi: city.Lokasi,
		},
	})
}

func SearchCities(w http.ResponseWriter, r *http.Request) {
	keyword := r.PathValue("keyword")

	if len(keyword) < 3 {
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: "Keyword minimal 3 karakter.",
		})
		return
	}

	data := service.SearchCities(keyword)

	if len(data) == 0 {
		writeJSON(w, http.StatusNotFound, model.APIResponse{
			Status:  false,
			Message: "Tidak ditemukan kota untuk keyword \"" + keyword + "\".",
		})
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, http.StatusOK, model.APIResponse{
		Status:  true,
		Message: "success",
		Data:    data,
	})
}

func GetJadwalToday(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	result, err := service.GetJadwalHariIni(id)

	if err != nil {
		writeJSON(w, http.StatusNotFound, model.APIResponse{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, http.StatusOK, model.APIResponse{
		Status:  true,
		Message: "success",
		Data:    result,
	})
}

func GetJadwal(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	period := r.PathValue("period")

	var result *model.JadwalResult
	var err error

	switch {
	case dailyPattern.MatchString(period):
		result, err = service.GetJadwalHarian(id, period)
	case monthlyPattern.MatchString(period):
		result, err = service.GetJadwalBulanan(id, period)
	default:
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: "Format period tidak valid. Gunakan YYYY-MM-DD (harian) atau YYYY-MM (bulanan).",
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusNotFound, model.APIResponse{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=86400")
	writeJSON(w, http.StatusOK, model.APIResponse{
		Status:  true,
		Message: "success",
		Data:    result,
	})
}

func GetJadwalByKoordinat(w http.ResponseWriter, r *http.Request) {
	latStr := r.URL.Query().Get("lat")
	lngStr := r.URL.Query().Get("lng")
	tzStr := r.URL.Query().Get("tz")
	elevStr := r.URL.Query().Get("elev")
	dateStr := r.URL.Query().Get("tanggal")

	if latStr == "" || lngStr == "" {
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: "Parameter lat dan lng wajib diisi.",
		})
		return
	}

	lat, err1 := strconv.ParseFloat(latStr, 64)
	lng, err2 := strconv.ParseFloat(lngStr, 64)
	if err1 != nil || err2 != nil {
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: "Format lat/lng tidak valid.",
		})
		return
	}

	if lat < -90 || lat > 90 {
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: "Latitude harus berada dalam rentang -90 hingga 90.",
		})
		return
	}
	if lng < -180 || lng > 180 {
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: "Longitude harus berada dalam rentang -180 hingga 180.",
		})
		return
	}

	var elev float64
	if elevStr != "" {
		if parsedElev, err := strconv.ParseFloat(elevStr, 64); err == nil {
			if parsedElev < -500 || parsedElev > 9000 {
				writeJSON(w, http.StatusBadRequest, model.APIResponse{
					Status:  false,
					Message: "Elevasi harus berada dalam rentang -500 hingga 9000 meter.",
				})
				return
			}
			elev = parsedElev
		} else {
			writeJSON(w, http.StatusBadRequest, model.APIResponse{
				Status:  false,
				Message: "Format elevasi tidak valid.",
			})
			return
		}
	}

	if tzStr == "" {
		tzStr = "Asia/Jakarta" // Default
	}
	if dateStr == "" {
		dateStr = time.Now().Format("2006-01-02") // Default hari ini
	}

	result, err := service.GetJadwalByKoordinat(lat, lng, elev, tzStr, dateStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, http.StatusOK, model.APIResponse{
		Status:  true,
		Message: "success",
		Data:    result,
	})
}
