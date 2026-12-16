package main

import (
	"net/http/httptest"
	"testing"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/handler"
	"github.com/wisya/jadwal-sholat-api/internal/service"
)

func BenchmarkAPI(b *testing.B) {
	if err := service.InitCities(data.CitiesJSON); err != nil {
		b.Fatal(err)
	}
	for _, p := range []string{"2026-01", "2026-01-15", "coords", "static"} {
		b.Run(p, func(b *testing.B) {
			r := httptest.NewRequest("GET", "/?lat=-6&lng=106&tz=Asia/Jakarta&elev=10&tanggal=2026-01-15", nil)
			r.SetPathValue("id", "3171")
			r.SetPathValue("period", p)
			h := handler.GetJadwal
			if p == "static" {
				r.URL.RawQuery = "method=static"
				r.SetPathValue("period", "2026-01")
			}
			if p == "coords" {
				h = handler.GetJadwalByKoordinat
			}
			for b.Loop() {
				w := httptest.NewRecorder()
				h(w, r)
				if w.Code != 200 || w.Body.Len() == 0 {
					b.Fatal(w.Code)
				}
			}
		})
	}
}
