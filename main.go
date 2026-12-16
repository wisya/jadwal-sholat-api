package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/handler"
	"github.com/wisya/jadwal-sholat-api/internal/middleware"
	"github.com/wisya/jadwal-sholat-api/internal/service"
)

func main() {
	// 1) Load data kota dari embedded JSON
	if err := service.InitCities(data.CitiesJSON); err != nil {
		log.Fatalf("❌ Gagal load data kota: %v", err)
	}
	log.Println("✅ Data kota berhasil dimuat")

	mux := routes()

	// 3) Terapkan middleware: Logger → CORS → Router
	var h http.Handler = mux
	h = middleware.CORS(h)
	h = middleware.Logger(h)

	// 4) Configure HTTP Server dengan Graceful Shutdown
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	addr := ":" + port
	srv := &http.Server{
		Addr:         addr,
		Handler:      h,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Channel untuk menangkap sinyal shutdown OS
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Printf("🕌 Jadwal Sholat API berjalan di http://localhost%s\n", addr)
		fmt.Printf("📖 Health check: http://localhost%s/api/v1/health\n", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("❌ Server error: %v", err)
		}
	}()

	// Menunggu sinyal pemadaman (SIGINT/SIGTERM)
	<-stop
	log.Println("🛑 Mematikan server secara halus (graceful shutdown)...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Gagal mematikan server secara halus: %v", err)
	}

	log.Println("✅ Server berhasil dimatikan dengan aman")
}

func routes() *http.ServeMux {
	// 2) Setup routing (Go 1.22+ enhanced ServeMux)
	mux := http.NewServeMux()

	// Sholat endpoints
	mux.HandleFunc("GET /api/v1/sholat", handler.GetInfo)
	mux.HandleFunc("GET /api/v1/sholat/kota/semua", handler.GetAllCities)
	mux.HandleFunc("GET /api/v1/sholat/kota/cari/{keyword}", handler.SearchCities)
	mux.HandleFunc("GET /api/v1/sholat/kota/{id}", handler.GetCityByID)
	mux.HandleFunc("GET /api/v1/sholat/jadwal/koordinat", handler.GetJadwalByKoordinat)
	mux.HandleFunc("GET /api/v1/sholat/jadwal/{id}/today", handler.GetJadwalToday)
	mux.HandleFunc("GET /api/v1/sholat/jadwal/{id}/{period}", handler.GetJadwal)

	mux.HandleFunc("GET /api/v1/sholat/jadwal/{id}", handler.GetJadwal)
	mux.HandleFunc("GET /api/v1/sholat/kota/terdekat", handler.Nearest)
	mux.HandleFunc("GET /api/v1/sholat/kiblat", handler.Qibla)
	mux.HandleFunc("GET /api/v1/sholat/next/{id}", handler.Next)
	mux.HandleFunc("GET /api/v1/sholat/hijriah/{tanggal}", handler.Hijri)

	// Documentation endpoints
	mux.HandleFunc("GET /api/v1/openapi.json", handler.ServeOpenAPI)
	mux.HandleFunc("GET /api/v1/docs", handler.ServeDocs)

	// Health endpoint
	mux.HandleFunc("GET /api/v1/health", handler.HealthCheck)

	return mux
}
