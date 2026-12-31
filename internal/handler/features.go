package handler

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/model"
	"github.com/wisya/jadwal-sholat-api/internal/service"
)

func coordinates(w http.ResponseWriter, r *http.Request) (float64, float64, bool) {
	q, ok := queryParams(w, r)
	if !ok {
		return 0, 0, false
	}
	lat, e := strconv.ParseFloat(q.Get("lat"), 64)
	lng, f := strconv.ParseFloat(q.Get("lng"), 64)
	if e != nil || f != nil || math.IsNaN(lat) || math.IsNaN(lng) || math.Abs(lat) > 90 || math.Abs(lng) > 180 {
		writeJSON(w, 400, model.APIResponse{Message: "Koordinat tidak valid."})
		return 0, 0, false
	}
	return lat, lng, true
}

func Nearest(w http.ResponseWriter, r *http.Request) {
	lat, lng, ok := coordinates(w, r)
	if !ok {
		return
	}
	city, km := service.NearestCity(lat, lng)
	if city == nil {
		writeJSON(w, 404, model.APIResponse{Message: "Tidak ada kota."})
		return
	}
	scheduleJSON(map[string]any{"id": city.ID, "lokasi": city.Lokasi, "provinsi": city.Provinsi, "jarak_km": math.Round(km*1000) / 1000, "koordinat": model.Koordinat{Lat: city.Lat, Lng: city.Lng}}).serve(w, r, "private, max-age=3600")
}

func Qibla(w http.ResponseWriter, r *http.Request) {
	lat, lng, ok := coordinates(w, r)
	if !ok {
		return
	}
	angle, valid := service.QiblaBearing(lat, lng)
	if !valid {
		writeJSON(w, 400, model.APIResponse{Message: "Arah kiblat tidak terdefinisi di titik ini."})
		return
	}
	scheduleJSON(map[string]any{"azimut_derajat": math.Mod(math.Round(angle*100)/100, 360), "acuan": "utara sejati, searah jarum jam"}).serve(w, r, "private, max-age=86400")
}

func Next(w http.ResponseWriter, r *http.Request) {
	q, ok := queryParams(w, r)
	if !ok {
		return
	}
	method, ok := scheduleMethod(w, q)
	if !ok {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	result, err := service.NextPrayer(r.PathValue("id"), time.Now(), method)
	if err != nil {
		scheduleError(w, err)
		return
	}
	writeJSON(w, 200, model.APIResponse{Status: true, Message: "success", Data: result})
}

func Hijri(w http.ResponseWriter, r *http.Request) {
	day := r.PathValue("tanggal")
	date, err := time.Parse(time.DateOnly, day)
	q, ok := queryParams(w, r)
	if !ok {
		return
	}
	shift := 0
	if values, found := q["koreksi"]; found {
		n, e := strconv.Atoi(values[0])
		if len(values) != 1 || e != nil || n < -2 || n > 2 {
			scheduleError(w, service.ErrInvalidPeriod)
			return
		}
		shift = n
	}
	hijri, method, valid := service.Hijri(date.AddDate(0, 0, shift))
	if err != nil || !valid {
		scheduleError(w, service.ErrInvalidPeriod)
		return
	}
	scheduleJSON(map[string]string{"masehi": day, "hijriah": hijri, "metode": method}).serve(w, r, "public, max-age=3600")
}
