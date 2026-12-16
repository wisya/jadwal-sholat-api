package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRateLimit(t *testing.T) {
	for _, trust := range []bool{false, true} {
		h := RateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }), 1, trust)
		hit := func(path, ip string, want int) {
			r := httptest.NewRequest("GET", path, nil)
			r.Header.Set("Fly-Client-IP", ip)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != want || want == 429 && w.Header().Get("Retry-After") != "1" {
				t.Fatalf("got %d, want %d", w.Code, want)
			}
		}
		hit("/", "192.0.2.1", 204)
		hit("/", "192.0.2.1", 429)
		hit("/api/v1/health", "192.0.2.1", 204)
		if trust {
			hit("/", "192.0.2.2", 204)
		} else {
			hit("/", "192.0.2.2", 429)
		}
	}
}
