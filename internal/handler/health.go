package handler

import (
	"net/http"
	"time"

	"github.com/wisya/jadwal-sholat-api/internal/model"
)

var startTime = time.Now()

// HealthCheck mengembalikan status server.
// GET /api/v1/health
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	uptime := time.Since(startTime)

	writeJSON(w, http.StatusOK, model.APIResponse{
		Status:  true,
		Message: "ok",
		Data: map[string]any{
			"serverTime":    time.Now().Format(time.RFC3339),
			"startedAt":     startTime.Format(time.RFC3339),
			"uptimeSeconds": int(uptime.Seconds()),
			"humanReadable": uptime.Round(time.Second).String(),
		},
	})
}
