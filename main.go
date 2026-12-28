package main

import (
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/wisya/jadwal-sholat-api/data"
	"github.com/wisya/jadwal-sholat-api/internal/handler"
	"github.com/wisya/jadwal-sholat-api/internal/middleware"
	"github.com/wisya/jadwal-sholat-api/internal/service"
)

func logCache() {
	if h, m := handler.DrainResponseStats(); h+m > 0 {
		slog.Info("response_cache", "hits", h, "misses", m)
	}
	hits, misses := service.DrainMonthStats()
	if hits+misses > 0 {
		slog.Info("month_cache", "hits", hits, "misses", misses)
	}
}
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	// 1) Load data kota dari embedded JSON
	if err := service.InitCities(data.CitiesJSON); err != nil {
		log.Fatalf("❌ Gagal load data kota: %v", err)
	}
	log.Println("✅ Data kota berhasil dimuat")

	mux := routes()

	rate := 30
	if raw, ok := os.LookupEnv("RATE_LIMIT_RPS"); ok {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			log.Fatal("RATE_LIMIT_RPS harus bilangan bulat nonnegatif")
		}
		rate = n
	}
	h := middleware.Logger(middleware.CORS(middleware.RateLimit(mux, rate, os.Getenv("TRUST_FLY_PROXY") == "1")))

	// 4) Configure HTTP Server dengan Graceful Shutdown
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	addr := ":" + port
	srv := &http.Server{
		Addr:           addr,
		Handler:        h,
		MaxHeaderBytes: 32 << 10, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Channel untuk menangkap sinyal shutdown OS
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(stop)

	go func() {
		slog.Info("server starting", "address", addr, "rate_limit_rps", rate)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("❌ Server error: %v", err)
		}
	}()

	// Menunggu sinyal pemadaman (SIGINT/SIGTERM)
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
running:
	for {
		select {
		case <-ticker.C:
			logCache()
		case <-stop:
			break running
		}
	}
	log.Println("🛑 Mematikan server secara halus (graceful shutdown)...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		_ = srv.Close()
		log.Fatalf("❌ Gagal mematikan server secara halus: %v", err)
	}

	logCache()
	log.Println("✅ Server berhasil dimatikan dengan aman")
}

func routes() *http.ServeMux {
	// 2) Setup routing (Go 1.22+ enhanced ServeMux)
	mux := http.NewServeMux()
	handler.RegisterDiscovery(mux)

	// Sholat endpoints
	mux.HandleFunc("GET /api/v1/sholat", handler.NoIndex(handler.GetInfo))
	mux.HandleFunc("GET /api/v1/sholat/kota/semua", handler.NoIndex(handler.GetAllCities))
	mux.HandleFunc("GET /api/v1/sholat/kota/cari/{keyword}", handler.NoIndex(handler.SearchCities))
	mux.HandleFunc("GET /api/v1/sholat/kota/{id}", handler.NoIndex(handler.GetCityByID))
	mux.HandleFunc("GET /api/v1/sholat/jadwal/koordinat", handler.NoIndex(handler.GetJadwalByKoordinat))
	mux.HandleFunc("GET /api/v1/sholat/jadwal/{id}/today", handler.NoIndex(handler.GetJadwalToday))
	mux.HandleFunc("GET /api/v1/sholat/jadwal/{id}/{period}", handler.NoIndex(handler.GetJadwal))

	mux.HandleFunc("GET /api/v1/sholat/jadwal/{id}", handler.NoIndex(handler.GetJadwal))
	mux.HandleFunc("GET /api/v1/sholat/kota/terdekat", handler.NoIndex(handler.Nearest))
	mux.HandleFunc("GET /api/v1/sholat/kiblat", handler.NoIndex(handler.Qibla))
	mux.HandleFunc("GET /api/v1/sholat/next/{id}", handler.NoIndex(handler.Next))
	mux.HandleFunc("GET /api/v1/sholat/hijriah/{tanggal}", handler.NoIndex(handler.Hijri))

	// Documentation endpoints
	mux.HandleFunc("GET /api/v1/openapi.json", handler.NoIndex(handler.ServeOpenAPI))
	mux.HandleFunc("GET /api/v1/docs", handler.ServeDocs)

	// Health endpoint
	mux.HandleFunc("GET /api/v1/health", handler.NoIndex(handler.HealthCheck))

	return mux
}
