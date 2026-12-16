package middleware

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type bucket struct {
	last   time.Time
	tokens float64
}

func RateLimit(next http.Handler, rate int, flyProxy bool) http.Handler {
	if rate <= 0 {
		return next
	}
	var mu sync.Mutex
	clients := make(map[string]bucket)
	lastSweep := time.Now()
	allow := func(ip string) bool {
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		if now.Sub(lastSweep) >= time.Minute {
			for k, b := range clients {
				if now.Sub(b.last) > time.Minute {
					delete(clients, k)
				}
			}
			lastSweep = now
		}
		b, ok := clients[ip]
		if !ok {
			if len(clients) >= 16384 {
				return false
			}
			b.tokens = float64(rate)
		} else {
			b.tokens = min(float64(rate), b.tokens+now.Sub(b.last).Seconds()*float64(rate))
		}
		b.last = now
		accepted := b.tokens >= 1
		if accepted {
			b.tokens--
		}
		clients[ip] = b
		return accepted
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/health" {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				ip = r.RemoteAddr
			}
			if flyProxy {
				if addr := net.ParseIP(r.Header.Get("Fly-Client-IP")); addr != nil {
					ip = addr.String()
				}
			}
			if !allow(ip) {
				w.Header().Set("Retry-After", "1")
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Cache-Control", "no-store")
				w.WriteHeader(http.StatusTooManyRequests)
				fmt.Fprintln(w, `{"status":false,"message":"Terlalu banyak permintaan. Coba lagi nanti."}`)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
