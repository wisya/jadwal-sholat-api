package middleware

import (
	"log/slog"
	"net/http"
	"time"
)

type logWriter struct {
	http.ResponseWriter
	status, size int
}

func (w *logWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *logWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}
func (w *logWriter) Write(p []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(p)
	w.size += n
	return n, err
}

// Catat pola rute tanpa query GPS, kata pencarian atau alamat klien.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		out := &logWriter{ResponseWriter: w}
		next.ServeHTTP(out, r)
		if out.status == 0 {
			out.status = http.StatusOK
		}
		slog.Info("http", "method", r.Method, "route", r.Pattern, "status", out.status, "bytes", out.size, "duration_us", time.Since(start).Microseconds())
	})
}
