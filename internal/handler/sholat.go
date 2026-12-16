package handler

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/calculation"
	"github.com/wisya/jadwal-sholat-api/internal/config"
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
			"method":  "tiered",
			"parameters": map[string]string{
				"subuh":    "-20° (−21° mulai 1750 m)",
				"isya":     "-18° (−19° mulai 1750 m)",
				"dhuha":    "+4.5°",
				"ashar":    "Syafi'i (shadow factor 1)",
				"ihtiyati": "Dzuhur +3, Terbit -2, lainnya +2 menit",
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

func todayCacheControl(now time.Time) string {
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	seconds := min(3600, int(midnight.Sub(now)/time.Second))
	return "public, max-age=" + strconv.Itoa(seconds)
}

func queryParams(w http.ResponseWriter, r *http.Request) (url.Values, bool) {
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		writeJSON(w, 400, model.APIResponse{Message: "Format query tidak valid."})
		return nil, false
	}
	for key, values := range q {
		if len(values) != 1 || values[0] == "" || key == "" {
			writeJSON(w, 400, model.APIResponse{Message: "Parameter tidak boleh kosong atau berulang."})
			return nil, false
		}
	}
	return q, true
}

func scheduleMethod(w http.ResponseWriter, q url.Values) (calculation.Method, bool) {
	values, exists := q["method"]
	if !exists {
		return calculation.Default, true
	}
	if len(values) == 1 {
		switch calculation.Method(values[0]) {
		case "default", calculation.Tiered:
			return calculation.Tiered, true
		case service.Auto:
			return service.Auto, true
		case service.Static:
			return service.Static, true
		}
	}
	writeJSON(w, http.StatusBadRequest, model.APIResponse{Message: "Gunakan satu parameter method bernilai tiered, default, auto, atau static."})
	return "", false
}

func scheduleError(w http.ResponseWriter, err error) {
	status := http.StatusNotFound
	switch {
	case errors.Is(err, service.ErrInvalidPeriod):
		status = http.StatusBadRequest
	case errors.Is(err, service.ErrStaticArchive):
		status = http.StatusInternalServerError
	}
	writeJSON(w, status, model.APIResponse{Message: err.Error()})
}

func GetJadwalToday(w http.ResponseWriter, r *http.Request) {
	q, ok := queryParams(w, r)
	if !ok {
		return
	}
	method, valid := scheduleMethod(w, q)
	if !valid {
		return
	}
	id := r.PathValue("id")
	result, now, err := service.GetJadwalHariIni(id, method)

	if err != nil {
		scheduleError(w, err)
		return
	}

	scheduleJSON(result).serve(w, r, todayCacheControl(now))
}

func GetJadwal(w http.ResponseWriter, r *http.Request) {
	q, ok := queryParams(w, r)
	if !ok {
		return
	}
	method, valid := scheduleMethod(w, q)
	if !valid {
		return
	}
	id := r.PathValue("id")
	period := r.PathValue("period")
	if period == "" || len(period) == 4 {
		start, end := q.Get("start"), q.Get("end")
		if period != "" {
			if start != "" || end != "" {
				scheduleError(w, service.ErrInvalidPeriod)
				return
			}
			start, end = period+"-01-01", period+"-12-31"
		}
		result, err := service.ScheduleRange(id, start, end, method)
		if err != nil {
			scheduleError(w, err)
			return
		}
		scheduleJSON(result).serve(w, r, "public, max-age=86400")
		return
	}
	if q.Has("start") || q.Has("end") {
		scheduleError(w, service.ErrInvalidPeriod)
		return
	}
	key := scheduleKey{id, period, method}
	if v, ok := cachedSchedule(key); ok {
		v.serve(w, r, "public, max-age=86400")
		return
	}

	var result *model.JadwalResult
	var err error

	switch {
	case dailyPattern.MatchString(period):
		result, err = service.GetJadwalHarian(id, period, method)
	case monthlyPattern.MatchString(period):
		result, err = service.GetJadwalBulanan(id, period, method)
	default:
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: "Format period tidak valid. Gunakan YYYY-MM-DD, YYYY-MM atau YYYY.",
		})
		return
	}

	if err != nil {
		scheduleError(w, err)
		return
	}

	v := scheduleJSON(result)
	if v.body != nil {
		saveSchedule(key, v)
	}
	v.serve(w, r, "public, max-age=86400")
}

func GetJadwalByKoordinat(w http.ResponseWriter, r *http.Request) {
	q, ok := queryParams(w, r)
	if !ok {
		return
	}
	method, valid := scheduleMethod(w, q)
	if !valid {
		return
	}
	latStr := q.Get("lat")
	lngStr := q.Get("lng")
	tzStr := q.Get("tz")
	elevStr := q.Get("elev")
	dateStr := q.Get("tanggal")

	if latStr == "" || lngStr == "" {
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: "Parameter lat dan lng wajib diisi.",
		})
		return
	}

	lat, err1 := strconv.ParseFloat(latStr, 64)
	lng, err2 := strconv.ParseFloat(lngStr, 64)
	if err1 != nil || err2 != nil || math.IsNaN(lat) || math.IsNaN(lng) {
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
			if math.IsNaN(parsedElev) || parsedElev < -500 || parsedElev > 9000 {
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
	offset, ok := config.TimezoneOffset[tzStr]
	if !ok {
		writeJSON(w, http.StatusBadRequest, model.APIResponse{Status: false, Message: "Zona waktu tidak valid."})
		return
	}
	cacheControl := "public, max-age=3600"
	if dateStr == "" {
		now := service.LocalTime(time.Now(), offset)
		dateStr = now.Format(time.DateOnly)
		cacheControl = todayCacheControl(now)
	}

	result, err := service.GetJadwalByKoordinat(lat, lng, elev, offset, dateStr, method)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, model.APIResponse{
			Status:  false,
			Message: err.Error(),
		})
		return
	}

	result.Meta.Zone = tzStr
	scheduleJSON(result).serve(w, r, cacheControl)
}
